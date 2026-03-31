package main

import (
	"log"
	"os"

	"my-bill-book-backend/internal/config"
	"my-bill-book-backend/internal/database"
	"my-bill-book-backend/internal/dbutil"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("missing subcommand. supported: reset")
	}

	switch os.Args[1] {
	case "reset":
		runReset()
	default:
		log.Fatalf("unsupported subcommand: %s", os.Args[1])
	}
}

func runReset() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.NewPostgresConnection(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := dbutil.Reset(db); err != nil {
		log.Fatalf("db reset failed: %v", err)
	}

	log.Printf("db reset completed successfully")
}
