package service

import (
	"context"
	"time"

	"live_server/internal/model"
	"live_server/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type WorkspaceStats struct {
	ReadingTimeMinutes   int      `json:"readingTimeMinutes"`
	ReadingTimeHours     float64  `json:"readingTimeHours"`
	FileCount            int      `json:"fileCount"`
	FolderCount          int      `json:"folderCount"`
	FlashcardCoverage    string   `json:"flashcardCoverage"`
	HasAnyFlashcards     bool     `json:"hasAnyFlashcards"`
	HasWorkspaceLevelSet bool     `json:"hasWorkspaceLevelSet"`
	FoldersWithCards     int      `json:"foldersWithFlashcards"`
	FilesWithCards       int      `json:"filesWithFlashcards"`
	TotalCards           int      `json:"totalCards"`
	MasteredCount        int      `json:"masteredCount"`
	RecallRate           *float64 `json:"recallRate"`
	TotalReviewed        int      `json:"totalReviewed"`
	HasProgress          bool     `json:"hasProgress"`
	VelocityPercent      *int     `json:"velocityPercent,omitempty"`
}

type FolderStats struct {
	ReadingTimeMinutes int      `json:"readingTimeMinutes"`
	ReadingTimeHours   float64  `json:"readingTimeHours"`
	FileCount          int      `json:"fileCount"`
	FlashcardCoverage  string   `json:"flashcardCoverage"`
	HasAnyFlashcards   bool     `json:"hasAnyFlashcards"`
	HasFolderLevelSet  bool     `json:"hasFolderLevelSet"`
	FilesWithCards     int      `json:"filesWithFlashcards"`
	TotalCards         int      `json:"totalCards"`
	MasteredCount      int      `json:"masteredCount"`
	RecallRate         *float64 `json:"recallRate"`
	TotalReviewed      int      `json:"totalReviewed"`
	HasProgress        bool     `json:"hasProgress"`
	MasteryPercent     *int     `json:"masteryPercent"`
}

type StatsService struct {
	files    *repository.FileRepository
	folders  *repository.FolderRepository
	sets     *repository.FlashcardSetRepository
	cards    *repository.FlashcardRepository
	progress *repository.FlashcardProgressRepository
	guard    *Guard
}

func NewStatsService(
	files *repository.FileRepository,
	folders *repository.FolderRepository,
	sets *repository.FlashcardSetRepository,
	cards *repository.FlashcardRepository,
	progress *repository.FlashcardProgressRepository,
	guard *Guard,
) *StatsService {
	return &StatsService{files: files, folders: folders, sets: sets, cards: cards, progress: progress, guard: guard}
}

func (s *StatsService) Workspace(ctx context.Context, workspaceID, userID bson.ObjectID) (*WorkspaceStats, error) {
	if _, err := s.guard.Workspace(ctx, workspaceID, userID); err != nil {
		return nil, err
	}

	files, err := s.files.ByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	folders, err := s.folders.ByWorkspace(ctx, workspaceID.Hex())
	if err != nil {
		return nil, err
	}

	totalMinutes := 0
	for _, f := range files {
		totalMinutes += f.ReadingTimeMinutes
	}

	stats := &WorkspaceStats{
		ReadingTimeMinutes: totalMinutes,
		ReadingTimeHours:   roundTo1(float64(totalMinutes) / 60),
		FileCount:          len(files),
		FolderCount:        len(folders),
	}

	sets, err := s.sets.ByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	stats.HasAnyFlashcards = len(sets) > 0

	folderIDsWithSets := map[string]bool{}
	fileIDsWithSets := map[string]bool{}
	for _, set := range sets {
		switch set.ResourceType {
		case model.ResourceWorkspace:
			if set.ResourceID == workspaceID {
				stats.HasWorkspaceLevelSet = true
			}
		case model.ResourceFolder:
			folderIDsWithSets[set.ResourceID.Hex()] = true
		case model.ResourceFile:
			fileIDsWithSets[set.ResourceID.Hex()] = true
		}
	}

	for _, folder := range folders {
		if folderIDsWithSets[folder.ID.Hex()] {
			stats.FoldersWithCards++
		}
	}
	stats.FilesWithCards = len(fileIDsWithSets)
	stats.FlashcardCoverage = coverage(stats.HasAnyFlashcards, stats.HasWorkspaceLevelSet,
		stats.FoldersWithCards, stats.FolderCount, "workspace_set")

	now := time.Now().UTC()
	thisWeek, lastWeek := 0, 0
	for _, f := range files {
		switch {
		case f.LastUpdated.After(now.AddDate(0, 0, -7)):
			thisWeek += f.ReadingTimeMinutes
		case f.LastUpdated.After(now.AddDate(0, 0, -14)):
			lastWeek += f.ReadingTimeMinutes
		}
	}
	if lastWeek > 0 {
		velocity := int(float64(thisWeek-lastWeek) / float64(lastWeek) * 100)
		stats.VelocityPercent = &velocity
	}

	if !stats.HasAnyFlashcards {
		return stats, nil
	}

	setIDs := make([]bson.ObjectID, 0, len(sets))
	for _, set := range sets {
		setIDs = append(setIDs, set.ID)
	}
	cardIDs, err := s.cards.IDsBySets(ctx, setIDs)
	if err != nil {
		return nil, err
	}
	stats.TotalCards = len(cardIDs)

	mastery, err := s.progress.Mastery(ctx, userID, cardIDs, masteredRepetitio, masteredInterval)
	if err != nil {
		return nil, err
	}
	if mastery != nil {
		stats.HasProgress = true
		stats.MasteredCount = mastery.Mastered
		stats.TotalReviewed = mastery.Reviewed
		rate := RecallRate(mastery.AvgDifficulty)
		stats.RecallRate = &rate
	}

	return stats, nil
}

func (s *StatsService) Folder(ctx context.Context, folderID, userID bson.ObjectID) (*FolderStats, error) {
	files, err := s.files.ByFolder(ctx, folderID)
	if err != nil {
		return nil, err
	}

	totalMinutes := 0
	for _, f := range files {
		totalMinutes += f.ReadingTimeMinutes
	}

	stats := &FolderStats{
		ReadingTimeMinutes: totalMinutes,
		ReadingTimeHours:   roundTo1(float64(totalMinutes) / 60),
		FileCount:          len(files),
	}

	sets, err := s.sets.ByFolder(ctx, folderID)
	if err != nil {
		return nil, err
	}
	stats.HasAnyFlashcards = len(sets) > 0

	fileIDsWithSets := map[string]bool{}
	for _, set := range sets {
		switch set.ResourceType {
		case model.ResourceFolder:
			if set.ResourceID == folderID {
				stats.HasFolderLevelSet = true
			}
		case model.ResourceFile:
			fileIDsWithSets[set.ResourceID.Hex()] = true
		}
	}
	for _, f := range files {
		if fileIDsWithSets[f.ID.Hex()] {
			stats.FilesWithCards++
		}
	}
	stats.FlashcardCoverage = coverage(stats.HasAnyFlashcards, stats.HasFolderLevelSet,
		stats.FilesWithCards, stats.FileCount, "folder_set")

	if !stats.HasAnyFlashcards {
		return stats, nil
	}

	setIDs := make([]bson.ObjectID, 0, len(sets))
	for _, set := range sets {
		setIDs = append(setIDs, set.ID)
	}
	cardIDs, err := s.cards.IDsBySets(ctx, setIDs)
	if err != nil {
		return nil, err
	}
	stats.TotalCards = len(cardIDs)

	mastery, err := s.progress.Mastery(ctx, userID, cardIDs, masteredRepetitio, masteredInterval)
	if err != nil {
		return nil, err
	}
	if mastery != nil && stats.TotalCards > 0 {
		stats.HasProgress = true
		stats.MasteredCount = mastery.Mastered
		stats.TotalReviewed = mastery.Reviewed
		percent := mastery.Mastered * 100 / stats.TotalCards
		stats.MasteryPercent = &percent
		rate := RecallRate(mastery.AvgDifficulty)
		stats.RecallRate = &rate
	}

	return stats, nil
}

func coverage(hasAny, hasOwnLevel bool, withCards, total int, ownLabel string) string {
	switch {
	case !hasAny:
		return "none"
	case hasOwnLevel:
		return ownLabel
	case total > 0 && withCards == total:
		return "full"
	default:
		return "partial"
	}
}

func roundTo1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}
