package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"live_server/internal/config"

	"github.com/gofiber/fiber/v3"
)

func TestCORSAllowsConfiguredFrontend(t *testing.T) {
	t.Parallel()

	app := fiber.New()
	app.Use(CORS(&config.Config{
		AppURL:         "http://localhost:3000",
		AllowedOrigins: []string{"http://127.0.0.1:3000"},
	}))
	app.Get("/api/auth/session", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true})
	})

	for _, origin := range []string{"http://localhost:3000", "http://127.0.0.1:3000"} {
		origin := origin
		t.Run(origin, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/auth/session", nil)
			req.Header.Set("Origin", origin)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if got := resp.Header.Get("Access-Control-Allow-Origin"); got != origin {
				t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, origin)
			}
			if got := resp.Header.Get("Access-Control-Allow-Credentials"); got != "true" {
				t.Fatalf("Access-Control-Allow-Credentials = %q, want true", got)
			}

			preflight := httptest.NewRequest(http.MethodOptions, "/api/auth/session", nil)
			preflight.Header.Set("Origin", origin)
			preflight.Header.Set("Access-Control-Request-Method", http.MethodGet)
			preflightResp, err := app.Test(preflight)
			if err != nil {
				t.Fatal(err)
			}
			defer preflightResp.Body.Close()
			if got := preflightResp.Header.Get("Access-Control-Allow-Origin"); got != origin {
				t.Fatalf("preflight Access-Control-Allow-Origin = %q, want %q", got, origin)
			}
		})
	}
}
