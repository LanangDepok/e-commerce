package main

import (
	"log"
	"net/http"

	"github.com/LanangDepok/e-commerce/config"
	"github.com/LanangDepok/e-commerce/migration"
	"github.com/LanangDepok/e-commerce/router"
)

func main() {
	// Load config
	cfg := config.LoadConfig()

	// Connect to database
	db := config.ConnectDB(cfg)
	defer db.Close()

	// Run migrations
	migration.RunMigrations(db)

	// Run seeder (optional, comment if not needed)
	migration.RunSeeder(db)

	// Setup router
	r := router.SetupRouter(db)

	// Start server
	log.Printf("Server started on port %s", cfg.ServerPort)
	log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, r))
}
