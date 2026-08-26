package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config struct of the application
type Config struct {
	Port string
	DatabaseURL string
}

// LoadConfig function to load the configuration from the .env file
func LoadConfig() Config{
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config := Config{
		Port: os.Getenv("PORT"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	if config.Port == "" || config.DatabaseURL == "" {
		log.Fatal("PORT or DATABASE_URL is not set")
	}

	return config
}