package repository

import (
	"context"
	"database/sql/driver"
	"errors"
	"go_blog/core/domain/entity"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestLikeRepository_CreateLikePostUser(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"id"},
				rows: [][]driver.Value{{int64(1)}},
			},
		})
		repo := NewLikeRepository(db)

		err := repo.CreateLikePostUser(ctx, entity.LikeEntity{UserID: uuid.New(), PostId: 1})
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("create failed")},
		})
		repo := NewLikeRepository(db)

		err := repo.CreateLikePostUser(ctx, entity.LikeEntity{UserID: uuid.New(), PostId: 1})
		assert.EqualError(t, err, "create failed")
	})
}

func TestLikeRepository_DeleteLikePostUser(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{rowsAffected: 1},
		})
		repo := NewLikeRepository(db)

		err := repo.DeleteLikePostUser(ctx, entity.LikeEntity{UserID: uuid.New(), PostId: 1})
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("delete failed")},
		})
		repo := NewLikeRepository(db)

		err := repo.DeleteLikePostUser(ctx, entity.LikeEntity{UserID: uuid.New(), PostId: 1})
		assert.EqualError(t, err, "delete failed")
	})
}

func TestLikeRepository_ToggleLikePostUser(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("creates like when not found", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{err: errors.New("record not found")},
			},
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id"},
					rows: [][]driver.Value{{int64(1)}},
				},
			},
		)
		repo := NewLikeRepository(db)

		action, err := repo.ToggleLikePostUser(ctx, entity.LikeEntity{UserID: userID, PostId: 1})
		assert.NoError(t, err)
		assert.Equal(t, "create", action)
	})

	t.Run("deletes like when found", func(t *testing.T) {
		db := newMockGormDB(t,
			mockStep{
				resp: mockQueryResponse{
					cols: []string{"id", "user_id", "post_id"},
					rows: [][]driver.Value{{int64(1), userID.String(), int64(1)}},
				},
			},
			mockStep{
				resp: mockQueryResponse{rowsAffected: 1},
			},
		)
		repo := NewLikeRepository(db)

		action, err := repo.ToggleLikePostUser(ctx, entity.LikeEntity{UserID: userID, PostId: 1})
		assert.NoError(t, err)
		assert.Equal(t, "delete", action)
	})
}

