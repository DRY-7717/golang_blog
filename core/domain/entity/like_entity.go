package entity

import "github.com/google/uuid"

type LikeEntity struct {
	UserID uuid.UUID `json:"user_id"`
	PostID int64     `json:"post_id"`
}
