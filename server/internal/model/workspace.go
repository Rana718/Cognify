package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type MemberRole string

const (
	RoleEditor MemberRole = "editor"
	RoleViewer MemberRole = "viewer"
	RoleOwner  MemberRole = "owner"
)

type ResourceType string

const (
	ResourceWorkspace ResourceType = "Workspace"
	ResourceFolder    ResourceType = "Folder"
	ResourceFile      ResourceType = "File"
)

type GraphNode struct {
	ID        string `bson:"id" json:"id"`
	Label     string `bson:"label" json:"label"`
	FileCount int    `bson:"fileCount" json:"fileCount"`
}

type GraphEdge struct {
	Source string `bson:"source" json:"source"`
	Target string `bson:"target" json:"target"`
}

type ConceptGraph struct {
	Nodes       []GraphNode `bson:"nodes" json:"nodes"`
	Edges       []GraphEdge `bson:"edges" json:"edges"`
	GeneratedAt time.Time   `bson:"generatedAt" json:"generatedAt"`
}

type WorkspaceMember struct {
	UserID  bson.ObjectID `bson:"userId" json:"userId"`
	Role    MemberRole    `bson:"role" json:"role"`
	AddedAt time.Time     `bson:"addedAt,omitempty" json:"addedAt,omitempty"`
}

type FlashcardUsage struct {
	SetsGenerated int       `bson:"setsGenerated" json:"setsGenerated"`
	ResetAt       time.Time `bson:"resetAt" json:"resetAt"`
}

type Workspace struct {
	ID             bson.ObjectID       `bson:"_id,omitempty" json:"_id"`
	WorkspaceOwner bson.ObjectID       `bson:"workspace_owner" json:"workspace_owner"`
	Title          string              `bson:"title,omitempty" json:"title,omitempty"`
	IconID         string              `bson:"iconId,omitempty" json:"iconId,omitempty"`
	Data           string              `bson:"data,omitempty" json:"data,omitempty"`
	InTrash        string              `bson:"inTrash,omitempty" json:"inTrash,omitempty"`
	Logo           *bson.ObjectID      `bson:"logo,omitempty" json:"logo,omitempty"`
	BannerURL      string              `bson:"bannerUrl,omitempty" json:"bannerUrl,omitempty"`
	Folders        []bson.ObjectID     `bson:"folders,omitempty" json:"folders,omitempty"`
	Members        []WorkspaceMember   `bson:"members" json:"members"`
	IsPublic       bool                `bson:"isPublic" json:"isPublic"`
	TermIndex      map[string][]string `bson:"termIndex,omitempty" json:"termIndex,omitempty"`
	TermIndexStale bool                `bson:"termIndexStale" json:"termIndexStale"`
	TermIndexBuilt *time.Time          `bson:"termIndexLastBuilt,omitempty" json:"termIndexLastBuilt,omitempty"`

	ConceptGraph       *ConceptGraph `bson:"conceptGraph,omitempty" json:"conceptGraph"`
	ConceptGraphStale  bool          `bson:"conceptGraphStale" json:"conceptGraphStale"`
	ConceptGraphStatus string        `bson:"conceptGraphStatus,omitempty" json:"conceptGraphStatus,omitempty"`

	FlashcardUsage *FlashcardUsage `bson:"flashcardUsage,omitempty" json:"flashcardUsage,omitempty"`

	CreatedAt time.Time `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt time.Time `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

func (w *Workspace) HasAccess(userID bson.ObjectID) bool {
	if w.WorkspaceOwner == userID {
		return true
	}
	for _, m := range w.Members {
		if m.UserID == userID {
			return true
		}
	}
	return false
}

func (w *Workspace) IsOwner(userID bson.ObjectID) bool {
	return w.WorkspaceOwner == userID
}

func (w *Workspace) MemberRole(userID bson.ObjectID) (MemberRole, bool) {
	if w.WorkspaceOwner == userID {
		return RoleOwner, true
	}
	for _, m := range w.Members {
		if m.UserID == userID {
			return m.Role, true
		}
	}
	return "", false
}

func (w *Workspace) MemberIDs() []bson.ObjectID {
	ids := make([]bson.ObjectID, 0, len(w.Members))
	for _, m := range w.Members {
		ids = append(ids, m.UserID)
	}
	return ids
}

type Folder struct {
	ID        bson.ObjectID   `bson:"_id,omitempty" json:"_id"`
	Title     string          `bson:"title" json:"title"`
	IconID    string          `bson:"iconId,omitempty" json:"iconId,omitempty"`
	Data      string          `bson:"data,omitempty" json:"data,omitempty"`
	InTrash   string          `bson:"inTrash,omitempty" json:"inTrash,omitempty"`
	BannerURL string          `bson:"bannerUrl,omitempty" json:"bannerUrl,omitempty"`
	Workspace string          `bson:"workspaceId,omitempty" json:"workspaceId,omitempty"`
	Files     []bson.ObjectID `bson:"files,omitempty" json:"files,omitempty"`

	IsPDFWorkspace bool   `bson:"isPDFWorkspace" json:"isPDFWorkspace"`
	Status         string `bson:"status,omitempty" json:"status,omitempty"`
	Progress       int    `bson:"progress" json:"progress"`

	PDFUrl           string `bson:"pdfUrl,omitempty" json:"pdfUrl,omitempty"`
	PageCount        int    `bson:"pageCount,omitempty" json:"pageCount,omitempty"`
	PDFFingerprint   string `bson:"pdfFingerprint,omitempty" json:"pdfFingerprint,omitempty"`
	StartOffset      int    `bson:"startOffset,omitempty" json:"startOffset,omitempty"`
	EndOffset        int    `bson:"endOffset,omitempty" json:"endOffset,omitempty"`
	TotalFileCount   int    `bson:"totalFileCount,omitempty" json:"totalFileCount,omitempty"`
	PDFType          string `bson:"pdfType,omitempty" json:"pdfType,omitempty"`
	CurrentFileCount int    `bson:"currentFileCount" json:"currentFileCount"`

	ConceptGraph       *ConceptGraph `bson:"conceptGraph,omitempty" json:"conceptGraph"`
	ConceptGraphStale  bool          `bson:"conceptGraphStale" json:"conceptGraphStale"`
	ConceptGraphStatus string        `bson:"conceptGraphStatus,omitempty" json:"conceptGraphStatus,omitempty"`

	CreatedAt time.Time `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt time.Time `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

type Block struct {
	ID             string    `bson:"id" json:"id"`
	Type           string    `bson:"type" json:"type"`
	Props          any       `bson:"props,omitempty" json:"props"`
	Content        any       `bson:"content,omitempty" json:"content"`
	PlainText      string    `bson:"plainText,omitempty" json:"plainText"`
	StructuredText any       `bson:"structuredText,omitempty" json:"structuredText"`
	ContentHash    string    `bson:"contentHash,omitempty" json:"contentHash,omitempty"`
	UpdatedAt      time.Time `bson:"updatedAt,omitempty" json:"updatedAt"`
}

type File struct {
	ID        bson.ObjectID  `bson:"_id,omitempty" json:"_id"`
	Title     string         `bson:"title" json:"title"`
	IconID    string         `bson:"iconId,omitempty" json:"iconId,omitempty"`
	Workspace *bson.ObjectID `bson:"workspaceId,omitempty" json:"workspaceId,omitempty"`
	Folder    *bson.ObjectID `bson:"folderId,omitempty" json:"folderId,omitempty"`
	BannerURL string         `bson:"bannerUrl,omitempty" json:"bannerUrl,omitempty"`
	InTrash   *string        `bson:"inTrash" json:"inTrash"`

	ContentBinary []byte           `bson:"contentBinary,omitempty" json:"contentBinary"`
	Blocks        map[string]Block `bson:"blocks" json:"blocks"`
	BlockOrder    []string         `bson:"blockOrder" json:"blockOrder"`

	ContentLastModified time.Time  `bson:"contentLastModified,omitempty" json:"contentLastModified,omitempty"`
	DeletedAt           *time.Time `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`

	ContentHash   string          `bson:"contentHash,omitempty" json:"contentHash,omitempty"`
	Prerequisites []bson.ObjectID `bson:"prerequisites,omitempty" json:"prerequisites,omitempty"`

	ReadingTimeMinutes    int        `bson:"readingTimeMinutes,omitempty" json:"readingTimeMinutes,omitempty"`
	PlainText             string     `bson:"plainText,omitempty" json:"plainText,omitempty"`
	StructuredText        string     `bson:"structuredText,omitempty" json:"structuredText,omitempty"`
	AutoSummary           any        `bson:"autoSummary,omitempty" json:"autoSummary,omitempty"`
	SimplifiedContent     string     `bson:"simplifiedContent,omitempty" json:"simplifiedContent,omitempty"`
	SimplificationOutdate bool       `bson:"simplificationOutdated" json:"simplificationOutdated"`
	SimplifiedAt          *time.Time `bson:"simplifiedAt,omitempty" json:"simplifiedAt,omitempty"`

	Source     string   `bson:"source,omitempty" json:"source,omitempty"`
	PageNumber int      `bson:"pageNumber,omitempty" json:"pageNumber,omitempty"`
	Terms      []string `bson:"terms,omitempty" json:"terms,omitempty"`

	Version     int       `bson:"version,omitempty" json:"version,omitempty"`
	CreatedAt   time.Time `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	LastUpdated time.Time `bson:"lastUpdated,omitempty" json:"lastUpdated,omitempty"`
	UpdatedAt   time.Time `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
