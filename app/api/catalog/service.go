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

func (s *Service) GetAll(ctx context.Context, filters FilterParams) (*ProductListResponse, error) {
	filters, ok, err := s.prepareFilters(ctx, filters)
	if err != nil || !ok {
		return &ProductListResponse{Products: []ProductResponse{}, Total: 0}, err
	}

	products, total, err := s.r.FindAll(ctx, filters)
	if err != nil {
		return nil, err
	}

	if err := s.enrichProducts(ctx, products); err != nil {
		return nil, err
	}

	return &ProductListResponse{
		Products: s.toResponse(products),
		Total:    total,
	}, nil
}

func (s *Service) prepareFilters(ctx context.Context, filters FilterParams) (FilterParams, bool, error) {
	if filters.Category == "" {
		return filters, true, nil
	}

	cat, err := s.cs.GetByCode(ctx, filters.Category)
	if err != nil {
		return filters, false, err
	}
	if cat == nil {
		return filters, false, nil
	}

	filters.CategoryID = cat.ID
	return filters, true, nil
}

func (s *Service) enrichProducts(ctx context.Context, products []models.Product) error {
	for i := range products {
		cat, err := s.cs.Get(ctx, products[i].CategoryID)
		if err != nil {
			return err
		}
		products[i].Category = cat
	}
	return nil
}

func (s *Service) GetByCode(ctx context.Context, code string) (*ProductDetailResponse, error) {
	product, err := s.r.FindByCode(ctx, code)
	if err != nil || product == nil {
		return nil, err
	}

	if err := s.enrichProducts(ctx, []models.Product{*product}); err != nil {
		return nil, err
	}

	s.applyPriceInheritance(product)

	response := s.toDetailResponse(*product)
	return &response, nil
}

func (s *Service) applyPriceInheritance(p *models.Product) {
	for i := range p.Variants {
		if p.Variants[i].Price.IsZero() {
			p.Variants[i].Price = p.Price
		}
	}
}

func (s *Service) toResponse(products []models.Product) []ProductResponse {
	result := make([]ProductResponse, len(products))
	for i, p := range products {
		result[i] = ProductResponse{
			Code:     p.Code,
			Price:    p.Price.String(),
			Category: s.mapCategory(p.Category),
		}
	}
	return result
}

func (s *Service) toDetailResponse(p models.Product) ProductDetailResponse {
	variants := make([]VariantResponse, len(p.Variants))
	for i, v := range p.Variants {
		variants[i] = VariantResponse{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: v.Price.String(),
		}
	}

	return ProductDetailResponse{
		Code:     p.Code,
		Price:    p.Price.String(),
		Category: s.mapCategory(p.Category),
		Variants: variants,
	}
}

func (s *Service) mapCategory(c *models.Category) *CategoryResponse {
	if c == nil {
		return nil
	}
	return &CategoryResponse{
		Code: c.Code,
		Name: c.Name,
	}
}
