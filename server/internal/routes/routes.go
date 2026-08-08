package routes

import (
	"live_server/internal/app"
	"live_server/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

func Register(f *fiber.App, c *app.Container) {
	auth := middleware.Auth(c.Tokens, c.Cfg)
	optional := middleware.OptionalAuth(c.Tokens, c.Cfg)
	internal := middleware.Internal(c.Cfg.InternalToken)

	api := f.Group("/api")

	api.Get("/health", c.Handlers.Health.Get)
	api.Head("/health", c.Handlers.Health.Head)

	f.Get("/ws", optional, c.Handlers.Socket.Upgrade)

	registerAuth(api, c, optional)
	registerWorkspace(api, c, auth, internal)
	registerFolder(api, c, auth)
	registerFile(api, c, auth)
	registerFlashcard(api, c, auth)
}

func registerFlashcard(api fiber.Router, c *app.Container, auth fiber.Handler) {
	h := c.Handlers.Flashcard

	api.Post("/flashcard-set", auth, h.Generate)
	api.Get("/flashcard-set", auth, h.SetsForResource)
	api.Get("/flashcard-set/:setId", auth, h.SetDetail)
	api.Patch("/flashcard-set/:setId", auth, h.RenameSet)
	api.Delete("/flashcard-set/:setId", auth, h.DeleteSet)

	api.Get("/get-flashcard-sets", auth, h.WorkspaceSets)
	api.Get("/flashcard", auth, h.Cards)

	api.Post("/flashcard-progress/rate", auth, h.Rate)
	api.Post("/flashcard-review", auth, h.Review)
	api.Post("/reset-flashcard", auth, h.Reset)

	api.Get("/workspace/:workspaceId/usage", auth, h.Usage)
}

func registerAuth(api fiber.Router, c *app.Container, optional fiber.Handler) {
	h := c.Handlers.Auth

	api.Post("/sign-up", h.SignUp)
	api.Post("/verify-code", h.VerifyCode)
	api.Get("/check-username-unique", h.CheckUsername)
	api.Post("/forgot-password", h.ForgotPassword)
	api.Post("/reset-password", h.ResetPassword)

	group := api.Group("/auth")
	group.Post("/login", h.Login)
	group.Post("/logout", h.Logout)
	group.Get("/session", optional, h.Session)
}

func registerWorkspace(api fiber.Router, c *app.Container, auth, internal fiber.Handler) {
	h := c.Handlers.Workspace

	api.Get("/workspace", auth, h.List)
	api.Post("/workspace", auth, h.Create)
	api.Get("/workspace/:workspaceId", auth, h.Get)
	api.Post("/workspace/:workspaceId", auth, h.Update)
	api.Delete("/workspace/:workspaceId", auth, h.Delete)
	api.Post("/workspace/:workspaceId/logo", auth, h.UpdateLogo)

	api.Post("/internal/workspaces/verify", internal, h.VerifyInternal)
}

func registerFolder(api fiber.Router, c *app.Container, auth fiber.Handler) {
	h := c.Handlers.Folder

	api.Get("/folder", auth, h.List)
	api.Post("/folder", auth, h.Create)
	api.Get("/folder/:folderId", auth, h.Get)
	api.Post("/folder/:folderId", auth, h.Update)
	api.Delete("/folder/:folderId", auth, h.Delete)
}

func registerFile(api fiber.Router, c *app.Container, auth fiber.Handler) {
	h := c.Handlers.File

	api.Get("/file", auth, h.List)
	api.Post("/file", auth, h.Create)
	api.Get("/file/:fileId", h.Get)
	api.Post("/file/:fileId", auth, h.Update)
	api.Delete("/file/:fileId", auth, h.Delete)

	api.Post("/file/:fileId/blocks", auth, h.AddBlock)
	api.Patch("/file/:fileId/blocks/:blockId", auth, h.UpdateBlock)
	api.Delete("/file/:fileId/blocks/:blockId", auth, h.DeleteBlock)
}
