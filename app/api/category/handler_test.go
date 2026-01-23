package category

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/models"
	"github.com/stretchr/testify/assert"
)

func setup(t *testing.T) (*Handler, *mockRepository) {
	mockRepo := &mockRepository{}
	svc := NewService(mockRepo, nil)
	h := NewHandler(svc)
	return h, mockRepo
}

func TestHandleGet(t *testing.T) {
	h, mockRepo := setup(t)

	tests := []struct {
		name           string
		mockRepo       func(ctx context.Context) ([]models.Category, error)
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "returns all categories successfully",
			mockRepo: func(ctx context.Context) ([]models.Category, error) {
				return []models.Category{
					{ID: 1, Code: "clothing", Name: "Clothing"},
					{ID: 2, Code: "shoes", Name: "Shoes"},
				}, nil
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"categories":[{"code":"clothing","name":"Clothing"},{"code":"shoes","name":"Shoes"}]}`,
		},
		{
			name: "returns 500 when service fails",
			mockRepo: func(ctx context.Context) ([]models.Category, error) {
				return nil, errors.New("database error")
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.findAllFunc = tt.mockRepo

			req := httptest.NewRequest(http.MethodGet, "/categories", nil)
			w := httptest.NewRecorder()

			h.HandleGet(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.expectedStatus == http.StatusOK {
				assert.JSONEq(t, tt.expectedBody, w.Body.String())
			} else {
				assert.Equal(t, tt.expectedBody, w.Body.String())
			}
		})
	}
}
