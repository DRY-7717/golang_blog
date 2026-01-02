package response

type PostResponse struct {
	ID           int64             `json:"id"`
	UserName     string            `json:"user_name"`
	CategoryName string            `json:"category_name"`
	Title        string            `json:"title"`
	Slug         string            `json:"slug"`
	Body         string            `json:"body"`
	ImageUrl     string            `json:"image_url"`
	IsActive     bool              `json:"is_active"`
	IsLike       bool              `json:"is_like,omitempty"`
	LikeCount    int64             `json:"like_count"`
	CommentCount int64             `json:"comment_count"`
	CreatedAt    string            `json:"created_at"`
	Comments     []CommentResponse `json:"comments,omitempty"`
}
