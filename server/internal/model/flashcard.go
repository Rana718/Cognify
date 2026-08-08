package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type FlashcardType string

const (
	CardQuestionAnswer FlashcardType = "question-answer"
	CardFillInTheBlank FlashcardType = "fill-in-the-blank"
	CardMCQ            FlashcardType = "mcq"
	CardDiagram        FlashcardType = "diagram"
	CardChart          FlashcardType = "chart"
	CardImageLabeling  FlashcardType = "image-labeling"
)

type ChartData struct {
	ChartType string    `bson:"chartType" json:"chartType"`
	Labels    []string  `bson:"labels" json:"labels"`
	Values    []float64 `bson:"values" json:"values"`
	Title     string    `bson:"title,omitempty" json:"title,omitempty"`
}

type BlockState struct {
	UpdatedAt   time.Time `bson:"updatedAt" json:"updatedAt"`
	ContentHash string    `bson:"contentHash,omitempty" json:"contentHash,omitempty"`
}

type FlashcardSource struct {
	FileIDs      []bson.ObjectID       `bson:"fileIds" json:"fileIds"`
	BlockIDs     []string              `bson:"blockIds" json:"blockIds"`
	StartBlockID string                `bson:"startBlockId,omitempty" json:"startBlockId,omitempty"`
	EndBlockID   string                `bson:"endBlockId,omitempty" json:"endBlockId,omitempty"`
	BlocksState  map[string]BlockState `bson:"blocksState" json:"blocksState"`
}

type Flashcard struct {
	ID            bson.ObjectID   `bson:"_id,omitempty" json:"_id"`
	Question      string          `bson:"question" json:"question"`
	Answer        string          `bson:"answer" json:"answer"`
	Type          FlashcardType   `bson:"type" json:"type"`
	Options       []string        `bson:"options,omitempty" json:"options,omitempty"`
	Diagram       string          `bson:"diagram,omitempty" json:"diagram,omitempty"`
	ChartData     *ChartData      `bson:"chartData,omitempty" json:"chartData"`
	SourceContext string          `bson:"source_context,omitempty" json:"source_context,omitempty"`
	ParentSetID   *bson.ObjectID  `bson:"parentSetId,omitempty" json:"parentSetId,omitempty"`
	ResourceID    bson.ObjectID   `bson:"resourceId" json:"resourceId"`
	ResourceType  ResourceType    `bson:"resourceType" json:"resourceType"`
	CreatedBy     bson.ObjectID   `bson:"createdBy" json:"createdBy"`
	CreatedFor    string          `bson:"createdFor,omitempty" json:"createdFor,omitempty"`
	Source        FlashcardSource `bson:"source" json:"source"`
	CreatedAt     time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt     time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

type SourceSnapshot struct {
	FileIDs    []bson.ObjectID `bson:"fileIds,omitempty" json:"fileIds,omitempty"`
	BlockCount int             `bson:"blockCount" json:"blockCount"`
	TotalChars int             `bson:"totalChars" json:"totalChars"`
}

type FlashcardSet struct {
	ID             bson.ObjectID   `bson:"_id,omitempty" json:"_id"`
	Title          string          `bson:"title" json:"title"`
	Description    string          `bson:"description,omitempty" json:"description,omitempty"`
	WorkspaceID    bson.ObjectID   `bson:"workspaceId" json:"workspaceId"`
	FolderID       *bson.ObjectID  `bson:"folderId,omitempty" json:"folderId,omitempty"`
	ResourceID     bson.ObjectID   `bson:"resourceId" json:"resourceId"`
	ResourceType   ResourceType    `bson:"resourceType" json:"resourceType"`
	CreatedBy      bson.ObjectID   `bson:"createdBy" json:"createdBy"`
	TotalCards     int             `bson:"totalCards" json:"totalCards"`
	Flashcards     []bson.ObjectID `bson:"flashcards" json:"flashcards"`
	SourceSnapshot *SourceSnapshot `bson:"sourceSnapshot,omitempty" json:"sourceSnapshot,omitempty"`
	DesiredTypes   []string        `bson:"desiredTypes,omitempty" json:"desiredTypes,omitempty"`
	CreatedAt      time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt      time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

type FlashcardProgress struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"_id"`
	UserID       bson.ObjectID `bson:"userId" json:"userId"`
	FlashcardID  bson.ObjectID `bson:"flashcardId" json:"flashcardId"`
	WorkspaceID  bson.ObjectID `bson:"workspaceId" json:"workspaceId"`
	Interval     int           `bson:"interval" json:"interval"`
	Difficulty   float64       `bson:"difficulty" json:"difficulty"`
	Repetition   int           `bson:"repetition" json:"repetition"`
	DueDate      time.Time     `bson:"dueDate" json:"dueDate"`
	LastReviewed *time.Time    `bson:"lastReviewed,omitempty" json:"lastReviewed,omitempty"`
	Flagged      bool          `bson:"flagged" json:"flagged"`
	CreatedAt    time.Time     `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt    time.Time     `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
