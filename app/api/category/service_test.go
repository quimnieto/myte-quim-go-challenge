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
