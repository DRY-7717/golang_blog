package response

type CategoryResponse struct {
	ID        int64          `json:"id"`
	Name      string         `json:"name"`
	CreatedAt string         `json:"created_at"`
	PostCount int64          `json:"post_count"`
	Posts     []PostResponse `json:"posts,omitempty"`
}
