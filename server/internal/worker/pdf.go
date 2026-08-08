package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"live_server/internal/model"
	"live_server/internal/pkg/hash"
	"live_server/internal/pkg/intelligence"
	"live_server/internal/pkg/pdf"
	"live_server/internal/pkg/ydoc"
	"live_server/internal/repository"
	"live_server/internal/ws"

	"github.com/hibiken/asynq"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type PDFHandler struct {
	folders    *repository.FolderRepository
	files      *repository.FileRepository
	workspaces *repository.WorkspaceRepository
	extractor  *pdf.Extractor
	hub        *ws.Hub
	http       *http.Client
	log        *slog.Logger
}

func NewPDFHandler(
	folders *repository.FolderRepository,
	files *repository.FileRepository,
	workspaces *repository.WorkspaceRepository,
	extractor *pdf.Extractor,
	hub *ws.Hub,
	log *slog.Logger,
) *PDFHandler {
	return &PDFHandler{
		folders: folders, files: files, workspaces: workspaces,
		extractor: extractor, hub: hub,
		http: &http.Client{Timeout: 5 * time.Minute},
		log:  log,
	}
}

func (h *PDFHandler) ProcessTask(ctx context.Context, task *asynq.Task) error {
	var payload PDFPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("pdf payload: %w", err)
	}

	folderID, err := bson.ObjectIDFromHex(payload.FolderID)
	if err != nil {
		return fmt.Errorf("pdf folderId: %w", err)
	}
	workspaceID, err := bson.ObjectIDFromHex(payload.WorkspaceID)
	if err != nil {
		return fmt.Errorf("pdf workspaceId: %w", err)
	}

	if err := h.process(ctx, folderID, workspaceID, payload); err != nil {
		h.log.Error("pdf processing failed",
			slog.String("folderId", payload.FolderID),
			slog.String("error", err.Error()),
		)
		_ = h.folders.UpdateByID(ctx, folderID, bson.M{"$set": bson.M{"status": "error"}})
		h.hub.EmitTreeUpdate(payload.WorkspaceID, ws.TreePDFFolderError, map[string]any{
			"folderId": payload.FolderID,
		}, "")
		return err
	}
	return nil
}

func (h *PDFHandler) process(ctx context.Context, folderID, workspaceID bson.ObjectID, payload PDFPayload) error {
	if !h.extractor.Available() {
		return fmt.Errorf("pdf extractor unavailable: check PYTHON_BIN and PDF_EXTRACTOR")
	}

	if _, err := h.files.DeleteByFolder(ctx, folderID); err != nil {
		return err
	}
	if err := h.folders.UpdateByID(ctx, folderID, bson.M{"$set": bson.M{
		"status": "processing", "currentFileCount": 0,
	}}); err != nil {
		return err
	}

	data, err := h.download(ctx, payload.PDFUrl)
	if err != nil {
		return err
	}

	blocks, err := h.extractor.Extract(ctx, data, payload.StartOffset, payload.EndOffset)
	if err != nil {
		return err
	}

	totalPages := payload.EndOffset - payload.StartOffset + 1
	h.hub.EmitTreeUpdate(workspaceID.Hex(), ws.TreePDFParseProgress, map[string]any{
		"folderId":    folderID.Hex(),
		"parsedPages": totalPages,
		"totalPages":  totalPages,
		"percent":     100,
	}, "")

	chunks := pdf.SplitIntoTopicChunks(blocks, 40)
	if err := h.folders.UpdateByID(ctx, folderID, bson.M{"$set": bson.M{
		"totalFileCount": len(chunks),
	}}); err != nil {
		return err
	}
	h.hub.EmitTreeUpdate(workspaceID.Hex(), ws.TreePDFTotalFiles, map[string]any{
		"workspaceId":    workspaceID.Hex(),
		"folderId":       folderID.Hex(),
		"totalFileCount": len(chunks),
	}, "")

	fileIDs := []bson.ObjectID{}
	for index, chunk := range chunks {
		fileID, err := h.createFile(ctx, folderID, workspaceID, chunk)
		if err != nil {
			return err
		}
		fileIDs = append(fileIDs, fileID)

		if err := h.folders.UpdateByID(ctx, folderID, bson.M{
			"$push": bson.M{"files": fileID},
			"$set":  bson.M{"currentFileCount": index + 1},
		}); err != nil {
			return err
		}

		h.hub.EmitTreeUpdate(workspaceID.Hex(), ws.TreePDFFileCreated, map[string]any{
			"workspaceId":      workspaceID.Hex(),
			"folderId":         folderID.Hex(),
			"_id":              fileID.Hex(),
			"title":            chunk.Title,
			"iconId":           "📄",
			"status":           "completed",
			"currentFileCount": index + 1,
			"totalFiles":       len(chunks),
		}, "")
	}

	if err := h.workspaces.MarkTermIndexStale(ctx, workspaceID); err != nil {
		h.log.Warn("term index not marked stale", slog.String("error", err.Error()))
	}

	if err := h.folders.UpdateByID(ctx, folderID, bson.M{"$set": bson.M{
		"status": "completed", "progress": 100, "files": fileIDs,
	}}); err != nil {
		return err
	}

	h.hub.EmitTreeUpdate(workspaceID.Hex(), ws.TreePDFFolderCompleted, map[string]any{
		"workspaceId":  workspaceID.Hex(),
		"folderId":     folderID.Hex(),
		"conceptGraph": nil,
	}, "")
	return nil
}

func (h *PDFHandler) createFile(ctx context.Context, folderID, workspaceID bson.ObjectID, chunk pdf.Chunk) (bson.ObjectID, error) {
	doc := ydoc.NewBuilder()
	blocks := map[string]model.Block{}
	order := []string{}
	source := map[string]intelligence.Block{}
	var hashInput strings.Builder

	for _, block := range chunk.Blocks {
		content := pdf.BuildMarkdown(block)
		if strings.TrimSpace(content) == "" {
			continue
		}

		blockType := resolveBlockType(block.Type)
		aiText := content
		if block.Type == "image" {
			aiText = fmt.Sprintf("[Image: page %d]", block.PageNumber)
		} else if block.Type == "table" || block.IsMath() {
			aiText = block.Text()
		}

		attrs := map[string]string{}
		if blockType == "heading" {
			attrs["level"] = fmt.Sprint(block.Level())
		}
		if blockType == "codeBlock" {
			attrs["language"] = "text"
		}
		doc.AddBlock(block.ID, blockType, attrs, content)

		blocks[block.ID] = model.Block{
			ID:             block.ID,
			Type:           blockType,
			Props:          block.Props,
			Content:        content,
			PlainText:      aiText,
			StructuredText: aiText,
			ContentHash:    hash.SHA256Hex(aiText)[:16],
			UpdatedAt:      now(),
		}
		order = append(order, block.ID)
		source[block.ID] = intelligence.Block{
			ID: block.ID, Type: blockType, PlainText: aiText, Content: content, IsMath: block.IsMath(),
		}
		hashInput.WriteString(block.Text())
		hashInput.WriteByte('|')
	}

	binary, err := doc.Encode()
	if err != nil {
		return bson.NilObjectID, err
	}

	file := &model.File{
		Title:               chunk.Title,
		Folder:              &folderID,
		Workspace:           &workspaceID,
		IconID:              "📄",
		ContentBinary:       binary,
		Blocks:              blocks,
		BlockOrder:          order,
		PlainText:           intelligence.DerivePlainText(source, order),
		Terms:               intelligence.ExtractTerms(source, order),
		ReadingTimeMinutes:  intelligence.EstimateReadingTime(source, order),
		ContentHash:         hash.SHA256Hex(hashInput.String())[:16],
		Source:              "pdf",
		CreatedAt:           now(),
		LastUpdated:         now(),
		UpdatedAt:           now(),
		ContentLastModified: now(),
	}

	return h.files.Insert(ctx, file)
}

func (h *PDFHandler) download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "application/pdf")

	resp, err := h.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PDF URL unreachable: %s", url)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PDF download failed with status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 200<<20))
}

func resolveBlockType(raw string) string {
	switch raw {
	case "heading", "codeBlock", "bulletListItem", "numberedListItem", "image":
		return raw
	default:
		return "paragraph"
	}
}

func now() time.Time {
	return time.Now().UTC()
}
