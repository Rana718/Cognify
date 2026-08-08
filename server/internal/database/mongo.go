package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"live_server/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Mongo struct {
	Client *mongo.Client
	DB     *mongo.Database
}

func NewMongo(ctx context.Context, uri, dbName string) (*Mongo, error) {
	opts := options.Client().
		ApplyURI(uri).
		SetServerSelectionTimeout(10 * time.Second).
		SetConnectTimeout(10 * time.Second).
		SetMaxPoolSize(100).
		SetRetryWrites(true)

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx, nil); err != nil {
		return nil, fmt.Errorf("mongo ping: %w", err)
	}

	return &Mongo{Client: client, DB: client.Database(dbName)}, nil
}

func (m *Mongo) Close(ctx context.Context) error {
	return m.Client.Disconnect(ctx)
}

func (m *Mongo) EnsureIndexes(ctx context.Context, log *slog.Logger) {
	specs := []struct {
		collection string
		models     []mongo.IndexModel
	}{
		{model.CollectionUser, []mongo.IndexModel{
			{Keys: bson.D{{Key: "username", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		}},
		{model.CollectionUnverifiedUser, []mongo.IndexModel{
			{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "verifyCodeExpiry", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(600)},
		}},
		{model.CollectionPasswordResetToken, []mongo.IndexModel{
			{Keys: bson.D{{Key: "userId", Value: 1}}},
			{Keys: bson.D{{Key: "expiresAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
		}},
		{model.CollectionWorkspace, []mongo.IndexModel{
			{Keys: bson.D{{Key: "workspace_owner", Value: 1}}},
			{Keys: bson.D{{Key: "members.userId", Value: 1}}},
			{Keys: bson.D{{Key: "termIndexStale", Value: 1}}},
		}},
		{model.CollectionFolder, []mongo.IndexModel{
			{Keys: bson.D{{Key: "workspaceId", Value: 1}}},
			{Keys: bson.D{{Key: "pdfFingerprint", Value: 1}}},
		}},
		{model.CollectionFile, []mongo.IndexModel{
			{Keys: bson.D{{Key: "workspaceId", Value: 1}}},
			{Keys: bson.D{{Key: "folderId", Value: 1}}},
			{Keys: bson.D{{Key: "terms", Value: 1}}},
		}},
		{model.CollectionFlashcard, []mongo.IndexModel{
			{Keys: bson.D{{Key: "parentSetId", Value: 1}}},
			{Keys: bson.D{{Key: "resourceId", Value: 1}}},
		}},
		{model.CollectionFlashcardSet, []mongo.IndexModel{
			{Keys: bson.D{{Key: "workspaceId", Value: 1}}},
			{Keys: bson.D{{Key: "folderId", Value: 1}}},
			{Keys: bson.D{{Key: "resourceId", Value: 1}, {Key: "resourceType", Value: 1}}},
		}},
		{model.CollectionFlashcardProgress, []mongo.IndexModel{
			{
				Keys:    bson.D{{Key: "userId", Value: 1}, {Key: "flashcardId", Value: 1}, {Key: "dueDate", Value: 1}},
				Options: options.Index().SetUnique(true),
			},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "flashcardId", Value: 1}}},
		}},
		{model.CollectionStudyGoal, []mongo.IndexModel{
			{
				Keys:    bson.D{{Key: "userId", Value: 1}, {Key: "workspaceId", Value: 1}, {Key: "folderId", Value: 1}},
				Options: options.Index().SetUnique(true),
			},
		}},
		{model.CollectionActivityEvent, []mongo.IndexModel{
			{Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "createdAt", Value: -1}}},
			{Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "folderId", Value: 1}, {Key: "createdAt", Value: -1}}},
			{Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "type", Value: 1}, {Key: "createdAt", Value: -1}}},
			{Keys: bson.D{{Key: "createdAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(60 * 60 * 24 * 90)},
		}},
		{model.CollectionUserProgress, []mongo.IndexModel{
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "fileId", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "folderId", Value: 1}, {Key: "completedAt", Value: -1}}},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "workspaceId", Value: 1}, {Key: "completedAt", Value: -1}}},
		}},
		{model.CollectionWorkspaceInvite, []mongo.IndexModel{
			{
				Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "invitedUser", Value: 1}},
				Options: options.Index().
					SetName("unique_pending_invite_v2").
					SetUnique(true).
					SetPartialFilterExpression(bson.D{{Key: "status", Value: "pending"}}),
			},
		}},
		{model.CollectionNotification, []mongo.IndexModel{
			{Keys: bson.D{{Key: "recipientId", Value: 1}, {Key: "createdAt", Value: -1}}},
			{
				Keys: bson.D{{Key: "createdAt", Value: 1}},
				Options: options.Index().
					SetName("notification_read_ttl").
					SetExpireAfterSeconds(30 * 24 * 60 * 60).
					SetPartialFilterExpression(bson.D{
						{Key: "read", Value: true},
						{Key: "type", Value: bson.D{{Key: "$in", Value: bson.A{"invitation_accepted", "invitation_rejected"}}}},
					}),
			},
		}},
	}

	for _, spec := range specs {
		for _, idx := range spec.models {
			if _, err := m.DB.Collection(spec.collection).Indexes().CreateOne(ctx, idx); err != nil {
				log.Warn("index not created",
					slog.String("collection", spec.collection),
					slog.Any("keys", idx.Keys),
					slog.String("error", err.Error()),
				)
			}
		}
	}
}
