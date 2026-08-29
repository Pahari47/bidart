package repositories

import (
	"context"

	"github.com/pahari47/bidart/internal/models"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ArtRepository struct {
	collection *mongo.Collection
}

func NewArtRepository(db *mongo.Database) *ArtRepository {
	return &ArtRepository{
		collection: db.Collection("arts"),
	}
}

func (r *ArtRepository) Create(ctx context.Context, art *models.Art) error {
	_, err := r.collection.InsertOne(ctx, art)

	return err
}