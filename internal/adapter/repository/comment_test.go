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
)

func TestCommentRepository_CreateComment(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"id"},
				rows: [][]driver.Value{{int64(1)}},
			},
		})
		repo := NewCommentRepository(db)

		err := repo.CreateComment(ctx, entity.CommentEntity{
			UserID:  uuid.New(),
			PostID:  1,
			Comment: "Nice!",
		})
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("create failed")},
		})
		repo := NewCommentRepository(db)

		err := repo.CreateComment(ctx, entity.CommentEntity{Comment: "Nice!"})
		assert.EqualError(t, err, "create failed")
	})
}

func TestCommentRepository_DeleteComment(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{rowsAffected: 1},
		})
		repo := NewCommentRepository(db)

		err := repo.DeleteComment(ctx, 1)
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("delete failed")},
		})
		repo := NewCommentRepository(db)

		err := repo.DeleteComment(ctx, 1)
		assert.EqualError(t, err, "delete failed")
	})
}

func TestCommentRepository_UpdateComment(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "post_id", "comment", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), userID.String(), int64(2), "Old", now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{rowsAffected: 1},
			},
		)
		repo := NewCommentRepository(db)

		err := repo.UpdateComment(ctx, entity.CommentEntity{
			ID:      1,
			UserID:  userID,
			PostID:  2,
			Comment: "Updated",
		})
		assert.NoError(t, err)
	})

	t.Run("first error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("not found")},
		})
		repo := NewCommentRepository(db)

		err := repo.UpdateComment(ctx, entity.CommentEntity{ID: 1})
		assert.EqualError(t, err, "not found")
	})

	t.Run("save error", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "post_id", "comment", "created_at", "updated_at"},
					rows: [][]driver.Value{{int64(1), userID.String(), int64(2), "Old", now, now}},
				},
			},
			mockStep{
				resp: mockQueryResponse{err: errors.New("save failed")},
			},
		)
		repo := NewCommentRepository(db)

		err := repo.UpdateComment(ctx, entity.CommentEntity{
			ID:      1,
			UserID:  userID,
			PostID:  2,
			Comment: "Updated",
		})
		assert.EqualError(t, err, "save failed")
	})
}

