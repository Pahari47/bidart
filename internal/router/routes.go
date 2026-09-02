package router

import (
	"github.com/gin-gonic/gin"
)

func registerRoutes(r *gin.Engine, h *Handlers) {
	r.POST("/signup", h.User.SignUp)
	r.POST("/signin", h.User.Login)
	r.POST("/arts", h.Art.CreateArt)
}
