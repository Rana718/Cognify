package service

import (
	"context"
	"math"
	"time"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/ws"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	outdatedBlockThreshold = 3
	outdatedCharRatio      = 0.10
	outdatedCharFloor      = 50
)

type CardProgress struct {
	Interval     int     `json:"interval"`
	Difficulty   float64 `json:"difficulty"`
	Repetition   int     `json:"repetition"`
	DueDate      string  `json:"dueDate"`
	LastReviewed *string `json:"lastReviewed"`
}

type CardView struct {
	model.Flashcard
	IsOutdated bool          `json:"isOutdated"`
	Progress   *CardProgress `json:"progress"`
}

type SetView struct {
	model.FlashcardSet
	IsOutdated bool `json:"isOutdated"`
}

type SetDetail struct {
	Set        SetView    `json:"set"`
	Flashcards []CardView `json:"flashcards"`
}

func (s *FlashcardService) SetDetail(ctx context.Context, setID, userID bson.ObjectID) (*SetDetail, error) {
	set, err := s.Sets.FindByID(ctx, setID)
	if err != nil {
		return nil, err
	}

	cards, err := s.Cards.BySet(ctx, setID)
	if err != nil {
		return nil, err
	}

	cardIDs := make([]bson.ObjectID, 0, len(cards))
	for _, c := range cards {
		cardIDs = append(cardIDs, c.ID)
	}

	progressRows, err := s.Progress.ForUserAndCards(ctx, userID, cardIDs)
	if err != nil {
		return nil, err
	}
	progressByCard := make(map[bson.ObjectID]model.FlashcardProgress, len(progressRows))
	for _, p := range progressRows {
		progressByCard[p.FlashcardID] = p
	}

	files, err := s.setFiles(ctx, set)
	if err != nil {
		return nil, err
	}

	live, liveBlocks, liveChars := liveBlockState(files)

	blockDelta := liveBlocks
	charDelta := liveChars
	if set.SourceSnapshot != nil {
		blockDelta -= set.SourceSnapshot.BlockCount
		charDelta -= set.SourceSnapshot.TotalChars
	}
	charThreshold := outdatedCharFloor
	if set.SourceSnapshot != nil {
		if scaled := int(float64(set.SourceSnapshot.TotalChars) * outdatedCharRatio); scaled > charThreshold {
			charThreshold = scaled
		}
	}
	setOutdated := blockDelta >= outdatedBlockThreshold || charDelta >= charThreshold

	views := make([]CardView, 0, len(cards))
	for _, card := range cards {
		view := CardView{Flashcard: card, IsOutdated: cardOutdated(card, live)}
		if p, ok := progressByCard[card.ID]; ok {
			view.Progress = &CardProgress{
				Interval:     p.Interval,
				Difficulty:   p.Difficulty,
				Repetition:   p.Repetition,
				DueDate:      p.DueDate.Format(time.RFC3339),
				LastReviewed: formatOptional(p.LastReviewed),
			}
		}
		views = append(views, view)
	}

	return &SetDetail{
		Set:        SetView{FlashcardSet: *set, IsOutdated: setOutdated},
		Flashcards: views,
	}, nil
}

func cardOutdated(card model.Flashcard, live map[string]model.BlockState) bool {
	for _, blockID := range card.Source.BlockIDs {
		liveState, ok := live[blockID]
		if !ok {
			continue
		}
		snapshot, ok := card.Source.BlocksState[blockID]
		if !ok {
			continue
		}
		if liveState.ContentHash != "" && snapshot.ContentHash != "" {
			if liveState.ContentHash != snapshot.ContentHash {
				return true
			}
			continue
		}
		if liveState.UpdatedAt.IsZero() || snapshot.UpdatedAt.IsZero() {
			continue
		}
		if liveState.UpdatedAt.After(snapshot.UpdatedAt) {
			return true
		}
	}
	return false
}

func liveBlockState(files []model.File) (map[string]model.BlockState, int, int) {
	live := map[string]model.BlockState{}
	blocks, chars := 0, 0

	for _, file := range files {
		for _, blockID := range file.BlockOrder {
			block, ok := file.Blocks[blockID]
			if !ok {
				continue
			}
			text := blockText(block)
			if text != "" {
				blocks++
				chars += len(text)
			}
			live[blockID] = model.BlockState{UpdatedAt: block.UpdatedAt, ContentHash: block.ContentHash}
		}
	}
	return live, blocks, chars
}

func (s *FlashcardService) setFiles(ctx context.Context, set *model.FlashcardSet) ([]model.File, error) {
	switch set.ResourceType {
	case model.ResourceWorkspace:
		return s.Files.ByWorkspace(ctx, set.WorkspaceID)
	case model.ResourceFolder:
		if set.FolderID != nil {
			return s.Files.ByFolder(ctx, *set.FolderID)
		}
		return s.Files.ByFolder(ctx, set.ResourceID)
	default:
		file, err := s.Files.FindByID(ctx, set.ResourceID)
		if err != nil {
			if apperr.IsNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		return []model.File{*file}, nil
	}
}

type SetSummary struct {
	ID           bson.ObjectID      `json:"_id"`
	Title        string             `json:"title"`
	ResourceType model.ResourceType `json:"resourceType"`
	WorkspaceID  bson.ObjectID      `json:"workspaceId"`
	TotalCards   int                `json:"totalCards"`
	ResourceID   bson.ObjectID      `json:"resourceId"`
	FolderID     *bson.ObjectID     `json:"folderId"`
	DueCount     int                `json:"dueCount"`
}

func (s *FlashcardService) WorkspaceSets(ctx context.Context, workspaceID, userID bson.ObjectID) ([]SetSummary, error) {
	sets, err := s.Sets.ByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if len(sets) == 0 {
		return []SetSummary{}, nil
	}

	today := now()
	out := make([]SetSummary, 0, len(sets))

	for _, set := range sets {
		cards, err := s.Cards.BySet(ctx, set.ID)
		if err != nil {
			return nil, err
		}

		cardIDs := make([]bson.ObjectID, 0, len(cards))
		for _, c := range cards {
			cardIDs = append(cardIDs, c.ID)
		}

		progressRows, err := s.Progress.ForUserAndCards(ctx, userID, cardIDs)
		if err != nil {
			return nil, err
		}
		byCard := make(map[bson.ObjectID]model.FlashcardProgress, len(progressRows))
		for _, p := range progressRows {
			byCard[p.FlashcardID] = p
		}

		due := 0
		for _, card := range cards {
			p, ok := byCard[card.ID]
			if !ok || !p.DueDate.After(today) {
				due++
			}
		}

		out = append(out, SetSummary{
			ID:           set.ID,
			Title:        set.Title,
			ResourceType: set.ResourceType,
			WorkspaceID:  set.WorkspaceID,
			TotalCards:   len(cards),
			ResourceID:   set.ResourceID,
			FolderID:     set.FolderID,
			DueCount:     due,
		})
	}
	return out, nil
}

type ResourceSets struct {
	Current  *model.FlashcardSet  `json:"current"`
	Children []model.FlashcardSet `json:"children"`
}

func (s *FlashcardService) SetsForResource(ctx context.Context, workspaceID, resourceID bson.ObjectID, resourceType model.ResourceType) (*ResourceSets, error) {
	current, err := s.Sets.ByResource(ctx, resourceID, resourceType)
	if err != nil {
		return nil, err
	}

	children := []model.FlashcardSet{}
	switch resourceType {
	case model.ResourceWorkspace:
		children, err = s.Sets.ChildrenOfWorkspace(ctx, workspaceID)
	case model.ResourceFolder:
		children, err = s.Sets.ChildrenOfFolder(ctx, resourceID)
	}
	if err != nil {
		return nil, err
	}

	return &ResourceSets{Current: current, Children: children}, nil
}

func (s *FlashcardService) RenameSet(ctx context.Context, setID, userID bson.ObjectID, title string) (*model.FlashcardSet, error) {
	updated, err := s.Sets.FindOneAndUpdate(ctx,
		bson.M{"_id": setID, "createdBy": userID},
		bson.M{"$set": bson.M{"title": title}},
	)
	if err != nil {
		if apperr.IsNotFound(err) {
			return nil, apperr.NotFound("Flashcard set not found or you do not have permission to rename it")
		}
		return nil, err
	}

	s.hub.EmitTreeUpdate(updated.WorkspaceID.Hex(), ws.TreeFlashcardSetUpdated, map[string]any{
		"setId":   setID.Hex(),
		"updates": map[string]any{"title": title},
	}, "")

	return updated, nil
}

func (s *FlashcardService) DeleteSet(ctx context.Context, setID, userID bson.ObjectID) error {
	set, err := s.Sets.FindOne(ctx, bson.M{"_id": setID, "createdBy": userID})
	if err != nil {
		if apperr.IsNotFound(err) {
			return apperr.NotFound("Flashcard set not found")
		}
		return err
	}

	cardIDs, err := s.Cards.IDsBySets(ctx, []bson.ObjectID{setID})
	if err != nil {
		return err
	}
	if err := s.Progress.DeleteByCards(ctx, cardIDs); err != nil {
		return err
	}
	if _, err := s.Cards.DeleteBySet(ctx, setID); err != nil {
		return err
	}
	if err := s.Sets.DeleteByID(ctx, setID); err != nil {
		return err
	}

	s.activity.FlashcardSetDeleted(ctx, set.WorkspaceID, userID, set.Title, set.TotalCards)
	s.hub.EmitToWorkspace(set.WorkspaceID.Hex(), ws.EventFlashcardSetDeleted, map[string]any{"setId": setID.Hex()})
	return nil
}

func (s *FlashcardService) CardsForSet(ctx context.Context, setID bson.ObjectID) ([]CardView, error) {
	cards, err := s.Cards.BySet(ctx, setID)
	if err != nil {
		return nil, err
	}

	fileIDSet := map[bson.ObjectID]bool{}
	for _, card := range cards {
		for _, id := range card.Source.FileIDs {
			fileIDSet[id] = true
		}
	}
	ids := make([]bson.ObjectID, 0, len(fileIDSet))
	for id := range fileIDSet {
		ids = append(ids, id)
	}

	files, err := s.Files.ByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	live, _, _ := liveBlockState(files)

	out := make([]CardView, 0, len(cards))
	for _, card := range cards {
		out = append(out, CardView{Flashcard: card, IsOutdated: cardOutdated(card, live)})
	}
	return out, nil
}

type RatingResult struct {
	Progress    CardProgress   `json:"progress"`
	ParentSetID *bson.ObjectID `json:"parentSetId,omitempty"`
}

func (s *FlashcardService) Rate(ctx context.Context, cardID, userID bson.ObjectID, rating string) (*RatingResult, error) {
	quality, ok := QualityScore(rating)
	if !ok {
		return nil, apperr.BadRequest("quality must be: again | hard | good | easy ")
	}

	card, err := s.Cards.FindByID(ctx, cardID)
	if err != nil {
		return nil, err
	}

	existing, err := s.Progress.ForUserAndCard(ctx, userID, cardID)
	if err != nil {
		return nil, err
	}

	interval, repetition, ease := 0, 0, defaultEase
	if existing != nil {
		interval, repetition, ease = existing.Interval, existing.Repetition, existing.Difficulty
	}

	state := CalculateSM2(quality, repetition, interval, ease, now())
	reviewed := now()

	workspaceID := bson.NilObjectID
	if card.ParentSetID != nil {
		if set, err := s.Sets.FindByID(ctx, *card.ParentSetID); err == nil {
			workspaceID = set.WorkspaceID
		}
	}

	saved, err := s.Progress.Save(ctx, &model.FlashcardProgress{
		UserID:       userID,
		FlashcardID:  cardID,
		WorkspaceID:  workspaceID,
		Interval:     state.Interval,
		Difficulty:   state.EaseFactor,
		Repetition:   state.Repetition,
		DueDate:      state.DueDate,
		LastReviewed: &reviewed,
	})
	if err != nil {
		return nil, err
	}

	return &RatingResult{
		Progress: CardProgress{
			Interval:     saved.Interval,
			Difficulty:   math.Round(saved.Difficulty*100) / 100,
			Repetition:   saved.Repetition,
			DueDate:      saved.DueDate.Format(time.RFC3339),
			LastReviewed: formatOptional(saved.LastReviewed),
		},
		ParentSetID: card.ParentSetID,
	}, nil
}

func (s *FlashcardService) ResetCard(ctx context.Context, cardID, userID bson.ObjectID) error {
	if _, err := s.Cards.FindByID(ctx, cardID); err != nil {
		return err
	}
	return s.Progress.DeleteForUserAndCard(ctx, userID, cardID)
}

func formatOptional(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	formatted := t.Format(time.RFC3339)
	return &formatted
}
