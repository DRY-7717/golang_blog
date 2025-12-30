package service

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/repository"

	"github.com/rs/zerolog/log"
)

type LikeServiceInterface interface {
	LikePostUser(ctx context.Context, req entity.LikeEntity) (string, error)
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

// LikePostUser implements LikeServiceInterface.
func (l *LikeService) LikePostUser(ctx context.Context, req entity.LikeEntity) (string, error) {

	_, err := l.PostRepoInterface.FindBySlugPost(ctx, req.PostSlug)
	if err != nil {
		log.Err(err).Msg("[SERVICE] ToogleLIke - 1")
		return "", err
	}
	return l.LikeRepoInterface.ToggleLikePostUser(ctx, req)
}
