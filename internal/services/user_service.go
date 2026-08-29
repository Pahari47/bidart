package services

import (
	"context"
	"time"

	"github.com/pahari47/bidart/internal/models"
	"github.com/pahari47/bidart/internal/repositories"
	"github.com/pahari47/bidart/internal/utils"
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
	Password string
}

// Create creates a new user and return the user for make it mongo collection to repository
func (s *UserService) Create(ctx context.Context, input CreateUserInput) (*models.User, error) {
	passwordHash, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}
	user := &models.User{
		Id: bson.NewObjectID().Hex(),
		Name: input.Name,
		Email: input.Email,
		PasswordHash: passwordHash,
		CreatedAt: time.Now(),
	}

	err = s.repository.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}