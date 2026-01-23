package catalog

import (
	"context"
	"errors"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/api/category"
	"github.com/mytheresa/go-hiring-challenge/app/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestServiceFindByCode(t *testing.T) {
	t.Run("returns product with variants with specific prices unchanged", func(t *testing.T) {
		// Arrange
		productPrice := decimal.NewFromFloat(100.00)
		variantPrice := decimal.NewFromFloat(80.00)

		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*models.Product, error) {
				return &models.Product{
					ID:         1,
					Code:       "PROD001",
					Price:      productPrice,
					CategoryID: 1,
					Variants: []models.Variant{
						{
							ID:        1,
							ProductID: 1,
							Name:      "Variant with price",
							SKU:       "VAR001",
							Price:     variantPrice,
						},
					},
				}, nil
			},
		}

		mockCatService := &mockCategoryService{
			getFunc: func(ctx context.Context, id uint) (*category.Category, error) {
				return &category.Category{
					ID:   1,
					Code: "test",
					Name: "Test",
				}, nil
			},
		}

		service := NewService(mockRepo, mockCatService)

		// Act
		result, err := service.GetByCode(context.TODO(), "PROD001")

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, 1, len(result.Variants))
		assert.Equal(t, variantPrice.String(), result.Variants[0].Price)
		assert.NotNil(t, result.Category)
		assert.Equal(t, "test", result.Category.Code)
	})

	t.Run("applies price inheritance to variants without price", func(t *testing.T) {
		// Arrange
		productPrice := decimal.NewFromFloat(100.00)

		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*models.Product, error) {
				return &models.Product{
					ID:         1,
					Code:       "PROD001",
					Price:      productPrice,
					CategoryID: 1,
					Variants: []models.Variant{
						{
							ID:        1,
							ProductID: 1,
							Name:      "Variant without price",
							SKU:       "VAR001",
							Price:     decimal.Zero, // No price set
						},
					},
				}, nil
			},
		}

		mockCatService := &mockCategoryService{
			getFunc: func(ctx context.Context, id uint) (*category.Category, error) {
				return &category.Category{
					ID:   1,
					Code: "test",
					Name: "Test",
				}, nil
			},
		}

		service := NewService(mockRepo, mockCatService)

		// Act
		result, err := service.GetByCode(context.TODO(), "PROD001")

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, 1, len(result.Variants))
		// Variant should inherit product price
		assert.Equal(t, productPrice.String(), result.Variants[0].Price)
	})

	t.Run("applies price inheritance to multiple variants with mixed prices", func(t *testing.T) {
		// Arrange
		productPrice := decimal.NewFromFloat(100.00)
		specificPrice := decimal.NewFromFloat(80.00)

		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*models.Product, error) {
				return &models.Product{
					ID:         1,
					Code:       "PROD001",
					Price:      productPrice,
					CategoryID: 1,
					Variants: []models.Variant{
						{
							ID:        1,
							ProductID: 1,
							Name:      "Variant with specific price",
							SKU:       "VAR001",
							Price:     specificPrice,
						},
						{
							ID:        2,
							ProductID: 1,
							Name:      "Variant without price",
							SKU:       "VAR002",
							Price:     decimal.Zero,
						},
						{
							ID:        3,
							ProductID: 1,
							Name:      "Another variant without price",
							SKU:       "VAR003",
							Price:     decimal.Zero,
						},
					},
				}, nil
			},
		}

		mockCatService := &mockCategoryService{
			getFunc: func(ctx context.Context, id uint) (*category.Category, error) {
				return &category.Category{
					ID:   1,
					Code: "test",
					Name: "Test",
				}, nil
			},
		}

		service := NewService(mockRepo, mockCatService)

		// Act
		result, err := service.GetByCode(context.TODO(), "PROD001")

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, 3, len(result.Variants))
		// First variant keeps its specific price
		assert.Equal(t, specificPrice.String(), result.Variants[0].Price)
		// Second and third variants inherit product price
		assert.Equal(t, productPrice.String(), result.Variants[1].Price)
		assert.Equal(t, productPrice.String(), result.Variants[2].Price)
	})

	t.Run("returns nil when product not found", func(t *testing.T) {
		// Arrange
		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*models.Product, error) {
				return nil, nil
			},
		}

		mockCatService := &mockCategoryService{}

		service := NewService(mockRepo, mockCatService)

		// Act
		result, err := service.GetByCode(context.TODO(), "NOTFOUND")

		// Assert
		assert.NoError(t, err)
		assert.Nil(t, result)
	})

	t.Run("returns error when r fails", func(t *testing.T) {
		// Arrange
		expectedError := errors.New("database connection error")

		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*models.Product, error) {
				return nil, expectedError
			},
		}

		mockCatService := &mockCategoryService{}

		service := NewService(mockRepo, mockCatService)

		// Act
		result, err := service.GetByCode(context.TODO(), "PROD001")

		// Assert
		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
		assert.Nil(t, result)
	})

	t.Run("handles product with no variants", func(t *testing.T) {
		// Arrange
		productPrice := decimal.NewFromFloat(100.00)

		mockRepo := &mockRepository{
			findByCodeFunc: func(ctx context.Context, code string) (*models.Product, error) {
				return &models.Product{
					ID:         1,
					Code:       "PROD001",
					Price:      productPrice,
					CategoryID: 1,
					Variants:   []models.Variant{},
				}, nil
			},
		}

		mockCatService := &mockCategoryService{
			getFunc: func(ctx context.Context, id uint) (*category.Category, error) {
				return &category.Category{
					ID:   1,
					Code: "test",
					Name: "Test",
				}, nil
			},
		}

		service := NewService(mockRepo, mockCatService)

		// Act
		result, err := service.GetByCode(context.TODO(), "PROD001")

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, 0, len(result.Variants))
	})
}
