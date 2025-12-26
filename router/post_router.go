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

	adminPost := posts.Group("/admin")
	adminPost.Get("", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.FindAllPost)
	adminPost.Post("", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.CreatePost)
	adminPost.Get("/:slug", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.FindByIDPost)
	adminPost.Put("/:slug", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.UpdatePost)
	adminPost.Delete("/:slug", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.DeletePost)

	// Like Post

	likeRepository := repository.NewLikeRepository(db)
	likeService := service.NewLikeService(likeRepository, postRepository)
	likeHandler := handler.NewLikeHandler(likeService, validator)
	likes := router.Group("/likes")
	adminLike := likes.Group("/admin") 
	adminLike.Post("", middleware.APIRateLimiter(), mid.CheckToken(), likeHandler.ToggleLike)

}
