package list

import (
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToCommentEntityList(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 30, 0, 0, time.UTC)
	userID := uuid.New()

	t.Run("non-empty comments", func(t *testing.T) {
		models := []model.Comment{
			{
				ID:        1,
				UserID:    userID,
				PostID:    10,
				Comment:   "Great post!",
				User:      &model.User{ID: userID, Name: "Bima"},
				CreatedAt: now,
			},
		}

		res := ToCommentEntityList(models)
		require.Len(t, res, 1)
		assert.Equal(t, int64(1), res[0].ID)
		assert.Equal(t, userID, res[0].UserID)
		assert.Equal(t, "Bima", res[0].UserName)
		assert.Equal(t, int64(10), res[0].PostID)
		assert.Equal(t, "Great post!", res[0].Comment)
		assert.Equal(t, now, res[0].CreatedAt)
	})

	t.Run("empty comments", func(t *testing.T) {
		res := ToCommentEntityList([]model.Comment{})
		assert.Empty(t, res)
	})
}

func TestToCommentResponseList(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 30, 45, 0, time.UTC)
	userID := uuid.New()

	t.Run("non-empty entities", func(t *testing.T) {
		entities := []entity.CommentEntity{
			{
				ID:        2,
				UserID:    userID,
				UserName:  "Arya",
				PostID:    20,
				Comment:   "Nice article",
				CreatedAt: now,
			},
		}

		res := ToCommentResponseList(entities)
		require.Len(t, res, 1)
		assert.Equal(t, int64(2), res[0].ID)
		assert.Equal(t, userID, res[0].UserID)
		assert.Equal(t, "Arya", res[0].UserName)
		assert.Equal(t, int64(20), res[0].PostID)
		assert.Equal(t, "Nice article", res[0].Comment)
		assert.Equal(t, "08 Dec 2026 10:30:45", res[0].CreatedAt)
	})

	t.Run("empty entities", func(t *testing.T) {
		res := ToCommentResponseList([]entity.CommentEntity{})
		assert.Empty(t, res)
	})
}

