package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"sort"
	"strings"
	"time"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/flashcard"
	"live_server/internal/pkg/gemini"
	"live_server/internal/pkg/hash"
	"live_server/internal/pkg/ydoc"
	"live_server/internal/repository"
	"live_server/internal/ws"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type FlashcardDeps struct {
	Cards      *repository.FlashcardRepository
	Sets       *repository.FlashcardSetRepository
	Progress   *repository.FlashcardProgressRepository
	Files      *repository.FileRepository
	Folders    *repository.FolderRepository
	Workspaces *repository.WorkspaceRepository
}

type FlashcardService struct {
	FlashcardDeps

	guard    *Guard
	usage    *UsageService
	activity *ActivityService
	ai       *gemini.Client
	hub      *ws.Hub
	log      *slog.Logger
	useMock  bool
}

func NewFlashcardService(deps FlashcardDeps, guard *Guard, usage *UsageService, activity *ActivityService, ai *gemini.Client, hub *ws.Hub, log *slog.Logger, useMock bool) *FlashcardService {
	return &FlashcardService{
		FlashcardDeps: deps,
		guard:         guard,
		usage:         usage,
		activity:      activity,
		ai:            ai,
		hub:           hub,
		log:           log,
		useMock:       useMock,
	}
}

type GenerateRequest struct {
	WorkspaceID  bson.ObjectID
	FolderID     *bson.ObjectID
	ResourceID   bson.ObjectID
	ResourceType model.ResourceType
	CardCount    int
	DesiredTypes []string
	TimeZone     string
	UserID       bson.ObjectID
}

type GenerateResult struct {
	Flashcards []model.Flashcard   `json:"flashcards"`
	Set        *model.FlashcardSet `json:"flashcardSet"`
}

func (s *FlashcardService) Generate(ctx context.Context, req GenerateRequest) (*GenerateResult, error) {
	if req.CardCount <= 0 {
		return nil, apperr.BadRequest("Invalid card count or card count is missing")
	}
	if req.ResourceType == "" {
		return nil, apperr.BadRequest("Invalid resource type or resource type is missing")
	}
	if len(req.DesiredTypes) == 0 {
		req.DesiredTypes = []string{"question-answer", "fill-in-the-blank", "mcq"}
	}

	if _, err := s.guard.Workspace(ctx, req.WorkspaceID, req.UserID); err != nil {
		return nil, err
	}

	existing, err := s.Sets.ByResourceAndCreator(ctx, req.ResourceID, req.ResourceType, req.UserID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, apperr.Conflict("Flashcards already exist for this resource. Delete or regenerate instead.")
	}

	files, err := s.resourceFiles(ctx, req.ResourceID, req.ResourceType)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, apperr.NotFound("No Files found for this resource")
	}

	blocks, lookup := collectBlocks(files)
	chunks := flashcard.ChunkBlocks(blocks, 12000)
	if len(chunks) == 0 {
		fileDiagnostics := make([]map[string]any, 0, len(files))
		for _, file := range files {
			fileDiagnostics = append(fileDiagnostics, map[string]any{
				"fileId":          file.ID.Hex(),
				"title":           file.Title,
				"blockCount":      len(file.Blocks),
				"blockOrderCount": len(file.BlockOrder),
				"plainTextChars":  len(strings.TrimSpace(file.PlainText)),
				"contentBytes":    len(file.ContentBinary),
			})
		}
		s.log.Warn("flashcard source has no extractable content",
			slog.String("workspaceId", req.WorkspaceID.Hex()),
			slog.String("resourceId", req.ResourceID.Hex()),
			slog.String("resourceType", string(req.ResourceType)),
			slog.Int("fileCount", len(files)),
			slog.Any("files", fileDiagnostics),
		)
		return nil, apperr.BadRequest("No content available to generate flashcards.")
	}

	allowed, usage, err := s.usage.CheckAndIncrement(ctx, req.WorkspaceID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, apperr.Forbidden(monthlyLimitMessage(usage))
	}

	generated := s.generateCards(ctx, req, chunks)
	if len(generated) == 0 {
		return nil, apperr.Internal(nil, "Failed to generate flashcards")
	}
	if len(generated) > req.CardCount {
		generated = generated[:req.CardCount]
	}

	documents := make([]any, 0, len(generated))
	now := time.Now().UTC()
	for _, card := range generated {
		documents = append(documents, buildCard(card, lookup, req, now))
	}

	cardIDs, err := s.Cards.InsertMany(ctx, documents)
	if err != nil {
		return nil, err
	}

	resourceName := s.resourceName(ctx, req.ResourceID, req.ResourceType)
	set := &model.FlashcardSet{
		Title:        flashcard.SetTitle(string(req.ResourceType), resourceName, formatSetTime(now, req.TimeZone)),
		WorkspaceID:  req.WorkspaceID,
		FolderID:     s.resolveFolder(ctx, req),
		ResourceID:   req.ResourceID,
		ResourceType: req.ResourceType,
		CreatedBy:    req.UserID,
		TotalCards:   len(cardIDs),
		Flashcards:   cardIDs,
		DesiredTypes: req.DesiredTypes,
		SourceSnapshot: &model.SourceSnapshot{
			FileIDs:    fileIDs(files),
			BlockCount: len(lookup),
			TotalChars: totalChars(blocks),
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	setID, err := s.Sets.Insert(ctx, set)
	if err != nil {
		return nil, err
	}
	set.ID = setID

	if err := s.Cards.AssignParentSet(ctx, cardIDs, setID); err != nil {
		return nil, err
	}

	workspaceHex := req.WorkspaceID.Hex()
	s.hub.EmitToWorkspace(workspaceHex, ws.EventFlashcardSetCreated, map[string]any{"resourceId": req.ResourceID.Hex()})
	s.hub.EmitTreeUpdate(workspaceHex, ws.TreeUsageUpdated, map[string]any{"workspaceId": workspaceHex}, "")

	var activityFolder, activityFile *bson.ObjectID
	fileTitle, folderTitle := "", ""
	switch req.ResourceType {
	case model.ResourceFile:
		id := req.ResourceID
		activityFile = &id
		fileTitle = resourceName
	case model.ResourceFolder:
		id := req.ResourceID
		activityFolder = &id
		folderTitle = resourceName
	}
	s.activity.FlashcardSetGenerated(ctx, req.WorkspaceID, req.UserID, set.Title, set.TotalCards, activityFolder, activityFile, fileTitle, folderTitle)

	cards, err := s.Cards.BySet(ctx, setID)
	if err != nil {
		return nil, err
	}
	return &GenerateResult{Flashcards: cards, Set: set}, nil
}

func (s *FlashcardService) generateCards(ctx context.Context, req GenerateRequest, chunks [][]flashcard.SourceBlock) []aiCard {
	targets := flashcard.DistributeTargets(req.CardCount, len(chunks))
	system := flashcard.SystemInstruction(req.DesiredTypes, req.CardCount)
	schema := flashcard.Schema()

	out := []aiCard{}
	for i, chunk := range chunks {
		if targets[i] <= 0 {
			continue
		}

		blockIDs := make([]string, 0, len(chunk))
		var sb strings.Builder
		for j, block := range chunk {
			if j > 0 {
				sb.WriteString("\n\n")
			}
			sb.WriteString("[BLOCK:" + block.BlockID + "]\n" + block.Text)
			blockIDs = append(blockIDs, block.BlockID)
		}

		if s.useMock {
			out = append(out, mockCards(targets[i], blockIDs)...)
			s.emitProgress(req, i+1, len(chunks), len(out))
			continue
		}

		raw, err := s.ai.GenerateJSON(ctx, system, flashcard.UserPrompt(sb.String(), i, len(chunks), ""), schema, 8192)
		if err != nil {
			s.log.Warn("flashcard chunk failed", slog.Int("chunk", i+1), slog.String("error", err.Error()))
			continue
		}

		var parsed struct {
			Flashcards []aiCard `json:"flashcards"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			s.log.Warn("flashcard chunk unparseable", slog.Int("chunk", i+1), slog.String("error", err.Error()))
			continue
		}

		for k := range parsed.Flashcards {
			if len(parsed.Flashcards[k].BlockIDsUsed) == 0 {
				parsed.Flashcards[k].BlockIDsUsed = blockIDs
			}
		}
		out = append(out, parsed.Flashcards...)
		s.emitProgress(req, i+1, len(chunks), len(out))
	}
	return out
}

func (s *FlashcardService) emitProgress(req GenerateRequest, done, total, count int) {
	s.hub.EmitToWorkspace(req.WorkspaceID.Hex(), ws.EventGenStatusUpdate, map[string]any{
		"resourceId":   req.ResourceID.Hex(),
		"workspaceId":  req.WorkspaceID.Hex(),
		"progress":     done * 100 / total,
		"currentCount": count,
		"totalCards":   req.CardCount,
	})
}

type aiCard struct {
	Type          string   `json:"type"`
	Question      string   `json:"question"`
	Answer        string   `json:"answer"`
	Options       []string `json:"options"`
	Diagram       string   `json:"diagram"`
	SourceContext string   `json:"source_context"`
	BlockIDsUsed  []string `json:"blockIdsUsed"`
}

type blockRef struct {
	FileID      bson.ObjectID
	UpdatedAt   time.Time
	ContentHash string
}

func collectBlocks(files []model.File) ([]flashcard.SourceBlock, map[string]blockRef) {
	blocks := []flashcard.SourceBlock{}
	lookup := map[string]blockRef{}

	for _, file := range files {
		order := file.BlockOrder
		if len(order) == 0 && len(file.Blocks) > 0 {
			order = make([]string, 0, len(file.Blocks))
			for blockID := range file.Blocks {
				order = append(order, blockID)
			}
			sort.Strings(order)
		}

		fileHadContent := false
		for _, blockID := range order {
			block, ok := file.Blocks[blockID]
			if !ok {
				continue
			}
			text := blockText(block)
			if strings.TrimSpace(text) == "" {
				continue
			}
			blocks = append(blocks, flashcard.SourceBlock{
				FileID:      file.ID.Hex(),
				BlockID:     blockID,
				Text:        text,
				ContentHash: block.ContentHash,
			})
			fileHadContent = true
			lookup[blockID] = blockRef{FileID: file.ID, UpdatedAt: block.UpdatedAt, ContentHash: block.ContentHash}
		}

		// Compatibility fallback for legacy/imported files that have derived text
		// but no persisted block map/order yet.
		if !fileHadContent && strings.TrimSpace(file.PlainText) != "" {
			blockID := "file:" + file.ID.Hex()
			blocks = append(blocks, flashcard.SourceBlock{
				FileID: file.ID.Hex(), BlockID: blockID, Text: file.PlainText,
				ContentHash: file.ContentHash,
			})
			lookup[blockID] = blockRef{FileID: file.ID, UpdatedAt: file.ContentLastModified, ContentHash: file.ContentHash}
			fileHadContent = true
		}

		// Last-resort source for realtime documents whose derived fields have not
		// been persisted yet (for example, a recently edited document).
		if !fileHadContent && len(file.ContentBinary) > 0 {
			extracted, err := ydoc.ExtractBlocks(file.ContentBinary)
			if err != nil {
				continue
			}
			for _, block := range extracted {
				text := block.StructuredText
				if strings.TrimSpace(text) == "" {
					text = block.PlainText
				}
				if strings.TrimSpace(text) == "" {
					continue
				}
				contentHash := hash.SHA256Hex(block.PlainText)[:16]
				blocks = append(blocks, flashcard.SourceBlock{
					FileID: file.ID.Hex(), BlockID: block.ID, Text: text,
					ContentHash: contentHash,
				})
				lookup[block.ID] = blockRef{FileID: file.ID, UpdatedAt: block.UpdatedAt, ContentHash: contentHash}
			}
		}
	}
	return blocks, lookup
}

func blockText(block model.Block) string {
	if s, ok := block.StructuredText.(string); ok && s != "" {
		return s
	}
	if block.PlainText != "" {
		return block.PlainText
	}
	if s, ok := block.Content.(string); ok {
		return s
	}
	return ""
}

func buildCard(card aiCard, lookup map[string]blockRef, req GenerateRequest, now time.Time) model.Flashcard {
	safeIDs := []string{}
	fileSet := map[bson.ObjectID]bool{}
	state := map[string]model.BlockState{}

	for _, id := range card.BlockIDsUsed {
		ref, ok := lookup[id]
		if !ok {
			continue
		}
		safeIDs = append(safeIDs, id)
		fileSet[ref.FileID] = true
		state[id] = model.BlockState{UpdatedAt: ref.UpdatedAt, ContentHash: ref.ContentHash}
	}

	files := make([]bson.ObjectID, 0, len(fileSet))
	for id := range fileSet {
		files = append(files, id)
	}

	source := model.FlashcardSource{FileIDs: files, BlockIDs: safeIDs, BlocksState: state}
	if len(safeIDs) > 0 {
		source.StartBlockID = safeIDs[0]
		source.EndBlockID = safeIDs[len(safeIDs)-1]
	}

	return model.Flashcard{
		Question:      card.Question,
		Answer:        card.Answer,
		Type:          model.FlashcardType(card.Type),
		Options:       card.Options,
		Diagram:       card.Diagram,
		SourceContext: card.SourceContext,
		ResourceID:    req.ResourceID,
		ResourceType:  req.ResourceType,
		CreatedBy:     req.UserID,
		Source:        source,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func (s *FlashcardService) resourceFiles(ctx context.Context, resourceID bson.ObjectID, resourceType model.ResourceType) ([]model.File, error) {
	switch resourceType {
	case model.ResourceWorkspace:
		return s.Files.ByWorkspace(ctx, resourceID)
	case model.ResourceFolder:
		return s.Files.ByFolder(ctx, resourceID)
	case model.ResourceFile:
		file, err := s.Files.FindByID(ctx, resourceID)
		if err != nil {
			return nil, err
		}
		return []model.File{*file}, nil
	}
	return nil, apperr.BadRequest("Invalid resource type or resource type is missing")
}

func (s *FlashcardService) resourceName(ctx context.Context, resourceID bson.ObjectID, resourceType model.ResourceType) string {
	switch resourceType {
	case model.ResourceWorkspace:
		if w, err := s.Workspaces.FindByID(ctx, resourceID); err == nil {
			return fallback(w.Title, "Workspace")
		}
		return "Workspace"
	case model.ResourceFolder:
		if f, err := s.Folders.FindByID(ctx, resourceID); err == nil {
			return fallback(f.Title, "Folder")
		}
		return "Folder"
	case model.ResourceFile:
		if f, err := s.Files.FindByID(ctx, resourceID); err == nil {
			return fallback(f.Title, "File")
		}
		return "File"
	}
	return "Unknown"
}

func (s *FlashcardService) resolveFolder(ctx context.Context, req GenerateRequest) *bson.ObjectID {
	switch req.ResourceType {
	case model.ResourceFolder:
		id := req.ResourceID
		return &id
	case model.ResourceFile:
		if req.FolderID != nil {
			return req.FolderID
		}
		if file, err := s.Files.FindByID(ctx, req.ResourceID); err == nil {
			return file.Folder
		}
	}
	return req.FolderID
}

func fileIDs(files []model.File) []bson.ObjectID {
	ids := make([]bson.ObjectID, 0, len(files))
	for _, f := range files {
		ids = append(ids, f.ID)
	}
	return ids
}

func totalChars(blocks []flashcard.SourceBlock) int {
	seen := map[string]bool{}
	total := 0
	for _, b := range blocks {
		if seen[b.BlockID] {
			continue
		}
		seen[b.BlockID] = true
		total += len(b.Text)
	}
	return total
}

func fallback(value, def string) string {
	if strings.TrimSpace(value) == "" {
		return def
	}
	return value
}

func monthlyLimitMessage(usage *Usage) string {
	if usage == nil {
		return "Monthly limit reached."
	}
	return "Monthly limit reached. This workspace has used " +
		itoa(usage.Used) + "/" + itoa(usage.Limit) +
		" flashcard sets this month. Limit resets on " +
		usage.ResetAt.Format("January 2") + "."
}

func mockCards(count int, blockIDs []string) []aiCard {
	out := make([]aiCard, 0, count)
	for i := range count {
		out = append(out, aiCard{
			Type:          "question-answer",
			Question:      "Mock question " + itoa(i+1),
			Answer:        "Mock answer " + itoa(i+1),
			SourceContext: "mock source context",
			BlockIDsUsed:  blockIDs,
		})
	}
	return out
}
