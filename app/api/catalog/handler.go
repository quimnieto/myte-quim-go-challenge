package catalog

import (
	"encoding/json"
	"log"
	"net/http"
)

type Response struct {
	Products []ProductResponse `json:"products"`
}

type ProductResponse struct {
	Code  string `json:"code"`
	Price string `json:"price"`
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
		result[i] = ProductResponse{
			Code:  p.Code,
			Price: p.Price.String(),
		}
	}
	return result
}
