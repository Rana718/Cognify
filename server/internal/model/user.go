package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type AvatarType string

const (
	AvatarImage   AvatarType = "image"
	AvatarInitial AvatarType = "initial"
)

type LastStudied struct {
	SetID        string    `bson:"setId,omitempty" json:"setId,omitempty"`
	SetTitle     string    `bson:"setTitle,omitempty" json:"setTitle,omitempty"`
	CardIndex    int       `bson:"cardIndex" json:"cardIndex"`
	TotalCards   int       `bson:"totalCards,omitempty" json:"totalCards,omitempty"`
	ResourceType string    `bson:"resourceType,omitempty" json:"resourceType,omitempty"`
	WorkspaceID  string    `bson:"workspaceId,omitempty" json:"workspaceId,omitempty"`
	FolderID     *string   `bson:"folderId,omitempty" json:"folderId,omitempty"`
	StudiedAt    time.Time `bson:"studiedAt,omitempty" json:"studiedAt,omitempty"`
}

type User struct {
	ID               bson.ObjectID   `bson:"_id,omitempty" json:"_id"`
	Username         string          `bson:"username" json:"username"`
	Email            string          `bson:"email" json:"email"`
	Password         string          `bson:"password" json:"-"`
	VerifyCode       string          `bson:"verifyCode,omitempty" json:"-"`
	VerifyCodeExpiry *time.Time      `bson:"verifyCodeExpiry,omitempty" json:"-"`
	IsVerified       bool            `bson:"isVerified" json:"isVerified"`
	Workspace        []bson.ObjectID `bson:"workspace,omitempty" json:"workspace,omitempty"`
	AvatarType       AvatarType      `bson:"avatarType" json:"avatarType"`
	AvatarURL        *string         `bson:"avatarUrl,omitempty" json:"avatarUrl,omitempty"`
	AvatarInitials   string          `bson:"avatarInitials" json:"avatarInitials"`
	LastStudied      *LastStudied    `bson:"lastStudied,omitempty" json:"lastStudied,omitempty"`
	CreatedAt        time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt        time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

type PublicUser struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"_id"`
	Username       string        `bson:"username" json:"username"`
	Email          string        `bson:"email" json:"email"`
	AvatarType     AvatarType    `bson:"avatarType" json:"avatarType"`
	AvatarURL      *string       `bson:"avatarUrl,omitempty" json:"avatarUrl,omitempty"`
	AvatarInitials string        `bson:"avatarInitials" json:"avatarInitials"`
}

type UnverifiedUser struct {
	ID               bson.ObjectID `bson:"_id,omitempty" json:"_id"`
	Username         string        `bson:"username" json:"username"`
	Email            string        `bson:"email" json:"email"`
	Password         string        `bson:"password" json:"-"`
	VerifyCode       string        `bson:"verifyCode" json:"-"`
	VerifyCodeExpiry time.Time     `bson:"verifyCodeExpiry" json:"-"`
	CreatedAt        time.Time     `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
}

type PasswordResetToken struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"_id"`
	UserID    bson.ObjectID `bson:"userId" json:"userId"`
	TokenHash string        `bson:"tokenHash" json:"-"`
	ExpiresAt time.Time     `bson:"expiresAt" json:"expiresAt"`
}

type Image struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"_id"`
	ImageURL  string        `bson:"image_url" json:"image_url"`
	PublicID  string        `bson:"public_id" json:"public_id"`
	CreatedAt time.Time     `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt time.Time     `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

type Feedback struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"_id"`
	UserID    bson.ObjectID `bson:"userId" json:"userId"`
	UserEmail string        `bson:"userEmail" json:"userEmail"`
	Type      string        `bson:"type" json:"type"`
	Message   string        `bson:"message" json:"message"`
	CreatedAt time.Time     `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt time.Time     `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
