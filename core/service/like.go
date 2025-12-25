package service

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/repository"

	"github.com/rs/zerolog/log"
)

type LikeServiceInterface interface {
	ToggleLike(ctx context.Context, req entity.LikeEntity) error
}

type LikeService struct {
	LikeRepoInterface repository.LikeRepositoryInterface
	PostRepoInterface repository.PostRepositoryInterface
}

func NewLikeService(likeRepoInterface repository.LikeRepositoryInterface, postRepoInterface repository.PostRepositoryInterface) LikeServiceInterface {
	return &LikeService{
		LikeRepoInterface: likeRepoInterface,
		PostRepoInterface: postRepoInterface,
	}
}

// ToggleLike implements LikeServiceInterface.
func (l *LikeService) ToggleLike(ctx context.Context, req entity.LikeEntity) error {

	_, err := l.PostRepoInterface.FindByIDPost(ctx, req.PostSlug)
	if err != nil {
		log.Err(err).Msg("[SERVICE] ToogleLIke - 1")
		return err
	}

	_, err = l.LikeRepoInterface.FindLikeByUserPost(ctx, req.UserID, req.PostSlug)

	if err != nil {
		return l.LikeRepoInterface.CreateLikePostUser(ctx, req)
	} else {
		return l.LikeRepoInterface.DeleteLikePostUser(ctx)
	}

}
