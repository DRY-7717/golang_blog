package handler

import (
	"go_blog/core/domain/entity"
	"go_blog/core/service"
	"go_blog/internal/adapter/handler/request"
	"go_blog/internal/adapter/handler/response"
	"go_blog/utils/conv"
	"go_blog/utils/validation"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type CommentHandlerInterface interface {
	CreateComment(c *fiber.Ctx) error
	DeleteComment(c *fiber.Ctx) error
	UpdateComment(c *fiber.Ctx) error
}

type CommentHandler struct {
	CommentServiceInterface service.CommentServiceInterface
	Validator               *validator.Validate
}

func NewCommentHandler(commentServiceInterface service.CommentServiceInterface, validator *validator.Validate) CommentHandlerInterface {
	return &CommentHandler{
		CommentServiceInterface: commentServiceInterface,
		Validator:               validator,
	}
}

var parseUUID = uuid.Parse

// CreateComment implements CommentHandlerInterface.
func (ch *CommentHandler) CreateComment(c *fiber.Ctx) error {
	var (
		req     = request.CommentRequest{}
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] CreateComment - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreateComment - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	if err := ch.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreateComment - 3 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	userID, err := parseUUID(req.UserID)
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreateComment - 4")
		respErr.Message = "Invalid user_id format"
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	

	reqEntity := entity.CommentEntity{
		UserID:  userID,
		PostID:  req.PostID,
		Comment: req.Comment,
	}

	err = ch.CommentServiceInterface.CreateComment(ctx, reqEntity)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreateComment - 5 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "Create comment successfully"
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusCreated).JSON(resp)

}

// DeleteComment implements CommentHandlerInterface.
func (ch *CommentHandler) DeleteComment(c *fiber.Ctx) error {
	var (
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] DeleteComment - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	idParam := c.Params("id")
	id, err := conv.StringToInt64(idParam)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] DeleteComment - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	err = ch.CommentServiceInterface.DeleteComment(ctx, id)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] DeleteComment - 3 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "Delete comment successfully"
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusCreated).JSON(resp)

}

// UpdateComment implements CommentHandlerInterface.
func (ch *CommentHandler) UpdateComment(c *fiber.Ctx) error {
	var (
		req     = request.CommentRequest{}
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] UpdateComment - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	idParam := c.Params("id")
	id, err := conv.StringToInt64(idParam)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateComment - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateComment - 3 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	if err := ch.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateComment - 4 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	userID, err := parseUUID(req.UserID)
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateComment - 5")
		respErr.Message = "Invalid user_id format"
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	reqEntity := entity.CommentEntity{
		ID:      id,
		UserID:  userID,
		PostID:  req.PostID,
		Comment: req.Comment,
	}

	err = ch.CommentServiceInterface.UpdateComment(ctx, reqEntity)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateComment - 6 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "Update comment successfully"
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusCreated).JSON(resp)
}
