package category

import (
	"encoding/json"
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
	res, err := h.s.GetAll(r.Context())
	if err != nil {
		api.HandleError(w, err)
		return
	}

	api.OKResponse(w, res)
}

func (h *Handler) HandlePost(w http.ResponseWriter, r *http.Request) {
	var request CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := request.Validate(); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.s.Save(r.Context(), request); err != nil {
		api.HandleError(w, err)
		return
	}

	api.CreatedResponse(w)
}
