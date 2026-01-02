package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Post struct {
	ID           int64          `gorm:"primaryKey,autoIncrement"`
	UserID       uuid.UUID      `gorm:"type:uuid;column:user_id;index:idx_posts_user_id"`
	CategoryID   int64          `gorm:"column:category_id;index:idx_posts_category_id"`
	Title        string         `gorm:"column:title;not null"`
	Slug         string         `gorm:"column:slug;uniqueIndex;not null"`
	Body         string         `gorm:"column:body;not null"`
	ImageUrl     string         `gorm:"column:image_url;not null"`
	IsActive     bool           `gorm:"column:is_active;default:false"`
	User         *User          `gorm:"foreignKey:user_id;references:id"`
	Category     *Category      `gorm:"foreignKey:category_id;references:id"`
	Comments     []Comment      `gorm:"foreignKey:post_id;references:id"`
	IsLike       bool           `gorm:"-:migrate;column:is_like;->"`
	LikeCount    int64          `gorm:"-:migrate;column:like_count;->"`
	CommentCount int64          `gorm:"-:migrate;column:comment_count;->"`
	CreatedAt    time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time      `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

func (Post) TableName() string {
	return "posts"
}
