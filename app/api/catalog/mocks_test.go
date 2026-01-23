package catalog

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/app/api/category"
)

// mockRepository implements the Repository interface for testing
type mockRepository struct {
	findByCodeFunc func(ctx context.Context, code string) (*Product, error)
	findAllFunc    func(ctx context.Context, filters FilterParams) ([]Product, int, error)
}

func (m *mockRepository) FindByCode(ctx context.Context, code string) (*Product, error) {
	if m.findByCodeFunc != nil {
		return m.findByCodeFunc(ctx, code)
	}
	return nil, nil
}

func (m *mockRepository) FindAll(ctx context.Context, filters FilterParams) ([]Product, int, error) {
	if m.findAllFunc != nil {
		return m.findAllFunc(ctx, filters)
	}
	return nil, 0, nil
}

// mockCategoryService implements the categoryService interface for testing
type mockCategoryService struct {
	getFunc       func(ctx context.Context, id uint) (*category.Category, error)
	getByCodeFunc func(ctx context.Context, code string) (*category.Category, error)
}

func (m *mockCategoryService) Get(ctx context.Context, id uint) (*category.Category, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockCategoryService) GetByCode(ctx context.Context, code string) (*category.Category, error) {
	if m.getByCodeFunc != nil {
		return m.getByCodeFunc(ctx, code)
	}
	return nil, nil
}
