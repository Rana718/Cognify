package handler

import (
	"live_server/internal/middleware"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/cloudinary"
	"live_server/internal/pkg/response"
	"live_server/internal/service"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type WorkspaceHandler struct {
	workspaces *service.WorkspaceService
	media      *cloudinary.Client
}

func NewWorkspaceHandler(workspaces *service.WorkspaceService, media *cloudinary.Client) *WorkspaceHandler {
	return &WorkspaceHandler{workspaces: workspaces, media: media}
}

func (h *WorkspaceHandler) List(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	workspaces, err := h.workspaces.ListForUser(c.Context(), userID)
	if err != nil {
		return err
	}
	if len(workspaces) == 0 {
		return response.Success(c, "User don't have any workspace", workspaces)
	}
	return response.Success(c, "Successfully fetched all workspaces for the user", workspaces)
}

func (h *WorkspaceHandler) Get(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	workspaceID, err := service.ObjectID(c.Params("workspaceId"), "workspaceId")
	if err != nil {
		return err
	}

	workspace, err := h.workspaces.Get(c.Context(), workspaceID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully fetched current workspace", workspace)
}

func (h *WorkspaceHandler) Create(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	title := c.FormValue("workspaceName")
	if title == "" {
		return apperr.BadRequest("Workspace name is required")
	}

	in := service.CreateWorkspaceInput{
		Title:    title,
		IconID:   c.FormValue("iconId"),
		IsPublic: c.FormValue("isPublic") == "true",
	}

	if upload, err := uploadFormFile(c, h.media, "logo", "studysprout", cloudinary.ResourceImage); err != nil {
		return err
	} else {
		in.Logo = upload
	}

	workspace, err := h.workspaces.Create(c.Context(), userID, in)
	if err != nil {
		return err
	}
	return response.Success(c, "SuccessFully create new workspace", workspace)
}

func (h *WorkspaceHandler) Update(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	workspaceID, err := service.ObjectID(c.Params("workspaceId"), "workspaceId")
	if err != nil {
		return err
	}

	updates := bson.M{}
	if err := c.Bind().JSON(&updates); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	workspace, err := h.workspaces.Update(c.Context(), workspaceID, userID, updates)
	if err != nil {
		return err
	}
	return response.Success(c, "Updated data in workspace sucessfully. ", workspace)
}

func (h *WorkspaceHandler) Delete(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	workspaceID, err := service.ObjectID(c.Params("workspaceId"), "workspaceId")
	if err != nil {
		return err
	}

	if err := h.workspaces.Delete(c.Context(), workspaceID, userID); err != nil {
		return err
	}
	return response.Success(c, "Workspace and all its contents (folders, files, images) deleted successfully.", nil)
}

func (h *WorkspaceHandler) UpdateLogo(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	raw := c.FormValue("_id")
	if raw == "" {
		raw = c.Params("workspaceId")
	}
	workspaceID, err := service.ObjectID(raw, "workspaceId")
	if err != nil {
		return err
	}

	upload, err := uploadFormFile(c, h.media, "newLogo", "studysprout", cloudinary.ResourceImage)
	if err != nil {
		return err
	}
	if upload == nil {
		return apperr.BadRequest("Bad Request: A new logo image file is required.")
	}

	workspace, err := h.workspaces.UpdateLogo(c.Context(), workspaceID, userID, upload)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully updated the workspace logo.", workspace)
}

func (h *WorkspaceHandler) VerifyInternal(c fiber.Ctx) error {
	var body struct {
		WorkspaceID string `json:"workspaceId"`
		UserID      string `json:"userId"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"allowed": false})
	}

	workspaceID, err1 := bson.ObjectIDFromHex(body.WorkspaceID)
	userID, err2 := bson.ObjectIDFromHex(body.UserID)
	if err1 != nil || err2 != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"allowed": false})
	}

	allowed, err := h.workspaces.VerifyAccess(c.Context(), workspaceID, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"allowed": false})
	}
	return c.JSON(fiber.Map{"allowed": allowed})
}

func uploadFormFile(c fiber.Ctx, media *cloudinary.Client, field, folder string, resource cloudinary.ResourceType) (*cloudinary.Upload, error) {
	header, err := c.FormFile(field)
	if err != nil || header == nil {
		return nil, nil
	}
	if header.Size == 0 {
		return nil, nil
	}
	if !media.Enabled() {
		return nil, apperr.Internal(nil, "File storage is not configured")
	}

	src, err := header.Open()
	if err != nil {
		return nil, apperr.BadRequest("Unable to read uploaded file")
	}
	defer src.Close()

	upload, err := media.Upload(c.Context(), header.Filename, src, folder, resource)
	if err != nil {
		return nil, apperr.Internal(err, "Failed to upload file to cloud storage.")
	}
	return upload, nil
}
