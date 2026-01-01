package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        uuid.UUID      `gorm:"type:uuid;column:id;primaryKey;default:gen_random_uuid()"`
	Name      string         `gorm:"column:name;not null"`
	Email     string         `gorm:"column:email;uniqueIndex;not null"`
	Address   string         `gorm:"column:address;not null"`
	Role      string         `gorm:"column:role;default:'user'"`
	Password  string         `gorm:"column:password;not null"`
	Posts     []Post         `gorm:"foreignKey:user_id;references:id"`
	Comments  []Comment      `gorm:"foreignKey:user_id;references:id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (User) TableName() string {
	return "users"
}
