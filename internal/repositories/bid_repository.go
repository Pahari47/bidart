package repositories

import (
	"context"

	"github.com/pahari47/bidart/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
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

func (r *BidRepository) GetAllByArtId(ctx context.Context, artId string) ([]*models.Bid, error) {
	opts := options.Find().SetSort(bson.D{{Key: "amount", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"artId": artId}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	bids := []*models.Bid{}
	for cursor.Next(ctx) {
		var bid models.Bid
		if err := cursor.Decode(&bid); err != nil {
			return nil, err
		}
		bids = append(bids, &bid)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return bids, nil
}