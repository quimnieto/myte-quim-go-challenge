package catalog

import (
	"log"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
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

	res, err := h.s.GetAll(r.Context(), filters)
	if err != nil {
		log.Printf("error fetching products: %v", err)
		api.ErrorResponse(w, http.StatusInternalServerError, "internal server error")
		return
	}

	api.OKResponse(w, res)
}

func (h *Handler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "product code is required")
		return
	}

	res, err := h.s.GetByCode(r.Context(), code)
	if err != nil {
		log.Printf("error fetching product: %v", err)
		api.ErrorResponse(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if res == nil {
		api.ErrorResponse(w, http.StatusNotFound, "product not found")
		return
	}

	api.OKResponse(w, res)
}