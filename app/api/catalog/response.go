package catalog

type ProductListResponse struct {
	Products []ProductResponse `json:"products"`
	Total    int               `json:"total"`
}

type ProductResponse struct {
	Code     string            `json:"code"`
	Price    string            `json:"price"`
	Category *CategoryResponse `json:"category,omitempty"`
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type VariantResponse struct {
	Name  string `json:"name"`
	SKU   string `json:"sku"`
	Price string `json:"price"`
}

type ProductDetailResponse struct {
	Code     string            `json:"code"`
	Price    string            `json:"price"`
	Category *CategoryResponse `json:"category,omitempty"`
	Variants []VariantResponse `json:"variants"`
}
