package request

type PostRequest struct {
	UserID     string `json:"user_id" validate:"required,uuid4"`
	CategoryID int64  `json:"category_id" validate:"required"`
	Title      string `json:"title" validate:"required"`
	Body       string `json:"body" validate:"required"`
	ImageUrl   string `json:"image_url" validate:"required"`
	IsActive   bool   `json:"is_active"`
}
