package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ActivityType string

const (
	ActivityFileCreated             ActivityType = "FILE_CREATED"
	ActivityFileUpdated             ActivityType = "FILE_UPDATED"
	ActivityFileArchived            ActivityType = "FILE_ARCHIVED"
	ActivityFlashcardSetGenerated   ActivityType = "FLASHCARD_SET_GENERATED"
	ActivityFlashcardSetDeleted     ActivityType = "FLASHCARD_SET_DELETED"
	ActivityFlashcardSetRegenerated ActivityType = "FLASHCARD_SET_REGENERATED"
	ActivitySynthesisCompleted      ActivityType = "SYNTHESIS_COMPLETED"
	ActivityFolderCreated           ActivityType = "FOLDER_CREATED"
	ActivityFolderDeleted           ActivityType = "FOLDER_DELETED"
	ActivityConnectionCreated       ActivityType = "CONNECTION_CREATED"
	ActivityGoalUpdated             ActivityType = "GOAL_UPDATED"
	ActivityMemberJoined            ActivityType = "MEMBER_JOINED"
	ActivityMemberRemoved           ActivityType = "MEMBER_REMOVED"
)

type ActivityEvent struct {
	ID          bson.ObjectID  `bson:"_id,omitempty" json:"_id"`
	WorkspaceID bson.ObjectID  `bson:"workspaceId" json:"workspaceId"`
	FolderID    *bson.ObjectID `bson:"folderId,omitempty" json:"folderId,omitempty"`
	FileID      *bson.ObjectID `bson:"fileId,omitempty" json:"fileId,omitempty"`
	UserID      bson.ObjectID  `bson:"userId" json:"userId"`
	Type        ActivityType   `bson:"type" json:"type"`
	Description string         `bson:"description" json:"description"`
	Metadata    map[string]any `bson:"metadata,omitempty" json:"metadata,omitempty"`
	CreatedAt   time.Time      `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
}

type StudyGoal struct {
	ID                bson.ObjectID  `bson:"_id,omitempty" json:"_id"`
	UserID            bson.ObjectID  `bson:"userId" json:"userId"`
	WorkspaceID       bson.ObjectID  `bson:"workspaceId" json:"workspaceId"`
	FolderID          *bson.ObjectID `bson:"folderId" json:"folderId"`
	DailyTarget       int            `bson:"dailyTarget" json:"dailyTarget"`
	WeeklyTargetHours float64        `bson:"weeklyTargetHours" json:"weeklyTargetHours"`
	SubjectLabel      string         `bson:"subjectLabel,omitempty" json:"subjectLabel,omitempty"`
	CreatedAt         time.Time      `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt         time.Time      `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

type UserProgress struct {
	ID                    bson.ObjectID `bson:"_id,omitempty" json:"_id"`
	UserID                bson.ObjectID `bson:"userId" json:"userId"`
	FileID                bson.ObjectID `bson:"fileId" json:"fileId"`
	FolderID              bson.ObjectID `bson:"folderId" json:"folderId"`
	WorkspaceID           bson.ObjectID `bson:"workspaceId" json:"workspaceId"`
	CompletedAt           time.Time     `bson:"completedAt" json:"completedAt"`
	MinuteSpent           float64       `bson:"minuteSpent,omitempty" json:"minuteSpent,omitempty"`
	CompletedViaFlashcard bool          `bson:"completedViaFlashcards" json:"completedViaFlashcards"`
	CreatedAt             time.Time     `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
}

type InviteStatus string

const (
	InvitePending  InviteStatus = "pending"
	InviteAccepted InviteStatus = "accepted"
	InviteRejected InviteStatus = "rejected"
)

type WorkspaceInvitation struct {
	ID                bson.ObjectID `bson:"_id,omitempty" json:"_id"`
	WorkspaceID       bson.ObjectID `bson:"workspaceId" json:"workspaceId"`
	WorkspaceTitle    string        `bson:"workspaceTitle" json:"workspaceTitle"`
	InvitedBy         bson.ObjectID `bson:"invitedBy" json:"invitedBy"`
	InvitedByUsername string        `bson:"invitedByUsername" json:"invitedByUsername"`
	InvitedUser       bson.ObjectID `bson:"invitedUser" json:"invitedUser"`
	Role              MemberRole    `bson:"role" json:"role"`
	Status            InviteStatus  `bson:"status" json:"status"`
	CreatedAt         time.Time     `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt         time.Time     `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

type NotificationType string

const (
	NotificationInviteReceived NotificationType = "invitation_received"
	NotificationInviteAccepted NotificationType = "invitation_accepted"
	NotificationInviteRejected NotificationType = "invitation_rejected"
)

type Notification struct {
	ID             bson.ObjectID    `bson:"_id,omitempty" json:"_id"`
	RecipientID    bson.ObjectID    `bson:"recipientId" json:"recipientId"`
	SenderID       bson.ObjectID    `bson:"senderId" json:"senderId"`
	SenderUsername string           `bson:"senderUsername" json:"senderUsername"`
	Type           NotificationType `bson:"type" json:"type"`
	WorkspaceID    bson.ObjectID    `bson:"workspaceId" json:"workspaceId"`
	WorkspaceTitle string           `bson:"workspaceTitle" json:"workspaceTitle"`
	InvitationID   *bson.ObjectID   `bson:"invitationId,omitempty" json:"invitationId,omitempty"`
	Role           MemberRole       `bson:"role,omitempty" json:"role,omitempty"`
	Read           bool             `bson:"read" json:"read"`
	CreatedAt      time.Time        `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt      time.Time        `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
