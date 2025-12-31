package model

import (
	"time"

	"github.com/google/uuid"
)

type Comment struct {
	ID        int64     `gorm:"primaryKey,autoIncrement"`
	UserID    uuid.UUID `gorm:"type:uuid;column:user_id;index:idx_comments_user_id"`
	PostID    int64     `gorm:"column:post_id;index:idx_comments_post_id"`
	Comment   string    `gorm:"column:comment;not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
}

func (Comment) TableName() string {
	return "comments"
}
