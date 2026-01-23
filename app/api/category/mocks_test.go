package category

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/app/models"
)

type mockRepository struct {
	findFunc       func(ctx context.Context, id uint) (*models.Category, error)
	findByCodeFunc func(ctx context.Context, code string) (*models.Category, error)
	findAllFunc    func(ctx context.Context) ([]models.Category, error)
}

func (m *mockRepository) Find(ctx context.Context, id uint) (*models.Category, error) {
	if m.findFunc != nil {
		return m.findFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockRepository) FindByCode(ctx context.Context, code string) (*models.Category, error) {
	if m.findByCodeFunc != nil {
		return m.findByCodeFunc(ctx, code)
	}
	return nil, nil
}

func (m *mockRepository) FindAll(ctx context.Context) ([]models.Category, error) {
	if m.findAllFunc != nil {
		return m.findAllFunc(ctx)
	}
	return nil, nil
}
