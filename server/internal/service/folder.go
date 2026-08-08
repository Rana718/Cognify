package service

import (
	"context"
	"log/slog"
	"time"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/cloudinary"
	"live_server/internal/repository"
	"live_server/internal/ws"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const staleProcessingWindow = 30 * time.Minute

type FolderService struct {
	folders    *repository.FolderRepository
	files      *repository.FileRepository
	workspaces *repository.WorkspaceRepository
	images     *repository.ImageRepository

	guard    *Guard
	activity *ActivityService
	media    *cloudinary.Client
	hub      *ws.Hub
	log      *slog.Logger
}

func NewFolderService(
	folders *repository.FolderRepository,
	files *repository.FileRepository,
	workspaces *repository.WorkspaceRepository,
	images *repository.ImageRepository,
	guard *Guard,
	activity *ActivityService,
	media *cloudinary.Client,
	hub *ws.Hub,
	log *slog.Logger,
) *FolderService {
	return &FolderService{
		folders: folders, files: files, workspaces: workspaces, images: images,
		guard: guard, activity: activity, media: media, hub: hub, log: log,
	}
}

func (s *FolderService) List(ctx context.Context, workspaceID, userID bson.ObjectID) ([]model.Folder, error) {
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return nil, err
	}

	folders, err := s.folders.ByWorkspace(ctx, workspaceID.Hex())
	if err != nil {
		return nil, err
	}

	cutoff := now().Add(-staleProcessingWindow)
	for i := range folders {
		f := &folders[i]

		if f.Status == "processing" && f.CreatedAt.Before(cutoff) {
			f.Status = "error"
			continue
		}
		if f.IsPDFWorkspace && f.Status == "completed" && f.PageCount > 0 {
			expected := (f.PageCount + 19) / 20
			if len(f.Files) < expected || len(f.Files) == 0 {
				f.Status = "error"
			}
		}
	}
	return folders, nil
}

func (s *FolderService) Get(ctx context.Context, folderID bson.ObjectID) (*model.Folder, error) {
	return s.folders.FindByID(ctx, folderID)
}

func (s *FolderService) Create(ctx context.Context, workspaceID, userID bson.ObjectID) (*model.Folder, *model.Workspace, error) {
	workspace, err := s.guard.Workspace(ctx, workspaceID, userID)
	if err != nil {
		return nil, nil, err
	}

	folder := &model.Folder{
		Title:             "Untitled",
		IconID:            "📁",
		Workspace:         workspaceID.Hex(),
		Files:             []bson.ObjectID{},
		IsPDFWorkspace:    false,
		Status:            "idle",
		ConceptGraphStale: true,
		CreatedAt:         now(),
		UpdatedAt:         now(),
	}

	id, err := s.folders.Insert(ctx, folder)
	if err != nil {
		return nil, nil, err
	}
	folder.ID = id

	if err := s.workspaces.AddFolder(ctx, workspaceID, id); err != nil {
		_ = s.folders.DeleteByID(ctx, id)
		return nil, nil, apperr.Internal(err, "Workspace not found. Folder not created.")
	}

	s.hub.EmitTreeUpdate(workspaceID.Hex(), ws.TreeFolderCreated, map[string]any{
		"workspaceId": workspaceID.Hex(),
		"folder":      folder,
		"actorId":     userID.Hex(),
	}, "")

	s.activity.FolderCreated(ctx, workspaceID, id, userID, folder.Title)

	updated, err := s.workspaces.FindByID(ctx, workspaceID)
	if err != nil {
		updated = workspace
	}
	return folder, updated, nil
}

func (s *FolderService) Update(ctx context.Context, folderID, userID bson.ObjectID, updates bson.M) (*model.Folder, error) {
	delete(updates, "_id")

	eventType := ws.TreeFolderUpdated
	if raw, ok := updates["inTrash"]; ok {
		if isEmptyTrash(raw) {
			eventType = ws.TreeFolderRestored
		} else {
			eventType = ws.TreeFolderTrashed
		}
	}

	folder, err := s.folders.FindOneAndUpdate(ctx, bson.M{"_id": folderID}, bson.M{"$set": updates})
	if err != nil {
		return nil, err
	}

	s.hub.EmitTreeUpdate(folder.Workspace, eventType, map[string]any{
		"workspaceId": folder.Workspace,
		"folderId":    folder.ID.Hex(),
		"updates":     folder,
		"actorId":     userID.Hex(),
	}, "")

	return folder, nil
}

func (s *FolderService) Delete(ctx context.Context, folderID, userID bson.ObjectID) error {
	folder, err := s.folders.FindByID(ctx, folderID)
	if err != nil {
		return err
	}
	if folder.Workspace == "" {
		return apperr.BadRequest("Workspace Id not found in folder")
	}

	workspaceID, err := ObjectID(folder.Workspace, "workspaceId")
	if err != nil {
		return err
	}
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return err
	}

	if folder.IsPDFWorkspace && folder.PDFUrl != "" {
		if publicID := cloudinary.PublicIDFromURL(folder.PDFUrl); publicID != "" {
			_ = s.media.Delete(ctx, publicID, cloudinary.ResourceImage)
		}
	}

	imageIDs := []bson.ObjectID{}
	if id := OptionalObjectID(folder.BannerURL); id != nil {
		imageIDs = append(imageIDs, *id)
	}

	files, err := s.files.ByFolder(ctx, folderID)
	if err != nil {
		return err
	}
	for _, f := range files {
		if id := OptionalObjectID(f.BannerURL); id != nil {
			imageIDs = append(imageIDs, *id)
		}
	}

	s.purgeImages(ctx, imageIDs)

	if _, err := s.files.DeleteByFolder(ctx, folderID); err != nil {
		return err
	}
	if err := s.workspaces.RemoveFolder(ctx, folderID); err != nil {
		s.log.Warn("failed to unlink folder from workspace", slog.String("error", err.Error()))
	}
	if err := s.folders.DeleteByID(ctx, folderID); err != nil {
		return err
	}

	s.activity.FolderDeleted(ctx, workspaceID, folderID, userID, folder.Title)
	s.hub.EmitTreeUpdate(folder.Workspace, ws.TreeFolderDeleted, map[string]any{
		"workspaceId": folder.Workspace,
		"folderId":    folderID.Hex(),
		"actorId":     userID.Hex(),
	}, "")
	return nil
}

func (s *FolderService) purgeImages(ctx context.Context, ids []bson.ObjectID) {
	if len(ids) == 0 {
		return
	}
	publicIDs, err := s.images.PublicIDs(ctx, ids)
	if err != nil {
		return
	}
	for _, publicID := range publicIDs {
		_ = s.media.Delete(ctx, publicID, cloudinary.ResourceImage)
		_ = s.images.DeleteByPublicID(ctx, publicID)
	}
}

func isEmptyTrash(raw any) bool {
	switch v := raw.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case bool:
		return !v
	default:
		return false
	}
}
