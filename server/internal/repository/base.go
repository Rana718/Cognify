package repository

import (
	"context"
	"errors"
	"time"

	"live_server/internal/pkg/apperr"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Base[T any] struct {
	coll   *mongo.Collection
	entity string
}

func NewBase[T any](db *mongo.Database, collection, entity string) *Base[T] {
	return &Base[T]{coll: db.Collection(collection), entity: entity}
}

func (r *Base[T]) Collection() *mongo.Collection {
	return r.coll
}

func (r *Base[T]) Insert(ctx context.Context, doc *T) (bson.ObjectID, error) {
	res, err := r.coll.InsertOne(ctx, doc)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return bson.NilObjectID, apperr.Conflict(r.entity + " already exists")
		}
		return bson.NilObjectID, apperr.Internal(err, "Failed to create "+r.entity)
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		return id, nil
	}
	return bson.NilObjectID, nil
}

func (r *Base[T]) InsertMany(ctx context.Context, docs []any) ([]bson.ObjectID, error) {
	if len(docs) == 0 {
		return nil, nil
	}
	res, err := r.coll.InsertMany(ctx, docs)
	if err != nil {
		return nil, apperr.Internal(err, "Failed to create "+r.entity)
	}
	ids := make([]bson.ObjectID, 0, len(res.InsertedIDs))
	for _, raw := range res.InsertedIDs {
		if id, ok := raw.(bson.ObjectID); ok {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (r *Base[T]) FindByID(ctx context.Context, id bson.ObjectID) (*T, error) {
	return r.FindOne(ctx, bson.M{"_id": id})
}

func (r *Base[T]) FindOne(ctx context.Context, filter bson.M, opts ...options.Lister[options.FindOneOptions]) (*T, error) {
	var out T
	if err := r.coll.FindOne(ctx, filter, opts...).Decode(&out); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperr.NotFound(r.entity + " not found")
		}
		return nil, apperr.Internal(err, "Failed to load "+r.entity)
	}
	return &out, nil
}

func (r *Base[T]) FindOneOrNil(ctx context.Context, filter bson.M) (*T, error) {
	out, err := r.FindOne(ctx, filter)
	if err != nil {
		if apperr.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return out, nil
}

func (r *Base[T]) Find(ctx context.Context, filter bson.M, opts ...options.Lister[options.FindOptions]) ([]T, error) {
	cur, err := r.coll.Find(ctx, filter, opts...)
	if err != nil {
		return nil, apperr.Internal(err, "Failed to list "+r.entity)
	}
	defer cur.Close(ctx)

	out := []T{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, apperr.Internal(err, "Failed to decode "+r.entity)
	}
	return out, nil
}

func (r *Base[T]) Aggregate(ctx context.Context, pipeline mongo.Pipeline, out any) error {
	cur, err := r.coll.Aggregate(ctx, pipeline)
	if err != nil {
		return apperr.Internal(err, "Failed to aggregate "+r.entity)
	}
	defer cur.Close(ctx)

	if err := cur.All(ctx, out); err != nil {
		return apperr.Internal(err, "Failed to decode "+r.entity)
	}
	return nil
}

func (r *Base[T]) Exists(ctx context.Context, filter bson.M) (bool, error) {
	n, err := r.coll.CountDocuments(ctx, filter, options.Count().SetLimit(1))
	if err != nil {
		return false, apperr.Internal(err, "Failed to check "+r.entity)
	}
	return n > 0, nil
}

func (r *Base[T]) Count(ctx context.Context, filter bson.M) (int64, error) {
	n, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return 0, apperr.Internal(err, "Failed to count "+r.entity)
	}
	return n, nil
}

func (r *Base[T]) UpdateByID(ctx context.Context, id bson.ObjectID, update bson.M) error {
	return r.UpdateOne(ctx, bson.M{"_id": id}, update)
}

func (r *Base[T]) UpdateOne(ctx context.Context, filter, update bson.M) error {
	res, err := r.coll.UpdateOne(ctx, filter, r.stamp(update))
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return apperr.Conflict(r.entity + " already exists")
		}
		return apperr.Internal(err, "Failed to update "+r.entity)
	}
	if res.MatchedCount == 0 {
		return apperr.NotFound(r.entity + " not found")
	}
	return nil
}

func (r *Base[T]) UpdateMany(ctx context.Context, filter, update bson.M) (int64, error) {
	res, err := r.coll.UpdateMany(ctx, filter, r.stamp(update))
	if err != nil {
		return 0, apperr.Internal(err, "Failed to update "+r.entity)
	}
	return res.ModifiedCount, nil
}

func (r *Base[T]) FindOneAndUpdate(ctx context.Context, filter, update bson.M) (*T, error) {
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var out T
	err := r.coll.FindOneAndUpdate(ctx, filter, r.stamp(update), opts).Decode(&out)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperr.NotFound(r.entity + " not found")
		}
		if mongo.IsDuplicateKeyError(err) {
			return nil, apperr.Conflict(r.entity + " already exists")
		}
		return nil, apperr.Internal(err, "Failed to update "+r.entity)
	}
	return &out, nil
}

func (r *Base[T]) Upsert(ctx context.Context, filter, update bson.M) (*T, error) {
	opts := options.FindOneAndUpdate().
		SetReturnDocument(options.After).
		SetUpsert(true)

	var out T
	if err := r.coll.FindOneAndUpdate(ctx, filter, r.stamp(update), opts).Decode(&out); err != nil {
		return nil, apperr.Internal(err, "Failed to save "+r.entity)
	}
	return &out, nil
}

func (r *Base[T]) DeleteByID(ctx context.Context, id bson.ObjectID) error {
	res, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return apperr.Internal(err, "Failed to delete "+r.entity)
	}
	if res.DeletedCount == 0 {
		return apperr.NotFound(r.entity + " not found")
	}
	return nil
}

func (r *Base[T]) DeleteMany(ctx context.Context, filter bson.M) (int64, error) {
	res, err := r.coll.DeleteMany(ctx, filter)
	if err != nil {
		return 0, apperr.Internal(err, "Failed to delete "+r.entity)
	}
	return res.DeletedCount, nil
}

func (r *Base[T]) BulkWrite(ctx context.Context, models []mongo.WriteModel) error {
	if len(models) == 0 {
		return nil
	}
	if _, err := r.coll.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false)); err != nil {
		return apperr.Internal(err, "Failed to write "+r.entity)
	}
	return nil
}

func (r *Base[T]) stamp(update bson.M) bson.M {
	set, ok := update["$set"].(bson.M)
	if !ok {
		set = bson.M{}
		if raw, exists := update["$set"]; exists {
			if casted, isDoc := raw.(bson.D); isDoc {
				for _, e := range casted {
					set[e.Key] = e.Value
				}
			}
		}
	}
	set["updatedAt"] = time.Now().UTC()
	update["$set"] = set
	return update
}
