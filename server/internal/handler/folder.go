package handler

import (
	"live_server/internal/middleware"
	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/response"
	"live_server/internal/service"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type FolderHandler struct {
	folders *service.FolderService
}

func NewFolderHandler(folders *service.FolderService) *FolderHandler {
	return &FolderHandler{folders: folders}
}

func (h *FolderHandler) List(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	workspaceID, err := service.ObjectID(c.Query("workspaceId"), "workspaceId")
	if err != nil {
		return err
	}

	folders, err := h.folders.List(c.Context(), workspaceID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully fetched all files for the folder.", folders)
}

func (h *FolderHandler) Get(c fiber.Ctx) error {
	folderID, err := service.ObjectID(c.Params("folderId"), "folderId")
	if err != nil {
		return err
	}

	folder, err := h.folders.Get(c.Context(), folderID)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully fetched current folder", folder)
}

func (h *FolderHandler) Create(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		WorkspaceID string `json:"workspaceId"`
	}
	if err := c.Bind().JSON(&body); err != nil || body.WorkspaceID == "" {
		return apperr.BadRequest("Bad Request: 'workspaceId' are required to create a folder.")
	}

	workspaceID, err := service.ObjectID(body.WorkspaceID, "workspaceId")
	if err != nil {
		return err
	}

	folder, workspace, err := h.folders.Create(c.Context(), workspaceID, userID)
	if err != nil {
		return err
	}
	return response.Created(c, "Folder created successfully and added to workspace.", fiber.Map{
		"folder":           folder,
		"updatedWorkspace": workspace,
	})
}

func (h *FolderHandler) Update(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	folderID, err := service.ObjectID(c.Params("folderId"), "folderId")
	if err != nil {
		return err
	}

	updates := bson.M{}
	if err := c.Bind().JSON(&updates); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	folder, err := h.folders.Update(c.Context(), folderID, userID, updates)
	if err != nil {
		return err
	}
	return response.Success(c, "Updated data in folder sucessfully. ", fiber.Map{"folder": folder})
}

func (h *FolderHandler) Delete(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	folderID, err := service.ObjectID(c.Params("folderId"), "folderId")
	if err != nil {
		return err
	}

	if err := h.folders.Delete(c.Context(), folderID, userID); err != nil {
		return err
	}
	return response.Success(c, "Successfully deleted the folder", nil)
}

type FileHandler struct {
	files *service.FileService
}

func NewFileHandler(files *service.FileService) *FileHandler {
	return &FileHandler{files: files}
}

func (h *FileHandler) List(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	workspaceID := service.OptionalObjectID(c.Query("workspaceId"))
	folderID := service.OptionalObjectID(c.Query("folderId"))

	files, err := h.files.List(c.Context(), workspaceID, folderID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully fetched all files", files)
}

func (h *FileHandler) Get(c fiber.Ctx) error {
	fileID, err := service.ObjectID(c.Params("fileId"), "fileId")
	if err != nil {
		return err
	}

	file, err := h.files.Get(c.Context(), fileID)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully fetched current file", file)
}

func (h *FileHandler) PersistContent(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	fileID, err := service.ObjectID(c.Params("fileId"), "fileId")
	if err != nil {
		return err
	}
	var body struct {
		Update    []int  `json:"update"`
		PlainText string `json:"plainText"`
	}
	if err := c.Bind().JSON(&body); err != nil || (len(body.Update) == 0 && body.PlainText == "") {
		return apperr.BadRequest("Document update is required")
	}
	update := make([]byte, len(body.Update))
	for i, value := range body.Update {
		if value < 0 || value > 255 {
			return apperr.BadRequest("Document update is invalid")
		}
		update[i] = byte(value)
	}
	if err := h.files.PersistContent(c.Context(), fileID, userID, update, body.PlainText); err != nil {
		return err
	}
	return response.Success(c, "Document saved", nil)
}

func (h *FileHandler) Create(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		WorkspaceID string `json:"workspaceId"`
		FolderID    string `json:"folderId"`
		Title       string `json:"title"`
	}
	if err := c.Bind().JSON(&body); err != nil || body.FolderID == "" || body.WorkspaceID == "" {
		return apperr.BadRequest("Bad Request: 'folderId' and 'workspaceID' are required to create a file.")
	}

	workspaceID, err := service.ObjectID(body.WorkspaceID, "workspaceId")
	if err != nil {
		return err
	}
	folderID, err := service.ObjectID(body.FolderID, "folderId")
	if err != nil {
		return err
	}

	file, err := h.files.Create(c.Context(), workspaceID, folderID, userID, body.Title)
	if err != nil {
		return err
	}
	return response.Created(c, "File created successfully and added to folder.", fiber.Map{"file": file})
}

func (h *FileHandler) Update(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	fileID, err := service.ObjectID(c.Params("fileId"), "fileId")
	if err != nil {
		return err
	}

	updates := bson.M{}
	if err := c.Bind().JSON(&updates); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	file, err := h.files.Update(c.Context(), fileID, userID, updates)
	if err != nil {
		return err
	}
	return response.Success(c, "File updated successfully.", file)
}

func (h *FileHandler) Delete(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	fileID, err := service.ObjectID(c.Params("fileId"), "fileId")
	if err != nil {
		return err
	}

	if err := h.files.Delete(c.Context(), fileID, userID); err != nil {
		return err
	}
	return response.Success(c, "Successfully deleted the file", nil)
}

func (h *FileHandler) AddBlock(c fiber.Ctx) error {
	fileID, err := service.ObjectID(c.Params("fileId"), "fileId")
	if err != nil {
		return err
	}

	var body struct {
		Block        model.Block `json:"block"`
		AfterBlockID string      `json:"afterBlockId"`
	}
	if err := c.Bind().JSON(&body); err != nil || body.Block.ID == "" || body.Block.Type == "" {
		return apperr.BadRequest("Bad Request: Block is required.")
	}

	file, err := h.files.AddBlock(c.Context(), fileID, body.Block, body.AfterBlockID)
	if err != nil {
		return err
	}
	return response.Success(c, "Block added successfully.", fiber.Map{
		"block":      file.Blocks[body.Block.ID],
		"blockOrder": file.BlockOrder,
	})
}

func (h *FileHandler) UpdateBlock(c fiber.Ctx) error {
	fileID, err := service.ObjectID(c.Params("fileId"), "fileId")
	if err != nil {
		return err
	}
	blockID := c.Params("blockId")
	if blockID == "" {
		return apperr.BadRequest("Invalid blockId")
	}

	var block model.Block
	if err := c.Bind().JSON(&block); err != nil {
		return apperr.BadRequest("Bad Request: Block content is required.")
	}
	block.ID = blockID

	file, err := h.files.UpdateBlock(c.Context(), fileID, blockID, block)
	if err != nil {
		return err
	}
	return response.Success(c, "Block updated successfully.", fiber.Map{
		"block":      file.Blocks[blockID],
		"blockOrder": file.BlockOrder,
	})
}

func (h *FileHandler) DeleteBlock(c fiber.Ctx) error {
	fileID, err := service.ObjectID(c.Params("fileId"), "fileId")
	if err != nil {
		return err
	}
	blockID := c.Params("blockId")
	if blockID == "" {
		return apperr.BadRequest("Invalid blockId")
	}

	if err := h.files.DeleteBlock(c.Context(), fileID, blockID); err != nil {
		return err
	}
	return response.Success(c, "Block deleted successfully.", nil)
}
