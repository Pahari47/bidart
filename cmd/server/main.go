package main

import (
	"context"
	"log"

	"github.com/pahari47/bidart/internal/config"
	"github.com/pahari47/bidart/internal/database"
	"github.com/pahari47/bidart/internal/router"
)

// entry point of the server
func main() {
	cfg := config.LoadConfig()

	client, err := database.ConnectDb(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Error connecting to database", err)
	}

	defer client.Disconnect(context.Background())

	db := client.Database(cfg.DbName)

	log.Println("Connected to database:", db.Name())

	r := router.SetupRouter(db)
	log.Println("running server on port", cfg.Port)

	r.Run(":" + cfg.Port)
}
