package service

import (
	"context"
	"fmt"
	"log/slog"

	"live_server/internal/model"
	"live_server/internal/repository"
	"live_server/internal/ws"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ActivityService struct {
	events *repository.ActivityRepository
	hub    *ws.Hub
	log    *slog.Logger
}

func NewActivityService(events *repository.ActivityRepository, hub *ws.Hub, log *slog.Logger) *ActivityService {
	return &ActivityService{events: events, hub: hub, log: log}
}

type ActivityInput struct {
	WorkspaceID bson.ObjectID
	FolderID    *bson.ObjectID
	FileID      *bson.ObjectID
	UserID      bson.ObjectID
	Type        model.ActivityType
	Description string
	Metadata    map[string]any
}

func (s *ActivityService) Record(ctx context.Context, in ActivityInput) {
	if in.Metadata == nil {
		in.Metadata = map[string]any{}
	}

	event := &model.ActivityEvent{
		WorkspaceID: in.WorkspaceID,
		FolderID:    in.FolderID,
		FileID:      in.FileID,
		UserID:      in.UserID,
		Type:        in.Type,
		Description: in.Description,
		Metadata:    in.Metadata,
		CreatedAt:   now(),
	}

	if _, err := s.events.Insert(ctx, event); err != nil {
		s.log.Warn("activity write failed", slog.String("type", string(in.Type)), slog.String("error", err.Error()))
		return
	}

	s.hub.EmitTreeUpdate(in.WorkspaceID.Hex(), ws.TreeActivityCreated, map[string]any{
		"events": map[string]any{
			"type":        in.Type,
			"description": in.Description,
			"metadata":    in.Metadata,
		},
	}, "")
}

func (s *ActivityService) FolderCreated(ctx context.Context, workspaceID, folderID, userID bson.ObjectID, title string) {
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		FolderID:    &folderID,
		UserID:      userID,
		Type:        model.ActivityFolderCreated,
		Description: fmt.Sprintf("Created %s folder.", title),
		Metadata:    map[string]any{"folderTitle": title},
	})
}

func (s *ActivityService) FolderDeleted(ctx context.Context, workspaceID, folderID, userID bson.ObjectID, title string) {
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		FolderID:    &folderID,
		UserID:      userID,
		Type:        model.ActivityFolderDeleted,
		Description: fmt.Sprintf("Deleted %s folder.", title),
		Metadata:    map[string]any{"folderTitle": title},
	})
}

func (s *ActivityService) FileCreated(ctx context.Context, workspaceID, folderID, fileID, userID bson.ObjectID, title string) {
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		FolderID:    &folderID,
		FileID:      &fileID,
		UserID:      userID,
		Type:        model.ActivityFileCreated,
		Description: fmt.Sprintf("Created %s file.", title),
		Metadata:    map[string]any{"fileTitle": title},
	})
}

func (s *ActivityService) FileUpdated(ctx context.Context, workspaceID, folderID, fileID, userID bson.ObjectID, title string) {
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		FolderID:    &folderID,
		FileID:      &fileID,
		UserID:      userID,
		Type:        model.ActivityFileUpdated,
		Description: fmt.Sprintf("Updated project architecture in  %s", title),
		Metadata:    map[string]any{"fileTitle": title},
	})
}

func (s *ActivityService) FileArchived(ctx context.Context, workspaceID, userID bson.ObjectID, folderID *bson.ObjectID, count int) {
	plural := ""
	if count > 1 {
		plural = "s"
	}
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		FolderID:    folderID,
		UserID:      userID,
		Type:        model.ActivityFileArchived,
		Description: fmt.Sprintf("Archived %d reference file%s", count, plural),
		Metadata:    map[string]any{"fileCount": count},
	})
}

func (s *ActivityService) FlashcardSetGenerated(ctx context.Context, workspaceID, userID bson.ObjectID, setTitle string, cardCount int, folderID, fileID *bson.ObjectID, fileTitle, folderTitle string) {
	description := fmt.Sprintf("Generated %q (%d cards)", setTitle, cardCount)
	switch {
	case fileTitle != "":
		description += " for file " + fileTitle
	case folderTitle != "":
		description += " for folder " + folderTitle
	default:
		description += " for this workspace"
	}

	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		FolderID:    folderID,
		FileID:      fileID,
		UserID:      userID,
		Type:        model.ActivityFlashcardSetGenerated,
		Description: description,
		Metadata: map[string]any{
			"setTitle":    setTitle,
			"cardCount":   cardCount,
			"fileTitle":   fileTitle,
			"folderTitle": folderTitle,
		},
	})
}

func (s *ActivityService) FlashcardSetDeleted(ctx context.Context, workspaceID, userID bson.ObjectID, setTitle string, cardCount int) {
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		UserID:      userID,
		Type:        model.ActivityFlashcardSetDeleted,
		Description: fmt.Sprintf("Deleted flashcard set %q (%d cards)", setTitle, cardCount),
		Metadata:    map[string]any{"setTitle": setTitle, "cardCount": cardCount},
	})
}

func (s *ActivityService) SynthesisCompleted(ctx context.Context, workspaceID, userID bson.ObjectID, nodeCount int, sourceTitle string, folderID *bson.ObjectID) {
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		FolderID:    folderID,
		UserID:      userID,
		Type:        model.ActivitySynthesisCompleted,
		Description: fmt.Sprintf("Synthesized %d nodes from %s", nodeCount, sourceTitle),
		Metadata:    map[string]any{"nodeCount": nodeCount, "fileTitle": sourceTitle},
	})
}

func (s *ActivityService) MemberJoined(ctx context.Context, workspaceID, userID bson.ObjectID, memberName, memberEmail string) {
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		UserID:      userID,
		Type:        model.ActivityMemberJoined,
		Description: memberName + " joined the workspace",
		Metadata:    map[string]any{"memberName": memberName, "memberEmail": memberEmail},
	})
}

func (s *ActivityService) MemberRemoved(ctx context.Context, workspaceID, userID bson.ObjectID, memberName, memberEmail string) {
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		UserID:      userID,
		Type:        model.ActivityMemberRemoved,
		Description: memberName + " was removed from workspace",
		Metadata:    map[string]any{"memberName": memberName, "memberEmail": memberEmail},
	})
}

func (s *ActivityService) GoalUpdated(ctx context.Context, workspaceID, userID bson.ObjectID, dailyTarget int) {
	s.Record(ctx, ActivityInput{
		WorkspaceID: workspaceID,
		UserID:      userID,
		Type:        model.ActivityGoalUpdated,
		Description: fmt.Sprintf("Updated daily goal to %d activities", dailyTarget),
		Metadata:    map[string]any{"hours": dailyTarget},
	})
}

func (s *ActivityService) List(ctx context.Context, workspaceID bson.ObjectID, page, limit int64, eventType string, folderID *bson.ObjectID) ([]model.ActivityEvent, int64, error) {
	filter := bson.M{"workspaceId": workspaceID}
	if eventType != "" {
		filter["type"] = eventType
	}
	if folderID != nil {
		filter["folderId"] = *folderID
	}

	total, err := s.events.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	events, err := s.events.Page(ctx, filter, page, limit)
	if err != nil {
		return nil, 0, err
	}
	return events, total, nil
}
