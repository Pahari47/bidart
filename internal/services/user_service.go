package services

import (
	"context"
	"time"

	"github.com/pahari47/bidart/internal/models"
	"github.com/pahari47/bidart/internal/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// UserService is the service for the user model
type UserService struct {
	repository *repositories.UserRepository
}

// NewUserService creates a new user service
func NewUserService(repository *repositories.UserRepository) *UserService {
	return &UserService{
		repository: repository,
	}
}

type CreateUserInput struct {
	Name string
	Email string
	PasswordHash string
}

// Create creates a new user and return the user for make it mongo collection to repository
func (s *UserService) Create(ctx context.Context, input CreateUserInput) (*models.User, error) {
	user := &models.User{
		Id: bson.NewObjectID().Hex(),
		Name: input.Name,
		Email: input.Email,
		PasswordHash: input.PasswordHash,
		CreatedAt: time.Now(),
	}

	err := s.repository.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}