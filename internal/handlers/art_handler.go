package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pahari47/bidart/internal/services"
)

type ArtHandler struct {
	artService *services.ArtService
}

func NewArtHandler(artService *services.ArtService) *ArtHandler {
	return &ArtHandler{
		artService: artService,
	}
}

type CreateArtRequest struct {
	UserId string `json:"userId"`
	Title string `json:"title"`
	Description string `json:"description"`
	ImageUrl string `json:"imageUrl"`
}

func (h *ArtHandler) CreateArt(c *gin.Context) {
	var req CreateArtRequest

	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// userId := c.MustGet("userId").(string) for prod

	art, err := h.artService.CreateArt(
		c.Request.Context(),
		services.CreateArtInput{
			UserId: req.UserId,
			Title: req.Title,
			Description: req.Description,
			ImageUrl: req.ImageUrl,
		},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create art",
		})
		return
	}

	c.JSON(http.StatusCreated, art)

}