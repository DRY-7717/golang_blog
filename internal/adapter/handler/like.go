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

type LikeHandlerInterface interface {
	ToggleLike(c *fiber.Ctx) error
}

type LikeHandler struct {
	LikeServiceInterface service.LikeServiceInterface
	Validator            *validator.Validate
}

func NewLikeHandler(likeServiceInterface service.LikeServiceInterface, validator *validator.Validate) LikeHandlerInterface {
	return &LikeHandler{
		LikeServiceInterface: likeServiceInterface,
		Validator:            validator,
	}
}

// ToggleLike implements LikeHandlerInterface.
func (l *LikeHandler) ToggleLike(c *fiber.Ctx) error {
	var (
		req     = request.LikeRequest{}
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] ToggleLike - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] ToggleLike - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	if err := l.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] ToggleLike - 3 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] ToggleLike - 4")
		respErr.Message = "Invalid user_id format"
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	postID, err := conv.StringToInt64(req.PostID)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateCategory - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	reqEntity := entity.LikeEntity{
		UserID: userID,
		PostId: postID,
	}

	action, err := l.LikeServiceInterface.LikePostUser(ctx, reqEntity)

	messageResp := ""
	if action == "create" {
		messageResp = "Like post successfully"
	} else {
		messageResp = "Unlike post successfully"

	}

	resp.Meta.Message = messageResp
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusOK).JSON(resp)

}
