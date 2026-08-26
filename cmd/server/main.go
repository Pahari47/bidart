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

	db, err := database.ConnectDb(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Error connecting to database", err)
	}

	defer db.Close()

	err = db.Ping(context.Background())
	if err != nil {
		log.Fatal("Error pinging database", err)
	}

	log.Println("Connected to database")

	r := router.SetupRouter()
	log.Println("running server on port", cfg.Port)

	r.Run(":" + cfg.Port)
}