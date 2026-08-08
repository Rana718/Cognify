package service

import (
	"context"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Guard struct {
	workspaces *repository.WorkspaceRepository
}

func NewGuard(workspaces *repository.WorkspaceRepository) *Guard {
	return &Guard{workspaces: workspaces}
}

func (g *Guard) Workspace(ctx context.Context, workspaceID, userID bson.ObjectID) (*model.Workspace, error) {
	workspace, err := g.workspaces.FindByID(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if !workspace.HasAccess(userID) {
		return nil, apperr.Forbidden("You do not have access to this workspace")
	}
	return workspace, nil
}

func (g *Guard) Owner(ctx context.Context, workspaceID, userID bson.ObjectID) (*model.Workspace, error) {
	workspace, err := g.workspaces.FindByID(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if !workspace.IsOwner(userID) {
		return nil, apperr.Forbidden("Only the owner can perform this action")
	}
	return workspace, nil
}

func ObjectID(raw, field string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(raw)
	if err != nil {
		return bson.NilObjectID, apperr.BadRequest("Bad Request: Invalid '" + field + "' format.")
	}
	return id, nil
}

func OptionalObjectID(raw string) *bson.ObjectID {
	if raw == "" {
		return nil
	}
	id, err := bson.ObjectIDFromHex(raw)
	if err != nil {
		return nil
	}
	return &id
}
