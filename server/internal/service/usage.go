package service

import (
	"context"
	"time"

	"live_server/internal/model"
	"live_server/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const MonthlySetLimit = 5

type Usage struct {
	Used    int       `json:"used"`
	Limit   int       `json:"limit"`
	ResetAt time.Time `json:"resetAt"`
}

func EndOfMonth(now time.Time) time.Time {
	firstOfNext := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location())
	return firstOfNext.Add(-time.Millisecond)
}

type UsageService struct {
	workspaces *repository.WorkspaceRepository
}

func NewUsageService(workspaces *repository.WorkspaceRepository) *UsageService {
	return &UsageService{workspaces: workspaces}
}

func (s *UsageService) resetIfExpired(ctx context.Context, workspaceID bson.ObjectID, now time.Time) error {
	_, err := s.workspaces.Collection().UpdateOne(ctx,
		bson.M{"_id": workspaceID, "flashcardUsage.resetAt": bson.M{"$lte": now}},
		bson.M{"$set": bson.M{
			"flashcardUsage.setsGenerated": 0,
			"flashcardUsage.resetAt":       EndOfMonth(now),
		}},
	)
	return err
}

func (s *UsageService) Get(ctx context.Context, workspaceID bson.ObjectID) (*Usage, error) {
	now := time.Now().UTC()
	if err := s.resetIfExpired(ctx, workspaceID, now); err != nil {
		return nil, err
	}

	workspace, err := s.workspaces.FindByID(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	usage := &Usage{Used: 0, Limit: MonthlySetLimit, ResetAt: EndOfMonth(now)}
	if workspace.FlashcardUsage != nil {
		usage.Used = workspace.FlashcardUsage.SetsGenerated
		if !workspace.FlashcardUsage.ResetAt.IsZero() {
			usage.ResetAt = workspace.FlashcardUsage.ResetAt
		}
	}
	return usage, nil
}

func (s *UsageService) CheckAndIncrement(ctx context.Context, workspaceID bson.ObjectID) (bool, *Usage, error) {
	now := time.Now().UTC()
	if err := s.resetIfExpired(ctx, workspaceID, now); err != nil {
		return false, nil, err
	}

	res := s.workspaces.Collection().FindOneAndUpdate(ctx,
		bson.M{
			"_id": workspaceID,
			"$expr": bson.M{"$lt": bson.A{
				bson.M{"$ifNull": bson.A{"$flashcardUsage.setsGenerated", 0}},
				MonthlySetLimit,
			}},
		},
		bson.M{
			"$inc":         bson.M{"flashcardUsage.setsGenerated": 1},
			"$setOnInsert": bson.M{"flashcardUsage.resetAt": EndOfMonth(now)},
		},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	var updated model.Workspace
	if err := res.Decode(&updated); err != nil {
		usage, getErr := s.Get(ctx, workspaceID)
		if getErr != nil {
			return false, nil, getErr
		}
		if usage.Used == 0 {
			usage.Used = MonthlySetLimit
		}
		return false, usage, nil
	}

	return true, nil, nil
}
