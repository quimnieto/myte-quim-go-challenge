package category

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/app/models"
)

type Category = models.Category

type Service struct {
	repository Repository
}

func NewService(r Repository) *Service {
	return &Service{
		repository: r,
	}
}

func (s *Service) Get(ctx context.Context, id uint) (*models.Category, error) {
	cat, err := s.repository.Find(ctx, id)
	if err != nil || cat == nil {
		return cat, err
	}

	return cat, nil
}

func (s *Service) GetByCode(ctx context.Context, code string) (*models.Category, error) {
	cat, err := s.repository.FindByCode(ctx, code)
	if err != nil || cat == nil {
		return cat, err
	}

	return cat, nil
}
