package catalog

import (
	"context"
	"errors"

	"github.com/mytheresa/go-hiring-challenge/app/models"
	"gorm.io/gorm"
)

type Repository interface {
	FindAll(ctx context.Context, filters FilterParams) ([]models.Product, int, error)
	FindByCode(ctx context.Context, code string) (*models.Product, error)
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

// FindAll Here we could use a criteria pattern to make the query more flexible
func (r *baseRepository) FindAll(ctx context.Context, filters FilterParams) ([]models.Product, int, error) {
	var products []models.Product
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Product{})

	if filters.CategoryID != 0 {
		query = query.Where("products.category_id = ?", filters.CategoryID)
	}

	if filters.PriceLessThan != "" {
		query = query.Where("products.price < ?", filters.PriceLessThan)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Variants").
		Offset(filters.Offset).
		Limit(filters.Limit).
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, int(total), nil
}

func (r *baseRepository) FindByCode(ctx context.Context, code string) (*models.Product, error) {
	var product models.Product

	if err := r.db.WithContext(ctx).Preload("Variants").
		Where("code = ?", code).
		First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &product, nil
}
