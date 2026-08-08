package worker

import (
	"context"
	"log/slog"

	"live_server/internal/pkg/intelligence"
	"live_server/internal/repository"

	"github.com/hibiken/asynq"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type TermIndexHandler struct {
	workspaces *repository.WorkspaceRepository
	files      *repository.FileRepository
	log        *slog.Logger
}

func NewTermIndexHandler(workspaces *repository.WorkspaceRepository, files *repository.FileRepository, log *slog.Logger) *TermIndexHandler {
	return &TermIndexHandler{workspaces: workspaces, files: files, log: log}
}

func (h *TermIndexHandler) ProcessTask(ctx context.Context, _ *asynq.Task) error {
	stale, err := h.workspaces.StaleTermIndexes(ctx)
	if err != nil {
		return err
	}
	if len(stale) == 0 {
		return nil
	}

	for _, workspace := range stale {
		if err := h.Rebuild(ctx, workspace.ID); err != nil {
			h.log.Error("term index rebuild failed",
				slog.String("workspaceId", workspace.ID.Hex()),
				slog.String("error", err.Error()),
			)
		}
	}
	return nil
}

func (h *TermIndexHandler) Rebuild(ctx context.Context, workspaceID bson.ObjectID) error {
	files, err := h.files.TermsByWorkspace(ctx, workspaceID)
	if err != nil {
		return err
	}

	index := map[string][]string{}
	for _, file := range files {
		fileID := file.ID.Hex()
		for _, term := range file.Terms {
			if !contains(index[term], fileID) {
				index[term] = append(index[term], fileID)
			}
		}
	}

	return h.workspaces.UpdateByID(ctx, workspaceID, bson.M{"$set": bson.M{
		"termIndex":          index,
		"termIndexStale":     false,
		"termIndexLastBuilt": now(),
	}})
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

var _ = intelligence.ExtractTerms
