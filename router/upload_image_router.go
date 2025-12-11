package router

import (
	"go_blog/config"
	"go_blog/internal/adapter/handler"
	"go_blog/internal/adapter/storage"
	"go_blog/utils/middleware"

	"github.com/gofiber/fiber/v2"
)

func UploadImageRouter(router fiber.Router, config *config.Config) {

	supabaseStorage := storage.NewSupabase(config)
	storageHandler := handler.NewUploadImageHandler(supabaseStorage)

	mid := middleware.NewCheckTokenMiddleware(config)

	admin := router.Group("/admin")

	admin.Post("/upload-image", middleware.APIRateLimiter(), mid.CheckToken(), storageHandler.UploadImage)

}
