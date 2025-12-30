package request

type LikeRequest struct {
	UserID string `json:"user_id" validate:"required,uuid4"`
	PostID string `json:"post_id" validate:"required"`
}
