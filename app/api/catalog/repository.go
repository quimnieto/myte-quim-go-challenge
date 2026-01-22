package catalog

import (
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

func (r *Repository) FindAll(filters FilterParams) ([]Product, int, error) {
	var entities []ProductEntity
	var total int64

	query := r.db.Model(&ProductEntity{})

	if filters.Category != "" {
		query = query.Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.code = ?", filters.Category)
	}

	if filters.PriceLessThan != "" {
		query = query.Where("products.price < ?", filters.PriceLessThan)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Category").Preload("Variants").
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
