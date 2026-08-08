package handler

import (
	"live_server/internal/config"
	"live_server/internal/middleware"
	"live_server/internal/ws"

	"github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"
)

type WebSocketHandler struct {
	hub      *ws.Hub
	cfg      *config.Config
	upgrader *websocket.FastHTTPUpgrader
}

func NewWebSocketHandler(hub *ws.Hub, cfg *config.Config) *WebSocketHandler {
	allowed := make(map[string]bool, len(cfg.AllowedOrigins))
	for _, origin := range cfg.AllowedOrigins {
		allowed[origin] = true
	}

	return &WebSocketHandler{
		hub: hub,
		cfg: cfg,
		upgrader: &websocket.FastHTTPUpgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin: func(ctx *fasthttp.RequestCtx) bool {
				origin := string(ctx.Request.Header.Peek(fiber.HeaderOrigin))
				if origin == "" {
					return true
				}
				return allowed[origin]
			},
		},
	}
}

func (h *WebSocketHandler) Upgrade(c fiber.Ctx) error {
	userID := middleware.UserID(c)
	username := middleware.Username(c)
	avatarURL := c.Query("avatarUrl")

	err := h.upgrader.Upgrade(c.RequestCtx(), func(conn *websocket.Conn) {
		h.hub.Serve(conn, userID, username, avatarURL)
	})
	if err != nil {
		return fiber.NewError(fiber.StatusUpgradeRequired, "websocket upgrade required")
	}
	return nil
}
