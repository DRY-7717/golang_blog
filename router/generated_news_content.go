package router

import (
	"go_blog/config"
	"go_blog/internal/adapter/gemini"
	"go_blog/internal/adapter/handler"
	"go_blog/utils/middleware"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func GeneratedNewsContentRouter(router fiber.Router, config *config.Config, validator *validator.Validate) {

	geminiGeneratedNewsContent := gemini.NewGeminiAI(config)
	geminiGeneratedNewsContentHandler := handler.NewGeneratedNewsContentHandler(geminiGeneratedNewsContent, validator)

	mid := middleware.NewCheckTokenMiddleware(config)

	admin := router.Group("/admin")

	admin.Post("/generated-news-content", middleware.APIRateLimiter(), mid.CheckToken(), geminiGeneratedNewsContentHandler.GeneratedNewsContent)

}
