package handler

import (
	"live_server/internal/middleware"
	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/cloudinary"
	"live_server/internal/pkg/mailer"
	"live_server/internal/pkg/response"
	"live_server/internal/service"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type CollabHandler struct {
	collab *service.CollabService
	search *service.SearchService
	stats  *service.StatsService
	users  *service.UserService
	media  *cloudinary.Client
}

func NewCollabHandler(
	collab *service.CollabService,
	search *service.SearchService,
	stats *service.StatsService,
	users *service.UserService,
	media *cloudinary.Client,
) *CollabHandler {
	return &CollabHandler{collab: collab, search: search, stats: stats, users: users, media: media}
}

func (h *CollabHandler) Members(c fiber.Ctx) error {
	workspaceID, err := objectID(c.Params("workspaceId"), "Invalid workspace id")
	if err != nil {
		return err
	}
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	members, err := h.collab.Members(c.Context(), workspaceID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Workspace members fetched successfully", members)
}

func (h *CollabHandler) AddMember(c fiber.Ctx) error {
	workspaceID, err := objectID(c.Params("workspaceId"), "Invalid workspace id")
	if err != nil {
		return err
	}
	actorID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		UserID string           `json:"userId"`
		Role   model.MemberRole `json:"role"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}
	memberID, err := objectID(body.UserID, "User id is required to add member to workspace")
	if err != nil {
		return err
	}

	if err := h.collab.AddMember(c.Context(), workspaceID, actorID, memberID, body.Role); err != nil {
		return err
	}
	return response.Success(c, "Member added successfully", nil)
}

func (h *CollabHandler) RemoveMember(c fiber.Ctx) error {
	workspaceID, err := objectID(c.Params("workspaceId"), "Invalid workspace id")
	if err != nil {
		return err
	}
	actorID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		UserID string `json:"userId"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}
	memberID, err := objectID(body.UserID, "User id is required to remove member from workspace")
	if err != nil {
		return err
	}

	if err := h.collab.RemoveMember(c.Context(), workspaceID, actorID, memberID); err != nil {
		return err
	}
	return response.Success(c, "Member removed successfully", nil)
}

func (h *CollabHandler) CreateInvitation(c fiber.Ctx) error {
	actorID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		UserID      string           `json:"userId"`
		WorkspaceID string           `json:"workspaceId"`
		Role        model.MemberRole `json:"role"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}
	inviteeID, err := objectID(body.UserID, "UserId is required")
	if err != nil {
		return err
	}
	workspaceID, err := objectID(body.WorkspaceID, "Invalid workspaceId")
	if err != nil {
		return err
	}

	invitationID, err := h.collab.Invite(c.Context(), workspaceID, actorID, inviteeID, body.Role)
	if err != nil {
		return err
	}
	return response.Success(c, "Invitation sent successfully", fiber.Map{"invitaionId": invitationID})
}

func (h *CollabHandler) ListInvitations(c fiber.Ctx) error {
	actorID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	workspaceID, err := objectID(c.Query("workspaceId"), "Invalid workspace id")
	if err != nil {
		return err
	}

	ids, err := h.collab.PendingInviteeIDs(c.Context(), workspaceID, actorID)
	if err != nil {
		return err
	}
	return response.Success(c, "Sent invitations fetched", fiber.Map{"invitedUserIds": ids})
}

func (h *CollabHandler) RespondInvitation(c fiber.Ctx) error {
	invitationID, err := objectID(c.Params("invitationId"), "Invalid invitation id")
	if err != nil {
		return err
	}
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		Action string `json:"action"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	if err := h.collab.RespondToInvite(c.Context(), invitationID, userID, body.Action); err != nil {
		return err
	}
	return response.Success(c, "Invitation "+body.Action+" successfully", fiber.Map{"action": body.Action})
}

func (h *CollabHandler) Notifications(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	buckets, err := h.collab.Notifications(c.Context(), userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Notifications fetched", buckets)
}

func (h *CollabHandler) ReadNotification(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	raw := c.Params("notificationId")
	if raw == "mark-all" {
		if err := h.collab.MarkAllNotificationsRead(c.Context(), userID); err != nil {
			return err
		}
		return response.Success(c, "All notification marked as read", fiber.Map{})
	}

	notificationID, err := objectID(raw, "Invalid notificationId")
	if err != nil {
		return err
	}
	if err := h.collab.MarkNotificationRead(c.Context(), notificationID, userID); err != nil {
		return err
	}
	return response.Success(c, "Notification marked as read", fiber.Map{"_id": raw})
}

func (h *CollabHandler) Search(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	kind := c.Query("type", "all")
	var scoped *bson.ObjectID
	if raw := c.Query("workspaceId"); raw != "" {
		if id, err := bson.ObjectIDFromHex(raw); err == nil {
			scoped = &id
		}
	}

	results, err := h.search.Search(c.Context(), userID, c.Query("q"), kind, scoped)
	if err != nil {
		return err
	}
	return response.Success(c, "Search results", results)
}

func (h *CollabHandler) WorkspaceStats(c fiber.Ctx) error {
	workspaceID, err := objectID(c.Params("workspaceId"), "WorkspaceId is required")
	if err != nil {
		return err
	}
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	stats, err := h.stats.Workspace(c.Context(), workspaceID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Workspace stats", stats)
}

func (h *CollabHandler) FolderStats(c fiber.Ctx) error {
	folderID, err := objectID(c.Params("folderId"), "FolderId is required")
	if err != nil {
		return err
	}
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	stats, err := h.stats.Folder(c.Context(), folderID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Folder stats", stats)
}

func (h *CollabHandler) GetUser(c fiber.Ctx) error {
	userID, err := objectID(c.Query("userId"), "Not login")
	if err != nil {
		return err
	}

	user, err := h.users.Get(c.Context(), userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully fetched public url", user)
}

func (h *CollabHandler) SearchUsers(c fiber.Ctx) error {
	if _, err := middleware.UserObjectID(c); err != nil {
		return err
	}

	users, err := h.users.Search(c.Context(), c.Query("q"))
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully searched the user", users)
}

func (h *CollabHandler) UserWorkspaces(c fiber.Ctx) error {
	userID, err := objectID(c.Query("userId"), "User Id is required")
	if err != nil {
		return err
	}

	workspaces, err := h.users.Workspaces(c.Context(), userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Workspaces retrieved successfully", workspaces)
}

func (h *CollabHandler) DeleteAccount(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	if err := h.users.DeleteAccount(c.Context(), userID); err != nil {
		return err
	}
	return response.Success(c, "Account and all associated data deleted successfully", nil)
}

func (h *CollabHandler) GetLastStudied(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	entry, err := h.users.LastStudied(c.Context(), userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Last Studied Fetched", fiber.Map{"lastStudied": entry})
}

func (h *CollabHandler) SetLastStudied(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body model.LastStudied
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	if err := h.users.SetLastStudied(c.Context(), userID, body); err != nil {
		return err
	}
	return response.Success(c, "Successfully updated last studied", fiber.Map{})
}

func (h *CollabHandler) Feedback(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		UserEmail string                 `json:"userEmail"`
		Feedbacks []mailer.FeedbackEntry `json:"feedbacks"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	if err := h.users.SubmitFeedback(c.Context(), userID, body.UserEmail, body.Feedbacks); err != nil {
		return err
	}
	return response.Success(c, "Feedback submitted successfully", fiber.Map{})
}

func (h *CollabHandler) UploadImage(c fiber.Ctx) error {
	if _, err := middleware.UserObjectID(c); err != nil {
		return err
	}

	file, err := c.FormFile("file")
	if err != nil {
		return apperr.BadRequest("No File provided")
	}
	if file.Size > 5*1024*1024 {
		return apperr.BadRequest("Image must be under 5MB")
	}

	handle, err := file.Open()
	if err != nil {
		return apperr.BadRequest("No File provided")
	}
	defer handle.Close()

	upload, err := h.media.Upload(c.Context(), file.Filename, handle, "studysprout-images", cloudinary.ResourceImage)
	if err != nil {
		return err
	}
	return response.Success(c, "Image uploaded", fiber.Map{"url": upload.SecureURL})
}
