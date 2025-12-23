package service

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/repository"
)

type CategoryServiceInterface interface {
	CreateCategory(ctx context.Context, req entity.CategoryEntity) error
	FindAllCategory(ctx context.Context, search string, page, pageSize int) ([]entity.CategoryEntity, int64, error)
	FindByIDCategory(ctx context.Context, id int64) (*entity.CategoryEntity, error)
	UpdateCategory(ctx context.Context, req entity.CategoryEntity) error
	DeleteCategory(ctx context.Context, id int64) error
}

type CategoryService struct {
	CategoryRepoistoryInterface repository.CategoryRepoistoryInterface
}

func NewCategoryService(categoryRepoistoryInterface repository.CategoryRepoistoryInterface) CategoryServiceInterface {
	return &CategoryService{
		CategoryRepoistoryInterface: categoryRepoistoryInterface,
	}
}

// CreateCategory implements CategoryServiceInterface.
func (c *CategoryService) CreateCategory(ctx context.Context, req entity.CategoryEntity) error {
	return c.CategoryRepoistoryInterface.CreateCategory(ctx, req)
}

// FindAllCategory implements CategoryServiceInterface.
func (c *CategoryService) FindAllCategory(ctx context.Context, search string, page, pageSize int) ([]entity.CategoryEntity, int64, error) {
	return c.CategoryRepoistoryInterface.FindAllCategory(ctx, search, page, pageSize)
}

// FindByIDCategory implements CategoryServiceInterface.
func (c *CategoryService) FindByIDCategory(ctx context.Context, id int64) (*entity.CategoryEntity, error) {
	return c.CategoryRepoistoryInterface.FindByIDCategory(ctx, id)
}

// UpdateCategory implements CategoryServiceInterface.
func (c *CategoryService) UpdateCategory(ctx context.Context, req entity.CategoryEntity) error {
	return c.CategoryRepoistoryInterface.UpdateCategory(ctx, req)
}

// DeleteCategory implements CategoryServiceInterface.
func (c *CategoryService) DeleteCategory(ctx context.Context, id int64) error {
	return c.CategoryRepoistoryInterface.DeleteCategory(ctx, id)
}
