package service

import (
	"context"
	"errors"
	"go_blog/core/domain/entity"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCategoryService(t *testing.T) {
	ctx := context.Background()

	t.Run("CreateCategory", func(t *testing.T) {
		repo := new(mockCategoryRepo)
		svc := NewCategoryService(repo)
		req := entity.CategoryEntity{Name: "Tech"}
		repo.On("CreateCategory", ctx, req).Return(nil).Once()

		err := svc.CreateCategory(ctx, req)
		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("FindAllCategory", func(t *testing.T) {
		repo := new(mockCategoryRepo)
		svc := NewCategoryService(repo)
		expected := []entity.CategoryEntity{{ID: 1, Name: "Tech"}}
		repo.On("FindAllCategory", ctx, "Tech", 1, 10).Return(expected, int64(1), nil).Once()

		res, total, err := svc.FindAllCategory(ctx, "Tech", 1, 10)
		assert.NoError(t, err)
		assert.Equal(t, expected, res)
		assert.Equal(t, int64(1), total)
		repo.AssertExpectations(t)
	})

	t.Run("FindByIDCategory", func(t *testing.T) {
		repo := new(mockCategoryRepo)
		svc := NewCategoryService(repo)
		expected := &entity.CategoryEntity{ID: 1, Name: "Tech"}
		repo.On("FindByIDCategory", ctx, int64(1)).Return(expected, nil).Once()

		res, err := svc.FindByIDCategory(ctx, 1)
		assert.NoError(t, err)
		assert.Equal(t, expected, res)
		repo.AssertExpectations(t)
	})

	t.Run("UpdateCategory", func(t *testing.T) {
		repo := new(mockCategoryRepo)
		svc := NewCategoryService(repo)
		req := entity.CategoryEntity{ID: 1, Name: "Updated"}
		repo.On("UpdateCategory", ctx, req).Return(errors.New("update err")).Once()

		err := svc.UpdateCategory(ctx, req)
		assert.EqualError(t, err, "update err")
		repo.AssertExpectations(t)
	})

	t.Run("DeleteCategory", func(t *testing.T) {
		repo := new(mockCategoryRepo)
		svc := NewCategoryService(repo)
		repo.On("DeleteCategory", ctx, int64(1)).Return(nil).Once()

		err := svc.DeleteCategory(ctx, 1)
		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})
}

