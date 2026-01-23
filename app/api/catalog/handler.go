package catalog

import (
	"encoding/json"
	"log"
	"net/http"
)

type Response struct {
	Products []ProductResponse `json:"products"`
	Total    int               `json:"total"`
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ProductResponse struct {
	Code     string            `json:"code"`
	Price    string            `json:"price"`
	Category *CategoryResponse `json:"category,omitempty"`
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

type service interface {
	GetAll(filters FilterParams) ([]Product, int, error)
	GetByCode(code string) (*Product, error)
}

type Handler struct {
	service service
}

func NewHandler(s service) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := ParsePaginationParams(
		r.URL.Query().Get("offset"),
		r.URL.Query().Get("limit"),
	)

	filters := FilterParams{
		Offset:        params.Offset,
		Limit:         params.Limit,
		Category:      r.URL.Query().Get("category"),
		PriceLessThan: r.URL.Query().Get("price_less_than"),
	}

	products, total, err := h.service.GetAll(filters)
	if err != nil {
		log.Printf("error fetching products: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := Response{
		Products: h.toResponse(products),
		Total:    total,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("error encoding response: %v", err)
		return
	}
}

func (h *Handler) toResponse(products []Product) []ProductResponse {
	result := make([]ProductResponse, len(products))
	for i, p := range products {
		var category *CategoryResponse
		if p.Category != nil {
			category = &CategoryResponse{
				Code: p.Category.Code,
				Name: p.Category.Name,
			}
		}

		result[i] = ProductResponse{
			Code:     p.Code,
			Price:    p.Price.String(),
			Category: category,
		}
	}
	return result
}

func (h *Handler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	code := r.PathValue("code")
	if code == "" {
		http.Error(w, "product code is required", http.StatusBadRequest)
		return
	}

	product, err := h.service.GetByCode(code)
	if err != nil {
		log.Printf("error fetching product: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if product == nil {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	response := h.toDetailResponse(*product)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("error encoding response: %v", err)
		return
	}
}

func (h *Handler) toDetailResponse(p Product) ProductDetailResponse {
	var category *CategoryResponse
	if p.Category != nil {
		category = &CategoryResponse{
			Code: p.Category.Code,
			Name: p.Category.Name,
		}
	}

	variants := make([]VariantResponse, len(p.Variants))
	for i, v := range p.Variants {
		variants[i] = VariantResponse{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: v.Price.String(),
		}
	}

	return ProductDetailResponse{
		Code:     p.Code,
		Price:    p.Price.String(),
		Category: category,
		Variants: variants,
	}
}
