package repositories

import (
	"context"

	"github.com/pahari47/bidart/internal/models"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// UserRepository is the repository for the user model
type UserRepository struct {
	collection *mongo.Collection
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{
		collection: db.Collection("users"),
	}
}

// Create creates a new user collection in the db table
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	_, err := r.collection.InsertOne(ctx, user)

	return err
}