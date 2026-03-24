package main

import (
	"log"

	"my-bill-book-backend/internal/config"
	"my-bill-book-backend/internal/database"
	"my-bill-book-backend/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.NewPostgresConnection(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	app := server.New(cfg, db)
	if err := app.Run(); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}
