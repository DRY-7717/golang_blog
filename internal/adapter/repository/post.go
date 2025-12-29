package repository

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"
	"go_blog/utils/pagination"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type PostRepositoryInterface interface {
	CreatePost(ctx context.Context, req entity.PostEntity) error
	FindAllPost(ctx context.Context, search string, page, pageSize int) ([]entity.PostEntity, int64, error)
	FindByIDPost(ctx context.Context, slug string) (*entity.PostEntity, error)
	UpdatePost(ctx context.Context, req entity.PostEntity) error
	DeletePost(ctx context.Context, slug string) error
}

type PostRepository struct {
	DB *gorm.DB
}

func NewPostRepository(db *gorm.DB) PostRepositoryInterface {
	return &PostRepository{
		DB: db,
	}
}

// CreatePost implements PostRepositoryInterface.
func (p *PostRepository) CreatePost(ctx context.Context, req entity.PostEntity) error {

	modelPost := model.Post{
		UserID:     req.UserID,
		CategoryID: req.CategoryID,
		Title:      req.Title,
		Slug:       req.Slug,
		Body:       req.Body,
		IsActive:   req.IsActive,
	}

	if err := p.DB.Create(&modelPost).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] CreatePost - 1 ")
		return err
	}
	return nil
}

// FindAllPost implements PostRepositoryInterface.
func (p *PostRepository) FindAllPost(ctx context.Context, search string, page int, pageSize int) ([]entity.PostEntity, int64, error) {
	var (
		total     int64
		modelPost []model.Post
	)

	query := p.DB.Model(&model.Post{})

	if search != "" {
		query = query.Where("title ilike ?", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] FindAllPost - 1 ")
		return nil, 0, err
	}
	err := query.Select(`
						posts.id, 
						posts.user_id, 
						posts.category_id, 
						posts.title, 
						posts.slug, 
						posts.body, 
						posts.is_active, 
						posts.created_at, 
						exists (select 1 from likes l where l.user_id = posts.user_id and l.post_slug = posts.slug) as is_like,
						(select count(*) from likes where likes.post_slug = posts.slug) as like_post`).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name")
		}).Preload("Category", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "name")
	}).Scopes(pagination.Paginate(page, pageSize)).
		Order("created_at desc").
		Find(&modelPost).Error

	if err != nil {
		log.Err(err).Msg("[REPOSITORY] FindAllPost - 2 ")
		return nil, 0, err
	}

	postEntities := make([]entity.PostEntity, 0, len(modelPost))
	for _, post := range modelPost {
		postEntities = append(postEntities, entity.PostEntity{
			ID:           post.ID,
			UserID:       post.UserID,
			UserName:     post.User.Name,
			CategoryID:   post.CategoryID,
			CategoryName: post.Category.Name,
			Title:        post.Title,
			Slug:         post.Slug,
			Body:         post.Body,
			IsActive:     post.IsActive,
			IsLike:       post.IsLike,
			LikePost:     post.LikePost,
			CreatedAt:    post.CreatedAt,
		})
	}

	return postEntities, total, nil

}

// FindByIDPost implements PostRepositoryInterface.
func (p *PostRepository) FindByIDPost(ctx context.Context, slug string) (*entity.PostEntity, error) {

	modelPost := model.Post{}

	err := p.DB.Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "name")
	}).Preload("Category", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "name")
	}).Where("slug = ?", slug).
		Order("created_at desc").
		First(&modelPost).Error

	if err != nil {
		log.Err(err).Msg("[REPOSITORY] FindByIDPost - 1 ")
		return nil, err
	}

	postEntity := &entity.PostEntity{
		ID:           modelPost.ID,
		UserID:       modelPost.UserID,
		UserName:     modelPost.User.Name,
		CategoryID:   modelPost.CategoryID,
		CategoryName: modelPost.Category.Name,
		Title:        modelPost.Title,
		Slug:         modelPost.Slug,
		Body:         modelPost.Body,
		IsActive:     modelPost.IsActive,
		CreatedAt:    modelPost.CreatedAt,
	}

	return postEntity, nil
}

// UpdatePost implements PostRepositoryInterface.
func (p *PostRepository) UpdatePost(ctx context.Context, req entity.PostEntity) error {

	modelPost := model.Post{}

	if err := p.DB.Where("slug = ?", req.Slug).First(&modelPost).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] UpdatePost - 1 ")
		return err
	}

	modelPost.UserID = req.UserID
	modelPost.CategoryID = req.CategoryID
	modelPost.Title = req.Title
	modelPost.Slug = req.Slug
	modelPost.Body = req.Body
	modelPost.IsActive = req.IsActive

	if err := p.DB.Save(&modelPost).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] UpdatePost - 2 ")
		return err
	}

	return nil

}

// DeletePost implements PostRepositoryInterface.
func (p *PostRepository) DeletePost(ctx context.Context, slug string) error {
	modelPost := model.Post{}

	if err := p.DB.Where("slug = ?", slug).First(&modelPost).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] DeletePost - 1 ")
		return err
	}

	if err := p.DB.Delete(&modelPost).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] DeletePost - 2 ")
		return err
	}

	return nil
}
