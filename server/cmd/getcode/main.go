package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"live_server/internal/config"
	"live_server/internal/database"
	"live_server/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: getcode <email>")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Println("config error:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	m, err := database.NewMongo(ctx, cfg.MongoURL, cfg.DBName)
	if err != nil {
		fmt.Println("connect error:", err)
		os.Exit(1)
	}
	defer m.Close(ctx)

	pending, err := repository.NewUnverifiedUserRepository(m.DB).FindOne(ctx, bson.M{"email": os.Args[1]})
	if err != nil || pending == nil {
		fmt.Println("none")
		os.Exit(1)
	}
	fmt.Println(pending.VerifyCode)
}
