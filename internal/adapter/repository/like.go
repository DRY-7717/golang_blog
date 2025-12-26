package repository

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type LikeRepositoryInterface interface {
	CreateLikePostUser(ctx context.Context, req entity.LikeEntity) error
	DeleteLikePostUser(ctx context.Context, req entity.LikeEntity) error
	ToggleLikePostUser(ctx context.Context, req entity.LikeEntity) (string, error)
}

type LikeRepository struct {
	DB *gorm.DB
}

func NewLikeRepository(db *gorm.DB) LikeRepositoryInterface {
	return &LikeRepository{
		DB: db,
	}
}

// CreateLikePostUser implements LikeRepositoryInterface.
func (l *LikeRepository) CreateLikePostUser(ctx context.Context, req entity.LikeEntity) error {

	modelLike := model.Like{
		UserID:   req.UserID,
		PostSlug: req.PostSlug,
	}

	if err := l.DB.Create(&modelLike).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] CreateLike - 1 ")
		return err
	}

	return nil
}

// DeleteLikePostUser implements LikeRepositoryInterface.
func (l *LikeRepository) DeleteLikePostUser(ctx context.Context, req entity.LikeEntity) error {
	modelLike := model.Like{}

	if err := l.DB.Where("user_id = ? and post_slug = ?", req.UserID, req.PostSlug).Delete(&modelLike).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] DeleteLike - 2 ")
		return err
	}

	return nil
}

// ToggleLikePostUser implements LikeRepositoryInterface.
func (l *LikeRepository) ToggleLikePostUser(ctx context.Context, req entity.LikeEntity) (string, error) {
	modelLike := model.Like{}
	err := l.DB.Where("user_id = ? and post_slug = ?", req.UserID, req.PostSlug).First(&modelLike).Error
	if err != nil {
		return "create", l.CreateLikePostUser(ctx, req)
	} else {
		return "delete", l.DeleteLikePostUser(ctx, req)
	}

}
