package repository

import (
	"context"
	"database/sql/driver"
	"errors"
	"go_blog/core/domain/entity"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostRepository_CreatePost(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"id"},
				rows: [][]driver.Value{{int64(1)}},
			},
		})
		repo := NewPostRepository(db)

		err := repo.CreatePost(ctx, entity.PostEntity{
			UserID:     uuid.New(),
			CategoryID: 1,
			Title:      "Title",
			Slug:       "title",
			Body:       "Body",
			ImageUrl:   "img.png",
			IsActive:   true,
		})
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("create failed")},
		})
		repo := NewPostRepository(db)

		err := repo.CreatePost(ctx, entity.PostEntity{Title: "Title"})
		assert.EqualError(t, err, "create failed")
	})
}

func TestPostRepository_FindAllPost(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	userID := uuid.New()

	t.Run("success with search and preloads", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				match: func(q string) bool { return strings.Contains(q, "count(") },
				resp: mockQueryResponse{
					cols: []string{"count"},
					rows: [][]driver.Value{{int64(1)}},
				},
			},
			mockStep{
				match: func(q string) bool { return strings.Contains(q, `"posts"`) },
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "category_id", "title", "slug", "body", "image_url", "is_active", "created_at", "like_count", "comment_count", "is_like"},
					rows: [][]driver.Value{{int64(1), userID.String(), int64(2), "Go Post", "go-post", "Body", "img.png", true, now, int64(3), int64(4), true}},
				},
			},
			mockStep{
				match: func(q string) bool { return strings.Contains(q, `"users"`) },
				resp: mockQueryResponse{
					cols: []string{"id", "name"},
					rows: [][]driver.Value{{userID.String(), "Bima"}},
				},
			},
			mockStep{
				match: func(q string) bool { return strings.Contains(q, `"categories"`) },
				resp: mockQueryResponse{
					cols: []string{"id", "name"},
					rows: [][]driver.Value{{int64(2), "Tech"}},
				},
			},
		)
		repo := NewPostRepository(db)

		res, total, err := repo.FindAllPost(ctx, userID, "Go", 1, 10)
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, res, 1)
		assert.Equal(t, "Bima", res[0].UserName)
		assert.Equal(t, "Tech", res[0].CategoryName)
		assert.True(t, res[0].IsLike)
	})

	t.Run("count error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("count error")},
		})
		repo := NewPostRepository(db)

		res, total, err := repo.FindAllPost(ctx, uuid.Nil, "", 1, 10)
		assert.EqualError(t, err, "count error")
		assert.Nil(t, res)
		assert.Zero(t, total)
	})

	t.Run("find error", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"count"},
					rows: [][]driver.Value{{int64(1)}},
				},
			},
			mockStep{
				resp: mockQueryResponse{err: errors.New("find error")},
			},
		)
		repo := NewPostRepository(db)

		res, total, err := repo.FindAllPost(ctx, uuid.Nil, "", 1, 10)
		assert.EqualError(t, err, "find error")
		assert.Nil(t, res)
		assert.Zero(t, total)
	})
}

func TestPostRepository_FindBySlugPost(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	userID := uuid.New()
	commenterID := uuid.New()

	t.Run("success with relations and comments", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				match: func(q string) bool { return strings.Contains(q, `"posts"`) },
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "category_id", "title", "slug", "body", "image_url", "is_active", "created_at", "like_count", "comment_count", "is_like"},
					rows: [][]driver.Value{{int64(1), userID.String(), int64(2), "Go Post", "go-post", "Body", "img.png", true, now, int64(3), int64(1), true}},
				},
			},
			mockStep{
				match: func(q string) bool { return strings.Contains(q, `"categories"`) },
				resp: mockQueryResponse{
					cols: []string{"id", "name"},
					rows: [][]driver.Value{{int64(2), "Tech"}},
				},
			},
			mockStep{
				match: func(q string) bool { return strings.Contains(q, `"comments"`) },
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "post_id", "comment", "created_at"},
					rows: [][]driver.Value{{int64(5), commenterID.String(), int64(1), "Nice!", now}},
				},
			},
			mockStep{
				match: func(q string) bool { return strings.Contains(q, `"users"`) },
				resp: mockQueryResponse{
					cols: []string{"id", "name"},
					rows: [][]driver.Value{{commenterID.String(), "Arya"}},
				},
			},
			mockStep{
				match: func(q string) bool { return strings.Contains(q, `"users"`) },
				resp: mockQueryResponse{
					cols: []string{"id", "name"},
					rows: [][]driver.Value{{userID.String(), "Bima"}},
				},
			},
		)
		repo := NewPostRepository(db)

		res, err := repo.FindBySlugPost(ctx, "go-post", userID)
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "Bima", res.UserName)
		assert.Equal(t, "Tech", res.CategoryName)
		require.Len(t, res.Comments, 1)
		assert.Equal(t, "Arya", res.Comments[0].UserName)
	})

	t.Run("not found error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("not found")},
		})
		repo := NewPostRepository(db)

		res, err := repo.FindBySlugPost(ctx, "missing", uuid.Nil)
		assert.EqualError(t, err, "not found")
		assert.Nil(t, res)
	})
}

func TestPostRepository_FindByIDPost(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"id", "user_id", "category_id", "title", "slug", "body", "is_active", "created_at"},
				rows: [][]driver.Value{{int64(1), userID.String(), int64(2), "Go Post", "go-post", "Body", true, now}},
			},
		})
		repo := NewPostRepository(db)

		res, err := repo.FindByIDPost(ctx, 1)
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, int64(1), res.ID)
		assert.Equal(t, "Go Post", res.Title)
	})

	t.Run("not found error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("not found")},
		})
		repo := NewPostRepository(db)

		res, err := repo.FindByIDPost(ctx, 99)
		assert.EqualError(t, err, "not found")
		assert.Nil(t, res)
	})
}

func TestPostRepository_UpdatePost(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "category_id", "title", "slug", "body", "image_url", "is_active", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), userID.String(), int64(2), "Old", "old", "Body", "img.png", true, now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{rowsAffected: 1},
			},
		)
		repo := NewPostRepository(db)

		err := repo.UpdatePost(ctx, entity.PostEntity{
			ID:         1,
			UserID:     userID,
			CategoryID: 2,
			Title:      "New",
			Slug:       "new",
			Body:       "New Body",
			ImageUrl:   "new.png",
			IsActive:   false,
		})
		assert.NoError(t, err)
	})

	t.Run("first error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("not found")},
		})
		repo := NewPostRepository(db)

		err := repo.UpdatePost(ctx, entity.PostEntity{ID: 1})
		assert.EqualError(t, err, "not found")
	})

	t.Run("save error", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "category_id", "title", "slug", "body", "image_url", "is_active", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), userID.String(), int64(2), "Old", "old", "Body", "img.png", true, now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{err: errors.New("save failed")},
			},
		)
		repo := NewPostRepository(db)

		err := repo.UpdatePost(ctx, entity.PostEntity{ID: 1, UserID: userID})
		assert.EqualError(t, err, "save failed")
	})
}

func TestPostRepository_DeletePost(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "category_id", "title", "slug", "body", "image_url", "is_active", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), userID.String(), int64(2), "Title", "slug", "Body", "img.png", true, now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{rowsAffected: 1},
			},
		)
		repo := NewPostRepository(db)

		err := repo.DeletePost(ctx, 1)
		assert.NoError(t, err)
	})

	t.Run("first error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("not found")},
		})
		repo := NewPostRepository(db)

		err := repo.DeletePost(ctx, 1)
		assert.EqualError(t, err, "not found")
	})

	t.Run("delete error", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "category_id", "title", "slug", "body", "image_url", "is_active", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), userID.String(), int64(2), "Title", "slug", "Body", "img.png", true, now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{err: errors.New("delete failed")},
			},
		)
		repo := NewPostRepository(db)

		err := repo.DeletePost(ctx, 1)
		assert.EqualError(t, err, "delete failed")
	})
}
