package category

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/models"
	"github.com/stretchr/testify/assert"
)

func setup(t *testing.T) (*Handler, *mockRepository, *mockCache) {
	mockRepo := &mockRepository{}
	mc := &mockCache{}
	svc := NewService(mockRepo, mc)
	h := NewHandler(svc)
	return h, mockRepo, mc
}

func TestHandleGet(t *testing.T) {
	h, mockRepo, _ := setup(t)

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
			expectedBody:   "{\"error\":\"internal server error\"}\n",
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
func TestHandlePost(t *testing.T) {
	h, mockRepo, _ := setup(t)

	tests := []struct {
		name           string
		body           string
		mockRepo       func(ctx context.Context, category *models.Category) error
		expectedStatus int
	}{
		{
			name: "creates category successfully",
			body: `{"code":"NEW","name":"New Cat"}`,
			mockRepo: func(ctx context.Context, category *models.Category) error {
				return nil
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "returns 400 for invalid json",
			body:           `{invalid}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "returns 400 for validation error",
			body:           `{"code":"","name":""}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "returns 409 for duplicate code",
			body: `{"code":"DUP","name":"Duplicate"}`,
			mockRepo: func(ctx context.Context, category *models.Category) error {
				return errors.New("duplicate key value violates unique constraint \"categories_code_key\"\"")
			},
			expectedStatus: http.StatusConflict,
		},
		{
			name: "returns 500 for internal error",
			body: `{"code":"ERR","name":"Error"}`,
			mockRepo: func(ctx context.Context, category *models.Category) error {
				return errors.New("db error")
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.createFunc = tt.mockRepo
			req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(tt.body))
			w := httptest.NewRecorder()

			h.HandlePost(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
