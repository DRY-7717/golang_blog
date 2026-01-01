package repository

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"

	"github.com/rs/zerolog/log"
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
	modelComment := model.Comment{
		UserID:  req.UserID,
		PostID:  req.PostID,
		Comment: req.Comment,
	}

	if err := c.DB.Create(&modelComment).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] CreateComment - 1 ")
		return err
	}

	return nil

}

// DeleteComment implements CommentRepositoryInterface.
func (c *CommentRepository) DeleteComment(ctx context.Context, idComment int64) error {
	modelComment := model.Comment{}

	if err := c.DB.Where("id = ?", idComment).Delete(&modelComment).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] DeleteComment - 1 ")
		return err
	}

	return nil

}

// UpdateComment implements CommentRepositoryInterface.
func (c *CommentRepository) UpdateComment(ctx context.Context, req entity.CommentEntity) error {
	modelComment := model.Comment{}

	if err := c.DB.Where("id = ?", req.ID).First(&modelComment).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] UpdateComment - 1 ")
		return err
	}

	modelComment.UserID = req.UserID
	modelComment.PostID = req.PostID
	modelComment.Comment = req.Comment

	if err := c.DB.Save(&modelComment).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] UpdateComment - 2 ")
		return err
	}

	return nil 

}
