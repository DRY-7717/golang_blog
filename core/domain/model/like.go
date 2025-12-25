package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Like struct {
	ID        int64          `gorm:"primaryKey,autoIncrement"`
	UserID    uuid.UUID      `gorm:"type:uuid;column:user_id;index:idx_likes_user_id"`
	PostSlug  string         `gorm:"column:post_slug;index:idx_likes_post_slug"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
