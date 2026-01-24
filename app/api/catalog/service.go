package catalog

import (
	"context"

	models2 "github.com/mytheresa/go-hiring-challenge/models"
)

type categoryService interface {
	Get(ctx context.Context, id uint) (*models2.Category, error)
	GetByCode(ctx context.Context, code string) (*models2.Category, error)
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

func (s *Service) GetAll(ctx context.Context, filters FilterParams) (ProductListResponse, error) {
	voidResponse := ProductListResponse{Products: []ProductResponse{}, Total: 0}

	filters, ok, err := s.prepareFilters(ctx, filters)
	if err != nil || !ok {
		return voidResponse, err
	}

	products, total, err := s.r.FindAll(ctx, filters)
	if err != nil {
		return voidResponse, err
	}

	if err := s.enrichProducts(ctx, products); err != nil {
		return voidResponse, err
	}

	return s.toResponse(products, total), nil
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

func (s *Service) enrichProduct(ctx context.Context, p *models2.Product) error {
	cat, err := s.cs.Get(ctx, p.CategoryID)
	if err != nil {
		return err
	}
	p.Category = cat
	return nil
}

func (s *Service) enrichProducts(ctx context.Context, products []models2.Product) error {
	for i := range products {
		if err := s.enrichProduct(ctx, &products[i]); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) GetByCode(ctx context.Context, code string) (*ProductDetailResponse, error) {
	product, err := s.r.FindByCode(ctx, code)
	if err != nil || product == nil {
		return nil, err
	}

	if err := s.enrichProduct(ctx, product); err != nil {
		return nil, err
	}

	s.applyPriceInheritance(product)

	response := s.toDetailResponse(*product)
	return &response, nil
}

func (s *Service) applyPriceInheritance(p *models2.Product) {
	for i := range p.Variants {
		if p.Variants[i].Price.IsZero() {
			p.Variants[i].Price = p.Price
		}
	}
}

func (s *Service) toResponse(products []models2.Product, total int) ProductListResponse {
	productResponses := make([]ProductResponse, len(products))
	for i, p := range products {
		productResponses[i] = ProductResponse{
			Code:     p.Code,
			Price:    p.Price.String(),
			Category: s.mapCategory(p.Category),
		}
	}
	return ProductListResponse{
		Products: productResponses,
		Total:    total,
	}
}

func (s *Service) toDetailResponse(p models2.Product) ProductDetailResponse {
	variantResponses := make([]VariantResponse, len(p.Variants))
	for i, v := range p.Variants {
		variantResponses[i] = VariantResponse{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: v.Price.String(),
		}
	}

	return ProductDetailResponse{
		Code:     p.Code,
		Price:    p.Price.String(),
		Category: s.mapCategory(p.Category),
		Variants: variantResponses,
	}
}

func (s *Service) mapCategory(c *models2.Category) *CategoryResponse {
	if c == nil {
		return nil
	}
	return &CategoryResponse{
		Code: c.Code,
		Name: c.Name,
	}
}
