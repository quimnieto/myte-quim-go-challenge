package category

import (
	"context"
	"fmt"

	"github.com/mytheresa/go-hiring-challenge/app/models"
)

type Service struct {
	repository Repository
	cache      Cache
}

func NewService(r Repository, c Cache) *Service {
	return &Service{
		repository: r,
		cache:      c,
	}
}

func (s *Service) Get(ctx context.Context, id uint) (*models.Category, error) {
	key := fmt.Sprintf("category:id:%d", id)
	var cat models.Category

	if s.cache != nil {
		found, err := s.cache.Get(ctx, key, &cat)
		if err == nil && found {
			return &cat, nil
		}
	}

	c, err := s.repository.Find(ctx, id)
	if err != nil || c == nil {
		return c, err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, key, c)
	}

	return c, nil
}

func (s *Service) GetByCode(ctx context.Context, code string) (*models.Category, error) {
	key := fmt.Sprintf("category:code:%s", code)
	var cat models.Category

	if s.cache != nil {
		found, err := s.cache.Get(ctx, key, &cat)
		if err == nil && found {
			return &cat, nil
		}
	}

	c, err := s.repository.FindByCode(ctx, code)
	if err != nil || c == nil {
		return c, err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, key, c)
	}

	return c, nil
}

func (s *Service) GetAll(ctx context.Context) (CategoryListResponse, error) {
	key := "categories:all"
	var categories []models.Category

	if s.cache != nil {
		found, err := s.cache.Get(ctx, key, &categories)
		if err == nil && found {
			return s.toResponse(categories), nil
		}
	}

	catList, err := s.repository.FindAll(ctx)
	if err != nil || catList == nil {
		return CategoryListResponse{}, err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, key, catList)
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
