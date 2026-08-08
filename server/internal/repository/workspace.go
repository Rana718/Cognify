package repository

import (
	"context"

	"live_server/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type WorkspaceRepository struct {
	*Base[model.Workspace]
}

func NewWorkspaceRepository(db *mongo.Database) *WorkspaceRepository {
	return &WorkspaceRepository{NewBase[model.Workspace](db, model.CollectionWorkspace, "Workspace")}
}

func accessibleFilter(userID bson.ObjectID) bson.M {
	return bson.M{"$or": []bson.M{
		{"workspace_owner": userID},
		{"members.userId": userID},
	}}
}

func (r *WorkspaceRepository) AccessibleTo(ctx context.Context, userID bson.ObjectID) ([]model.Workspace, error) {
	return r.Find(ctx, accessibleFilter(userID), options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))
}

func (r *WorkspaceRepository) AccessibleIDs(ctx context.Context, userID bson.ObjectID, scoped *bson.ObjectID) ([]model.Workspace, error) {
	filter := accessibleFilter(userID)
	if scoped != nil {
		filter["_id"] = *scoped
	}
	return r.Find(ctx, filter, options.Find().SetProjection(bson.M{"title": 1, "iconId": 1}))
}

func (r *WorkspaceRepository) HasAccess(ctx context.Context, workspaceID, userID bson.ObjectID) (bool, error) {
	filter := accessibleFilter(userID)
	filter["_id"] = workspaceID
	return r.Exists(ctx, filter)
}

func (r *WorkspaceRepository) ByTitleAndOwner(ctx context.Context, title string, owner bson.ObjectID) (*model.Workspace, error) {
	return r.FindOneOrNil(ctx, bson.M{"title": title, "workspace_owner": owner})
}

func (r *WorkspaceRepository) AddFolder(ctx context.Context, workspaceID, folderID bson.ObjectID) error {
	_, err := r.Collection().UpdateByID(ctx, workspaceID, bson.M{"$push": bson.M{"folders": folderID}})
	return err
}

func (r *WorkspaceRepository) RemoveFolder(ctx context.Context, folderID bson.ObjectID) error {
	_, err := r.Collection().UpdateMany(ctx,
		bson.M{"folders": folderID},
		bson.M{"$pull": bson.M{"folders": folderID}},
	)
	return err
}

func (r *WorkspaceRepository) AddMember(ctx context.Context, workspaceID bson.ObjectID, member model.WorkspaceMember) error {
	_, err := r.Collection().UpdateByID(ctx, workspaceID, bson.M{"$push": bson.M{"members": member}})
	return err
}

func (r *WorkspaceRepository) RemoveMember(ctx context.Context, workspaceID, userID bson.ObjectID) error {
	_, err := r.Collection().UpdateByID(ctx, workspaceID,
		bson.M{"$pull": bson.M{"members": bson.M{"userId": userID}}},
	)
	return err
}

func (r *WorkspaceRepository) MarkTermIndexStale(ctx context.Context, workspaceID bson.ObjectID) error {
	_, err := r.Collection().UpdateByID(ctx, workspaceID, bson.M{"$set": bson.M{"termIndexStale": true}})
	return err
}

func (r *WorkspaceRepository) StaleTermIndexes(ctx context.Context) ([]model.Workspace, error) {
	return r.Find(ctx, bson.M{"termIndexStale": true}, options.Find().SetProjection(bson.M{"_id": 1}))
}

type FolderRepository struct {
	*Base[model.Folder]
}

func NewFolderRepository(db *mongo.Database) *FolderRepository {
	return &FolderRepository{NewBase[model.Folder](db, model.CollectionFolder, "Folder")}
}

func (r *FolderRepository) ByWorkspace(ctx context.Context, workspaceID string) ([]model.Folder, error) {
	return r.Find(ctx, bson.M{"workspaceId": workspaceID}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))
}

func (r *FolderRepository) IDsByWorkspace(ctx context.Context, workspaceID string) ([]bson.ObjectID, error) {
	folders, err := r.Find(ctx, bson.M{"workspaceId": workspaceID}, options.Find().SetProjection(bson.M{"_id": 1, "bannerUrl": 1}))
	if err != nil {
		return nil, err
	}
	ids := make([]bson.ObjectID, 0, len(folders))
	for _, f := range folders {
		ids = append(ids, f.ID)
	}
	return ids, nil
}

func (r *FolderRepository) AddFile(ctx context.Context, folderID, fileID bson.ObjectID) error {
	_, err := r.Collection().UpdateByID(ctx, folderID, bson.M{"$push": bson.M{"files": fileID}})
	return err
}

func (r *FolderRepository) RemoveFile(ctx context.Context, fileID bson.ObjectID) (int64, error) {
	res, err := r.Collection().UpdateMany(ctx,
		bson.M{"files": fileID},
		bson.M{"$pull": bson.M{"files": fileID}},
	)
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}

type FileRepository struct {
	*Base[model.File]
}

func NewFileRepository(db *mongo.Database) *FileRepository {
	return &FileRepository{NewBase[model.File](db, model.CollectionFile, "File")}
}

func (r *FileRepository) ByFolder(ctx context.Context, folderID bson.ObjectID) ([]model.File, error) {
	return r.Find(ctx, bson.M{"folderId": folderID}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))
}

func (r *FileRepository) ByWorkspace(ctx context.Context, workspaceID bson.ObjectID) ([]model.File, error) {
	return r.Find(ctx, bson.M{"workspaceId": workspaceID}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))
}

func (r *FileRepository) ByIDs(ctx context.Context, ids []bson.ObjectID) ([]model.File, error) {
	if len(ids) == 0 {
		return []model.File{}, nil
	}
	return r.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
}

func (r *FileRepository) TitlesByIDs(ctx context.Context, ids []bson.ObjectID) (map[string]string, error) {
	if len(ids) == 0 {
		return map[string]string{}, nil
	}
	files, err := r.Find(ctx, bson.M{"_id": bson.M{"$in": ids}}, options.Find().SetProjection(bson.M{"title": 1}))
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(files))
	for _, f := range files {
		out[f.ID.Hex()] = f.Title
	}
	return out, nil
}

func (r *FileRepository) TermsByWorkspace(ctx context.Context, workspaceID bson.ObjectID) ([]model.File, error) {
	return r.Find(ctx, bson.M{"workspaceId": workspaceID}, options.Find().SetProjection(bson.M{"_id": 1, "terms": 1}))
}

func (r *FileRepository) DeleteByFolder(ctx context.Context, folderID bson.ObjectID) (int64, error) {
	return r.DeleteMany(ctx, bson.M{"folderId": folderID})
}
