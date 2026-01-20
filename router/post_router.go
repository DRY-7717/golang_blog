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

	mid := middleware.NewCheckTokenMiddleware(config)

	// admin posts
	postRepository := repository.NewPostRepository(db)
	postService := service.NewPostService(postRepository)
	postHandler := handler.NewPostHandler(postService, validator)
	posts := router.Group("/posts")
	posts.Get("", middleware.APIRateLimiter(), mid.CheckGuestAuth(), postHandler.FindAllPost)

	adminPost := posts.Group("/admin")
	adminPost.Post("", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.CreatePost)
	adminPost.Get("/:slug", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.FindBySlugPost)
	adminPost.Put("/:id", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.UpdatePost)
	adminPost.Delete("/:id", middleware.APIRateLimiter(), mid.CheckToken(), postHandler.DeletePost)

	// Like Post
	likeRepository := repository.NewLikeRepository(db)
	likeService := service.NewLikeService(likeRepository, postRepository)
	likeHandler := handler.NewLikeHandler(likeService, validator)
	
	likes := router.Group("/likes")
	likes.Post("", middleware.APIRateLimiter(), mid.CheckToken(), likeHandler.ToggleLike)

	// Comment Post
	commentRepository := repository.NewCommentRepository(db)
	commentService := service.NewCommentService(commentRepository, postRepository)
	commentHandler := handler.NewCommentHandler(commentService, validator)

	comments := router.Group("/comments")
	comments.Post("", middleware.APIRateLimiter(), mid.CheckToken(), commentHandler.CreateComment)
	comments.Delete("/:id", middleware.APIRateLimiter(), mid.CheckToken(), commentHandler.DeleteComment)
	comments.Put("/:id", middleware.APIRateLimiter(), mid.CheckToken(), commentHandler.UpdateComment)

}
