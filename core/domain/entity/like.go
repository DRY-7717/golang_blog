package entity

import "github.com/google/uuid"

type LikeEntity struct {
	ID     int64     `json:"id"`
	UserID uuid.UUID `json:"user_id"`
	PostId int64     `json:"post_id"`
}
