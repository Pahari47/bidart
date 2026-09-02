package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/pahari47/bidart/internal/models"
	"github.com/pahari47/bidart/internal/repositories"
	"github.com/pahari47/bidart/internal/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// UserService is the service for the user model
type UserService struct {
	repository *repositories.UserRepository
	jwtSecret string
}

// NewUserService creates a new user service
func NewUserService(repository *repositories.UserRepository, jwtSecret string) *UserService {
	return &UserService{
		repository: repository,
		jwtSecret: jwtSecret,
	}
}

type SignUpInput struct {
	Name string
	Email string
	Password string
}

type SignInInput struct {
	Email string
	Password string
}

// Create creates a new user and return the user for make it mongo collection to repository
func (s *UserService) SignUp(ctx context.Context, input SignUpInput) (*models.User, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if name == "" || email == "" {
		return nil, errors.New("name and email are required")
	}
	if len(input.Password) < 8 {
		return nil, errors.New("password must be at least 8 characters long")
	}

	existingUser, err := s.repository.FindByEmail(ctx, email)

	if err == nil && existingUser != nil {
		return nil, errors.New("email already in use")
	}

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

func (s *UserService) SignIn(ctx context.Context, input SignInInput) (string, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if email == "" {
		return "", errors.New("email is required")
	}

	existingUser, err := s.repository.FindByEmail(ctx, email)
	
	if err != nil {
		return "", errors.New("invalid email")
	}

	if !utils.ComparePassword(input.Password, existingUser.PasswordHash) {
		return "", errors.New("invalid email or password")
	}

	token, err := utils.GenerateToken(existingUser.Id, s.jwtSecret)
	if err != nil {
		return "", err
	}

	return token, nil
}