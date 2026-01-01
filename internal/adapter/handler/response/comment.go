package response

import (
	"github.com/google/uuid"
)

type CommentResponse struct {
	ID        int64     `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	UserName  string    `json:"user_name"`
	PostID    int64     `json:"post_id"`
	Comment   string    `json:"comment"`
	CreatedAt string    `json:"created_at"`
}
