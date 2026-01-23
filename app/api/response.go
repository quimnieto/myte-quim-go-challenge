package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/models"
)

var (
	ErrDuplicateCode = errors.New("category code already exists")
)

func OKResponse(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(data)
}

func CreatedResponse(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
}

func ErrorResponse(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func HandleError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	if errors.Is(err, models.ErrNameRequired) || errors.Is(err, models.ErrCodeRequired) {
		ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	errMsg := err.Error()
	if strings.Contains(errMsg, "categories_code_key") {
		ErrorResponse(w, http.StatusConflict, "category code already exists")
		return
	}

	ErrorResponse(w, http.StatusInternalServerError, "internal server error")
}
