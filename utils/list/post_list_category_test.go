package list

import (
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToPostEntityList(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	t.Run("non-empty posts", func(t *testing.T) {
		posts := []model.Post{
			{
				ID:           1,
				User:         &model.User{Name: "Bima"},
				Category:     &model.Category{Name: "Tech"},
				Title:        "Go Unit Testing",
				Slug:         "go-unit-testing",
				Body:         "Body content",
				IsActive:     true,
				LikeCount:    5,
				CommentCount: 3,
				CreatedAt:    now,
			},
		}

		res := ToPostEntityList(posts)
		require.Len(t, res, 1)
		assert.Equal(t, int64(1), res[0].ID)
		assert.Equal(t, "Bima", res[0].UserName)
		assert.Equal(t, "Tech", res[0].CategoryName)
		assert.Equal(t, "Go Unit Testing", res[0].Title)
		assert.Equal(t, "go-unit-testing", res[0].Slug)
		assert.Equal(t, "Body content", res[0].Body)
		assert.True(t, res[0].IsActive)
		assert.Equal(t, int64(5), res[0].LikeCount)
		assert.Equal(t, int64(3), res[0].CommentCount)
		assert.Equal(t, now, res[0].CreatedAt)
	})

	t.Run("empty posts", func(t *testing.T) {
		res := ToPostEntityList([]model.Post{})
		assert.Empty(t, res)
	})
}

func TestToPostResponseList(t *testing.T) {
	now := time.Date(2026, 12, 8, 14, 15, 30, 0, time.UTC)

	t.Run("non-empty entities", func(t *testing.T) {
		entities := []entity.PostEntity{
			{
				ID:           2,
				UserName:     "Arya",
				CategoryName: "Backend",
				Title:        "Fiber Middleware",
				Slug:         "fiber-middleware",
				Body:         "Some body",
				IsActive:     false,
				LikeCount:    10,
				CommentCount: 4,
				CreatedAt:    now,
			},
		}

		res := ToPostResponseList(entities)
		require.Len(t, res, 1)
		assert.Equal(t, int64(2), res[0].ID)
		assert.Equal(t, "Arya", res[0].UserName)
		assert.Equal(t, "Backend", res[0].CategoryName)
		assert.Equal(t, "Fiber Middleware", res[0].Title)
		assert.Equal(t, "fiber-middleware", res[0].Slug)
		assert.Equal(t, "Some body", res[0].Body)
		assert.False(t, res[0].IsActive)
		assert.Equal(t, int64(10), res[0].LikeCount)
		assert.Equal(t, int64(4), res[0].CommentCount)
		assert.Equal(t, "08 Dec 2026 14:15:30", res[0].CreatedAt)
	})

	t.Run("empty entities", func(t *testing.T) {
		res := ToPostResponseList([]entity.PostEntity{})
		assert.Empty(t, res)
	})
}

