package services

import (
	"context"
	"time"

	"github.com/pahari47/bidart/internal/models"
	"github.com/pahari47/bidart/internal/repositories"
)

type ArtService struct {
	artRepository *repositories.ArtRepository
}

func NewArtService(artRepository *repositories.ArtRepository) *ArtService {
	return &ArtService{
		artRepository: artRepository,
	}
}

type CreateArtInput struct {
	UserId string
	Title string
	Description string
	ImageUrl string
}

func (s *ArtService) CreateArt(ctx context.Context, input CreateArtInput) (*models.Art, error) {
	art := &models.Art{
		Id: models.GenerateTimeID(),
		UserId: input.UserId,
		Title: input.Title,
		Description: input.Description,
		ImageUrl: input.ImageUrl,
		CreatedAt: time.Now(),
	}
	err := s.artRepository.Create(ctx, art)
	if err != nil {
		return nil, err
	}
	return art, nil
}
