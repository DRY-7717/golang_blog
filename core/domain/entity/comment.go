package entity

import (
	"time"

	"github.com/google/uuid"
)

type CommentEntity struct {
	ID        int64     `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	UserName  string    `json:"user_name"`
	PostID    int64     `json:"post_id"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
	User      UserEntity
}
