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

func setupService(t *testing.T) (*Service, *mockRepository, *mockCategoryService) {
	mockRepo := &mockRepository{}
	mockCatSvc := &mockCategoryService{}
	service := NewService(mockRepo, mockCatSvc)
	return service, mockRepo, mockCatSvc
}

func TestServiceFindByCode(t *testing.T) {
	service, mockRepo, mockCatSvc := setupService(t)

	productPrice := decimal.NewFromFloat(100.00)
	variantPrice := decimal.NewFromFloat(80.00)

	tests := []struct {
		name           string
		code           string
		mockRepo       func(ctx context.Context, code string) (*models.Product, error)
		mockCat        func(ctx context.Context, id uint) (*category.Category, error)
		expectedErr    error
		expectedResult func(t *testing.T, result *ProductDetailResponse)
	}{
		{
			name: "returns product with variants with specific prices unchanged",
			code: "PROD001",
			mockRepo: func(ctx context.Context, code string) (*models.Product, error) {
				return &models.Product{
					ID:         1,
					Code:       "PROD001",
					Price:      productPrice,
					CategoryID: 1,
					Variants: []models.Variant{
						{ID: 1, ProductID: 1, Name: "V1", SKU: "VAR001", Price: variantPrice},
					},
				}, nil
			},
			mockCat: func(ctx context.Context, id uint) (*category.Category, error) {
				return &category.Category{ID: 1, Code: "test", Name: "Test"}, nil
			},
			expectedResult: func(t *testing.T, result *ProductDetailResponse) {
				assert.Equal(t, 1, len(result.Variants))
				assert.Equal(t, variantPrice.String(), result.Variants[0].Price)
				assert.NotNil(t, result.Category)
				assert.Equal(t, "test", result.Category.Code)
			},
		},
		{
			name: "applies price inheritance to variants without price",
			code: "PROD001",
			mockRepo: func(ctx context.Context, code string) (*models.Product, error) {
				return &models.Product{
					ID:         1,
					Code:       "PROD001",
					Price:      productPrice,
					CategoryID: 1,
					Variants: []models.Variant{
						{ID: 1, ProductID: 1, Name: "V1", SKU: "VAR001", Price: decimal.Zero},
					},
				}, nil
			},
			mockCat: func(ctx context.Context, id uint) (*category.Category, error) {
				return &category.Category{ID: 1, Code: "test", Name: "Test"}, nil
			},
			expectedResult: func(t *testing.T, result *ProductDetailResponse) {
				assert.Equal(t, 1, len(result.Variants))
				assert.Equal(t, productPrice.String(), result.Variants[0].Price)
			},
		},
		{
			name: "returns nil when product not found",
			code: "NOTFOUND",
			mockRepo: func(ctx context.Context, code string) (*models.Product, error) {
				return nil, nil
			},
			expectedResult: func(t *testing.T, result *ProductDetailResponse) {
				assert.Nil(t, result)
			},
		},
		{
			name: "returns error when repository fails",
			code: "FAIL",
			mockRepo: func(ctx context.Context, code string) (*models.Product, error) {
				return nil, errors.New("db error")
			},
			expectedErr: errors.New("db error"),
			expectedResult: func(t *testing.T, result *ProductDetailResponse) {
				assert.Nil(t, result)
			},
		},
		{
			name: "handles product with no variants",
			code: "PROD001",
			mockRepo: func(ctx context.Context, code string) (*models.Product, error) {
				return &models.Product{
					ID:         1,
					Code:       "PROD001",
					Price:      productPrice,
					CategoryID: 1,
					Variants:   []models.Variant{},
				}, nil
			},
			mockCat: func(ctx context.Context, id uint) (*category.Category, error) {
				return &category.Category{ID: 1, Code: "test", Name: "Test"}, nil
			},
			expectedResult: func(t *testing.T, result *ProductDetailResponse) {
				assert.Equal(t, 0, len(result.Variants))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.findByCodeFunc = tt.mockRepo
			mockCatSvc.getFunc = tt.mockCat

			result, err := service.GetByCode(context.TODO(), tt.code)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
			} else {
				assert.NoError(t, err)
			}

			if tt.expectedResult != nil {
				tt.expectedResult(t, result)
			}
		})
	}
}
