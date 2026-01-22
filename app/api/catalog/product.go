package catalog

import (
	"github.com/mytheresa/go-hiring-challenge/app/api/category"
	"github.com/shopspring/decimal"
)

type Product struct {
	ID         uint
	Code       string
	Price      decimal.Decimal
	CategoryID uint
	Category   *category.Category
	Variants   []Variant
}

type Variant struct {
	ID        uint
	ProductID uint
	Name      string
	SKU       string
	Price     decimal.Decimal
}
