package catalog

import "github.com/mytheresa/go-hiring-challenge/app/api/category"

type repository interface {
	FindAll(filters FilterParams) ([]Product, int, error)
	FindByCode(code string) (*Product, error)
}

type categoryService interface {
	Get(id uint) (*category.Category, error)
	GetByCode(code string) (*category.Category, error)
}

type Service struct {
	repository      repository
	categoryService categoryService
}

func NewService(r repository, cs categoryService) *Service {
	return &Service{
		repository:      r,
		categoryService: cs,
	}
}

func (s *Service) GetAll(filters FilterParams) ([]Product, int, error) {
	if filters.Category != "" {
		cat, err := s.categoryService.GetByCode(filters.Category)
		if err != nil {
			return nil, 0, err
		}
		if cat == nil {
			return []Product{}, 0, nil
		}
		filters.CategoryID = cat.ID
	}

	products, total, err := s.repository.FindAll(filters)
	if err != nil {
		return nil, 0, err
	}

	for i := range products {
		cat, err := s.categoryService.Get(products[i].CategoryID)
		if err != nil {
			return nil, 0, err
		}
		products[i].Category = cat
	}

	return products, total, nil
}

func (s *Service) GetByCode(code string) (*Product, error) {
	product, err := s.repository.FindByCode(code)
	if err != nil || product == nil {
		return product, err
	}

	cat, err := s.categoryService.Get(product.CategoryID)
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
