package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pahari47/bidart/internal/services"
	"github.com/pahari47/bidart/internal/storage"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ArtHandler struct {
	artService *services.ArtService
	r2 *storage.R2Storage
}

func NewArtHandler(artService *services.ArtService, r2 *storage.R2Storage) *ArtHandler {
	return &ArtHandler{
		artService: artService,
		r2: r2,
	}
}

type CreateArtRequest struct {
	Title string `json:"title"`
	Description string `json:"description"`
	ContentType string `json:"contentType"`
	BidRank *int `json:"bidRank,omitempty"`
	Price *int `json:"price,omitempty"`
}

func (h *ArtHandler) CreateArt(c *gin.Context) {
	var req CreateArtRequest

	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "invalid request body",
		})
		return
	}

	userId := c.MustGet("userId").(string)

	key := fmt.Sprintf(
		"users/%s/arts/%s.jpg",
		userId,
		bson.NewObjectID().Hex(),
	)

	uploadURL, err := h.r2.CreateUploadURL(
		c.Request.Context(),
		key,
		req.ContentType,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create upload URL",
		})
		return
	}

	art, err := h.artService.CreateArt(
		c.Request.Context(),
		services.CreateArtInput{
			UserId: userId,
			Title: req.Title,
			Description: req.Description,
			Key: key,
			BidRank: req.BidRank,
			Price: req.Price,
		},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create art",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"art": art,
		"uploadUrl": uploadURL,
	})

}

func (h *ArtHandler) GetArtById(c *gin.Context) {
	artId := c.Param("artId")
	art, err := h.artService.GetArtById(c.Request.Context(), artId)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "art not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get art by id",
		})
		return
	}

	item := gin.H{
		"id": art.Id,
		"userId": art.UserId,
		"title": art.Title,
		"description": art.Description,
		"key": art.Key,
		"bidRank": art.BidRank,
		"price": art.Price,
		"createdAt": art.CreatedAt,
	}

	if art.Key != "" {
		imageURL, err := h.r2.CreateDownloadURL(c.Request.Context(), art.Key)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to create image URL",
			})
			return
		}
		item["imageUrl"] = imageURL
	}

	c.JSON(http.StatusOK, gin.H{
		"art": item,
	})
}

func (h *ArtHandler) GetAllArts(c *gin.Context) {
	arts, err := h.artService.GetAllArts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get all arts",
		})
		return
	}

	items := make([]gin.H, 0, len(arts))
	for _, art := range arts {
		item := gin.H{
			"id":          art.Id,
			"userId":      art.UserId,
			"title":       art.Title,
			"description": art.Description,
			"key":         art.Key,
			"bidRank":     art.BidRank,
			"price":       art.Price,
			"createdAt":   art.CreatedAt,
		}

		if art.Key != "" {
			imageURL, err := h.r2.CreateDownloadURL(c.Request.Context(), art.Key)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "failed to create image URL",
				})
				return
			}
			item["imageUrl"] = imageURL
		}

		items = append(items, item)
	}

	c.JSON(http.StatusOK, gin.H{
		"arts": items,
	})
}