package repository

import (
	"context"
	"go_blog/core/domain/entity"

	"gorm.io/gorm"
)

type CommentRepositoryInterface interface {
	CreateComment(ctx context.Context, req entity.CommentEntity) error
	UpdateComment(ctx context.Context, req entity.CommentEntity) error
	DeleteComment(ctx context.Context, idComment int64) error
}

type CommentRepository struct {
	DB *gorm.DB
}

func NewCommentRepository(db *gorm.DB) CommentRepositoryInterface {
	return &CommentRepository{
		DB: db,
	}
}

// CreateComment implements CommentRepositoryInterface.
func (c *CommentRepository) CreateComment(ctx context.Context, req entity.CommentEntity) error {
	panic("unimplemented")
}

// DeleteComment implements CommentRepositoryInterface.
func (c *CommentRepository) DeleteComment(ctx context.Context, idComment int64) error {
	panic("unimplemented")
}

// UpdateComment implements CommentRepositoryInterface.
func (c *CommentRepository) UpdateComment(ctx context.Context, req entity.CommentEntity) error {
	panic("unimplemented")
}
