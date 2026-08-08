package repository

import (
	"context"

	"live_server/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserRepository struct {
	*Base[model.User]
}

func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{NewBase[model.User](db, model.CollectionUser, "User")}
}

func (r *UserRepository) ByEmail(ctx context.Context, email string) (*model.User, error) {
	return r.FindOneOrNil(ctx, bson.M{"email": email})
}

func (r *UserRepository) ByUsername(ctx context.Context, username string) (*model.User, error) {
	return r.FindOneOrNil(ctx, bson.M{"username": username})
}

func (r *UserRepository) ByIdentifier(ctx context.Context, identifier string) (*model.User, error) {
	return r.FindOneOrNil(ctx, bson.M{"$or": []bson.M{
		{"email": identifier},
		{"username": identifier},
	}})
}

func (r *UserRepository) VerifiedUsernameExists(ctx context.Context, username string) (bool, error) {
	return r.Exists(ctx, bson.M{"username": username, "isVerified": true})
}

func (r *UserRepository) PublicByIDs(ctx context.Context, ids []bson.ObjectID) ([]model.PublicUser, error) {
	if len(ids) == 0 {
		return []model.PublicUser{}, nil
	}
	cur, err := r.Collection().Find(ctx,
		bson.M{"_id": bson.M{"$in": ids}},
		options.Find().SetProjection(publicUserProjection()),
	)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	out := []model.PublicUser{}
	return out, cur.All(ctx, &out)
}

func (r *UserRepository) PublicByID(ctx context.Context, id bson.ObjectID) (*model.PublicUser, error) {
	var out model.PublicUser
	err := r.Collection().
		FindOne(ctx, bson.M{"_id": id}, options.FindOne().SetProjection(publicUserProjection())).
		Decode(&out)
	if err != nil {
		return nil, nil
	}
	return &out, nil
}

func (r *UserRepository) Search(ctx context.Context, query string, limit int64) ([]model.PublicUser, error) {
	filter := bson.M{"$or": []bson.M{
		{"username": bson.M{"$regex": query, "$options": "i"}},
		{"email": bson.M{"$regex": query, "$options": "i"}},
	}}
	cur, err := r.Collection().Find(ctx, filter,
		options.Find().SetProjection(publicUserProjection()).SetLimit(limit),
	)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	out := []model.PublicUser{}
	return out, cur.All(ctx, &out)
}

func (r *UserRepository) AddWorkspace(ctx context.Context, userID, workspaceID bson.ObjectID) error {
	_, err := r.Collection().UpdateByID(ctx, userID, bson.M{"$push": bson.M{"workspace": workspaceID}})
	return err
}

func (r *UserRepository) RemoveWorkspace(ctx context.Context, userID, workspaceID bson.ObjectID) error {
	_, err := r.Collection().UpdateByID(ctx, userID, bson.M{"$pull": bson.M{"workspace": workspaceID}})
	return err
}

func publicUserProjection() bson.M {
	return bson.M{
		"username":       1,
		"email":          1,
		"avatarType":     1,
		"avatarUrl":      1,
		"avatarInitials": 1,
	}
}

type UnverifiedUserRepository struct {
	*Base[model.UnverifiedUser]
}

func NewUnverifiedUserRepository(db *mongo.Database) *UnverifiedUserRepository {
	return &UnverifiedUserRepository{NewBase[model.UnverifiedUser](db, model.CollectionUnverifiedUser, "Pending registration")}
}

func (r *UnverifiedUserRepository) ByEmail(ctx context.Context, email string) (*model.UnverifiedUser, error) {
	return r.FindOneOrNil(ctx, bson.M{"email": email})
}

func (r *UnverifiedUserRepository) ByUsername(ctx context.Context, username string) (*model.UnverifiedUser, error) {
	return r.FindOneOrNil(ctx, bson.M{"username": username})
}

type PasswordResetRepository struct {
	*Base[model.PasswordResetToken]
}

func NewPasswordResetRepository(db *mongo.Database) *PasswordResetRepository {
	return &PasswordResetRepository{NewBase[model.PasswordResetToken](db, model.CollectionPasswordResetToken, "Reset token")}
}

func (r *PasswordResetRepository) ByUser(ctx context.Context, userID bson.ObjectID) (*model.PasswordResetToken, error) {
	return r.FindOneOrNil(ctx, bson.M{"userId": userID})
}

type ImageRepository struct {
	*Base[model.Image]
}

func NewImageRepository(db *mongo.Database) *ImageRepository {
	return &ImageRepository{NewBase[model.Image](db, model.CollectionImage, "Image")}
}

func (r *ImageRepository) PublicIDs(ctx context.Context, ids []bson.ObjectID) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	images, err := r.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(images))
	for _, img := range images {
		if img.PublicID != "" {
			out = append(out, img.PublicID)
		}
	}
	return out, nil
}

func (r *ImageRepository) DeleteByPublicID(ctx context.Context, publicID string) error {
	_, err := r.DeleteMany(ctx, bson.M{"public_id": publicID})
	return err
}

type FeedbackRepository struct {
	*Base[model.Feedback]
}

func NewFeedbackRepository(db *mongo.Database) *FeedbackRepository {
	return &FeedbackRepository{NewBase[model.Feedback](db, model.CollectionFeedback, "Feedback")}
}
