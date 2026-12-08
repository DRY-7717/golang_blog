package service

import (
	"context"
	"go_blog/core/domain/entity"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestPostService(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("CreatePost generates slug and calls repo", func(t *testing.T) {
		repo := new(mockPostRepo)
		svc := NewPostService(repo)
		req := entity.PostEntity{Title: "Hello World Post"}

		repo.On("CreatePost", ctx, mock.MatchedBy(func(p entity.PostEntity) bool {
			return p.Title == "Hello World Post" && p.Slug == "hello-world-post"
		})).Return(nil).Once()

		err := svc.CreatePost(ctx, req)
		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("FindAllPost", func(t *testing.T) {
		repo := new(mockPostRepo)
		svc := NewPostService(repo)
		expected := []entity.PostEntity{{ID: 1, Title: "Go"}}
		repo.On("FindAllPost", ctx, userID, "Go", 1, 10).Return(expected, int64(1), nil).Once()

		res, total, err := svc.FindAllPost(ctx, userID, "Go", 1, 10)
		assert.NoError(t, err)
		assert.Equal(t, expected, res)
		assert.Equal(t, int64(1), total)
		repo.AssertExpectations(t)
	})

	t.Run("FindBySlugPost", func(t *testing.T) {
		repo := new(mockPostRepo)
		svc := NewPostService(repo)
		expected := &entity.PostEntity{ID: 1, Slug: "hello-world"}
		repo.On("FindBySlugPost", ctx, "hello-world", userID).Return(expected, nil).Once()

		res, err := svc.FindBySlugPost(ctx, "hello-world", userID)
		assert.NoError(t, err)
		assert.Equal(t, expected, res)
		repo.AssertExpectations(t)
	})

	t.Run("UpdatePost regenerates slug and calls repo", func(t *testing.T) {
		repo := new(mockPostRepo)
		svc := NewPostService(repo)
		req := entity.PostEntity{ID: 1, Title: "Updated Title"}

		repo.On("UpdatePost", ctx, mock.MatchedBy(func(p entity.PostEntity) bool {
			return p.ID == 1 && p.Slug == "updated-title"
		})).Return(nil).Once()

		err := svc.UpdatePost(ctx, req)
		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("DeletePost", func(t *testing.T) {
		repo := new(mockPostRepo)
		svc := NewPostService(repo)
		repo.On("DeletePost", ctx, int64(1)).Return(nil).Once()

		err := svc.DeletePost(ctx, 1)
		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})
}

