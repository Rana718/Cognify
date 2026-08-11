package middleware

import (
	"errors"
	"log/slog"

	"live_server/internal/config"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/response"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func CORS(cfg *config.Config) fiber.Handler {
	// AllowCredentials=true forbids the wildcard origin; list allowed origins explicitly.
	origins := []string{cfg.AppURL}
	if cfg.APIURL != cfg.AppURL {
		origins = append(origins, cfg.APIURL)
	}
	return cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{fiber.MethodGet, fiber.MethodPost, fiber.MethodPut, fiber.MethodPatch, fiber.MethodDelete, fiber.MethodOptions},
		AllowHeaders:     []string{fiber.HeaderOrigin, fiber.HeaderContentType, fiber.HeaderAccept, fiber.HeaderAuthorization, "x-internal-secret"},
		AllowCredentials: true,
		MaxAge:           86400,
	})
}

func RequestID() fiber.Handler {
	return requestid.New()
}

func Recover() fiber.Handler {
	return recover.New(recover.Config{EnableStackTrace: true})
}

func ErrorHandler(log *slog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		status, message := resolve(err)

		attrs := []any{
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status", status),
			slog.String("error", err.Error()),
		}
		if status >= fiber.StatusInternalServerError {
			log.Error("request failed", attrs...)
		} else {
			log.Warn("request rejected", attrs...)
		}

		return response.Error(c, message, status)
	}
}

func resolve(err error) (int, string) {
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return fiberErr.Code, fiberErr.Message
	}
	return apperr.Resolve(err)
}
