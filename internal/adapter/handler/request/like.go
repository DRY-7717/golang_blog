package request

type LikeRequest struct {
	UserID   string `json:"user_id" validate:"required,uuid4"`
	PostSlug string `json:"post_slug" validate:"required"`
}
