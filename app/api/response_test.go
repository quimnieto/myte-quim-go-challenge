package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/models"
	"github.com/stretchr/testify/assert"
)

func TestOKResponse(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"foo": "bar"}

	OKResponse(w, data)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var res map[string]string
	err := json.NewDecoder(w.Body).Decode(&res)
	assert.NoError(t, err)
	assert.Equal(t, data, res)
}

func TestCreatedResponse(t *testing.T) {
	w := httptest.NewRecorder()

	CreatedResponse(w)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
}

func TestErrorResponse(t *testing.T) {
	w := httptest.NewRecorder()
	status := http.StatusBadRequest
	message := "something went wrong"

	ErrorResponse(w, status, message)

	assert.Equal(t, status, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var res map[string]string
	err := json.NewDecoder(w.Body).Decode(&res)
	assert.NoError(t, err)
	assert.Equal(t, message, res["error"])
}

func TestHandleError(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		expectedStatus int
		expectedMsg    string
	}{
		{
			name:           "bad request - name required",
			err:            models.ErrNameRequired,
			expectedStatus: http.StatusBadRequest,
			expectedMsg:    models.ErrNameRequired.Error(),
		},
		{
			name:           "bad request - code required",
			err:            models.ErrCodeRequired,
			expectedStatus: http.StatusBadRequest,
			expectedMsg:    models.ErrCodeRequired.Error(),
		},
		{
			name:           "conflict - duplicate category code",
			err:            errors.New("duplicate key: categories_code_key"),
			expectedStatus: http.StatusConflict,
			expectedMsg:    "category code already exists",
		},
		{
			name:           "internal server error",
			err:            errors.New("unexpected database error"),
			expectedStatus: http.StatusInternalServerError,
			expectedMsg:    "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			HandleError(w, tt.err)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

			var res map[string]string
			err := json.NewDecoder(w.Body).Decode(&res)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedMsg, res["error"])
		})
	}
}
