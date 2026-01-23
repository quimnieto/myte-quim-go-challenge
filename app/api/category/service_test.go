package category

import (
	"context"
	"errors"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/models"
	"github.com/stretchr/testify/assert"
)

func setupService(t *testing.T) (*Service, *mockRepository, *mockCache) {
	mockRepo := &mockRepository{}
	mockCache := &mockCache{}
	service := NewService(mockRepo, mockCache)
	return service, mockRepo, mockCache
}

func TestServiceGetAll(t *testing.T) {
	service, mockRepo, _ := setupService(t)

	tests := []struct {
		name           string
		mockRepo       func(ctx context.Context) ([]models.Category, error)
		expectedErr    error
		expectedResult func(t *testing.T, result CategoryListResponse)
	}{
		{
			name: "returns all categories successfully",
			mockRepo: func(ctx context.Context) ([]models.Category, error) {
				return []models.Category{
					{ID: 1, Code: "c1", Name: "Cat 1"},
					{ID: 2, Code: "c2", Name: "Cat 2"},
				}, nil
			},
			expectedResult: func(t *testing.T, result CategoryListResponse) {
				assert.Len(t, result.Categories, 2)
				assert.Equal(t, "c1", result.Categories[0].Code)
				assert.Equal(t, "c2", result.Categories[1].Code)
			},
		},
		{
			name: "returns error when repository fails",
			mockRepo: func(ctx context.Context) ([]models.Category, error) {
				return nil, errors.New("db error")
			},
			expectedErr: errors.New("db error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.findAllFunc = tt.mockRepo

			result, err := service.GetAll(context.TODO())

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

func TestServiceGetByCode(t *testing.T) {
	service, mockRepo, _ := setupService(t)

	tests := []struct {
		name           string
		code           string
		mockRepo       func(ctx context.Context, code string) (*models.Category, error)
		expectedErr    error
		expectedResult func(t *testing.T, result *models.Category)
	}{
		{
			name: "returns category successfully",
			code: "c1",
			mockRepo: func(ctx context.Context, code string) (*models.Category, error) {
				return &models.Category{ID: 1, Code: "c1", Name: "Cat 1"}, nil
			},
			expectedResult: func(t *testing.T, result *models.Category) {
				assert.NotNil(t, result)
				assert.Equal(t, uint(1), result.ID)
				assert.Equal(t, "c1", result.Code)
			},
		},
		{
			name: "returns nil when not found",
			code: "NOTFOUND",
			mockRepo: func(ctx context.Context, code string) (*models.Category, error) {
				return nil, nil
			},
			expectedResult: func(t *testing.T, result *models.Category) {
				assert.Nil(t, result)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.findByCodeFunc = tt.mockRepo

			result, err := service.GetByCode(context.TODO(), tt.code)

			if tt.expectedErr != nil {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			if tt.expectedResult != nil {
				tt.expectedResult(t, result)
			}
		})
	}
}

func TestServiceSave(t *testing.T) {
	service, mockRepo, _ := setupService(t)

	tests := []struct {
		name        string
		request     CreateCategoryRequest
		mockRepo    func(ctx context.Context, category *models.Category) error
		expectedErr error
	}{
		{
			name: "saves category successfully",
			request: CreateCategoryRequest{
				Code: "NEWCODE",
				Name: "New Category",
			},
			mockRepo: func(ctx context.Context, category *models.Category) error {
				assert.Equal(t, "NEWCODE", category.Code)
				assert.Equal(t, "New Category", category.Name)
				return nil
			},
			expectedErr: nil,
		},
		{
			name: "returns validation error for empty name",
			request: CreateCategoryRequest{
				Code: "NEWCODE",
				Name: "",
			},
			expectedErr: &ValidationError{},
		},
		{
			name: "returns duplicate code error",
			request: CreateCategoryRequest{
				Code: "DUP",
				Name: "Duplicate",
			},
			mockRepo: func(ctx context.Context, category *models.Category) error {
				return ErrDuplicateCode
			},
			expectedErr: ErrDuplicateCode,
		},
		{
			name: "returns repository error",
			request: CreateCategoryRequest{
				Code: "ERR",
				Name: "Error",
			},
			mockRepo: func(ctx context.Context, category *models.Category) error {
				return errors.New("db error")
			},
			expectedErr: errors.New("db error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.createFunc = tt.mockRepo

			err := service.Save(context.TODO(), tt.request)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				if _, ok := tt.expectedErr.(*ValidationError); ok {
					assert.IsType(t, &ValidationError{}, err)
				} else {
					assert.Equal(t, tt.expectedErr.Error(), err.Error())
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCategoryCaching_Unified(t *testing.T) {
	service, mockRepo, mockCache := setupService(t)
	ctx := context.TODO()

	t.Run("GetByCode retrieves full object directly", func(t *testing.T) {
		code := "shoes"
		expectedCat := &models.Category{ID: 42, Code: code, Name: "Shoes"}

		mockCache.getFunc = func(ctx context.Context, key string, val interface{}) (bool, error) {
			if key == "category:code:shoes" {
				v := val.(*models.Category)
				*v = *expectedCat
				return true, nil
			}
			return false, nil
		}
		mockRepo.findByCodeFunc = func(ctx context.Context, c string) (*models.Category, error) {
			t.Fatal("should not call repo on cache hit")
			return nil, nil
		}

		result, err := service.GetByCode(ctx, code)
		assert.NoError(t, err)
		assert.Equal(t, expectedCat.Name, result.Name)
	})

	t.Run("Setting one identifier caches both", func(t *testing.T) {
		cat := &models.Category{ID: 10, Code: "c10", Name: "Cat 10"}
		mockCache.getFunc = func(ctx context.Context, key string, val interface{}) (bool, error) {
			return false, nil
		}
		mockRepo.findByCodeFunc = func(ctx context.Context, c string) (*models.Category, error) {
			return cat, nil
		}

		setKeys := make(map[string]bool)
		mockCache.setFunc = func(ctx context.Context, key string, val interface{}) error {
			setKeys[key] = true
			return nil
		}

		_, err := service.GetByCode(ctx, "c10")
		assert.NoError(t, err)
		assert.True(t, setKeys["category:id:10"])
		assert.True(t, setKeys["category:code:c10"])
	})
}
