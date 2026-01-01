package service

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/repository"
)

type CommentServiceInterface interface {
	CreateComment(ctx context.Context, req entity.CommentEntity) error
	UpdateComment(ctx context.Context, req entity.CommentEntity) error
	DeleteComment(ctx context.Context, idComment int64) error
}

type CommentService struct {
	CommentRepoInterface repository.CommentRepositoryInterface
}

func NewCommentService(commenRepoInterface repository.CommentRepositoryInterface) CommentServiceInterface {
	return &CommentService{
		CommentRepoInterface: commenRepoInterface,
	}
}

// CreateComment implements CommentServiceInterface.
func (c *CommentService) CreateComment(ctx context.Context, req entity.CommentEntity) error {
	return c.CommentRepoInterface.CreateComment(ctx, req)
}

// DeleteComment implements CommentServiceInterface.
func (c *CommentService) DeleteComment(ctx context.Context, idComment int64) error {
	return c.CommentRepoInterface.DeleteComment(ctx, idComment)
}

// UpdateComment implements CommentServiceInterface.
func (c *CommentService) UpdateComment(ctx context.Context, req entity.CommentEntity) error {
	return c.CommentRepoInterface.UpdateComment(ctx, req)
}
