package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"live_server/internal/app"
	"live_server/internal/config"
	"live_server/internal/pkg/pdf"
	"live_server/internal/worker"
	"live_server/internal/ws"

	"github.com/hibiken/asynq"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	cfg, err := config.Load()
	if err != nil {
		log.Error("configuration error", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	container, err := app.New(ctx, cfg, log)
	if err != nil {
		log.Error("startup failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer container.Close(context.Background())

	redisOpt, err := worker.RedisOptions(cfg.RedisURL)
	if err != nil {
		log.Error("invalid REDIS_URL", slog.String("error", err.Error()))
		os.Exit(1)
	}

	hub := ws.NewHub(log)
	extractor := pdf.NewExtractor(cfg.PythonBin, cfg.PDFExtractor, cfg.PDFPagesPerRun)

	mux := asynq.NewServeMux()
	mux.Handle(worker.TaskTermIndex, worker.NewTermIndexHandler(container.Repos.Workspaces, container.Repos.Files, log))
	mux.Handle(worker.TaskPDFProcess, worker.NewPDFHandler(
		container.Repos.Folders,
		container.Repos.Files,
		container.Repos.Workspaces,
		extractor,
		hub,
		log,
	))

	server := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: 5,
		Logger:      slogAdapter{log},
	})

	scheduler := asynq.NewScheduler(redisOpt, nil)
	if _, err := scheduler.Register("@every 30s", worker.NewTermIndexTask()); err != nil {
		log.Error("scheduler registration failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	go func() {
		if err := server.Run(mux); err != nil {
			log.Error("worker stopped", slog.String("error", err.Error()))
			cancel()
		}
	}()
	go func() {
		if err := scheduler.Run(); err != nil {
			log.Error("scheduler stopped", slog.String("error", err.Error()))
			cancel()
		}
	}()

	log.Info("worker started", slog.Bool("pdfExtractor", extractor.Available()))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-quit:
	case <-ctx.Done():
	}

	log.Info("worker shutting down")
	scheduler.Shutdown()
	server.Shutdown()
}

type slogAdapter struct{ log *slog.Logger }

func (s slogAdapter) Debug(args ...any) { s.log.Debug(join(args)) }
func (s slogAdapter) Info(args ...any)  { s.log.Info(join(args)) }
func (s slogAdapter) Warn(args ...any)  { s.log.Warn(join(args)) }
func (s slogAdapter) Error(args ...any) { s.log.Error(join(args)) }
func (s slogAdapter) Fatal(args ...any) { s.log.Error(join(args)) }

func join(args []any) string {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		parts = append(parts, fmt.Sprint(a))
	}
	return strings.Join(parts, " ")
}
