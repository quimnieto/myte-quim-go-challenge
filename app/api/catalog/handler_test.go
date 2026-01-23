package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/api/category"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestHandleGetByCode(t *testing.T) {
	t.Run("returns product details with variants", func(t *testing.T) {
		// Arrange
		expectedProduct := &Product{
			ID:    1,
			Code:  "PROD001",
			Price: decimal.NewFromFloat(99.99),
			Category: &category.Category{
				ID:   1,
				Code: "clothing",
				Name: "Clothing",
			},
			Variants: []Variant{
				{
					ID:        1,
					ProductID: 1,
					Name:      "Small",
					SKU:       "PROD001-S",
					Price:     decimal.NewFromFloat(89.99),
				},
				{
					ID:        2,
					ProductID: 1,
					Name:      "Large",
					SKU:       "PROD001-L",
					Price:     decimal.NewFromFloat(99.99),
				},
			},
		}

		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*Product, error) {
				assert.Equal(t, "PROD001", code)
				return expectedProduct, nil
			},
		}
		mockCatSvc := &mockCategoryService{
			getFunc: func(ctx context.Context, id uint) (*category.Category, error) {
				return expectedProduct.Category, nil
			},
		}
		svc := NewService(mockRepo, mockCatSvc)
		handler := NewHandler(svc)

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		recorder := httptest.NewRecorder()

		// Act
		handler.HandleGetByCode(recorder, req)

		// Assert
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))

		expected := `{
			"code": "PROD001",
			"price": "99.99",
			"category": {
				"code": "clothing",
				"name": "Clothing"
			},
			"variants": [
				{
					"name": "Small",
					"sku": "PROD001-S",
					"price": "89.99"
				},
				{
					"name": "Large",
					"sku": "PROD001-L",
					"price": "99.99"
				}
			]
		}`
		assert.JSONEq(t, expected, recorder.Body.String())
	})

	t.Run("returns 404 when product not found", func(t *testing.T) {
		// Arrange
		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*Product, error) {
				return nil, nil
			},
		}
		mockCatSvc := &mockCategoryService{}
		svc := NewService(mockRepo, mockCatSvc)
		handler := NewHandler(svc)

		req := httptest.NewRequest(http.MethodGet, "/catalog/NOTFOUND", nil)
		req.SetPathValue("code", "NOTFOUND")
		recorder := httptest.NewRecorder()

		// Act
		handler.HandleGetByCode(recorder, req)

		// Assert
		assert.Equal(t, http.StatusNotFound, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "product not found")
	})

	t.Run("returns 500 when s returns error", func(t *testing.T) {
		// Arrange
		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*Product, error) {
				return nil, errors.New("database error")
			},
		}
		mockCatSvc := &mockCategoryService{}
		svc := NewService(mockRepo, mockCatSvc)
		handler := NewHandler(svc)

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		recorder := httptest.NewRecorder()

		// Act
		handler.HandleGetByCode(recorder, req)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "internal server error")
	})

	t.Run("returns product with empty variants array when no variants exist", func(t *testing.T) {
		// Arrange
		expectedProduct := &Product{
			ID:    2,
			Code:  "PROD002",
			Price: decimal.NewFromFloat(49.99),
			Category: &category.Category{
				ID:   2,
				Code: "accessories",
				Name: "Accessories",
			},
			Variants: []Variant{},
		}

		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*Product, error) {
				return expectedProduct, nil
			},
		}
		mockCatSvc := &mockCategoryService{
			getFunc: func(ctx context.Context, id uint) (*category.Category, error) {
				return expectedProduct.Category, nil
			},
		}
		svc := NewService(mockRepo, mockCatSvc)
		handler := NewHandler(svc)

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD002", nil)
		req.SetPathValue("code", "PROD002")
		recorder := httptest.NewRecorder()

		// Act
		handler.HandleGetByCode(recorder, req)

		// Assert
		assert.Equal(t, http.StatusOK, recorder.Code)

		expected := `{
			"code": "PROD002",
			"price": "49.99",
			"category": {
				"code": "accessories",
				"name": "Accessories"
			},
			"variants": []
		}`
		assert.JSONEq(t, expected, recorder.Body.String())
	})
}
