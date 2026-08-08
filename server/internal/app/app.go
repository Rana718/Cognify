package app

import (
	"context"
	"log/slog"

	"live_server/internal/config"
	"live_server/internal/database"
	"live_server/internal/handler"
	"live_server/internal/middleware"
	"live_server/internal/pkg/cloudinary"
	"live_server/internal/pkg/gemini"
	"live_server/internal/pkg/mailer"
	"live_server/internal/pkg/token"
	"live_server/internal/repository"
	"live_server/internal/service"
	"live_server/internal/ws"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Container struct {
	Cfg    *config.Config
	Log    *slog.Logger
	Mongo  *database.Mongo
	Tokens *token.Manager
	Hub    *ws.Hub

	Repos    *Repositories
	Services *Services
	Handlers *Handlers
}

type Repositories struct {
	Users       *repository.UserRepository
	Unverified  *repository.UnverifiedUserRepository
	Resets      *repository.PasswordResetRepository
	Images      *repository.ImageRepository
	Feedback    *repository.FeedbackRepository
	Workspaces  *repository.WorkspaceRepository
	Folders     *repository.FolderRepository
	Files       *repository.FileRepository
	Flashcards  *repository.FlashcardRepository
	Sets        *repository.FlashcardSetRepository
	Progress    *repository.FlashcardProgressRepository
	Activity    *repository.ActivityRepository
	Goals       *repository.StudyGoalRepository
	UserPro     *repository.UserProgressRepository
	Invitations *repository.InvitationRepository
	Notify      *repository.NotificationRepository
}

type Services struct {
	Auth      *service.AuthService
	Guard     *service.Guard
	Activity  *service.ActivityService
	Workspace *service.WorkspaceService
	Folder    *service.FolderService
	File      *service.FileService
	Usage     *service.UsageService
	Flashcard *service.FlashcardService
}

type Handlers struct {
	Auth      *handler.AuthHandler
	Health    *handler.HealthHandler
	Workspace *handler.WorkspaceHandler
	Folder    *handler.FolderHandler
	File      *handler.FileHandler
	Flashcard *handler.FlashcardHandler
	Socket    *handler.WebSocketHandler
}

func New(ctx context.Context, cfg *config.Config, log *slog.Logger) (*Container, error) {
	mongo, err := database.NewMongo(ctx, cfg.MongoURL, cfg.DBName)
	if err != nil {
		return nil, err
	}
	mongo.EnsureIndexes(ctx, log)

	db := mongo.DB
	repos := &Repositories{
		Users:       repository.NewUserRepository(db),
		Unverified:  repository.NewUnverifiedUserRepository(db),
		Resets:      repository.NewPasswordResetRepository(db),
		Images:      repository.NewImageRepository(db),
		Feedback:    repository.NewFeedbackRepository(db),
		Workspaces:  repository.NewWorkspaceRepository(db),
		Folders:     repository.NewFolderRepository(db),
		Files:       repository.NewFileRepository(db),
		Flashcards:  repository.NewFlashcardRepository(db),
		Sets:        repository.NewFlashcardSetRepository(db),
		Progress:    repository.NewFlashcardProgressRepository(db),
		Activity:    repository.NewActivityRepository(db),
		Goals:       repository.NewStudyGoalRepository(db),
		UserPro:     repository.NewUserProgressRepository(db),
		Invitations: repository.NewInvitationRepository(db),
		Notify:      repository.NewNotificationRepository(db),
	}

	tokens := token.NewManager(cfg.JWTSecret, cfg.JWTExpiry)
	mail := mailer.New(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.MailFrom, cfg.OwnerEmail, log)
	media := cloudinary.New(cfg.CloudinaryCloudName, cfg.CloudinaryAPIKey, cfg.CloudinaryAPISecret, cfg.CloudinaryPreset)
	hub := ws.NewHub(log)

	guard := service.NewGuard(repos.Workspaces)
	activity := service.NewActivityService(repos.Activity, hub, log)
	usage := service.NewUsageService(repos.Workspaces)
	ai := gemini.New(cfg.GeminiAPIKey, cfg.GeminiModel, log)

	services := &Services{
		Auth:     service.NewAuthService(repos.Users, repos.Unverified, repos.Resets, tokens, mail, cfg),
		Guard:    guard,
		Activity: activity,
		Workspace: service.NewWorkspaceService(service.WorkspaceDeps{
			Workspaces: repos.Workspaces,
			Folders:    repos.Folders,
			Files:      repos.Files,
			Users:      repos.Users,
			Images:     repos.Images,
			Sets:       repos.Sets,
			Cards:      repos.Flashcards,
			Progress:   repos.Progress,
			Invites:    repos.Invitations,
		}, guard, activity, media, hub, log),
		Folder: service.NewFolderService(repos.Folders, repos.Files, repos.Workspaces, repos.Images, guard, activity, media, hub, log),
		File:   service.NewFileService(repos.Files, repos.Folders, repos.Workspaces, repos.Images, guard, activity, media, hub, log),
		Usage:  usage,
		Flashcard: service.NewFlashcardService(service.FlashcardDeps{
			Cards:      repos.Flashcards,
			Sets:       repos.Sets,
			Progress:   repos.Progress,
			Files:      repos.Files,
			Folders:    repos.Folders,
			Workspaces: repos.Workspaces,
		}, guard, usage, activity, ai, hub, log, cfg.FlashcardUseMock),
	}

	handlers := &Handlers{
		Auth:      handler.NewAuthHandler(services.Auth, cfg),
		Health:    handler.NewHealthHandler(),
		Workspace: handler.NewWorkspaceHandler(services.Workspace, media),
		Folder:    handler.NewFolderHandler(services.Folder),
		File:      handler.NewFileHandler(services.File),
		Flashcard: handler.NewFlashcardHandler(services.Flashcard, usage),
		Socket:    handler.NewWebSocketHandler(hub, cfg),
	}

	c := &Container{
		Cfg:      cfg,
		Log:      log,
		Mongo:    mongo,
		Tokens:   tokens,
		Hub:      hub,
		Repos:    repos,
		Services: services,
		Handlers: handlers,
	}
	c.bindRealtime()
	return c, nil
}

func (c *Container) bindRealtime() {
	c.Hub.OnFileHydrate(func(fileID string) ([]byte, error) {
		id, err := bson.ObjectIDFromHex(fileID)
		if err != nil {
			return nil, err
		}
		return c.Services.File.HydrateDoc(context.Background(), id)
	})

	c.Hub.OnFileUpdate(func(fileID string, update []byte, userID string) {
		id, err := bson.ObjectIDFromHex(fileID)
		if err != nil {
			return
		}
		if err := c.Services.File.PersistDoc(context.Background(), id, update); err != nil {
			c.Log.Warn("document persist failed",
				slog.String("fileId", fileID),
				slog.String("error", err.Error()),
			)
		}
	})
}

func (c *Container) Fiber() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler(c.Log),
		BodyLimit:    50 * 1024 * 1024,
	})

	app.Use(middleware.Recover())
	app.Use(middleware.RequestID())
	app.Use(middleware.CORS(c.Cfg))

	return app
}

func (c *Container) Close(ctx context.Context) error {
	c.Hub.Shutdown()
	return c.Mongo.Close(ctx)
}
