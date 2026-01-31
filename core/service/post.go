package service

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/repository"

	"github.com/google/uuid"
	"github.com/gosimple/slug"
)

type PostServiceInterface interface {
	CreatePost(ctx context.Context, req entity.PostEntity) error
	FindAllPost(ctx context.Context, userID uuid.UUID, search string, page, pageSize int) ([]entity.PostEntity, int64, error)
	FindBySlugPost(ctx context.Context, slug string, userID uuid.UUID) (*entity.PostEntity, error)
	UpdatePost(ctx context.Context, req entity.PostEntity) error
	DeletePost(ctx context.Context, id int64) error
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
func (p *PostService) FindAllPost(ctx context.Context, userID uuid.UUID, search string, page int, pageSize int) ([]entity.PostEntity, int64, error) {
	return p.PostRepoInterface.FindAllPost(ctx, userID, search, page, pageSize)
}

// FindBySlugPost implements PostServiceInterface.
func (p *PostService) FindBySlugPost(ctx context.Context, slug string, userID uuid.UUID) (*entity.PostEntity, error) {
	return p.PostRepoInterface.FindBySlugPost(ctx, slug, userID)
}

// UpdatePost implements PostServiceInterface.
func (p *PostService) UpdatePost(ctx context.Context, req entity.PostEntity) error {

	req.Slug = slug.Make(req.Title)
	return p.PostRepoInterface.UpdatePost(ctx, req)

}

// DeletePost implements PostServiceInterface.
func (p *PostService) DeletePost(ctx context.Context, id int64) error {
	return p.PostRepoInterface.DeletePost(ctx, id)
}
