package category

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/app/models"
)

type mockRepository struct {
	findFunc       func(ctx context.Context, id uint) (*models.Category, error)
	findByCodeFunc func(ctx context.Context, code string) (*models.Category, error)
	findAllFunc    func(ctx context.Context) ([]models.Category, error)
	createFunc     func(ctx context.Context, category *models.Category) error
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

func (m *mockRepository) Create(ctx context.Context, category *models.Category) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, category)
	}
	return nil
}

type mockCache struct {
	getFunc    func(ctx context.Context, key string, val interface{}) (bool, error)
	setFunc    func(ctx context.Context, key string, val interface{}) error
	deleteFunc func(ctx context.Context, key string) error
}

func (m *mockCache) Get(ctx context.Context, key string, val interface{}) (bool, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, key, val)
	}
	return false, nil
}

func (m *mockCache) Set(ctx context.Context, key string, val interface{}) error {
	if m.setFunc != nil {
		return m.setFunc(ctx, key, val)
	}
	return nil
}

func (m *mockCache) Delete(ctx context.Context, key string) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, key)
	}
	return nil
}
