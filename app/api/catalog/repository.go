package catalog

import (
	"errors"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	if db == nil {
		panic("database connection cannot be nil")
	}
	return &Repository{
		db: db,
	}
}

// FindAll Here we could use a criteria pattern to make the query more flexible
func (r *Repository) FindAll(filters FilterParams) ([]Product, int, error) {
	var entities []ProductEntity
	var total int64

	query := r.db.Model(&ProductEntity{})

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
		Find(&entities).Error; err != nil {
		return nil, 0, err
	}

	products := make([]Product, len(entities))
	for i, entity := range entities {
		products[i] = entity.ToDomain()
	}

	return products, int(total), nil
}

func (r *Repository) FindByCode(code string) (*Product, error) {
	var entity ProductEntity

	if err := r.db.Preload("Variants").
		Where("code = ?", code).
		First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	product := entity.ToDomain()
	return &product, nil
}
