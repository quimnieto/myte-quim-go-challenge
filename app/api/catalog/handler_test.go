package catalog

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/api/category"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// mockService implements the service interface for testing
type mockService struct {
	getByCodeFunc func(code string) (*Product, error)
	getAllFunc    func(filters FilterParams) ([]Product, int, error)
}

func (m *mockService) GetByCode(code string) (*Product, error) {
	if m.getByCodeFunc != nil {
		return m.getByCodeFunc(code)
	}
	return nil, nil
}

func (m *mockService) GetAll(filters FilterParams) ([]Product, int, error) {
	if m.getAllFunc != nil {
		return m.getAllFunc(filters)
	}
	return nil, 0, nil
}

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

		mockSvc := &mockService{
			getByCodeFunc: func(code string) (*Product, error) {
				assert.Equal(t, "PROD001", code)
				return expectedProduct, nil
			},
		}

		handler := NewHandler(mockSvc)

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
		mockSvc := &mockService{
			getByCodeFunc: func(code string) (*Product, error) {
				return nil, nil
			},
		}

		handler := NewHandler(mockSvc)

		req := httptest.NewRequest(http.MethodGet, "/catalog/NOTFOUND", nil)
		req.SetPathValue("code", "NOTFOUND")
		recorder := httptest.NewRecorder()

		// Act
		handler.HandleGetByCode(recorder, req)

		// Assert
		assert.Equal(t, http.StatusNotFound, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "product not found")
	})

	t.Run("returns 500 when service returns error", func(t *testing.T) {
		// Arrange
		mockSvc := &mockService{
			getByCodeFunc: func(code string) (*Product, error) {
				return nil, errors.New("database error")
			},
		}

		handler := NewHandler(mockSvc)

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

		mockSvc := &mockService{
			getByCodeFunc: func(code string) (*Product, error) {
				return expectedProduct, nil
			},
		}

		handler := NewHandler(mockSvc)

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
