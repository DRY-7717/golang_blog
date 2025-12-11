package request

type GeneratedNewsContentRequest struct {
	Title string `json:"title" validate:"required"`
}
