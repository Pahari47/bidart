package router

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/pahari47/bidart/internal/handlers"
	"github.com/pahari47/bidart/internal/middleware"
	"github.com/pahari47/bidart/internal/repositories"
	"github.com/pahari47/bidart/internal/services"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Handlers holds all HTTP handlers
type Handlers struct {
	User *handlers.UserHandler
	Art *handlers.ArtHandler
}

// SetupRouter wires dependencies and registers routes
func SetupRouter(db *mongo.Database) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "OK"})
	})

	h := wireHandlers(db)
	registerRoutes(r, h)

	return r
}

func wireHandlers(db *mongo.Database) *Handlers {
	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo, os.Getenv("JWT_SECRET"))

	artRepo := repositories.NewArtRepository(db)
	artService := services.NewArtService(artRepo)

	return &Handlers{
		User: handlers.NewUserHandler(userService),
		Art:  handlers.NewArtHandler(artService),
	}
}