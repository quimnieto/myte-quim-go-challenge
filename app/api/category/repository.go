package category

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type Repository interface {
	Find(ctx context.Context, id uint) (*Category, error)
	FindByCode(ctx context.Context, code string) (*Category, error)
}

type baseRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	if db == nil {
		panic("database connection cannot be nil")
	}
	return &baseRepository{
		db: db,
	}
}

func (r *baseRepository) Find(ctx context.Context, id uint) (*Category, error) {
	var entity CategoryEntity

	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	category := entity.ToDomain()
	return &category, nil
}

func (r *baseRepository) FindByCode(ctx context.Context, code string) (*Category, error) {
	var entity CategoryEntity

	if err := r.db.WithContext(ctx).Where("code = ?", code).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	category := entity.ToDomain()
	return &category, nil
}
