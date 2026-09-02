package router

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/pahari47/bidart/internal/middleware"
)

func registerRoutes(r *gin.Engine, h *Handlers) {
	r.POST("/signup", h.User.SignUp)
	r.POST("/signin", h.User.Login)

	auth := middleware.AuthMiddleware(os.Getenv("JWT_SECRET"))
	r.POST("/arts", auth, h.Art.CreateArt)
}
