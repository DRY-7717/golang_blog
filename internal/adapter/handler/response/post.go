package response

type PostResponse struct {
	ID           int64  `json:"id"`
	UserName     string `json:"user_name"`
	CategoryName string `json:"category_name"`
	Title        string `json:"title"`
	Slug         string `json:"slug"`
	Body         string `json:"body"`
	IsActive     bool   `json:"is_active"`
	IsLike       bool   `json:"is_like,omitempty"`
	LikePost     int64  `json:"like_post"`
	CreatedAt    string `json:"created_at"`
}
