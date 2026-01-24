package catalog

type FilterParams struct {
	Offset        int
	Limit         int
	Category      string
	CategoryID    uint
	PriceLessThan string
}
