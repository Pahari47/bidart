package repositories

import (
	"context"

	"github.com/pahari47/bidart/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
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

func (r *ArtRepository) GetAll(ctx context.Context) ([]*models.Art, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	arts := []*models.Art{}
	for cursor.Next(ctx) {
		var art models.Art
		if err := cursor.Decode(&art); err != nil {
			return nil, err
		}
		arts = append(arts, &art)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return arts, nil
}