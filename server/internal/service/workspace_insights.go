package service

import (
	"context"
	"math"
	"time"

	"live_server/internal/model"
	"live_server/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const defaultDailyTarget = 10

type WorkspaceInsightsService struct {
	activities *ActivityService
	events     *repository.ActivityRepository
	goals      *repository.StudyGoalRepository
	workspaces *repository.WorkspaceRepository
	files      *repository.FileRepository
	guard      *Guard
}

func NewWorkspaceInsightsService(activities *ActivityService, events *repository.ActivityRepository, goals *repository.StudyGoalRepository, workspaces *repository.WorkspaceRepository, files *repository.FileRepository, guard *Guard) *WorkspaceInsightsService {
	return &WorkspaceInsightsService{activities: activities, events: events, goals: goals, workspaces: workspaces, files: files, guard: guard}
}

type BacklinkFile struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type TermIndexResult struct {
	TermIndex map[string][]BacklinkFile `json:"termIndex"`
}

func (s *WorkspaceInsightsService) TermIndex(ctx context.Context, workspaceID, userID bson.ObjectID) (*TermIndexResult, error) {
	workspace, err := s.guard.Workspace(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}

	index := workspace.TermIndex
	if workspace.TermIndexStale || index == nil {
		rows, err := s.files.TermsByWorkspace(ctx, workspaceID)
		if err != nil {
			return nil, err
		}
		index = make(map[string][]string)
		for _, file := range rows {
			fileID := file.ID.Hex()
			for _, term := range file.Terms {
				if term == "" || containsString(index[term], fileID) {
					continue
				}
				index[term] = append(index[term], fileID)
			}
		}
		now := time.Now().UTC()
		if err := s.workspaces.UpdateByID(ctx, workspaceID, bson.M{"$set": bson.M{
			"termIndex": index, "termIndexStale": false, "termIndexLastBuilt": now,
		}}); err != nil {
			return nil, err
		}
	}

	ids := make([]bson.ObjectID, 0)
	seen := make(map[bson.ObjectID]struct{})
	for _, fileIDs := range index {
		for _, rawID := range fileIDs {
			id, err := bson.ObjectIDFromHex(rawID)
			if err != nil {
				continue
			}
			if _, exists := seen[id]; !exists {
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
		}
	}
	titles, err := s.files.TitlesByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	result := make(map[string][]BacklinkFile, len(index))
	for term, fileIDs := range index {
		files := make([]BacklinkFile, 0, len(fileIDs))
		for _, id := range fileIDs {
			files = append(files, BacklinkFile{ID: id, Title: titles[id]})
		}
		result[term] = files
	}
	return &TermIndexResult{TermIndex: result}, nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

type ActivityPage struct {
	Events     []model.ActivityEvent `json:"events"`
	Pagination Pagination            `json:"pagination"`
}

type Pagination struct {
	Page        int64 `json:"page"`
	Limit       int64 `json:"limit"`
	Total       int64 `json:"total"`
	TotalPages  int64 `json:"totalPages"`
	HasNextPage bool  `json:"hasNextPage"`
}

func (s *WorkspaceInsightsService) Activity(ctx context.Context, workspaceID, userID bson.ObjectID, page, limit int64, eventType string, folderID *bson.ObjectID) (*ActivityPage, error) {
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	events, total, err := s.activities.List(ctx, workspaceID, page, limit, eventType, folderID)
	if err != nil {
		return nil, err
	}
	if events == nil {
		events = []model.ActivityEvent{}
	}
	return &ActivityPage{Events: events, Pagination: Pagination{
		Page: page, Limit: limit, Total: total,
		TotalPages:  int64(math.Ceil(float64(total) / float64(limit))),
		HasNextPage: page*limit < total,
	}}, nil
}

type ResearchDay struct {
	Date          string `json:"date"`
	Label         string `json:"label"`
	Score         int    `json:"score"`
	CardsReviewed int    `json:"cardsReviewed"`
	FilesTouched  int    `json:"filesTouched"`
}

type ResearchGraph struct {
	Days              []ResearchDay `json:"days"`
	DailyTarget       int           `json:"dailyTarget"`
	WeeklyTotal       int           `json:"weeklyTotal"`
	WeeklyTargetTotal int           `json:"weeklyTargetTotal"`
	PercentComplete   int           `json:"percentComplete"`
}

func (s *WorkspaceInsightsService) ResearchGraph(ctx context.Context, workspaceID, userID bson.ObjectID) (*ResearchGraph, error) {
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -6)
	events, err := s.events.Since(ctx, workspaceID, start)
	if err != nil {
		return nil, err
	}

	days := make([]ResearchDay, 7)
	byDate := make(map[string]*ResearchDay, 7)
	for i := range days {
		date := start.AddDate(0, 0, i)
		days[i] = ResearchDay{Date: date.Format("2006-01-02"), Label: date.Format("Mon")}
		byDate[days[i].Date] = &days[i]
	}
	for _, event := range events {
		day := byDate[event.CreatedAt.UTC().Format("2006-01-02")]
		if day == nil {
			continue
		}
		switch event.Type {
		case model.ActivityFlashcardSetGenerated, model.ActivityFlashcardSetRegenerated:
			count := metadataInt(event.Metadata, "cardCount")
			if count == 0 {
				count = metadataInt(event.Metadata, "totalCards")
			}
			day.CardsReviewed += count
		case model.ActivityFileCreated, model.ActivityFileUpdated, model.ActivitySynthesisCompleted:
			day.FilesTouched++
		}
	}
	weeklyTotal := 0
	for i := range days {
		days[i].Score = days[i].CardsReviewed + days[i].FilesTouched
		weeklyTotal += days[i].Score
	}
	goal, err := s.goals.Get(ctx, userID, workspaceID, nil)
	if err != nil {
		return nil, err
	}
	target := defaultDailyTarget
	if goal != nil && goal.DailyTarget > 0 {
		target = goal.DailyTarget
	}
	weeklyTarget := target * 7
	percent := 0
	if weeklyTarget > 0 {
		percent = int(math.Round(float64(weeklyTotal) * 100 / float64(weeklyTarget)))
	}
	return &ResearchGraph{Days: days, DailyTarget: target, WeeklyTotal: weeklyTotal, WeeklyTargetTotal: weeklyTarget, PercentComplete: percent}, nil
}

func (s *WorkspaceInsightsService) SaveGoal(ctx context.Context, workspaceID, userID bson.ObjectID, dailyTarget int) (*model.StudyGoal, error) {
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return nil, err
	}
	goal, err := s.goals.Save(ctx, userID, workspaceID, nil, bson.M{"dailyTarget": dailyTarget, "updatedAt": time.Now().UTC()})
	if err == nil {
		s.activities.GoalUpdated(ctx, workspaceID, userID, dailyTarget)
	}
	return goal, err
}

func metadataInt(metadata map[string]any, key string) int {
	switch value := metadata[key].(type) {
	case int:
		return value
	case int32:
		return int(value)
	case int64:
		return int(value)
	case float64:
		return int(value)
	default:
		return 0
	}
}
