package router

import (
	"go_blog/config"
	"go_blog/core/service"
	"go_blog/internal/adapter/handler"
	"go_blog/internal/adapter/repository"
	"go_blog/utils/auth"
	"go_blog/utils/middleware"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func AuthRouter(router fiber.Router, db *gorm.DB, validator *validator.Validate, config *config.Config) {

	authJwt := auth.NewJwt(config)
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository, authJwt)
	userHandler := handler.NewUserHandler(userService, validator)
	mid := middleware.NewCheckTokenMiddleware(config)
	user := router.Group("/auth")
	user.Post("/register", middleware.AuthRateLimiter(), userHandler.RegisterUser)
	user.Post("/login", middleware.AuthRateLimiter(), userHandler.Login)
	user.Get("/me", middleware.APIRateLimiter(), mid.CheckToken(), userHandler.GetUserLogin)
	user.Get("/change-password", middleware.APIRateLimiter(), mid.CheckToken(), userHandler.ChangePassword)
	user.Post("/refresh", middleware.APIRateLimiter(), mid.CheckToken(), userHandler.RefreshToken)
	user.Post("/logout", middleware.AuthRateLimiter(), mid.CheckToken(), userHandler.Logout)

}
