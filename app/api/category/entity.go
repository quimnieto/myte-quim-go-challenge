package category

type CategoryEntity struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
}

func (CategoryEntity) TableName() string {
	return "categories"
}

func (e *CategoryEntity) ToDomain() Category {
	return Category{
		ID:   e.ID,
		Code: e.Code,
		Name: e.Name,
	}
}
