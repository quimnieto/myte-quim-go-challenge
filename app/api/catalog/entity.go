package catalog

import "github.com/shopspring/decimal"

type ProductEntity struct {
	ID       uint                 `gorm:"primaryKey"`
	Code     string               `gorm:"uniqueIndex;not null"`
	Price    decimal.Decimal      `gorm:"type:decimal(10,2);not null"`
	Variants []VariantEntity      `gorm:"foreignKey:ProductID"`
}

func (ProductEntity) TableName() string {
	return "products"
}

type VariantEntity struct {
	ID        uint            `gorm:"primaryKey"`
	ProductID uint            `gorm:"not null"`
	Name      string          `gorm:"not null"`
	SKU       string          `gorm:"uniqueIndex;not null"`
	Price     decimal.Decimal `gorm:"type:decimal(10,2);null"`
}

func (VariantEntity) TableName() string {
	return "product_variants"
}

func (e *ProductEntity) ToDomain() Product {
	variants := make([]Variant, len(e.Variants))
	for i, v := range e.Variants {
		variants[i] = v.ToDomain()
	}

	return Product{
		ID:       e.ID,
		Code:     e.Code,
		Price:    e.Price,
		Variants: variants,
	}
}

func (e *VariantEntity) ToDomain() Variant {
	return Variant{
		ID:        e.ID,
		ProductID: e.ProductID,
		Name:      e.Name,
		SKU:       e.SKU,
		Price:     e.Price,
	}
}
