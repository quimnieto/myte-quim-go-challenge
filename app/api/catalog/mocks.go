package catalog

import (
	"context"

	models2 "github.com/mytheresa/go-hiring-challenge/models"
)

// mockRepository implements the Repository interface for testing
type mockRepository struct {
	findByCodeFunc func(ctx context.Context, code string) (*models2.Product, error)
	findAllFunc    func(ctx context.Context, filters FilterParams) ([]models2.Product, int, error)
}

func (m *mockRepository) FindByCode(ctx context.Context, code string) (*models2.Product, error) {
	if m.findByCodeFunc != nil {
		return m.findByCodeFunc(ctx, code)
	}
	return nil, nil
}

func (m *mockRepository) FindAll(ctx context.Context, filters FilterParams) ([]models2.Product, int, error) {
	if m.findAllFunc != nil {
		return m.findAllFunc(ctx, filters)
	}
	return nil, 0, nil
}

// mockCategoryService implements the categoryService interface for testing
type mockCategoryService struct {
	getFunc       func(ctx context.Context, id uint) (*models2.Category, error)
	getByCodeFunc func(ctx context.Context, code string) (*models2.Category, error)
}

func (m *mockCategoryService) Get(ctx context.Context, id uint) (*models2.Category, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockCategoryService) GetByCode(ctx context.Context, code string) (*models2.Category, error) {
	if m.getByCodeFunc != nil {
		return m.getByCodeFunc(ctx, code)
	}
	return nil, nil
}
