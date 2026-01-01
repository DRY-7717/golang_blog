package request

type CommentRequest struct {
	UserID  string `json:"user_id" validate:"required,uuid4"`
	PostID  int64  `json:"post_id" validate:"required"`
	Comment string `json:"comment" validate:"required"`
}
