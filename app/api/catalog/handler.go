package catalog

import (
	"encoding/json"
	"log"
	"net/http"
)

type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{
		s: s,
	}
}

func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	pagination := ParsePaginationParams(
		r.URL.Query().Get("offset"),
		r.URL.Query().Get("limit"),
	)

	filters := FilterParams{
		Offset:        pagination.Offset,
		Limit:         pagination.Limit,
		Category:      r.URL.Query().Get("category"),
		PriceLessThan: r.URL.Query().Get("price_less_than"),
	}

	response, err := h.s.GetAll(r.Context(), filters)
	if err != nil {
		log.Printf("error fetching products: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("error encoding response: %v", err)
		return
	}
}

func (h *Handler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	code := r.PathValue("code")
	if code == "" {
		http.Error(w, "product code is required", http.StatusBadRequest)
		return
	}

	response, err := h.s.GetByCode(r.Context(), code)
	if err != nil {
		log.Printf("error fetching product: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if response == nil {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("error encoding response: %v", err)
		return
	}
}
