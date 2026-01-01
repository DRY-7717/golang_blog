package list

import (
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"
	"go_blog/internal/adapter/handler/response"
)

func ToPostEntityList(posts []model.Post) []entity.PostEntity {
	result := make([]entity.PostEntity, len(posts))
	for i, p := range posts {
		result[i] = entity.PostEntity{
			ID:           p.ID,
			UserName:     p.User.Name,
			CategoryName: p.Category.Name,
			Title:        p.Title,
			Slug:         p.Slug,
			Body:         p.Body,
			IsActive:     p.IsActive,
			LikeCount:    p.LikeCount,
			CommentCount: p.CommentCount,
			CreatedAt:    p.CreatedAt,
		}
	}
	return result
}

func ToPostResponseList(posts []entity.PostEntity) []response.PostResponse {
	result := make([]response.PostResponse, len(posts))
	for i, p := range posts {
		result[i] = response.PostResponse{
			ID:           p.ID,
			UserName:     p.UserName,
			CategoryName: p.CategoryName,
			Title:        p.Title,
			Slug:         p.Slug,
			Body:         p.Body,
			IsActive:     p.IsActive,
			LikeCount:    p.LikeCount,
			CommentCount: p.CommentCount,
			CreatedAt:    p.CreatedAt.Format("02 Jan 2006 15:04:05"),
		}
	}
	return result
}
