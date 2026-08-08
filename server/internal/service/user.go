package service

import (
	"context"
	"log/slog"
	"strings"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/cloudinary"
	"live_server/internal/pkg/mailer"
	"live_server/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserService struct {
	users      *repository.UserRepository
	workspaces *repository.WorkspaceRepository
	folders    *repository.FolderRepository
	files      *repository.FileRepository
	images     *repository.ImageRepository
	feedback   *repository.FeedbackRepository

	media *cloudinary.Client
	mail  *mailer.Mailer
	log   *slog.Logger
}

func NewUserService(
	users *repository.UserRepository,
	workspaces *repository.WorkspaceRepository,
	folders *repository.FolderRepository,
	files *repository.FileRepository,
	images *repository.ImageRepository,
	feedback *repository.FeedbackRepository,
	media *cloudinary.Client,
	mail *mailer.Mailer,
	log *slog.Logger,
) *UserService {
	return &UserService{
		users: users, workspaces: workspaces, folders: folders, files: files,
		images: images, feedback: feedback, media: media, mail: mail, log: log,
	}
}

func (s *UserService) Get(ctx context.Context, userID bson.ObjectID) (*model.User, error) {
	return s.users.FindByID(ctx, userID)
}

func (s *UserService) Search(ctx context.Context, query string) ([]model.PublicUser, error) {
	query = strings.TrimSpace(query)
	if len(query) < 2 {
		return []model.PublicUser{}, nil
	}
	return s.users.Search(ctx, query, 10)
}

func (s *UserService) Workspaces(ctx context.Context, userID bson.ObjectID) ([]model.Workspace, error) {
	return s.workspaces.AccessibleTo(ctx, userID)
}

func (s *UserService) LastStudied(ctx context.Context, userID bson.ObjectID) (*model.LastStudied, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return user.LastStudied, nil
}

func (s *UserService) SetLastStudied(ctx context.Context, userID bson.ObjectID, entry model.LastStudied) error {
	entry.StudiedAt = now()
	return s.users.UpdateByID(ctx, userID, bson.M{"$set": bson.M{"lastStudied": entry}})
}

func (s *UserService) SubmitFeedback(ctx context.Context, userID bson.ObjectID, email string, entries []mailer.FeedbackEntry) error {
	if strings.TrimSpace(email) == "" || len(entries) == 0 {
		return apperr.BadRequest("Email and atleast one feedback entry are required")
	}

	documents := make([]any, 0, len(entries))
	for _, entry := range entries {
		documents = append(documents, model.Feedback{
			UserID:    userID,
			UserEmail: email,
			Type:      entry.Type,
			Message:   entry.Message,
			CreatedAt: now(),
			UpdatedAt: now(),
		})
	}

	if _, err := s.feedback.InsertMany(ctx, documents); err != nil {
		return err
	}

	if err := s.mail.SendFeedback(email, entries); err != nil {
		s.log.Warn("feedback saved but email failed", slog.String("error", err.Error()))
	}
	return nil
}

func (s *UserService) DeleteAccount(ctx context.Context, userID bson.ObjectID) error {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return apperr.NotFound("User not found. Account deletion aborted.")
	}

	workspaces, err := s.workspaces.Find(ctx, bson.M{"workspace_owner": user.ID})
	if err != nil {
		return err
	}

	logoIDs := []bson.ObjectID{}
	workspaceIDs := []bson.ObjectID{}
	workspaceHex := []string{}
	for _, w := range workspaces {
		workspaceIDs = append(workspaceIDs, w.ID)
		workspaceHex = append(workspaceHex, w.ID.Hex())
		if w.Logo != nil {
			logoIDs = append(logoIDs, *w.Logo)
		}
	}

	folderIDs := []bson.ObjectID{}
	if len(workspaceHex) > 0 {
		folders, err := s.folders.Find(ctx, bson.M{"workspaceId": bson.M{"$in": workspaceHex}})
		if err != nil {
			return err
		}
		for _, f := range folders {
			folderIDs = append(folderIDs, f.ID)
		}
	}

	if publicIDs, err := s.images.PublicIDs(ctx, logoIDs); err == nil {
		for _, id := range publicIDs {
			if err := s.media.Delete(ctx, id, cloudinary.ResourceImage); err != nil {
				s.log.Warn("cloudinary asset not deleted", slog.String("publicId", id), slog.String("error", err.Error()))
			}
			_ = s.images.DeleteByPublicID(ctx, id)
		}
	}

	if len(folderIDs) > 0 {
		if _, err := s.files.DeleteMany(ctx, bson.M{"folderId": bson.M{"$in": folderIDs}}); err != nil {
			return err
		}
		if _, err := s.folders.DeleteMany(ctx, bson.M{"_id": bson.M{"$in": folderIDs}}); err != nil {
			return err
		}
	}
	if len(workspaceIDs) > 0 {
		if _, err := s.workspaces.DeleteMany(ctx, bson.M{"_id": bson.M{"$in": workspaceIDs}}); err != nil {
			return err
		}
	}

	return s.users.DeleteByID(ctx, userID)
}
