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
	DbName string
	JwtSecret string
	R2AccountID string
	R2AccessKey string
	R2SecretKey string
	R2Bucket string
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
		DbName: os.Getenv("DB_NAME"),
		JwtSecret: os.Getenv("JWT_SECRET"),
		R2AccountID: os.Getenv("R2_ACCOUNT_ID"),
		R2AccessKey: os.Getenv("R2_ACCESS_KEY"),
		R2SecretKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2Bucket: os.Getenv("R2_BUCKET_NAME"),
	}

	if config.Port == "" || config.DatabaseURL == "" || config.DbName == "" || config.R2AccountID == "" || config.R2AccessKey == "" || config.R2SecretKey == "" || config.R2Bucket == "" {
		log.Fatal("PORT or DATABASE_URL or DB_NAME or R2_ACCOUNT_ID or R2_ACCESS_KEY or R2_SECRET_ACCESS_KEY or R2_BUCKET_NAME is not set")
	}

	return config
}