package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"live_server/internal/config"
	"live_server/internal/database"
	"live_server/internal/model"
	"live_server/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Println("config error:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	m, err := database.NewMongo(ctx, cfg.MongoURL, cfg.DBName)
	if err != nil {
		fmt.Println("connect error:", err)
		os.Exit(1)
	}
	defer m.Close(ctx)

	db := m.DB
	fmt.Printf("connected  db=%s\n\n", cfg.DBName)

	names, err := db.ListCollectionNames(ctx, bson.M{})
	if err != nil {
		fmt.Println("list collections error:", err)
		os.Exit(1)
	}

	fmt.Println("collections in database:")
	for _, n := range names {
		count, _ := db.Collection(n).CountDocuments(ctx, bson.M{})
		fmt.Printf("  %-28s %6d docs\n", n, count)
	}

	fmt.Println("\ncollection names expected by the Go port:")
	expected := []string{
		model.CollectionUser, model.CollectionUnverifiedUser, model.CollectionPasswordResetToken,
		model.CollectionWorkspace, model.CollectionFolder, model.CollectionFile,
		model.CollectionImage, model.CollectionFlashcard, model.CollectionFlashcardSet,
		model.CollectionFlashcardProgress, model.CollectionStudyGoal, model.CollectionActivityEvent,
		model.CollectionUserProgress, model.CollectionWorkspaceInvite, model.CollectionNotification,
		model.CollectionFeedback,
	}
	present := map[string]bool{}
	for _, n := range names {
		present[n] = true
	}
	for _, e := range expected {
		mark := "MISSING"
		if present[e] {
			mark = "found"
		}
		fmt.Printf("  %-28s %s\n", e, mark)
	}

	fmt.Println("\ndecode check (reads real documents into the Go structs):")
	checkDecode(ctx, "User", repository.NewUserRepository(db).Base)
	checkDecode(ctx, "Workspace", repository.NewWorkspaceRepository(db).Base)
	checkDecode(ctx, "Folder", repository.NewFolderRepository(db).Base)
	checkDecode(ctx, "File", repository.NewFileRepository(db).Base)
	checkDecode(ctx, "Flashcard", repository.NewFlashcardRepository(db).Base)
	checkDecode(ctx, "FlashcardSet", repository.NewFlashcardSetRepository(db).Base)
	checkDecode(ctx, "FlashcardProgress", repository.NewFlashcardProgressRepository(db).Base)
	checkDecode(ctx, "ActivityEvent", repository.NewActivityRepository(db).Base)
	checkDecode(ctx, "StudyGoal", repository.NewStudyGoalRepository(db).Base)
	checkDecode(ctx, "UserProgress", repository.NewUserProgressRepository(db).Base)
	checkDecode(ctx, "Invitation", repository.NewInvitationRepository(db).Base)
	checkDecode(ctx, "Notification", repository.NewNotificationRepository(db).Base)
	checkDecode(ctx, "Image", repository.NewImageRepository(db).Base)
	checkDecode(ctx, "Feedback", repository.NewFeedbackRepository(db).Base)

	fmt.Println("\nfield-level spot checks:")
	spotWorkspace(ctx, db)
	spotFile(ctx, db)
	spotFolder(ctx, db)
}

func checkDecode[T any](ctx context.Context, label string, repo *repository.Base[T]) {
	n, err := repo.Count(ctx, bson.M{})
	if err != nil {
		fmt.Printf("  %-20s ERROR counting: %v\n", label, err)
		return
	}
	if n == 0 {
		fmt.Printf("  %-20s empty\n", label)
		return
	}
	rows, err := repo.Find(ctx, bson.M{}, options.Find().SetLimit(20))
	if err != nil {
		fmt.Printf("  %-20s DECODE FAILED: %v\n", label, err)
		return
	}
	fmt.Printf("  %-20s ok  (%d docs, decoded %d)\n", label, n, len(rows))
}

func spotWorkspace(ctx context.Context, db *mongo.Database) {
	repo := repository.NewWorkspaceRepository(db)
	rows, err := repo.Find(ctx, bson.M{}, options.Find().SetLimit(1))
	if err != nil || len(rows) == 0 {
		fmt.Println("  workspace: none to inspect")
		return
	}
	w := rows[0]
	fmt.Printf("  workspace: id=%s title=%q owner=%s members=%d folders=%d isPublic=%v\n",
		w.ID.Hex(), w.Title, w.WorkspaceOwner.Hex(), len(w.Members), len(w.Folders), w.IsPublic)
	if w.FlashcardUsage != nil {
		fmt.Printf("             flashcardUsage: used=%d resetAt=%s\n",
			w.FlashcardUsage.SetsGenerated, w.FlashcardUsage.ResetAt.Format(time.RFC3339))
	}
	fmt.Printf("             termIndex entries=%d stale=%v\n", len(w.TermIndex), w.TermIndexStale)
}

func spotFolder(ctx context.Context, db *mongo.Database) {
	repo := repository.NewFolderRepository(db)
	rows, err := repo.Find(ctx, bson.M{}, options.Find().SetLimit(1))
	if err != nil || len(rows) == 0 {
		fmt.Println("  folder: none to inspect")
		return
	}
	f := rows[0]
	fmt.Printf("  folder:    id=%s title=%q workspaceId=%q files=%d isPDF=%v status=%q\n",
		f.ID.Hex(), f.Title, f.Workspace, len(f.Files), f.IsPDFWorkspace, f.Status)
}

func spotFile(ctx context.Context, db *mongo.Database) {
	repo := repository.NewFileRepository(db)
	rows, err := repo.Find(ctx, bson.M{}, options.Find().SetLimit(1))
	if err != nil || len(rows) == 0 {
		fmt.Println("  file: none to inspect")
		return
	}
	f := rows[0]
	ws, fo := "nil", "nil"
	if f.Workspace != nil {
		ws = f.Workspace.Hex()
	}
	if f.Folder != nil {
		fo = f.Folder.Hex()
	}
	fmt.Printf("  file:      id=%s title=%q workspaceId=%s folderId=%s\n", f.ID.Hex(), f.Title, ws, fo)
	fmt.Printf("             blocks=%d blockOrder=%d contentBinary=%dB terms=%d readingTime=%d\n",
		len(f.Blocks), len(f.BlockOrder), len(f.ContentBinary), len(f.Terms), f.ReadingTimeMinutes)

	for id, b := range f.Blocks {
		fmt.Printf("             sample block id=%s type=%q plainTextLen=%d hash=%q\n",
			id, b.Type, len(b.PlainText), b.ContentHash)
		break
	}
}
