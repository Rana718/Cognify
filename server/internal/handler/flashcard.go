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

type FlashcardHandler struct {
	cards *service.FlashcardService
	usage *service.UsageService
}

func NewFlashcardHandler(cards *service.FlashcardService, usage *service.UsageService) *FlashcardHandler {
	return &FlashcardHandler{cards: cards, usage: usage}
}

type generateRequest struct {
	WorkspaceID  string   `json:"workspaceId"`
	FolderID     string   `json:"folderId"`
	ResourceID   string   `json:"resourceId"`
	ResourceType string   `json:"resourceType"`
	CardCount    int      `json:"cardCount"`
	DesiredTypes []string `json:"desiredTypes"`
	TimeZone     string   `json:"timeZone"`
}

func (h *FlashcardHandler) Generate(c fiber.Ctx) error {
	var body generateRequest
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	workspaceID, err := objectID(body.WorkspaceID, "WorkspaceId is required")
	if err != nil {
		return err
	}
	resourceID, err := objectID(body.ResourceID, "Invalid resource id or resource id is missing")
	if err != nil {
		return err
	}

	req := service.GenerateRequest{
		WorkspaceID:  workspaceID,
		ResourceID:   resourceID,
		ResourceType: model.ResourceType(body.ResourceType),
		CardCount:    body.CardCount,
		DesiredTypes: body.DesiredTypes,
		TimeZone:     body.TimeZone,
		UserID:       userID,
	}
	if body.FolderID != "" {
		if folderID, err := bson.ObjectIDFromHex(body.FolderID); err == nil {
			req.FolderID = &folderID
		}
	}

	result, err := h.cards.Generate(c.Context(), req)
	if err != nil {
		return err
	}
	return response.Success(c, "Flashcards generated successfully", result)
}

func (h *FlashcardHandler) SetsForResource(c fiber.Ctx) error {
	workspaceID, err := objectID(c.Query("workspaceId"), "resourceId, resourceType and workspaceId is required")
	if err != nil {
		return err
	}
	resourceID, err := objectID(c.Query("resourceId"), "resourceId, resourceType and workspaceId is required")
	if err != nil {
		return err
	}
	resourceType := model.ResourceType(c.Query("resourceType"))
	if resourceType == "" {
		return apperr.BadRequest("resourceId, resourceType and workspaceId is required")
	}

	sets, err := h.cards.SetsForResource(c.Context(), workspaceID, resourceID, resourceType)
	if err != nil {
		return err
	}
	return response.Success(c, "Flashcard sets fetched successfully", sets)
}

func (h *FlashcardHandler) SetDetail(c fiber.Ctx) error {
	setID, err := objectID(c.Params("setId"), "Invalid params")
	if err != nil {
		return err
	}
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	detail, err := h.cards.SetDetail(c.Context(), setID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully fetched flashcard set", detail)
}

func (h *FlashcardHandler) RenameSet(c fiber.Ctx) error {
	setID, err := objectID(c.Params("setId"), "flashcard set Id is required")
	if err != nil {
		return err
	}
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		Title string `json:"title"`
	}
	if err := c.Bind().JSON(&body); err != nil || body.Title == "" {
		return apperr.BadRequest("Title is required and cannot be empty")
	}

	set, err := h.cards.RenameSet(c.Context(), setID, userID, body.Title)
	if err != nil {
		return err
	}
	return response.Success(c, "Flashcard set title updated", fiber.Map{"set": set})
}

func (h *FlashcardHandler) DeleteSet(c fiber.Ctx) error {
	setID, err := objectID(c.Params("setId"), "Invalid params")
	if err != nil {
		return err
	}
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	if err := h.cards.DeleteSet(c.Context(), setID, userID); err != nil {
		return err
	}
	return response.Success(c, "Flashcard set deleted successfully", fiber.Map{})
}

func (h *FlashcardHandler) WorkspaceSets(c fiber.Ctx) error {
	workspaceID, err := objectID(c.Query("workspaceId"), "Workspace Id is required")
	if err != nil {
		return err
	}
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	sets, err := h.cards.WorkspaceSets(c.Context(), workspaceID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully fetched all flashcard sets of current workspace", sets)
}

func (h *FlashcardHandler) Cards(c fiber.Ctx) error {
	setID, err := objectID(c.Query("setId"), "No set id present")
	if err != nil {
		return err
	}

	cards, err := h.cards.CardsForSet(c.Context(), setID)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully fetched flashcards", cards)
}

func (h *FlashcardHandler) Rate(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}

	var body struct {
		FlashcardID string `json:"flashcardId"`
		Quality     string `json:"quality"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	cardID, err := objectID(body.FlashcardID, "FlashcardId is required")
	if err != nil {
		return err
	}

	result, err := h.cards.Rate(c.Context(), cardID, userID, body.Quality)
	if err != nil {
		return err
	}
	return response.Success(c, "Progress updated", fiber.Map{"progress": result.Progress})
}

func (h *FlashcardHandler) Review(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	cardID, err := objectID(c.Query("cardId"), "No card id present")
	if err != nil {
		return err
	}

	var body struct {
		Rating string `json:"rating"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	result, err := h.cards.Rate(c.Context(), cardID, userID, body.Rating)
	if err != nil {
		return err
	}
	return response.Success(c, "Successfully updated card", result)
}

func (h *FlashcardHandler) Reset(c fiber.Ctx) error {
	userID, err := middleware.UserObjectID(c)
	if err != nil {
		return err
	}
	cardID, err := objectID(c.Query("cardId"), "No card id is present")
	if err != nil {
		return err
	}

	if err := h.cards.ResetCard(c.Context(), cardID, userID); err != nil {
		return err
	}
	return response.Success(c, "Successfully reset flashcard", nil)
}

func (h *FlashcardHandler) Usage(c fiber.Ctx) error {
	workspaceID, err := objectID(c.Params("workspaceId"), "Invalid workspace id")
	if err != nil {
		return err
	}

	usage, err := h.usage.Get(c.Context(), workspaceID)
	if err != nil {
		return err
	}
	return response.Success(c, "Usage fetched", usage)
}
