package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"live_server/internal/config"
	"live_server/internal/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Println("config:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	mongo, err := database.NewMongo(ctx, cfg.MongoURL, cfg.DBName)
	if err != nil {
		fmt.Println("connect:", err)
		os.Exit(1)
	}
	defer mongo.Close(ctx)

	names, err := mongo.DB.ListCollectionNames(ctx, bson.M{})
	if err != nil {
		fmt.Println("list:", err)
		os.Exit(1)
	}

	fmt.Printf("database: %s\n", cfg.DBName)
	for _, name := range names {
		n, _ := mongo.DB.Collection(name).CountDocuments(ctx, bson.M{})
		fmt.Printf("  %-24s %d\n", name, n)
	}

	if len(os.Args) > 1 && os.Args[1] == "--purge-test-data" {
		fmt.Println("\npurging migration test artefacts...")

		users, _ := mongo.DB.Collection("users").Find(ctx, bson.M{
			"$or": []bson.M{
				{"email": bson.M{"$regex": `^(e2e|out|fs)_.*@test\.dev$`}},
				{"username": bson.M{"$regex": `^(e2e|out|fs)[0-9]+$`}},
			},
		})
		var ids []bson.ObjectID
		for users.Next(ctx) {
			var u struct {
				ID bson.ObjectID `bson:"_id"`
			}
			if users.Decode(&u) == nil {
				ids = append(ids, u.ID)
			}
		}
		_ = users.Close(ctx)

		if len(ids) == 0 {
			fmt.Println("  no test users found")
			return
		}

		wsIDs, err := collectIDs(ctx, mongo.DB.Collection("workspaces"), bson.M{"workspace_owner": bson.M{"$in": ids}})
		if err != nil {
			fmt.Println("  lookup failed:", err)
			return
		}
		wsHex := make([]string, 0, len(wsIDs))
		for _, id := range wsIDs {
			wsHex = append(wsHex, id.Hex())
		}

		folderIDs, err := collectIDs(ctx, mongo.DB.Collection("folders"), bson.M{"workspaceId": bson.M{"$in": wsHex}})
		if err != nil {
			fmt.Println("  lookup failed:", err)
			return
		}

		setIDs, err := collectIDs(ctx, mongo.DB.Collection("flashcardsets"), bson.M{"workspaceId": bson.M{"$in": wsIDs}})
		if err != nil {
			fmt.Println("  lookup failed:", err)
			return
		}

		deletions := []struct {
			collection string
			filter     bson.M
		}{
			{"flashcard_progress", bson.M{"userId": bson.M{"$in": ids}}},
			{"flashcards", bson.M{"parentSetId": bson.M{"$in": setIDs}}},
			{"flashcardsets", bson.M{"_id": bson.M{"$in": setIDs}}},
			{"files", bson.M{"workspaceId": bson.M{"$in": wsIDs}}},
			{"folders", bson.M{"_id": bson.M{"$in": folderIDs}}},
			{"iactivityevents", bson.M{"workspaceId": bson.M{"$in": wsIDs}}},
			{"studygoals", bson.M{"userId": bson.M{"$in": ids}}},
			{"userprogresses", bson.M{"userId": bson.M{"$in": ids}}},
			{"notifications", bson.M{"recipientId": bson.M{"$in": ids}}},
			{"workspaceinvitations", bson.M{"workspaceId": bson.M{"$in": wsIDs}}},
			{"workspaces", bson.M{"_id": bson.M{"$in": wsIDs}}},
			{"unverifiedusers", bson.M{"email": bson.M{"$regex": `^(e2e|out|fs)_.*@test\.dev$`}}},
			{"users", bson.M{"_id": bson.M{"$in": ids}}},
		}

		for _, d := range deletions {
			res, err := mongo.DB.Collection(d.collection).DeleteMany(ctx, d.filter)
			if err != nil {
				fmt.Printf("  %-24s error: %v\n", d.collection, err)
				continue
			}
			if res.DeletedCount > 0 {
				fmt.Printf("  %-24s removed %d\n", d.collection, res.DeletedCount)
			}
		}
		fmt.Println("done. test users:", len(ids), "workspaces:", len(wsIDs))
		_ = strings.TrimSpace("")
	}
}

func collectIDs(ctx context.Context, coll *mongo.Collection, filter bson.M) ([]bson.ObjectID, error) {
	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	ids := []bson.ObjectID{}
	for cursor.Next(ctx) {
		var doc struct {
			ID bson.ObjectID `bson:"_id"`
		}
		if cursor.Decode(&doc) == nil {
			ids = append(ids, doc.ID)
		}
	}
	return ids, cursor.Err()
}
