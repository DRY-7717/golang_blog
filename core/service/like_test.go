package service

import (
	"context"
	"errors"
	"go_blog/core/domain/entity"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestLikeService_LikePostUser(t *testing.T) {
	ctx := context.Background()
	req := entity.LikeEntity{UserID: uuid.New(), PostId: 1}

	t.Run("success", func(t *testing.T) {
		likeRepo := new(mockLikeRepo)
		postRepo := new(mockPostRepo)
		svc := NewLikeService(likeRepo, postRepo)

		postRepo.On("FindByIDPost", ctx, int64(1)).Return(&entity.PostEntity{ID: 1}, nil).Once()
		likeRepo.On("ToggleLikePostUser", ctx, req).Return("create", nil).Once()

		action, err := svc.LikePostUser(ctx, req)
		assert.NoError(t, err)
		assert.Equal(t, "create", action)
		postRepo.AssertExpectations(t)
		likeRepo.AssertExpectations(t)
	})

	t.Run("post not found", func(t *testing.T) {
		likeRepo := new(mockLikeRepo)
		postRepo := new(mockPostRepo)
		svc := NewLikeService(likeRepo, postRepo)

		postRepo.On("FindByIDPost", ctx, int64(1)).Return(nil, errors.New("post not found")).Once()

		action, err := svc.LikePostUser(ctx, req)
		assert.EqualError(t, err, "post not found")
		assert.Empty(t, action)
		postRepo.AssertExpectations(t)
	})
}

