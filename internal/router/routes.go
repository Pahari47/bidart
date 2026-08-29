package router

import (
	"github.com/gin-gonic/gin"
)

func registerRoutes(r *gin.Engine, h *Handlers) {
	r.POST("/users", h.User.CreateUser)
	r.POST("/arts", h.Art.CreateArt)
}
