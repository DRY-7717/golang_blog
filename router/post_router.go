package router

import (
	"go_blog/config"
	"go_blog/core/service"
	"go_blog/internal/adapter/handler"
	"go_blog/internal/adapter/repository"
	"go_blog/utils/middleware"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func PostRouter(router fiber.Router, db *gorm.DB, validator *validator.Validate, config *config.Config) {

	postRepository := repository.NewPostRepository(db)
	postService := service.NewPostService(postRepository)
	postHandler := handler.NewPostHandler(postService, validator)

	mid := middleware.NewCheckTokenMiddleware(config)

	posts := router.Group("/posts")

	admin := posts.Group("/admin")
	admin.Get("", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.FindAllPost)
	admin.Post("", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.CreatePost)
	admin.Get("/:slug", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.FindByIDPost)
	admin.Put("/:slug", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.UpdatePost)
	admin.Delete("/:slug", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.DeletePost)

}
