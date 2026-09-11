package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pahari47/bidart/internal/services"
)

type BidHandler struct {
	bidService *services.BidService
}

func NewBidHandler(bidService *services.BidService) *BidHandler {
	return &BidHandler{
		bidService: bidService,
	}
}

type CreateBidRequest struct {
	Amount int `json:"amount"`
}

func (h *BidHandler) CreateBid(c *gin.Context) {
	var req CreateBidRequest

	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "invalid request body",
		})
		return
	}

	artId := c.Param("artId")
	userId := c.MustGet("userId").(string)

	bid, err := h.bidService.CreateBid(
		c.Request.Context(),
		services.CreateBidInput{
			ArtId: artId,
			UserId: userId,
			Amount: req.Amount,
		},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create bid",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"bid": bid,
	})
}

func (h *BidHandler) GetAllByArtId(c *gin.Context) {
	artId := c.Param("artId")
	bids, err := h.bidService.GetAllByArtId(c.Request.Context(), artId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get all bids by art id",
		})
		return
	}
	items := make([]gin.H, 0, len(bids))
	for _, bid := range bids {
		item := gin.H{
			"id": bid.Id,
			"userId": bid.UserId,
			"amount": bid.Amount,
			"createdAt": bid.CreatedAt,
		}
		items = append(items, item)
	}

	c.JSON(http.StatusOK, gin.H{
		"bids": items,
	})
}