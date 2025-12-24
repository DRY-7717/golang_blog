package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Like struct {
	ID        int64          `gorm:"primaryKey,autoIncrement"`
	UserID    uuid.UUID      `gorm:"type:uuid;column:user_id;index:idx_likes_user_id"`
	postID    int64          `gorm:"column:post_id;index:idx_likes_post_id"`
	User      *User          `gorm:"foreignKey:user_id;references:id"`
	Post      *Post          `gorm:"foreignKey:post_id;references:id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
 