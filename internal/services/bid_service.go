package services

import (
	"context"
	"time"

	"github.com/pahari47/bidart/internal/models"
	"github.com/pahari47/bidart/internal/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type BidService struct {
	BidRepository *repositories.BidRepository
}

func NewBidService(bidRepository *repositories.BidRepository) *BidService {
	return &BidService{
		BidRepository: bidRepository,
	}
}

type CreateBidInput struct {
	ArtId string
	UserId string
	Amount int
}

func (s *BidService) CreateBid(ctx context.Context, input CreateBidInput) (*models.Bid, error) {
	bid := &models.Bid{
		Id: bson.NewObjectID().Hex(),
		ArtId: input.ArtId,
		UserId: input.UserId,
		Amount: input.Amount,
		CreatedAt: time.Now(),
	}
	err := s.BidRepository.Create(ctx, bid)
	if err != nil {
		return nil, err
	}
	return bid, nil
}

func (s *BidService) GetAllByArtId(ctx context.Context, artId string) ([]*models.Bid, error) {
	bids, err := s.BidRepository.GetAllByArtId(ctx, artId)
	if err != nil {
		return nil, err
	}
	return bids, nil
}