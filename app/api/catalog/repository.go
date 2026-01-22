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

func (r *Repository) FindAll(offset, limit int) ([]Product, int, error) {
	var entities []ProductEntity
	var total int64

	if err := r.db.Model(&ProductEntity{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.Preload("Category").Preload("Variants").
		Offset(offset).
		Limit(limit).
		Find(&entities).Error; err != nil {
		return nil, 0, err
	}

	products := make([]Product, len(entities))
	for i, entity := range entities {
		products[i] = entity.ToDomain()
	}

	return products, int(total), nil
}
