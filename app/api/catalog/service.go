package catalog

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/app/models"
)

type categoryService interface {
	Get(ctx context.Context, id uint) (*models.Category, error)
	GetByCode(ctx context.Context, code string) (*models.Category, error)
}

type Service struct {
	r  Repository
	cs categoryService
}

func NewService(r Repository, cs categoryService) *Service {
	return &Service{
		r:  r,
		cs: cs,
	}
}

func (s *Service) GetAll(ctx context.Context, filters FilterParams) ([]models.Product, int, error) {
	if filters.Category != "" {
		cat, err := s.cs.GetByCode(ctx, filters.Category)
		if err != nil {
			return nil, 0, err
		}
		if cat == nil {
			return []models.Product{}, 0, nil
		}
		filters.CategoryID = cat.ID
	}

	products, total, err := s.r.FindAll(ctx, filters)
	if err != nil {
		return nil, 0, err
	}

	for i := range products {
		cat, err := s.cs.Get(ctx, products[i].CategoryID)
		if err != nil {
			return nil, 0, err
		}
		products[i].Category = cat
	}

	return products, total, nil
}

func (s *Service) GetByCode(ctx context.Context, code string) (*models.Product, error) {
	product, err := s.r.FindByCode(ctx, code)
	if err != nil || product == nil {
		return product, err
	}

	cat, err := s.cs.Get(ctx, product.CategoryID)
	if err != nil {
		return nil, err
	}
	product.Category = cat

	// Apply price inheritance
	for i := range product.Variants {
		if product.Variants[i].Price.IsZero() {
			product.Variants[i].Price = product.Price
		}
	}

	return product, nil
}
