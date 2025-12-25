package repository

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type LikeRepositoryInterface interface {
	CreateLikePostUser(ctx context.Context, req entity.LikeEntity) error
	DeleteLikePostUser(ctx context.Context) error
	FindLikeByUserPost(ctx context.Context, userID uuid.UUID, postSlug string) (*entity.LikeEntity, error)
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
func (l *LikeRepository) DeleteLikePostUser(ctx context.Context) error {
	modelLike := model.Like{}

	if err := l.DB.Delete(&modelLike).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] DeleteLike - 2 ")
		return err
	}

	return nil
}

// FindLikeByUserPost implements LikeRepositoryInterface.
func (l *LikeRepository) FindLikeByUserPost(ctx context.Context, userID uuid.UUID, postSlug string) (*entity.LikeEntity, error) {

	modelLike := model.Like{}

	if err := l.DB.Where("user_id = ? and post_slug = ?", userID, postSlug).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] FindLikeByUserPost - 1 ")
		return nil, err
	}

	return &entity.LikeEntity{
		ID:       modelLike.ID,
		UserID:   modelLike.UserID,
		PostSlug: modelLike.PostSlug,
	}, nil

}
