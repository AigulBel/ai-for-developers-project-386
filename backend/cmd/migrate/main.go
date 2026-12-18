package main

import (
	"context"
	"log"
	"os"
	"time"

	"my-cal-app/backend/internal/db"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.Migrate(ctx, databaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Print("migrations applied")
}
