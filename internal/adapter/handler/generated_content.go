package handler

import (
	"go_blog/internal/adapter/gemini"
	"go_blog/internal/adapter/handler/request"
	"go_blog/internal/adapter/handler/response"
	"go_blog/utils/conv"
	"go_blog/utils/validation"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type GeneratedNewsContentHandlerInterface interface {
	GeneratedNewsContent(c *fiber.Ctx) error
}

type GeneratedNewsContentHandler struct {
	GeminiAIInterface gemini.GeminiAIInterface
	Validator         *validator.Validate
}

func NewGeneratedNewsContentHandler(geminiAIInterface gemini.GeminiAIInterface, validator *validator.Validate) GeneratedNewsContentHandlerInterface {
	return &GeneratedNewsContentHandler{
		GeminiAIInterface: geminiAIInterface,
		Validator:         validator,
	}
}

// GeneratedNewsContent implements GeneratedNewsContentHandlerInterface.
func (g *GeneratedNewsContentHandler) GeneratedNewsContent(c *fiber.Ctx) error {
	var (
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		req     = request.GeneratedNewsContentRequest{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] GeneratedNewsContent - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] GeneratedNewsContent - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	if err := g.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] GeneratedNewsContent - 3 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	content := g.GeminiAIInterface.GetGeneratedContentNews(ctx, req.Title)

	htmlContent := conv.GenerateMarkdownToHTML(content)

	resp.Meta.Message = "Generated news content successfully"
	resp.Meta.Status = true
	resp.Data = map[string]string{
		"content": htmlContent,
	}
	resp.Pagination = nil

	return c.Status(fiber.StatusOK).JSON(resp)

}
