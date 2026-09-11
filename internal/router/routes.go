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
	r.POST("/art", auth, h.Art.CreateArt)
	r.GET("/arts", h.Art.GetAllArts)
	r.GET("/arts/:artId", h.Art.GetArtById)
	r.POST("/arts/:artId/bid", auth, h.Bid.CreateBid)
	r.GET("/arts/:artId/bids", h.Bid.GetAllByArtId)
}
