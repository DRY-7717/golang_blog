package model

import (
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID        int64     `gorm:"primaryKey,autoIncrement"`
	UserID    uuid.UUID `gorm:"type:uuid;column:user_id;index:idx_refresh_tokens_user_id"`
	Token     string    `gorm:"column:token;not null"`
	ExpiredAt time.Time `gorm:"column:expired_at;not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}
