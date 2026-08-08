package repository

import (
	"context"
	"time"

	"live_server/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type FlashcardRepository struct {
	*Base[model.Flashcard]
}

func NewFlashcardRepository(db *mongo.Database) *FlashcardRepository {
	return &FlashcardRepository{NewBase[model.Flashcard](db, model.CollectionFlashcard, "Flashcard")}
}

func (r *FlashcardRepository) BySet(ctx context.Context, setID bson.ObjectID) ([]model.Flashcard, error) {
	return r.Find(ctx, bson.M{"parentSetId": setID})
}

func (r *FlashcardRepository) IDsBySets(ctx context.Context, setIDs []bson.ObjectID) ([]bson.ObjectID, error) {
	if len(setIDs) == 0 {
		return nil, nil
	}
	cards, err := r.Find(ctx,
		bson.M{"parentSetId": bson.M{"$in": setIDs}},
		options.Find().SetProjection(bson.M{"_id": 1}),
	)
	if err != nil {
		return nil, err
	}
	ids := make([]bson.ObjectID, 0, len(cards))
	for _, c := range cards {
		ids = append(ids, c.ID)
	}
	return ids, nil
}

func (r *FlashcardRepository) AssignParentSet(ctx context.Context, cardIDs []bson.ObjectID, setID bson.ObjectID) error {
	if len(cardIDs) == 0 {
		return nil
	}
	_, err := r.UpdateMany(ctx,
		bson.M{"_id": bson.M{"$in": cardIDs}},
		bson.M{"$set": bson.M{"parentSetId": setID}},
	)
	return err
}

func (r *FlashcardRepository) DeleteBySet(ctx context.Context, setID bson.ObjectID) (int64, error) {
	return r.DeleteMany(ctx, bson.M{"parentSetId": setID})
}

type FlashcardSetRepository struct {
	*Base[model.FlashcardSet]
}

func NewFlashcardSetRepository(db *mongo.Database) *FlashcardSetRepository {
	return &FlashcardSetRepository{NewBase[model.FlashcardSet](db, model.CollectionFlashcardSet, "Flashcard set")}
}

func (r *FlashcardSetRepository) ByWorkspace(ctx context.Context, workspaceID bson.ObjectID) ([]model.FlashcardSet, error) {
	return r.Find(ctx, bson.M{"workspaceId": workspaceID})
}

func (r *FlashcardSetRepository) ByResource(ctx context.Context, resourceID bson.ObjectID, resourceType model.ResourceType) (*model.FlashcardSet, error) {
	return r.FindOneOrNil(ctx, bson.M{"resourceId": resourceID, "resourceType": resourceType})
}

func (r *FlashcardSetRepository) ByResourceAndCreator(ctx context.Context, resourceID bson.ObjectID, resourceType model.ResourceType, userID bson.ObjectID) (*model.FlashcardSet, error) {
	return r.FindOneOrNil(ctx, bson.M{"resourceId": resourceID, "resourceType": resourceType, "createdBy": userID})
}

func (r *FlashcardSetRepository) ChildrenOfWorkspace(ctx context.Context, workspaceID bson.ObjectID) ([]model.FlashcardSet, error) {
	return r.Find(ctx, bson.M{"workspaceId": workspaceID, "resourceType": model.ResourceFolder})
}

func (r *FlashcardSetRepository) ChildrenOfFolder(ctx context.Context, folderID bson.ObjectID) ([]model.FlashcardSet, error) {
	return r.Find(ctx, bson.M{"folderId": folderID, "resourceType": model.ResourceFile})
}

func (r *FlashcardSetRepository) ByFolder(ctx context.Context, folderID bson.ObjectID) ([]model.FlashcardSet, error) {
	return r.Find(ctx, bson.M{"folderId": folderID})
}

func (r *FlashcardSetRepository) IDsByWorkspace(ctx context.Context, workspaceID bson.ObjectID) ([]bson.ObjectID, error) {
	sets, err := r.Find(ctx, bson.M{"workspaceId": workspaceID}, options.Find().SetProjection(bson.M{"_id": 1}))
	if err != nil {
		return nil, err
	}
	ids := make([]bson.ObjectID, 0, len(sets))
	for _, s := range sets {
		ids = append(ids, s.ID)
	}
	return ids, nil
}

type FlashcardProgressRepository struct {
	*Base[model.FlashcardProgress]
}

func NewFlashcardProgressRepository(db *mongo.Database) *FlashcardProgressRepository {
	return &FlashcardProgressRepository{NewBase[model.FlashcardProgress](db, model.CollectionFlashcardProgress, "Flashcard progress")}
}

func (r *FlashcardProgressRepository) ForUserAndCard(ctx context.Context, userID, cardID bson.ObjectID) (*model.FlashcardProgress, error) {
	return r.FindOneOrNil(ctx, bson.M{"userId": userID, "flashcardId": cardID})
}

func (r *FlashcardProgressRepository) ForUserAndCards(ctx context.Context, userID bson.ObjectID, cardIDs []bson.ObjectID) ([]model.FlashcardProgress, error) {
	if len(cardIDs) == 0 {
		return []model.FlashcardProgress{}, nil
	}
	return r.Find(ctx, bson.M{"userId": userID, "flashcardId": bson.M{"$in": cardIDs}})
}

func (r *FlashcardProgressRepository) Save(ctx context.Context, p *model.FlashcardProgress) (*model.FlashcardProgress, error) {
	return r.Upsert(ctx,
		bson.M{"userId": p.UserID, "flashcardId": p.FlashcardID},
		bson.M{
			"$set": bson.M{
				"interval":     p.Interval,
				"difficulty":   p.Difficulty,
				"repetition":   p.Repetition,
				"dueDate":      p.DueDate,
				"lastReviewed": p.LastReviewed,
			},
			"$setOnInsert": bson.M{
				"userId":      p.UserID,
				"flashcardId": p.FlashcardID,
				"workspaceId": p.WorkspaceID,
				"createdAt":   time.Now().UTC(),
			},
		},
	)
}

func (r *FlashcardProgressRepository) DeleteForUserAndCard(ctx context.Context, userID, cardID bson.ObjectID) error {
	_, err := r.DeleteMany(ctx, bson.M{"userId": userID, "flashcardId": cardID})
	return err
}

func (r *FlashcardProgressRepository) DeleteByCards(ctx context.Context, cardIDs []bson.ObjectID) error {
	if len(cardIDs) == 0 {
		return nil
	}
	_, err := r.DeleteMany(ctx, bson.M{"flashcardId": bson.M{"$in": cardIDs}})
	return err
}

type MasteryStats struct {
	AvgDifficulty float64 `bson:"avgDifficulty"`
	Mastered      int     `bson:"mastered"`
	Reviewed      int     `bson:"reviewed"`
}

func (r *FlashcardProgressRepository) Mastery(ctx context.Context, userID bson.ObjectID, cardIDs []bson.ObjectID, masteredRepetition, masteredInterval int) (*MasteryStats, error) {
	if len(cardIDs) == 0 {
		return nil, nil
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"userId": userID, "flashcardId": bson.M{"$in": cardIDs}}}},
		{{Key: "$group", Value: bson.M{
			"_id":           nil,
			"avgDifficulty": bson.M{"$avg": "$difficulty"},
			"mastered": bson.M{"$sum": bson.M{"$cond": bson.A{
				bson.M{"$and": bson.A{
					bson.M{"$gte": bson.A{"$repetition", masteredRepetition}},
					bson.M{"$gte": bson.A{"$interval", masteredInterval}},
				}}, 1, 0,
			}}},
			"reviewed": bson.M{"$sum": bson.M{"$cond": bson.A{
				bson.M{"$gt": bson.A{"$repetition", 0}}, 1, 0,
			}}},
		}}},
	}

	var out []MasteryStats
	if err := r.Aggregate(ctx, pipeline, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}
	return &out[0], nil
}
