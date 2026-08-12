package middleware

import (
	"errors"
	"log/slog"
	"strings"

	"live_server/internal/config"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/response"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func CORS(cfg *config.Config) fiber.Handler {
	// Credentialed CORS requires explicit origins. Merge APP_URL with the
	// configured list so a deployment cannot accidentally omit its frontend.
	origins := make([]string, 0, len(cfg.AllowedOrigins)+1)
	seen := make(map[string]struct{}, len(cfg.AllowedOrigins)+1)
	for _, origin := range append([]string{cfg.AppURL}, cfg.AllowedOrigins...) {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		if origin == "" {
			continue
		}
		if _, exists := seen[origin]; exists {
			continue
		}
		seen[origin] = struct{}{}
		origins = append(origins, origin)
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
