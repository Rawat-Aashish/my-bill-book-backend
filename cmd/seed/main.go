package main

import (
	"log"

	"my-bill-book-backend/internal/config"
	"my-bill-book-backend/internal/database"
	"my-bill-book-backend/internal/seeder"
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

	seedSummary, err := seeder.Run(db)
	if err != nil {
		log.Fatalf("seeding failed: %v", err)
	}

	log.Printf("seeding completed: users_created=%d users_skipped=%d menu_items_created=%d ingredients_created=%d orders_created=%d order_items_created=%d",
		seedSummary.UsersCreated,
		seedSummary.UsersSkipped,
		seedSummary.MenuItemsCreated,
		seedSummary.IngredientsCreated,
		seedSummary.OrdersCreated,
		seedSummary.OrderItemsCreated,
	)
}
