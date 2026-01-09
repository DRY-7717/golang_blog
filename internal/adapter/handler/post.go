package handler

import (
	"fmt"
	"go_blog/core/domain/entity"
	"go_blog/core/service"
	"go_blog/internal/adapter/handler/request"
	"go_blog/internal/adapter/handler/response"
	"go_blog/utils/conv"
	"go_blog/utils/list"
	"go_blog/utils/pagination"
	"go_blog/utils/validation"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type PostHandlerInterface interface {
	CreatePost(c *fiber.Ctx) error
	FindAllPost(c *fiber.Ctx) error
	FindBySlugPost(c *fiber.Ctx) error
	UpdatePost(c *fiber.Ctx) error
	DeletePost(c *fiber.Ctx) error
}

type PostHandler struct {
	PostServiceInterface service.PostServiceInterface
	Validator            *validator.Validate
}

func NewPostHandler(postServiceInterface service.PostServiceInterface, validator *validator.Validate) PostHandlerInterface {
	return &PostHandler{
		PostServiceInterface: postServiceInterface,
		Validator:            validator,
	}
}

// CreatePost implements PostHandlerInterface.
func (p *PostHandler) CreatePost(c *fiber.Ctx) error {
	var (
		req     = request.PostRequest{}
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] CreatePost - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreatePost - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	if err := p.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreatePost - 3 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreatePost - 4")
		respErr.Message = "Invalid user_id format"
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	reqEntity := entity.PostEntity{
		UserID:     userID,
		CategoryID: req.CategoryID,
		Title:      req.Title,
		Body:       req.Body,
		ImageUrl:   req.ImageUrl,
		IsActive:   req.IsActive,
	}

	err = p.PostServiceInterface.CreatePost(ctx, reqEntity)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreatePost - 5 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "Create post successfully"
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusCreated).JSON(resp)
}

// FindAllPost implements PostHandlerInterface.
func (p *PostHandler) FindAllPost(c *fiber.Ctx) error {
	var (
		respPost = []response.PostResponse{}
		resp     = response.SuccessResponseDefault{}
		respErr  = response.ErrorResponseDefault{}
		ctx      = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] FindAllPost - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	page, pageSize := pagination.GetPaginationParams(c)
	search := c.Query("search")

	fmt.Println(search)
	results, total, err := p.PostServiceInterface.FindAllPost(ctx, user, search, page, pageSize)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] FindAllPost - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	for _, result := range results {
		respPost = append(respPost, response.PostResponse{
			ID:           result.ID,
			UserName:     result.UserName,
			CategoryName: result.CategoryName,
			Title:        result.Title,
			Slug:         result.Slug,
			Body:         result.Body,
			ImageUrl:     result.ImageUrl,
			IsActive:     result.IsActive,
			LikeCount:    result.LikeCount,
			CommentCount: result.CommentCount,
			CreatedAt:    result.CreatedAt.Format("02 Jan 2006 15:04:05"),
		})
	}

	paginationMeta := pagination.CalculatePaginationMeta(page, pageSize, total)

	resp.Meta.Message = "Fetch all post successfully"
	resp.Meta.Status = true
	resp.Data = respPost
	resp.Pagination = &paginationMeta
	return c.Status(fiber.StatusOK).JSON(resp)

}

// FindBySlugPost implements PostHandlerInterface.
func (p *PostHandler) FindBySlugPost(c *fiber.Ctx) error {
	var (
		respPost = response.PostResponse{}
		resp     = response.SuccessResponseDefault{}
		respErr  = response.ErrorResponseDefault{}
		ctx      = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] FindBySlugPost - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	slug := c.Params("slug")
	result, err := p.PostServiceInterface.FindBySlugPost(ctx, slug)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] FindBySlugPost - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	respPost.ID = result.ID
	respPost.UserName = result.UserName
	respPost.CategoryName = result.CategoryName
	respPost.Title = result.Title
	respPost.Slug = result.Slug
	respPost.Body = result.Body
	respPost.ImageUrl = result.ImageUrl
	respPost.IsActive = result.IsActive
	respPost.LikeCount = result.LikeCount
	respPost.CommentCount = result.CommentCount
	respPost.CreatedAt = result.CreatedAt.Format("02 Jan 2006 15:04:05")
	respPost.Comments = list.ToCommentResponseList(result.Comments)

	resp.Meta.Message = "Fetch all post by id successfully"
	resp.Meta.Status = true
	resp.Data = respPost
	resp.Pagination = nil
	return c.Status(fiber.StatusOK).JSON(resp)

}

// UpdatePost implements PostHandlerInterface.
func (p *PostHandler) UpdatePost(c *fiber.Ctx) error {
	var (
		req     = request.PostRequest{}
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] UpdatePost - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	idParam := c.Params("id")
	id, err := conv.StringToInt64(idParam)

	fmt.Println("ini id", id)
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdatePost - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdatePost - 3 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	if err := p.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdatePost - 4 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdatePost - 5")
		respErr.Message = "Invalid menu_id format"
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	reqEntity := entity.PostEntity{
		ID:         id,
		UserID:     userID,
		CategoryID: req.CategoryID,
		Title:      req.Title,
		Body:       req.Body,
		ImageUrl:   req.ImageUrl,
		IsActive:   req.IsActive,
	}

	err = p.PostServiceInterface.UpdatePost(ctx, reqEntity)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdatePost - 6 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "Update post successfully"
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusCreated).JSON(resp)

}

// DeletePost implements PostHandlerInterface.
func (p *PostHandler) DeletePost(c *fiber.Ctx) error {
	var (
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] DeletePost - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	idParam := c.Params("id")
	id, err := conv.StringToInt64(idParam)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] DeletePost - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	err = p.PostServiceInterface.DeletePost(ctx, id)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] DeletePost - 3 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "Delete post successfully"
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusCreated).JSON(resp)

}
