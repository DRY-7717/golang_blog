package service

import (
	"context"
	"errors"
	"go_blog/core/domain/entity"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCommentService_CreateComment(t *testing.T) {
	ctx := context.Background()
	req := entity.CommentEntity{UserID: uuid.New(), PostID: 1, Comment: "Hello"}

	t.Run("success", func(t *testing.T) {
		commentRepo := new(mockCommentRepo)
		postRepo := new(mockPostRepo)
		svc := NewCommentService(commentRepo, postRepo)

		postRepo.On("FindByIDPost", ctx, int64(1)).Return(&entity.PostEntity{ID: 1}, nil).Once()
		commentRepo.On("CreateComment", ctx, req).Return(nil).Once()

		err := svc.CreateComment(ctx, req)
		assert.NoError(t, err)
		postRepo.AssertExpectations(t)
		commentRepo.AssertExpectations(t)
	})

	t.Run("post not found", func(t *testing.T) {
		commentRepo := new(mockCommentRepo)
		postRepo := new(mockPostRepo)
		svc := NewCommentService(commentRepo, postRepo)

		postRepo.On("FindByIDPost", ctx, int64(1)).Return(nil, errors.New("post not found")).Once()

		err := svc.CreateComment(ctx, req)
		assert.EqualError(t, err, "post not found")
		postRepo.AssertExpectations(t)
	})
}

func TestCommentService_UpdateComment(t *testing.T) {
	ctx := context.Background()
	req := entity.CommentEntity{ID: 10, UserID: uuid.New(), PostID: 1, Comment: "Updated"}

	t.Run("success", func(t *testing.T) {
		commentRepo := new(mockCommentRepo)
		postRepo := new(mockPostRepo)
		svc := NewCommentService(commentRepo, postRepo)

		postRepo.On("FindByIDPost", ctx, int64(1)).Return(&entity.PostEntity{ID: 1}, nil).Once()
		commentRepo.On("UpdateComment", ctx, req).Return(nil).Once()

		err := svc.UpdateComment(ctx, req)
		assert.NoError(t, err)
		postRepo.AssertExpectations(t)
		commentRepo.AssertExpectations(t)
	})

	t.Run("post not found", func(t *testing.T) {
		commentRepo := new(mockCommentRepo)
		postRepo := new(mockPostRepo)
		svc := NewCommentService(commentRepo, postRepo)

		postRepo.On("FindByIDPost", ctx, int64(1)).Return(nil, errors.New("post not found")).Once()

		err := svc.UpdateComment(ctx, req)
		assert.EqualError(t, err, "post not found")
		postRepo.AssertExpectations(t)
	})
}

func TestCommentService_DeleteComment(t *testing.T) {
	ctx := context.Background()
	commentRepo := new(mockCommentRepo)
	postRepo := new(mockPostRepo)
	svc := NewCommentService(commentRepo, postRepo)

	commentRepo.On("DeleteComment", ctx, int64(5)).Return(nil).Once()

	err := svc.DeleteComment(ctx, 5)
	assert.NoError(t, err)
	commentRepo.AssertExpectations(t)
}

