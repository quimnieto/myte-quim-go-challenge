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

func (r *Repository) FindAll() ([]Product, error) {
	var entities []ProductEntity
	if err := r.db.Preload("Category").Preload("Variants").Find(&entities).Error; err != nil {
		return nil, err
	}

	products := make([]Product, len(entities))
	for i, entity := range entities {
		products[i] = entity.ToDomain()
	}

	return products, nil
}
