package list

import (
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"
	"go_blog/internal/adapter/handler/response"
)

func ToCommentEntityList(comments []model.Comment) []entity.CommentEntity {
	result := make([]entity.CommentEntity, len(comments))
	for i, c := range comments {
		result[i] = entity.CommentEntity{
			ID:        c.ID,
			UserID:    c.UserID,
			UserName:  c.User.Name,
			PostID:    c.PostID,
			Comment:   c.Comment,
			CreatedAt: c.CreatedAt,
		}
	}
	return result
}

func ToCommentResponseList(comments []entity.CommentEntity) []response.CommentResponse {
	result := make([]response.CommentResponse, len(comments))
	for i, c := range comments {
		result[i] = response.CommentResponse{
			ID:        c.ID,
			UserID:    c.UserID,
			UserName:  c.UserName,
			PostID:    c.PostID,
			Comment:   c.Comment,
			CreatedAt: c.CreatedAt.Format("02 Jan 2006 15:04:05"),
		}
	}
	return result
}
