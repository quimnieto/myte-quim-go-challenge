package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/api/category"
	"github.com/mytheresa/go-hiring-challenge/app/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func setup(t *testing.T) (*Handler, *mockRepository, *mockCategoryService) {
	mockRepo := &mockRepository{}
	mockCatSvc := &mockCategoryService{}
	svc := NewService(mockRepo, mockCatSvc)
	h := NewHandler(svc)
	return h, mockRepo, mockCatSvc
}

func TestHandleGet(t *testing.T) {
	h, mockRepo, _ := setup(t)

	tests := []struct {
		name           string
		url            string
		mockRepo       func(ctx context.Context, filters FilterParams) ([]models.Product, int, error)
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "returns list of products",
			url:  "/catalog",
			mockRepo: func(ctx context.Context, filters FilterParams) ([]models.Product, int, error) {
				return []models.Product{
					{Code: "PROD1", Price: decimal.NewFromInt(100)},
				}, 1, nil
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"products":[{"code":"PROD1","price":"100"}],"total":1}`,
		},
		{
			name: "returns 500 on repository error",
			url:  "/catalog",
			mockRepo: func(ctx context.Context, filters FilterParams) ([]models.Product, int, error) {
				return nil, 0, errors.New("db error")
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.findAllFunc = tt.mockRepo
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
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

func TestHandleGetByCode(t *testing.T) {
	h, mockRepo, mockCatSvc := setup(t)

	tests := []struct {
		name           string
		code           string
		mockRepo       func(ctx context.Context, code string) (*models.Product, error)
		mockCat        func(ctx context.Context, id uint) (*category.Category, error)
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "returns product details",
			code: "PROD001",
			mockRepo: func(ctx context.Context, code string) (*models.Product, error) {
				return &models.Product{
					ID:       1,
					Code:     "PROD001",
					Price:    decimal.NewFromFloat(99.99),
					Category: &category.Category{Code: "c1", Name: "Cat 1"},
				}, nil
			},
			mockCat: func(ctx context.Context, id uint) (*category.Category, error) {
				return &category.Category{Code: "c1", Name: "Cat 1"}, nil
			},
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"code": "PROD001",
				"price": "99.99",
				"category": {"code": "c1", "name": "Cat 1"},
				"variants": []
			}`,
		},
		{
			name: "returns 404 when not found",
			code: "NOTFOUND",
			mockRepo: func(ctx context.Context, code string) (*models.Product, error) {
				return nil, nil
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   "product not found\n",
		},
		{
			name: "returns 500 when repo fails",
			code: "FAIL",
			mockRepo: func(ctx context.Context, code string) (*models.Product, error) {
				return nil, errors.New("db error")
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.findByCodeFunc = tt.mockRepo
			mockCatSvc.getFunc = tt.mockCat

			req := httptest.NewRequest(http.MethodGet, "/catalog/"+tt.code, nil)
			req.SetPathValue("code", tt.code)
			w := httptest.NewRecorder()

			h.HandleGetByCode(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.expectedStatus == http.StatusOK {
				assert.JSONEq(t, tt.expectedBody, w.Body.String())
			} else {
				assert.Equal(t, tt.expectedBody, w.Body.String())
			}
		})
	}
}
