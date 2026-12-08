package repository

import (
	"context"
	"database/sql/driver"
	"errors"
	"go_blog/core/domain/entity"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryRepository_CreateCategory(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"id"},
				rows: [][]driver.Value{{int64(1)}},
			},
		})
		repo := NewCategoryRepository(db)

		err := repo.CreateCategory(ctx, entity.CategoryEntity{Name: "Tech"})
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("insert failed")},
		})
		repo := NewCategoryRepository(db)

		err := repo.CreateCategory(ctx, entity.CategoryEntity{Name: "Tech"})
		assert.EqualError(t, err, "insert failed")
	})
}

func TestCategoryRepository_FindAllCategory(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	t.Run("success with search", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"count"},
					rows: [][]driver.Value{{int64(1)}},
				},
			},
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "name", "created_at", "post_count"},
					rows: [][]driver.Value{{int64(1), "Tech", now, int64(5)}},
				},
			},
		)
		repo := NewCategoryRepository(db)

		res, total, err := repo.FindAllCategory(ctx, "Tech", 1, 10)
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, res, 1)
		assert.Equal(t, "Tech", res[0].Name)
		assert.Equal(t, int64(5), res[0].PostCount)
	})

	t.Run("count error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("count error")},
		})
		repo := NewCategoryRepository(db)

		res, total, err := repo.FindAllCategory(ctx, "", 1, 10)
		assert.EqualError(t, err, "count error")
		assert.Nil(t, res)
		assert.Zero(t, total)
	})

	t.Run("scan error", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"count"},
					rows: [][]driver.Value{{int64(1)}},
				},
			},
			mockStep{
				resp: mockQueryResponse{err: errors.New("scan error")},
			},
		)
		repo := NewCategoryRepository(db)

		res, total, err := repo.FindAllCategory(ctx, "", 1, 10)
		assert.EqualError(t, err, "scan error")
		assert.Nil(t, res)
		assert.Zero(t, total)
	})
}

func TestCategoryRepository_FindByIDCategory(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	userID := uuid.New()

	t.Run("success with preloaded posts", func(t *testing.T) {
		db := newMockGormDB(t,
			// Main category query
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "name", "created_at", "post_count"},
					rows: [][]driver.Value{{int64(1), "Tech", now, int64(1)}},
				},
			},
			// Preload Posts
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "category_id", "title", "slug", "body", "image_url", "is_active", "created_at", "like_count", "comment_count"},
					rows: [][]driver.Value{{int64(10), userID.String(), int64(1), "Go", "go", "Body", "img.png", true, now, int64(2), int64(3)}},
				},
			},
			// Preload Posts.Category
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "name"},
					rows: [][]driver.Value{{int64(1), "Tech"}},
				},
			},
			// Preload Posts.User
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "name"},
					rows: [][]driver.Value{{userID.String(), "Bima"}},
				},
			},
		)
		repo := NewCategoryRepository(db)

		res, err := repo.FindByIDCategory(ctx, 1)
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, int64(1), res.ID)
		assert.Equal(t, "Tech", res.Name)
		require.Len(t, res.Posts, 1)
		assert.Equal(t, "Bima", res.Posts[0].UserName)
		assert.Equal(t, "Tech", res.Posts[0].CategoryName)
	})

	t.Run("not found / db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("record not found")},
		})
		repo := NewCategoryRepository(db)

		res, err := repo.FindByIDCategory(ctx, 99)
		assert.EqualError(t, err, "record not found")
		assert.Nil(t, res)
	})
}

func TestCategoryRepository_UpdateCategory(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "name", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), "Old", now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{rowsAffected: 1},
			},
		)
		repo := NewCategoryRepository(db)

		err := repo.UpdateCategory(ctx, entity.CategoryEntity{ID: 1, Name: "New"})
		assert.NoError(t, err)
	})

	t.Run("first error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("not found")},
		})
		repo := NewCategoryRepository(db)

		err := repo.UpdateCategory(ctx, entity.CategoryEntity{ID: 1, Name: "New"})
		assert.EqualError(t, err, "not found")
	})

	t.Run("save error", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "name", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), "Old", now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{err: errors.New("save failed")},
			},
		)
		repo := NewCategoryRepository(db)

		err := repo.UpdateCategory(ctx, entity.CategoryEntity{ID: 1, Name: "New"})
		assert.EqualError(t, err, "save failed")
	})
}

func TestCategoryRepository_DeleteCategory(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "name", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), "Tech", now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{rowsAffected: 1},
			},
		)
		repo := NewCategoryRepository(db)

		err := repo.DeleteCategory(ctx, 1)
		assert.NoError(t, err)
	})

	t.Run("first error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("not found")},
		})
		repo := NewCategoryRepository(db)

		err := repo.DeleteCategory(ctx, 1)
		assert.EqualError(t, err, "not found")
	})

	t.Run("delete error", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "name", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), "Tech", now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{err: errors.New("delete failed")},
			},
		)
		repo := NewCategoryRepository(db)

		err := repo.DeleteCategory(ctx, 1)
		assert.EqualError(t, err, "delete failed")
	})
}

