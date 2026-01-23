package category

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/models"
	"github.com/stretchr/testify/assert"
)

func TestHandleGet(t *testing.T) {
	t.Run("returns all categories successfully", func(t *testing.T) {
		// Arrange
		categories := []models.Category{
			{ID: 1, Code: "clothing", Name: "Clothing"},
			{ID: 2, Code: "shoes", Name: "Shoes"},
		}
		mockRepo := &mockRepository{
			findAllFunc: func(ctx context.Context) ([]models.Category, error) {
				return categories, nil
			},
		}
		svc := NewService(mockRepo)
		h := NewHandler(svc)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		w := httptest.NewRecorder()

		// Act
		h.HandleGet(w, req)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response CategoryListResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response.Categories, 2)
		assert.Equal(t, "clothing", response.Categories[0].Code)
		assert.Equal(t, "shoes", response.Categories[1].Code)
	})

	t.Run("returns 500 when service fails", func(t *testing.T) {
		// Arrange
		mockRepo := &mockRepository{
			findAllFunc: func(ctx context.Context) ([]models.Category, error) {
				return nil, errors.New("database error")
			},
		}
		svc := NewService(mockRepo)
		h := NewHandler(svc)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		w := httptest.NewRecorder()

		// Act
		h.HandleGet(w, req)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Contains(t, w.Body.String(), "internal server error")
	})
}
