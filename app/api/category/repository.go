package category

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

func (r *Repository) Find(id uint) (*Category, error) {
	var entity CategoryEntity

	if err := r.db.Where("id = ?", id).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	category := entity.ToDomain()
	return &category, nil
}

func (r *Repository) FindByCode(code string) (*Category, error) {
	var entity CategoryEntity

	if err := r.db.Where("code = ?", code).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	category := entity.ToDomain()
	return &category, nil
}
