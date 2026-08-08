package repository

import (
	"context"
	"time"

	"live_server/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ActivityRepository struct {
	*Base[model.ActivityEvent]
}

func NewActivityRepository(db *mongo.Database) *ActivityRepository {
	return &ActivityRepository{NewBase[model.ActivityEvent](db, model.CollectionActivityEvent, "Activity")}
}

func (r *ActivityRepository) Recent(ctx context.Context, workspaceID bson.ObjectID, folderID *bson.ObjectID, limit int64) ([]model.ActivityEvent, error) {
	filter := bson.M{"workspaceId": workspaceID}
	if folderID != nil {
		filter["folderId"] = *folderID
	}
	return r.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetLimit(limit),
	)
}

func (r *ActivityRepository) Since(ctx context.Context, workspaceID bson.ObjectID, since time.Time) ([]model.ActivityEvent, error) {
	return r.Find(ctx,
		bson.M{"workspaceId": workspaceID, "createdAt": bson.M{"$gte": since}},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}),
	)
}

func (r *ActivityRepository) Page(ctx context.Context, filter bson.M, page, limit int64) ([]model.ActivityEvent, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	return r.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetSkip((page-1)*limit).
		SetLimit(limit),
	)
}

func (r *ActivityRepository) DeleteByWorkspace(ctx context.Context, workspaceID bson.ObjectID) error {
	_, err := r.DeleteMany(ctx, bson.M{"workspaceId": workspaceID})
	return err
}

func (r *ActivityRepository) DeleteByFolder(ctx context.Context, folderID bson.ObjectID) error {
	_, err := r.DeleteMany(ctx, bson.M{"folderId": folderID})
	return err
}

type StudyGoalRepository struct {
	*Base[model.StudyGoal]
}

func NewStudyGoalRepository(db *mongo.Database) *StudyGoalRepository {
	return &StudyGoalRepository{NewBase[model.StudyGoal](db, model.CollectionStudyGoal, "Study goal")}
}

func (r *StudyGoalRepository) Get(ctx context.Context, userID, workspaceID bson.ObjectID, folderID *bson.ObjectID) (*model.StudyGoal, error) {
	filter := bson.M{"userId": userID, "workspaceId": workspaceID}
	if folderID != nil {
		filter["folderId"] = *folderID
	} else {
		filter["folderId"] = nil
	}
	return r.FindOneOrNil(ctx, filter)
}

func (r *StudyGoalRepository) Save(ctx context.Context, userID, workspaceID bson.ObjectID, folderID *bson.ObjectID, set bson.M) (*model.StudyGoal, error) {
	filter := bson.M{"userId": userID, "workspaceId": workspaceID, "folderId": folderID}
	return r.Upsert(ctx, filter, bson.M{
		"$set": set,
		"$setOnInsert": bson.M{
			"userId":      userID,
			"workspaceId": workspaceID,
			"folderId":    folderID,
			"createdAt":   time.Now().UTC(),
		},
	})
}

type UserProgressRepository struct {
	*Base[model.UserProgress]
}

func NewUserProgressRepository(db *mongo.Database) *UserProgressRepository {
	return &UserProgressRepository{NewBase[model.UserProgress](db, model.CollectionUserProgress, "Progress")}
}

func (r *UserProgressRepository) ByWorkspace(ctx context.Context, userID, workspaceID bson.ObjectID) ([]model.UserProgress, error) {
	return r.Find(ctx, bson.M{"userId": userID, "workspaceId": workspaceID})
}

func (r *UserProgressRepository) ByFolder(ctx context.Context, userID, folderID bson.ObjectID) ([]model.UserProgress, error) {
	return r.Find(ctx, bson.M{"userId": userID, "folderId": folderID})
}

func (r *UserProgressRepository) Since(ctx context.Context, userID, workspaceID bson.ObjectID, since time.Time) ([]model.UserProgress, error) {
	return r.Find(ctx,
		bson.M{"userId": userID, "workspaceId": workspaceID, "completedAt": bson.M{"$gte": since}},
		options.Find().SetSort(bson.D{{Key: "completedAt", Value: 1}}),
	)
}

func (r *UserProgressRepository) CompletedFileIDs(ctx context.Context, userID, workspaceID bson.ObjectID) (map[string]bool, error) {
	rows, err := r.Find(ctx,
		bson.M{"userId": userID, "workspaceId": workspaceID},
		options.Find().SetProjection(bson.M{"fileId": 1}),
	)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(rows))
	for _, p := range rows {
		out[p.FileID.Hex()] = true
	}
	return out, nil
}

func (r *UserProgressRepository) MarkComplete(ctx context.Context, p *model.UserProgress) (*model.UserProgress, error) {
	return r.Upsert(ctx,
		bson.M{"userId": p.UserID, "fileId": p.FileID},
		bson.M{
			"$set": bson.M{
				"completedAt":            p.CompletedAt,
				"minuteSpent":            p.MinuteSpent,
				"completedViaFlashcards": p.CompletedViaFlashcard,
			},
			"$setOnInsert": bson.M{
				"userId":      p.UserID,
				"fileId":      p.FileID,
				"folderId":    p.FolderID,
				"workspaceId": p.WorkspaceID,
				"createdAt":   time.Now().UTC(),
			},
		},
	)
}

type InvitationRepository struct {
	*Base[model.WorkspaceInvitation]
}

func NewInvitationRepository(db *mongo.Database) *InvitationRepository {
	return &InvitationRepository{NewBase[model.WorkspaceInvitation](db, model.CollectionWorkspaceInvite, "Invitation")}
}

func (r *InvitationRepository) Pending(ctx context.Context, workspaceID, invitedUser bson.ObjectID) (*model.WorkspaceInvitation, error) {
	return r.FindOneOrNil(ctx, bson.M{
		"workspaceId": workspaceID,
		"invitedUser": invitedUser,
		"status":      model.InvitePending,
	})
}

func (r *InvitationRepository) ForUser(ctx context.Context, userID bson.ObjectID, status model.InviteStatus) ([]model.WorkspaceInvitation, error) {
	filter := bson.M{"invitedUser": userID}
	if status != "" {
		filter["status"] = status
	}
	return r.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
}

func (r *InvitationRepository) DeleteByWorkspace(ctx context.Context, workspaceID bson.ObjectID) error {
	_, err := r.DeleteMany(ctx, bson.M{"workspaceId": workspaceID})
	return err
}

type NotificationRepository struct {
	*Base[model.Notification]
}

func NewNotificationRepository(db *mongo.Database) *NotificationRepository {
	return &NotificationRepository{NewBase[model.Notification](db, model.CollectionNotification, "Notification")}
}

func (r *NotificationRepository) ForUser(ctx context.Context, userID bson.ObjectID, limit int64) ([]model.Notification, error) {
	return r.Find(ctx,
		bson.M{"recipientId": userID},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(limit),
	)
}

func (r *NotificationRepository) UnreadCount(ctx context.Context, userID bson.ObjectID) (int64, error) {
	return r.Count(ctx, bson.M{"recipientId": userID, "read": false})
}

func (r *NotificationRepository) MarkRead(ctx context.Context, notificationID, userID bson.ObjectID) (*model.Notification, error) {
	return r.FindOneAndUpdate(ctx,
		bson.M{"_id": notificationID, "recipientId": userID},
		bson.M{"$set": bson.M{"read": true}},
	)
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context, userID bson.ObjectID) (int64, error) {
	return r.UpdateMany(ctx,
		bson.M{"recipientId": userID, "read": false},
		bson.M{"$set": bson.M{"read": true}},
	)
}

func (r *NotificationRepository) DeleteByInvitation(ctx context.Context, invitationID bson.ObjectID) error {
	_, err := r.DeleteMany(ctx, bson.M{"invitationId": invitationID})
	return err
}
