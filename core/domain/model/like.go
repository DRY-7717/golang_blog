package model

import (
	"time"

	"github.com/google/uuid"
)

type Like struct {
	ID        int64     `gorm:"primaryKey,autoIncrement"`
	UserID    uuid.UUID `gorm:"type:uuid;column:user_id;index:idx_likes_user_id"`
	PostID    int64     `gorm:"column:post_id;index:idx_likes_post_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
}

func (Like) TableName() string {
	return "likes"
}
