package catalog

import (
	"encoding/json"
	"log"
	"net/http"
)

type Response struct {
	Products []ProductResponse `json:"products"`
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

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	products, err := h.service.FindAll()
	if err != nil {
		log.Printf("error fetching products: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := Response{
		Products: h.toResponse(products),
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
