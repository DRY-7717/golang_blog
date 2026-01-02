package entity

import (
	"time"

	"github.com/google/uuid"
)

type PostEntity struct {
	ID           int64     `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	UserName     string    `json:"user_name"`
	CategoryID   int64     `json:"category_id"`
	CategoryName string    `json:"category_name"`
	Title        string    `json:"title"`
	Slug         string    `json:"slug"`
	Body         string    `json:"body"`
	ImageUrl     string    `json:"image_url"`
	IsActive     bool      `json:"is_active"`
	IsLike       bool      `json:"is_like"`
	LikeCount    int64     `json:"like_count"`
	CommentCount int64     `json:"comment_count"`
	CreatedAt    time.Time `json:"created_at"`
	User         UserEntity
	Category     CategoryEntity
	Comments     []CommentEntity `json:"comments"`
}
