package model

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID        int64          `gorm:"primaryKey,autoIncrement"`
	Name      string         `gorm:"column:name;not null;"`
	Posts     []Post         `gorm:"foreignKey:category_id;references:id"`
	PostCount int64          `gorm:"-:migrate;column:post_count;->"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (Category) TableName() string {
	return "categories"
}
