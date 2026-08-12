package service

import (
	"context"
	"log/slog"
	"strings"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/cloudinary"
	"live_server/internal/pkg/hash"
	"live_server/internal/pkg/intelligence"
	"live_server/internal/pkg/ydoc"
	"live_server/internal/repository"
	"live_server/internal/ws"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type FileService struct {
	files      *repository.FileRepository
	folders    *repository.FolderRepository
	workspaces *repository.WorkspaceRepository
	images     *repository.ImageRepository

	guard    *Guard
	activity *ActivityService
	media    *cloudinary.Client
	hub      *ws.Hub
	log      *slog.Logger
}

func NewFileService(
	files *repository.FileRepository,
	folders *repository.FolderRepository,
	workspaces *repository.WorkspaceRepository,
	images *repository.ImageRepository,
	guard *Guard,
	activity *ActivityService,
	media *cloudinary.Client,
	hub *ws.Hub,
	log *slog.Logger,
) *FileService {
	return &FileService{
		files: files, folders: folders, workspaces: workspaces, images: images,
		guard: guard, activity: activity, media: media, hub: hub, log: log,
	}
}

func (s *FileService) Get(ctx context.Context, fileID bson.ObjectID) (*model.File, error) {
	return s.files.FindByID(ctx, fileID)
}

func (s *FileService) List(ctx context.Context, workspaceID, folderID *bson.ObjectID, userID bson.ObjectID) ([]model.File, error) {
	if workspaceID == nil && folderID == nil {
		return nil, apperr.BadRequest("WorkspaceId or FolderId is required")
	}

	filter := bson.M{"inTrash": bson.M{"$ne": true}}
	if workspaceID != nil {
		if _, err := s.guard.Workspace(ctx, *workspaceID, userID); err != nil {
			return nil, err
		}
		filter["workspaceId"] = *workspaceID
	}
	if folderID != nil {
		filter["folderId"] = *folderID
	}

	return s.files.Find(ctx, filter)
}

func (s *FileService) Create(ctx context.Context, workspaceID, folderID, userID bson.ObjectID, title string) (*model.File, error) {
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return nil, err
	}
	if title == "" {
		title = "Untitled"
	}

	file := &model.File{
		Title:               title,
		Workspace:           &workspaceID,
		Folder:              &folderID,
		IconID:              "📄",
		Blocks:              map[string]model.Block{},
		BlockOrder:          []string{},
		CreatedAt:           now(),
		LastUpdated:         now(),
		UpdatedAt:           now(),
		ContentLastModified: now(),
		Source:              "editor",
	}

	id, err := s.files.Insert(ctx, file)
	if err != nil {
		return nil, err
	}
	file.ID = id

	if err := s.folders.AddFile(ctx, folderID, id); err != nil {
		_ = s.files.DeleteByID(ctx, id)
		return nil, apperr.NotFound("Folder not found. File not created.")
	}

	s.hub.EmitTreeUpdate(workspaceID.Hex(), ws.TreeFileCreated, map[string]any{
		"workspaceId": workspaceID.Hex(),
		"folderId":    folderID.Hex(),
		"file":        file,
		"actorId":     userID.Hex(),
	}, "")

	s.activity.FileCreated(ctx, workspaceID, folderID, id, userID, file.Title)
	return file, nil
}

func (s *FileService) Update(ctx context.Context, fileID, userID bson.ObjectID, updates bson.M) (*model.File, error) {
	file, err := s.files.FindByID(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if file.Workspace == nil {
		return nil, apperr.NotFound("Workspace not found in the database.")
	}
	if _, err := s.guard.Workspace(ctx, *file.Workspace, userID); err != nil {
		return nil, err
	}

	allowed := bson.M{}
	for _, key := range []string{"title", "iconId", "bannerUrl", "folderId", "workspaceId"} {
		if v, ok := updates[key]; ok {
			allowed[key] = v
		}
	}

	eventType := ws.TreeFileUpdated
	if raw, ok := updates["inTrash"]; ok {
		if isEmptyTrash(raw) {
			allowed["inTrash"] = nil
			eventType = ws.TreeFileRestored
		} else {
			allowed["inTrash"] = raw
			eventType = ws.TreeFileTrashed
		}
	}

	allowed["lastUpdated"] = now()
	allowed["updatedAtLocal"] = now()

	updated, err := s.files.FindOneAndUpdate(ctx, bson.M{"_id": fileID}, bson.M{
		"$set": allowed,
		"$inc": bson.M{"version": 1, "lastLocalChangeId": 1},
	})
	if err != nil {
		return nil, err
	}

	folderID := ""
	if updated.Folder != nil {
		folderID = updated.Folder.Hex()
	}

	s.hub.EmitTreeUpdate(file.Workspace.Hex(), eventType, map[string]any{
		"workspaceId": file.Workspace.Hex(),
		"folderId":    folderID,
		"fileId":      fileID.Hex(),
		"actorId":     userID.Hex(),
		"updates":     updated,
	}, "")

	switch eventType {
	case ws.TreeFileUpdated:
		if updated.Folder != nil {
			s.activity.FileUpdated(ctx, *file.Workspace, *updated.Folder, fileID, userID, updated.Title)
		}
	case ws.TreeFileTrashed:
		s.activity.FileArchived(ctx, *file.Workspace, userID, updated.Folder, 1)
	}

	return updated, nil
}

func (s *FileService) Delete(ctx context.Context, fileID, userID bson.ObjectID) error {
	file, err := s.files.FindByID(ctx, fileID)
	if err != nil {
		return err
	}
	if file.Workspace == nil {
		return apperr.NotFound("Workspace not found.")
	}
	if _, err := s.guard.Workspace(ctx, *file.Workspace, userID); err != nil {
		return err
	}

	if id := OptionalObjectID(file.BannerURL); id != nil {
		if publicIDs, err := s.images.PublicIDs(ctx, []bson.ObjectID{*id}); err == nil {
			for _, publicID := range publicIDs {
				_ = s.media.Delete(ctx, publicID, cloudinary.ResourceImage)
				_ = s.images.DeleteByPublicID(ctx, publicID)
			}
		}
	}

	if _, err := s.folders.RemoveFile(ctx, fileID); err != nil {
		s.log.Warn("failed to unlink file from folder", slog.String("error", err.Error()))
	}
	if err := s.files.DeleteByID(ctx, fileID); err != nil {
		return err
	}

	folderID := ""
	if file.Folder != nil {
		folderID = file.Folder.Hex()
	}

	s.hub.EmitTreeUpdate(file.Workspace.Hex(), ws.TreeFileDeleted, map[string]any{
		"workspaceId": file.Workspace.Hex(),
		"folderId":    folderID,
		"fileId":      fileID.Hex(),
		"actorId":     userID.Hex(),
	}, "")
	return nil
}

func (s *FileService) AddBlock(ctx context.Context, fileID bson.ObjectID, block model.Block, afterBlockID string) (*model.File, error) {
	file, err := s.files.FindByID(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if _, exists := file.Blocks[block.ID]; exists {
		return file, nil
	}

	block.UpdatedAt = now()
	order := insertAfter(file.BlockOrder, block.ID, afterBlockID)

	return s.files.FindOneAndUpdate(ctx, bson.M{"_id": fileID}, bson.M{
		"$set": bson.M{
			"blocks." + block.ID: block,
			"blockOrder":         order,
			"lastUpdated":        now(),
		},
		"$inc": bson.M{"version": 1},
	})
}

func (s *FileService) UpdateBlock(ctx context.Context, fileID bson.ObjectID, blockID string, block model.Block) (*model.File, error) {
	file, err := s.files.FindByID(ctx, fileID)
	if err != nil {
		return nil, err
	}
	existing, ok := file.Blocks[blockID]
	if !ok {
		return nil, apperr.NotFound("Block not found in the database.")
	}

	if block.Type == "" {
		block.Type = existing.Type
	}
	if block.Props == nil {
		block.Props = existing.Props
	}
	if block.Content == nil {
		block.Content = existing.Content
	}

	return s.files.FindOneAndUpdate(ctx, bson.M{"_id": fileID}, bson.M{
		"$set": bson.M{
			"blocks." + blockID + ".content":        block.Content,
			"blocks." + blockID + ".type":           block.Type,
			"blocks." + blockID + ".props":          block.Props,
			"blocks." + blockID + ".plainText":      block.PlainText,
			"blocks." + blockID + ".structuredText": block.StructuredText,
			"blocks." + blockID + ".updatedAt":      now(),
			"lastUpdated":                           now(),
		},
		"$inc": bson.M{"version": 1},
	})
}

func (s *FileService) DeleteBlock(ctx context.Context, fileID bson.ObjectID, blockID string) error {
	_, err := s.files.FindOneAndUpdate(ctx, bson.M{"_id": fileID}, bson.M{
		"$unset": bson.M{"blocks." + blockID: ""},
		"$pull":  bson.M{"blockOrder": blockID},
		"$inc":   bson.M{"version": 1},
	})
	return err
}

func (s *FileService) HydrateDoc(ctx context.Context, fileID bson.ObjectID) ([]byte, error) {
	file, err := s.files.FindByID(ctx, fileID)
	if err != nil {
		return nil, err
	}
	return file.ContentBinary, nil
}

func (s *FileService) PersistDoc(ctx context.Context, fileID bson.ObjectID, update []byte) error {
	file, err := s.files.FindByID(ctx, fileID)
	if err != nil {
		return err
	}

	merged, err := ydoc.Apply(file.ContentBinary, update)
	if err != nil {
		return apperr.Internal(err, "Failed to merge document update")
	}

	extracted, err := ydoc.ExtractBlocks(merged)
	if err != nil {
		return apperr.Internal(err, "Failed to read document content")
	}

	set := bson.M{
		"contentBinary": merged,
		"lastUpdated":   now(),
	}

	blocks, order, derived, changed := s.deriveContent(file, extracted)
	if changed {
		set["blocks"] = blocks
		set["blockOrder"] = order
		set["plainText"] = derived.PlainText
		set["terms"] = derived.Terms
		set["readingTimeMinutes"] = derived.ReadingTime
		set["autoSummary"] = derived.Summary
		set["contentLastModified"] = now()
		set["simplificationOutdated"] = true
	}

	if err := s.files.UpdateByID(ctx, fileID, bson.M{"$set": set}); err != nil {
		return err
	}

	if changed {
		s.afterContentChange(ctx, file, derived.ReadingTime)
	}
	return nil
}

func (s *FileService) PersistContent(ctx context.Context, fileID, userID bson.ObjectID, update []byte, plainText string) error {
	file, err := s.files.FindByID(ctx, fileID)
	if err != nil {
		return err
	}
	if file.Workspace == nil {
		return apperr.BadRequest("File is not attached to a workspace")
	}
	if _, err := s.guard.Workspace(ctx, *file.Workspace, userID); err != nil {
		return err
	}
	if len(update) > 0 {
		if err := s.PersistDoc(ctx, fileID, update); err != nil {
			return err
		}
	}
	plainText = strings.TrimSpace(plainText)
	if plainText == "" {
		return nil
	}
	return s.files.UpdateByID(ctx, fileID, bson.M{"$set": bson.M{
		"plainText": plainText, "contentLastModified": now(), "lastUpdated": now(),
	}})
}

type derivedContent struct {
	PlainText   string
	Terms       []string
	ReadingTime int
	Summary     intelligence.AutoSummary
}

func (s *FileService) deriveContent(file *model.File, extracted []ydoc.Block) (map[string]model.Block, []string, derivedContent, bool) {
	blocks := make(map[string]model.Block, len(extracted))
	order := make([]string, 0, len(extracted))
	source := make(map[string]intelligence.Block, len(extracted))
	changed := len(extracted) != len(file.Blocks)

	for _, b := range extracted {
		previous, existed := file.Blocks[b.ID]
		updatedAt := b.UpdatedAt
		if existed && previous.PlainText == b.PlainText {
			updatedAt = previous.UpdatedAt
		} else {
			changed = true
		}

		blocks[b.ID] = model.Block{
			ID:             b.ID,
			Type:           b.Type,
			Props:          b.Props,
			Content:        b.Content,
			PlainText:      b.PlainText,
			StructuredText: b.StructuredText,
			ContentHash:    hash.SHA256Hex(b.PlainText)[:16],
			UpdatedAt:      updatedAt,
		}
		order = append(order, b.ID)
		source[b.ID] = intelligence.Block{
			ID:             b.ID,
			Type:           b.Type,
			PlainText:      b.PlainText,
			StructuredText: b.StructuredText,
			Content:        b.Content,
			IsMath:         b.Props["isMath"] == "true",
		}
	}

	return blocks, order, derivedContent{
		PlainText:   intelligence.DerivePlainText(source, order),
		Terms:       intelligence.ExtractTerms(source, order),
		ReadingTime: intelligence.EstimateReadingTime(source, order),
		Summary:     intelligence.GenerateAutoSummary(source, order, now()),
	}, changed
}

func (s *FileService) afterContentChange(ctx context.Context, file *model.File, readingTime int) {
	if file.Workspace == nil {
		return
	}
	workspaceID := file.Workspace.Hex()

	if err := s.workspaces.MarkTermIndexStale(ctx, *file.Workspace); err != nil {
		s.log.Warn("term index not marked stale", slog.String("error", err.Error()))
	}

	folderID := ""
	if file.Folder != nil {
		folderID = file.Folder.Hex()
	}

	s.hub.EmitTreeUpdate(workspaceID, ws.TreeFileStatsUpdated, map[string]any{
		"folderId":           folderID,
		"fileId":             file.ID.Hex(),
		"readingTimeMinutes": readingTime,
	}, "")

	s.hub.EmitTreeUpdate(workspaceID, ws.TreeFlashcardSetOutdated, map[string]any{
		"resourceId": file.ID.Hex(),
	}, "")
}

func insertAfter(order []string, id, after string) []string {
	if after == "" {
		return append(order, id)
	}
	for i, existing := range order {
		if existing == after {
			out := make([]string, 0, len(order)+1)
			out = append(out, order[:i+1]...)
			out = append(out, id)
			out = append(out, order[i+1:]...)
			return out
		}
	}
	return append(order, id)
}
