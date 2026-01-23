package category

import (
	"context"
	"fmt"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/app/models"
)

type Category = models.Category

var ErrDuplicateCode = api.ErrDuplicateCode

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

	s.cacheOne(ctx, c)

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

	s.cacheOne(ctx, c)

	return c, nil
}

func (s *Service) cacheOne(ctx context.Context, c *models.Category) {
	if s.cache == nil || c == nil {
		return
	}
	_ = s.cache.Set(ctx, fmt.Sprintf("category:id:%d", c.ID), c)
	_ = s.cache.Set(ctx, fmt.Sprintf("category:code:%s", c.Code), c)
}

func (s *Service) GetAll(ctx context.Context) (CategoryListResponse, error) {
	catList, err := s.repository.FindAll(ctx)
	if err != nil || catList == nil {
		return CategoryListResponse{}, err
	}

	return s.toResponse(catList), nil
}

func (s *Service) Save(ctx context.Context, request CreateCategoryRequest) error {
	category, err := models.NewCategory(request.Code, request.Name)
	if err != nil {
		return err
	}

	err = s.repository.Create(ctx, category)
	if err != nil {
		return err
	}
	return nil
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
