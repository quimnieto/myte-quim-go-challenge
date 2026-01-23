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

func (s *Service) GetAll(ctx context.Context) (CategoryListResponse, error) {
	catList, err := s.repository.FindAll(ctx)
	if err != nil || catList == nil {
		return CategoryListResponse{}, err
	}

	return s.toResponse(catList), nil
}

func (s *Service) toResponse(categories []models.Category) CategoryListResponse {
	categoryResponses := make([]CategoryResponse, len(categories))
	for i, c := range categories {
		categoryResponses[i] = CategoryResponse{
			Code: c.Code,
			Name: c.Name,
		}
	}
	return CategoryListResponse{
		Categories: categoryResponses,
	}
}
