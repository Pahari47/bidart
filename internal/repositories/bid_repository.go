package repositories

import (
	"context"

	"github.com/pahari47/bidart/internal/models"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type BidRepository struct {
	collection *mongo.Collection
}

func NewBidRepository(db *mongo.Database) *BidRepository {
	return &BidRepository{
		collection: db.Collection("bids"),
	}
}

func (r *BidRepository) Create(ctx context.Context, bid *models.Bid) error {
	_, err := r.collection.InsertOne(ctx, bid)

	return err
}