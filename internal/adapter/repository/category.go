package repository

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"
	"go_blog/internal/adapter/repository/scope"
	"go_blog/utils/list"
	"go_blog/utils/pagination"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type CategoryRepoistoryInterface interface {
	CreateCategory(ctx context.Context, req entity.CategoryEntity) error
	FindAllCategory(ctx context.Context, search string, page, pageSize int) ([]entity.CategoryEntity, int64, error)
	FindByIDCategory(ctx context.Context, id int64) (*entity.CategoryEntity, error)
	UpdateCategory(ctx context.Context, req entity.CategoryEntity) error
	DeleteCategory(ctx context.Context, id int64) error
}

type CategoryRepository struct {
	DB *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepoistoryInterface {
	return &CategoryRepository{
		DB: db,
	}
}

// CreateCategory implements CategoryRepoistoryInterface.
func (c *CategoryRepository) CreateCategory(ctx context.Context, req entity.CategoryEntity) error {

	modelCategory := model.Category{
		Name: req.Name,
	}

	if err := c.DB.Create(&modelCategory).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] CreateCategory - 1 ")
		return err
	}

	return nil

}

// FindAllCategory implements CategoryRepoistoryInterface.
func (c *CategoryRepository) FindAllCategory(ctx context.Context, search string, page, pageSize int) ([]entity.CategoryEntity, int64, error) {

	var (
		total         int64
		modelCategory []model.Category
	)

	query := c.DB.Model(&model.Category{}).
		Select(`
        categories.id,
        categories.name,
        categories.created_at,
        (select count(*) from posts where posts.category_id = categories.id and posts.deleted_at is null) as post_count
    `)

	if search != "" {
		// untuk postgresql untuk query like bukan pakai like tapi ilike
		query = query.Where("name ilike ?", "%"+search+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		log.Err(err).Msg("[REPOSITORY] FindAllCategory - 1")
		return nil, 0, err
	}

	err = query.Order("created_at desc").Scopes(pagination.Paginate(page, pageSize)).Scan(&modelCategory).Error
	if err != nil {
		log.Err(err).Msg("[REPOSITORY] UpdateCategory - 2 ")
		return nil, 0, err
	}

	categoryEntities := make([]entity.CategoryEntity, 0, len(modelCategory))

	for _, data := range modelCategory {
		categoryEntities = append(categoryEntities, entity.CategoryEntity{
			ID:        data.ID,
			Name:      data.Name,
			CreatedAt: data.CreatedAt,
			PostCount: data.PostCount,
		})
	}

	return categoryEntities, total, nil

}

// FindByIDCategory implements CategoryRepoistoryInterface.
func (c *CategoryRepository) FindByIDCategory(ctx context.Context, id int64) (*entity.CategoryEntity, error) {
	modelCategory := model.Category{}

	err := c.DB.Select(`categories.id,
        categories.name,
        categories.created_at,
        (select count(*) from posts where posts.category_id = categories.id and posts.deleted_at is null) as post_count`).
		Preload("Posts", func(db *gorm.DB) *gorm.DB {
			return db.Scopes(scope.SelectPostsWithLikeAndCommentCount)
		}).
		Preload("Posts.User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name")
		}).
		Preload("Posts.Category", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name")
		}).
		Where("id = ?", id).
		Order("created_at desc").
		First(&modelCategory).Error

	if err != nil {
		log.Err(err).Msg("[REPOSITORY] FindByIDCategory - 1 ")
		return nil, err
	}

	categoryEntity := &entity.CategoryEntity{
		ID:        modelCategory.ID,
		Name:      modelCategory.Name,
		CreatedAt: modelCategory.CreatedAt,
		PostCount: modelCategory.PostCount,
		Posts:     list.ToPostEntityList(modelCategory.Posts),
	}

	return categoryEntity, nil

}

// UpdateCategory implements CategoryRepoistoryInterface.
func (c *CategoryRepository) UpdateCategory(ctx context.Context, req entity.CategoryEntity) error {
	modelCategory := model.Category{}

	if err := c.DB.Where("id = ?", req.ID).First(&modelCategory).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] UpdateCategory - 1 ")
		return err
	}

	modelCategory.Name = req.Name

	if err := c.DB.Save(&modelCategory).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] UpdateCategory - 2 ")
		return err
	}

	return nil
}

// DeleteCategory implements CategoryRepoistoryInterface.
func (c *CategoryRepository) DeleteCategory(ctx context.Context, id int64) error {

	modelCategory := model.Category{}
	if err := c.DB.Where("id = ?", id).First(&modelCategory).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] UpdateCategory - 1 ")
		return err
	}

	if err := c.DB.Delete(&modelCategory).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] DeleteCategory - 2 ")
		return err
	}

	return nil
}
