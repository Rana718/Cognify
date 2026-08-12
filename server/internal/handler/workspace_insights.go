package handler

import (
	"strconv"

	"live_server/internal/middleware"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/response"
	"live_server/internal/service"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type WorkspaceInsightsHandler struct {
	insights *service.WorkspaceInsightsService
}

func NewWorkspaceInsightsHandler(insights *service.WorkspaceInsightsService) *WorkspaceInsightsHandler {
	return &WorkspaceInsightsHandler{insights: insights}
}

func (h *WorkspaceInsightsHandler) Activity(c fiber.Ctx) error {
	workspaceID, userID, err := insightIDs(c)
	if err != nil {
		return err
	}
	page := queryInt64(c, "page", 1)
	limit := queryInt64(c, "limit", 20)
	folderID := service.OptionalObjectID(c.Query("folderId"))
	data, err := h.insights.Activity(c.Context(), workspaceID, userID, page, limit, c.Query("type"), folderID)
	if err != nil {
		return err
	}
	return response.Success(c, "Workspace activity fetched successfully", data)
}

func (h *WorkspaceInsightsHandler) ResearchGraph(c fiber.Ctx) error {
	workspaceID, userID, err := insightIDs(c)
	if err != nil {
		return err
	}
	data, err := h.insights.ResearchGraph(c.Context(), workspaceID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Research graph fetched successfully", data)
}

func (h *WorkspaceInsightsHandler) TermIndex(c fiber.Ctx) error {
	workspaceID, userID, err := insightIDs(c)
	if err != nil {
		return err
	}
	data, err := h.insights.TermIndex(c.Context(), workspaceID, userID)
	if err != nil {
		return err
	}
	return response.Success(c, "Workspace term index fetched successfully", data)
}

func (h *WorkspaceInsightsHandler) SaveGoal(c fiber.Ctx) error {
	workspaceID, userID, err := insightIDs(c)
	if err != nil {
		return err
	}
	var body struct {
		DailyTarget int `json:"dailyTarget"`
	}
	if err := c.Bind().JSON(&body); err != nil || body.DailyTarget < 1 || body.DailyTarget > 200 {
		return apperr.BadRequest("Daily target must be between 1 and 200")
	}
	goal, err := h.insights.SaveGoal(c.Context(), workspaceID, userID, body.DailyTarget)
	if err != nil {
		return err
	}
	return response.Success(c, "Daily goal updated successfully", goal)
}

func insightIDs(c fiber.Ctx) (workspaceID, userID bson.ObjectID, err error) {
	workspaceID, err = service.ObjectID(c.Params("workspaceId"), "workspaceId")
	if err != nil {
		return
	}
	userID, err = middleware.UserObjectID(c)
	return
}

func queryInt64(c fiber.Ctx, key string, fallback int64) int64 {
	value, err := strconv.ParseInt(c.Query(key), 10, 64)
	if err != nil {
		return fallback
	}
	return value
}
