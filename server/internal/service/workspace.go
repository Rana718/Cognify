package service

import (
	"context"
	"log/slog"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/cloudinary"
	"live_server/internal/repository"
	"live_server/internal/ws"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type WorkspaceService struct {
	workspaces *repository.WorkspaceRepository
	folders    *repository.FolderRepository
	files      *repository.FileRepository
	users      *repository.UserRepository
	images     *repository.ImageRepository
	sets       *repository.FlashcardSetRepository
	cards      *repository.FlashcardRepository
	progress   *repository.FlashcardProgressRepository
	invites    *repository.InvitationRepository

	guard    *Guard
	activity *ActivityService
	media    *cloudinary.Client
	hub      *ws.Hub
	log      *slog.Logger
}

func NewWorkspaceService(
	repos WorkspaceDeps,
	guard *Guard,
	activity *ActivityService,
	media *cloudinary.Client,
	hub *ws.Hub,
	log *slog.Logger,
) *WorkspaceService {
	return &WorkspaceService{
		workspaces: repos.Workspaces,
		folders:    repos.Folders,
		files:      repos.Files,
		users:      repos.Users,
		images:     repos.Images,
		sets:       repos.Sets,
		cards:      repos.Cards,
		progress:   repos.Progress,
		invites:    repos.Invites,
		guard:      guard,
		activity:   activity,
		media:      media,
		hub:        hub,
		log:        log,
	}
}

type WorkspaceDeps struct {
	Workspaces *repository.WorkspaceRepository
	Folders    *repository.FolderRepository
	Files      *repository.FileRepository
	Users      *repository.UserRepository
	Images     *repository.ImageRepository
	Sets       *repository.FlashcardSetRepository
	Cards      *repository.FlashcardRepository
	Progress   *repository.FlashcardProgressRepository
	Invites    *repository.InvitationRepository
}

func (s *WorkspaceService) ListForUser(ctx context.Context, userID bson.ObjectID) ([]model.Workspace, error) {
	return s.workspaces.AccessibleTo(ctx, userID)
}

func (s *WorkspaceService) Get(ctx context.Context, workspaceID, userID bson.ObjectID) (*model.Workspace, error) {
	return s.guard.Workspace(ctx, workspaceID, userID)
}

type CreateWorkspaceInput struct {
	Title    string
	IconID   string
	IsPublic bool
	Logo     *cloudinary.Upload
}

func (s *WorkspaceService) Create(ctx context.Context, userID bson.ObjectID, in CreateWorkspaceInput) (*model.Workspace, error) {
	existing, err := s.workspaces.ByTitleAndOwner(ctx, in.Title, userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, apperr.Conflict("User already have same name workspace")
	}

	var logoID *bson.ObjectID
	if in.Logo != nil {
		image := &model.Image{ImageURL: in.Logo.SecureURL, PublicID: in.Logo.PublicID, CreatedAt: now(), UpdatedAt: now()}
		id, err := s.images.Insert(ctx, image)
		if err != nil {
			_ = s.media.Delete(ctx, in.Logo.PublicID, cloudinary.ResourceImage)
			return nil, err
		}
		logoID = &id
	}

	workspace := &model.Workspace{
		WorkspaceOwner:    userID,
		Title:             in.Title,
		IconID:            in.IconID,
		Logo:              logoID,
		IsPublic:          in.IsPublic,
		Members:           []model.WorkspaceMember{},
		Folders:           []bson.ObjectID{},
		ConceptGraphStale: true,
		FlashcardUsage:    &model.FlashcardUsage{SetsGenerated: 0, ResetAt: endOfMonth()},
		CreatedAt:         now(),
		UpdatedAt:         now(),
	}

	id, err := s.workspaces.Insert(ctx, workspace)
	if err != nil {
		if logoID != nil && in.Logo != nil {
			_ = s.media.Delete(ctx, in.Logo.PublicID, cloudinary.ResourceImage)
			_ = s.images.DeleteByID(ctx, *logoID)
		}
		return nil, err
	}
	workspace.ID = id

	if err := s.users.AddWorkspace(ctx, userID, id); err != nil {
		s.log.Warn("failed to link workspace to user", slog.String("error", err.Error()))
	}
	return workspace, nil
}

func (s *WorkspaceService) Update(ctx context.Context, workspaceID, userID bson.ObjectID, updates bson.M) (*model.Workspace, error) {
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return nil, err
	}
	delete(updates, "_id")
	delete(updates, "workspace_owner")
	delete(updates, "members")

	if len(updates) == 0 {
		return s.workspaces.FindByID(ctx, workspaceID)
	}
	return s.workspaces.FindOneAndUpdate(ctx, bson.M{"_id": workspaceID}, bson.M{"$set": updates})
}

func (s *WorkspaceService) Delete(ctx context.Context, workspaceID, userID bson.ObjectID) error {
	workspace, err := s.workspaces.FindByID(ctx, workspaceID)
	if err != nil {
		return err
	}
	if !workspace.IsOwner(userID) {
		return apperr.Forbidden("Only the owner can delete this workspace")
	}

	imageIDs := []bson.ObjectID{}
	if workspace.Logo != nil {
		imageIDs = append(imageIDs, *workspace.Logo)
	}

	folders, err := s.folders.ByWorkspace(ctx, workspaceID.Hex())
	if err != nil {
		return err
	}
	folderIDs := make([]bson.ObjectID, 0, len(folders))
	for _, f := range folders {
		folderIDs = append(folderIDs, f.ID)
		if id := OptionalObjectID(f.BannerURL); id != nil {
			imageIDs = append(imageIDs, *id)
		}
	}

	if len(folderIDs) > 0 {
		files, err := s.files.Find(ctx, bson.M{"folderId": bson.M{"$in": folderIDs}})
		if err != nil {
			return err
		}
		for _, f := range files {
			if id := OptionalObjectID(f.BannerURL); id != nil {
				imageIDs = append(imageIDs, *id)
			}
		}
		if _, err := s.files.DeleteMany(ctx, bson.M{"folderId": bson.M{"$in": folderIDs}}); err != nil {
			return err
		}
		if _, err := s.folders.DeleteMany(ctx, bson.M{"_id": bson.M{"$in": folderIDs}}); err != nil {
			return err
		}
	}

	s.purgeImages(ctx, imageIDs)

	setIDs, err := s.sets.IDsByWorkspace(ctx, workspaceID)
	if err == nil && len(setIDs) > 0 {
		cardIDs, err := s.cards.IDsBySets(ctx, setIDs)
		if err == nil && len(cardIDs) > 0 {
			_ = s.progress.DeleteByCards(ctx, cardIDs)
			_, _ = s.cards.DeleteMany(ctx, bson.M{"_id": bson.M{"$in": cardIDs}})
		}
		_, _ = s.sets.DeleteMany(ctx, bson.M{"_id": bson.M{"$in": setIDs}})
	}

	_ = s.invites.DeleteByWorkspace(ctx, workspaceID)
	if err := s.users.RemoveWorkspace(ctx, workspace.WorkspaceOwner, workspaceID); err != nil {
		s.log.Warn("failed to unlink workspace from owner", slog.String("error", err.Error()))
	}

	if err := s.workspaces.DeleteByID(ctx, workspaceID); err != nil {
		return err
	}

	for _, memberID := range workspace.MemberIDs() {
		s.hub.EmitToUser(memberID.Hex(), ws.EventWorkspaceLeft, map[string]any{
			"workspaceId": workspaceID.Hex(),
		})
	}
	return nil
}

func (s *WorkspaceService) UpdateLogo(ctx context.Context, workspaceID, userID bson.ObjectID, upload *cloudinary.Upload) (*model.Workspace, error) {
	workspace, err := s.guard.Workspace(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if upload == nil {
		return nil, apperr.BadRequest("Bad Request: A new logo image file is required.")
	}

	if workspace.Logo != nil {
		s.purgeImages(ctx, []bson.ObjectID{*workspace.Logo})
	}

	image := &model.Image{ImageURL: upload.SecureURL, PublicID: upload.PublicID, CreatedAt: now(), UpdatedAt: now()}
	imageID, err := s.images.Insert(ctx, image)
	if err != nil {
		_ = s.media.Delete(ctx, upload.PublicID, cloudinary.ResourceImage)
		return nil, err
	}

	updated, err := s.workspaces.FindOneAndUpdate(ctx, bson.M{"_id": workspaceID}, bson.M{"$set": bson.M{"logo": imageID}})
	if err != nil {
		_ = s.media.Delete(ctx, upload.PublicID, cloudinary.ResourceImage)
		_ = s.images.DeleteByID(ctx, imageID)
		return nil, err
	}
	return updated, nil
}

func (s *WorkspaceService) purgeImages(ctx context.Context, ids []bson.ObjectID) {
	if len(ids) == 0 {
		return
	}
	publicIDs, err := s.images.PublicIDs(ctx, ids)
	if err != nil {
		s.log.Warn("image lookup failed", slog.String("error", err.Error()))
		return
	}
	for _, publicID := range publicIDs {
		if err := s.media.Delete(ctx, publicID, cloudinary.ResourceImage); err != nil {
			s.log.Warn("cloudinary delete failed", slog.String("publicId", publicID), slog.String("error", err.Error()))
		}
		_ = s.images.DeleteByPublicID(ctx, publicID)
	}
}

func (s *WorkspaceService) VerifyAccess(ctx context.Context, workspaceID, userID bson.ObjectID) (bool, error) {
	return s.workspaces.HasAccess(ctx, workspaceID, userID)
}
