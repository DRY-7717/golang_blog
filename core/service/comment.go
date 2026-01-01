package service

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/repository"

	"github.com/rs/zerolog/log"
)

type CommentServiceInterface interface {
	CreateComment(ctx context.Context, req entity.CommentEntity) error
	UpdateComment(ctx context.Context, req entity.CommentEntity) error
	DeleteComment(ctx context.Context, idComment int64) error
}

type CommentService struct {
	CommentRepoInterface repository.CommentRepositoryInterface
	PostRepoInterface    repository.PostRepositoryInterface
}

func NewCommentService(commentRepoInterface repository.CommentRepositoryInterface, postRepoInterface repository.PostRepositoryInterface) CommentServiceInterface {
	return &CommentService{
		CommentRepoInterface: commentRepoInterface,
		PostRepoInterface:    postRepoInterface,
	}
}

// CreateComment implements CommentServiceInterface.
func (c *CommentService) CreateComment(ctx context.Context, req entity.CommentEntity) error {

	_, err := c.PostRepoInterface.FindByIDPost(ctx, req.PostID)

	if err != nil {
		log.Err(err).Msg("[SERVICE] CreateComment - 1")
		return err
	}

	return c.CommentRepoInterface.CreateComment(ctx, req)
}

// DeleteComment implements CommentServiceInterface.
func (c *CommentService) DeleteComment(ctx context.Context, idComment int64) error {
	return c.CommentRepoInterface.DeleteComment(ctx, idComment)
}

// UpdateComment implements CommentServiceInterface.
func (c *CommentService) UpdateComment(ctx context.Context, req entity.CommentEntity) error {
	_, err := c.PostRepoInterface.FindByIDPost(ctx, req.PostID)

	if err != nil {
		log.Err(err).Msg("[SERVICE] UpdateComment - 1")
		return err
	}

	return c.CommentRepoInterface.UpdateComment(ctx, req)
}
