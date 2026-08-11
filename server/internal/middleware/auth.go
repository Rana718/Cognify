package middleware

import (
	"strings"

	"live_server/internal/config"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/response"
	"live_server/internal/pkg/token"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	ctxUserID   = "userId"
	ctxUsername = "username"
	ctxClaims   = "claims"
)

func Auth(tm *token.Manager, cfg *config.Config) fiber.Handler {
	return func(c fiber.Ctx) error {
		raw := extractToken(c, cfg.CookieName)
		if raw == "" {
			return response.Error(c, "Unauthorized", fiber.StatusUnauthorized)
		}

		claims, err := tm.Verify(raw)
		if err != nil {
			status, message := apperr.Resolve(err)
			return response.Error(c, message, status)
		}

		c.Locals(ctxUserID, claims.UserID)
		c.Locals(ctxUsername, claims.Username)
		c.Locals(ctxClaims, claims)
		return c.Next()
	}
}

func OptionalAuth(tm *token.Manager, cfg *config.Config) fiber.Handler {
	return func(c fiber.Ctx) error {
		if raw := extractToken(c, cfg.CookieName); raw != "" {
			if claims, err := tm.Verify(raw); err == nil {
				c.Locals(ctxUserID, claims.UserID)
				c.Locals(ctxUsername, claims.Username)
				c.Locals(ctxClaims, claims)
			}
		}
		return c.Next()
	}
}

func Internal(secret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if secret == "" || c.Get("x-internal-secret") != secret {
			return c.Status(fiber.StatusForbidden).SendString("Forbidden")
		}
		return c.Next()
	}
}

func UserID(c fiber.Ctx) string {
	if v, ok := c.Locals(ctxUserID).(string); ok {
		return v
	}
	return ""
}

func Username(c fiber.Ctx) string {
	if v, ok := c.Locals(ctxUsername).(string); ok {
		return v
	}
	return ""
}

func UserObjectID(c fiber.Ctx) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(UserID(c))
	if err != nil {
		return bson.NilObjectID, apperr.Unauthorized("Unauthorized")
	}
	return id, nil
}

func extractToken(c fiber.Ctx, cookieName string) string {
	if header := c.Get(fiber.HeaderAuthorization); header != "" {
		if after, found := strings.CutPrefix(header, "Bearer "); found {
			return strings.TrimSpace(after)
		}
	}
	if token := c.Cookies(cookieName); token != "" {
		return token
	}
	return c.Query("token")
}
