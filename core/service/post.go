package service

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/repository"

	"github.com/gosimple/slug"
	"github.com/rs/zerolog/log"
)

type PostServiceInterface interface {
	CreatePost(ctx context.Context, req entity.PostEntity) error
	FindAllPost(ctx context.Context, search string, page, pageSize int) ([]entity.PostEntity, int64, error)
	FindByIDPost(ctx context.Context, slug string) (*entity.PostEntity, error)
	UpdatePost(ctx context.Context, req entity.PostEntity) error
	DeletePost(ctx context.Context, slug string) error
}

type PostService struct {
	PostRepoInterface repository.PostRepositoryInterface
}

func NewPostService(postRepoInterface repository.PostRepositoryInterface) PostServiceInterface {
	return &PostService{
		PostRepoInterface: postRepoInterface,
	}
}

// CreatePost implements PostServiceInterface.
func (p *PostService) CreatePost(ctx context.Context, req entity.PostEntity) error {
	req.Slug = slug.Make(req.Title)
	return p.PostRepoInterface.CreatePost(ctx, req)
}

// FindAllPost implements PostServiceInterface.
func (p *PostService) FindAllPost(ctx context.Context, search string, page int, pageSize int) ([]entity.PostEntity, int64, error) {
	return p.PostRepoInterface.FindAllPost(ctx, search, page, pageSize)
}

// FindByIDPost implements PostServiceInterface.
func (p *PostService) FindByIDPost(ctx context.Context, slug string) (*entity.PostEntity, error) {
	return p.PostRepoInterface.FindByIDPost(ctx, slug)
}

// UpdatePost implements PostServiceInterface.
func (p *PostService) UpdatePost(ctx context.Context, req entity.PostEntity) error {

	_, err := p.PostRepoInterface.FindByIDPost(ctx, req.Slug)
	if err != nil {
		log.Err(err).Msg("[Service] UpdatePost - 1")
		return err
	}
	req.Slug = slug.Make(req.Title)
	return p.PostRepoInterface.UpdatePost(ctx, req)

}

// DeletePost implements PostServiceInterface.
func (p *PostService) DeletePost(ctx context.Context, slug string) error {

	return p.PostRepoInterface.DeletePost(ctx, slug)
}
