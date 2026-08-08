package service

import (
	"context"
	"log/slog"

	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/repository"
	"live_server/internal/ws"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type MemberEntry struct {
	ID             bson.ObjectID    `json:"_id"`
	UserID         bson.ObjectID    `json:"userId"`
	Username       string           `json:"username"`
	Email          string           `json:"email"`
	AvatarType     model.AvatarType `json:"avatarType"`
	AvatarURL      *string          `json:"avatarUrl,omitempty"`
	AvatarInitials string           `json:"avatarInitials"`
	Role           model.MemberRole `json:"role"`
}

type MemberList struct {
	Owner   *MemberEntry  `json:"owner"`
	Members []MemberEntry `json:"members"`
}

type CollabService struct {
	workspaces  *repository.WorkspaceRepository
	users       *repository.UserRepository
	invitations *repository.InvitationRepository
	notify      *repository.NotificationRepository

	guard    *Guard
	activity *ActivityService
	hub      *ws.Hub
	log      *slog.Logger
}

func NewCollabService(
	workspaces *repository.WorkspaceRepository,
	users *repository.UserRepository,
	invitations *repository.InvitationRepository,
	notify *repository.NotificationRepository,
	guard *Guard,
	activity *ActivityService,
	hub *ws.Hub,
	log *slog.Logger,
) *CollabService {
	return &CollabService{
		workspaces: workspaces, users: users, invitations: invitations, notify: notify,
		guard: guard, activity: activity, hub: hub, log: log,
	}
}

func (s *CollabService) Members(ctx context.Context, workspaceID, userID bson.ObjectID) (*MemberList, error) {
	workspace, err := s.guard.Workspace(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}

	list := &MemberList{Members: []MemberEntry{}}

	if owner, err := s.users.PublicByID(ctx, workspace.WorkspaceOwner); err == nil && owner != nil {
		list.Owner = &MemberEntry{
			ID: owner.ID, UserID: owner.ID, Username: owner.Username, Email: owner.Email,
			AvatarType: owner.AvatarType, AvatarURL: owner.AvatarURL, AvatarInitials: owner.AvatarInitials,
			Role: model.RoleOwner,
		}
	}

	if len(workspace.Members) == 0 {
		return list, nil
	}

	roles := make(map[bson.ObjectID]model.MemberRole, len(workspace.Members))
	for _, m := range workspace.Members {
		roles[m.UserID] = m.Role
	}

	users, err := s.users.PublicByIDs(ctx, workspace.MemberIDs())
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		list.Members = append(list.Members, MemberEntry{
			ID: u.ID, UserID: u.ID, Username: u.Username, Email: u.Email,
			AvatarType: u.AvatarType, AvatarURL: u.AvatarURL, AvatarInitials: u.AvatarInitials,
			Role: roles[u.ID],
		})
	}
	return list, nil
}

func (s *CollabService) AddMember(ctx context.Context, workspaceID, actorID, memberID bson.ObjectID, role model.MemberRole) error {
	workspace, err := s.workspaces.FindByID(ctx, workspaceID)
	if err != nil {
		return err
	}
	if !workspace.IsOwner(actorID) {
		return apperr.Forbidden("Only owner can add the members")
	}
	if workspace.HasAccess(memberID) {
		return apperr.BadRequest("User is already a member of the workspace")
	}
	if role == "" {
		role = model.RoleEditor
	}

	if err := s.workspaces.AddMember(ctx, workspaceID, model.WorkspaceMember{
		UserID: memberID, Role: role, AddedAt: now(),
	}); err != nil {
		return err
	}

	username := s.username(ctx, memberID)
	s.activity.MemberJoined(ctx, workspaceID, actorID, username, "")
	s.hub.EmitToWorkspace(workspaceID.Hex(), ws.EventMembersUpdate, map[string]any{
		"workspaceId": workspaceID.Hex(),
		"userId":      memberID.Hex(),
		"username":    username,
		"action":      "added",
	})
	return nil
}

func (s *CollabService) RemoveMember(ctx context.Context, workspaceID, actorID, memberID bson.ObjectID) error {
	workspace, err := s.workspaces.FindByID(ctx, workspaceID)
	if err != nil {
		return err
	}

	isSelf := actorID == memberID
	if !workspace.IsOwner(actorID) && !isSelf {
		return apperr.Forbidden("You do not have permission to remove this member")
	}
	if workspace.IsOwner(memberID) {
		return apperr.BadRequest("The Owner cannot be removed")
	}
	if !workspace.HasAccess(memberID) {
		return apperr.BadRequest("User is not a member of the workspace")
	}

	if err := s.workspaces.RemoveMember(ctx, workspaceID, memberID); err != nil {
		return err
	}

	username := s.username(ctx, memberID)
	s.activity.MemberRemoved(ctx, workspaceID, actorID, username, "")
	s.hub.EmitToWorkspace(workspaceID.Hex(), ws.EventMembersUpdate, map[string]any{
		"workspaceId": workspaceID.Hex(),
		"userId":      memberID.Hex(),
		"username":    username,
		"action":      "removed",
	})
	s.hub.EmitToUser(memberID.Hex(), ws.EventWorkspaceLeft, map[string]any{"workspaceId": workspaceID.Hex()})
	return nil
}

func (s *CollabService) Invite(ctx context.Context, workspaceID, actorID, inviteeID bson.ObjectID, role model.MemberRole) (bson.ObjectID, error) {
	workspace, err := s.workspaces.FindByID(ctx, workspaceID)
	if err != nil {
		return bson.NilObjectID, err
	}
	if !workspace.IsOwner(actorID) {
		return bson.NilObjectID, apperr.Forbidden("Only the owner can invite members")
	}
	if workspace.IsOwner(inviteeID) {
		return bson.NilObjectID, apperr.BadRequest("Cannot invite the workspace owner")
	}
	if workspace.HasAccess(inviteeID) {
		return bson.NilObjectID, apperr.BadRequest("User is a already a member of this workspace")
	}

	pending, err := s.invitations.Pending(ctx, workspaceID, inviteeID)
	if err != nil {
		return bson.NilObjectID, err
	}
	if pending != nil {
		return bson.NilObjectID, apperr.BadRequest("An invitation is already pending for this user")
	}
	if role == "" {
		role = model.RoleEditor
	}

	inviter := s.username(ctx, actorID)
	invitationID, err := s.invitations.Insert(ctx, &model.WorkspaceInvitation{
		WorkspaceID:       workspaceID,
		WorkspaceTitle:    workspace.Title,
		InvitedBy:         actorID,
		InvitedByUsername: inviter,
		InvitedUser:       inviteeID,
		Role:              role,
		Status:            model.InvitePending,
		CreatedAt:         now(),
		UpdatedAt:         now(),
	})
	if err != nil {
		if apperr.IsConflict(err) {
			return bson.NilObjectID, apperr.BadRequest("An invitation is already pending for this user")
		}
		return bson.NilObjectID, err
	}

	s.createNotification(ctx, notificationInput{
		RecipientID:    inviteeID,
		SenderID:       actorID,
		SenderUsername: inviter,
		Type:           model.NotificationInviteReceived,
		WorkspaceID:    workspaceID,
		WorkspaceTitle: workspace.Title,
		InvitationID:   &invitationID,
		Role:           role,
	})

	s.hub.EmitToUser(inviteeID.Hex(), ws.EventWorkspaceInvitation, map[string]any{
		"invitationId":      invitationID.Hex(),
		"workspaceId":       workspaceID.Hex(),
		"workspaceTitle":    workspace.Title,
		"invitedByUsername": inviter,
		"role":              role,
		"action":            "received",
	})

	return invitationID, nil
}

func (s *CollabService) PendingInviteeIDs(ctx context.Context, workspaceID, actorID bson.ObjectID) ([]string, error) {
	workspace, err := s.workspaces.FindByID(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if !workspace.IsOwner(actorID) {
		return nil, apperr.Forbidden("Only the owner can view invitations")
	}

	invites, err := s.invitations.Find(ctx, bson.M{"workspaceId": workspaceID, "status": model.InvitePending})
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(invites))
	for _, inv := range invites {
		ids = append(ids, inv.InvitedUser.Hex())
	}
	return ids, nil
}

func (s *CollabService) RespondToInvite(ctx context.Context, invitationID, userID bson.ObjectID, action string) error {
	if action != string(model.InviteAccepted) && action != string(model.InviteRejected) {
		return apperr.BadRequest(`action must be "accepted" or "rejected"`)
	}

	invitation, err := s.invitations.FindByID(ctx, invitationID)
	if err != nil {
		return err
	}
	if invitation.InvitedUser != userID {
		return apperr.Forbidden("Forbidden")
	}
	if invitation.Status != model.InvitePending {
		return apperr.BadRequest("Invitation is already been " + string(invitation.Status))
	}

	if err := s.invitations.UpdateByID(ctx, invitationID, bson.M{"$set": bson.M{"status": action}}); err != nil {
		return err
	}

	if action == string(model.InviteAccepted) {
		workspace, err := s.workspaces.FindByID(ctx, invitation.WorkspaceID)
		if err != nil {
			_ = s.invitations.UpdateByID(ctx, invitationID, bson.M{"$set": bson.M{"status": model.InviteRejected}})
			return apperr.NotFound("Workspace no longer exists")
		}

		if !workspace.HasAccess(userID) {
			if err := s.workspaces.AddMember(ctx, workspace.ID, model.WorkspaceMember{
				UserID: userID, Role: invitation.Role, AddedAt: now(),
			}); err != nil {
				return err
			}
		}

		user, _ := s.users.PublicByID(ctx, userID)
		member := map[string]any{"_id": userID.Hex(), "role": invitation.Role}
		if user != nil {
			member["username"] = user.Username
			member["email"] = user.Email
			member["avatarType"] = user.AvatarType
			member["avatarUrl"] = user.AvatarURL
			member["avatarInitials"] = user.AvatarInitials
		}

		s.hub.EmitToWorkspace(workspace.ID.Hex(), ws.EventMembersUpdate, map[string]any{
			"workspaceId": workspace.ID.Hex(),
			"userId":      userID.Hex(),
			"username":    member["username"],
			"action":      "added",
			"member":      member,
		})
		s.hub.EmitToUser(userID.Hex(), ws.EventWorkspaceJoined, map[string]any{"workspace": workspace})
		s.activity.MemberJoined(ctx, workspace.ID, userID, s.username(ctx, userID), "")
	}

	_, _ = s.notify.UpdateMany(ctx,
		bson.M{"invitationId": invitationID, "type": model.NotificationInviteReceived, "recipientId": userID},
		bson.M{"$set": bson.M{"read": true}},
	)

	notificationType := model.NotificationInviteAccepted
	if action == string(model.InviteRejected) {
		notificationType = model.NotificationInviteRejected
	}

	s.createNotification(ctx, notificationInput{
		RecipientID:    invitation.InvitedBy,
		SenderID:       userID,
		SenderUsername: s.username(ctx, userID),
		Type:           notificationType,
		WorkspaceID:    invitation.WorkspaceID,
		WorkspaceTitle: invitation.WorkspaceTitle,
		Role:           invitation.Role,
	})

	s.hub.EmitToUser(invitation.InvitedBy.Hex(), ws.EventInvitationResponse, map[string]any{
		"workspaceId":   invitation.WorkspaceID.Hex(),
		"invitationId":  invitationID.Hex(),
		"invitedUserId": userID.Hex(),
		"action":        action,
	})
	return nil
}

type NotificationBuckets struct {
	Invitations []model.Notification `json:"invitations"`
	Unread      []model.Notification `json:"unread"`
	RecentRead  []model.Notification `json:"recentRead"`
}

func (s *CollabService) Notifications(ctx context.Context, userID bson.ObjectID) (*NotificationBuckets, error) {
	responses := []model.NotificationType{model.NotificationInviteAccepted, model.NotificationInviteRejected}

	invitations, err := s.notify.Find(ctx, bson.M{
		"recipientId": userID, "type": model.NotificationInviteReceived, "read": false,
	})
	if err != nil {
		return nil, err
	}
	unread, err := s.notify.Find(ctx, bson.M{
		"recipientId": userID, "type": bson.M{"$in": responses}, "read": false,
	})
	if err != nil {
		return nil, err
	}
	recent, err := s.notify.Find(ctx, bson.M{
		"recipientId": userID, "type": bson.M{"$in": responses}, "read": true,
	})
	if err != nil {
		return nil, err
	}
	if len(recent) > 10 {
		recent = recent[:10]
	}

	return &NotificationBuckets{Invitations: invitations, Unread: unread, RecentRead: recent}, nil
}

func (s *CollabService) MarkNotificationRead(ctx context.Context, notificationID, userID bson.ObjectID) error {
	_, err := s.notify.MarkRead(ctx, notificationID, userID)
	return err
}

func (s *CollabService) MarkAllNotificationsRead(ctx context.Context, userID bson.ObjectID) error {
	_, err := s.notify.MarkAllRead(ctx, userID)
	return err
}

type notificationInput struct {
	RecipientID    bson.ObjectID
	SenderID       bson.ObjectID
	SenderUsername string
	Type           model.NotificationType
	WorkspaceID    bson.ObjectID
	WorkspaceTitle string
	InvitationID   *bson.ObjectID
	Role           model.MemberRole
}

func (s *CollabService) createNotification(ctx context.Context, in notificationInput) {
	notification := &model.Notification{
		RecipientID:    in.RecipientID,
		SenderID:       in.SenderID,
		SenderUsername: in.SenderUsername,
		Type:           in.Type,
		WorkspaceID:    in.WorkspaceID,
		WorkspaceTitle: in.WorkspaceTitle,
		InvitationID:   in.InvitationID,
		Role:           in.Role,
		Read:           false,
		CreatedAt:      now(),
		UpdatedAt:      now(),
	}

	id, err := s.notify.Insert(ctx, notification)
	if err != nil {
		s.log.Warn("notification not created", slog.String("error", err.Error()))
		return
	}
	notification.ID = id

	s.hub.EmitToUser(in.RecipientID.Hex(), ws.EventNotificationNew, notification)
}

func (s *CollabService) username(ctx context.Context, userID bson.ObjectID) string {
	user, err := s.users.PublicByID(ctx, userID)
	if err != nil || user == nil {
		return ""
	}
	return user.Username
}
