package handler

import (
	"live_server/internal/pkg/response"

	"github.com/gofiber/fiber/v3"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Get(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store, must-revalidate")
	return response.Success(c, "ok", fiber.Map{"status": "ok"})
}

func (h *HealthHandler) Head(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store, must-revalidate")
	return c.SendStatus(fiber.StatusOK)
}
