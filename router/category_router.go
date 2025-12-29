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

func CategoryRouter(router fiber.Router, db *gorm.DB, validator *validator.Validate, config *config.Config) {

	categoryRepository := repository.NewCategoryRepository(db)
	categoryService := service.NewCategoryService(categoryRepository)
	categoryHandler := handler.NewCategoryHandler(categoryService, validator)

	mid := middleware.NewCheckTokenMiddleware(config)

	categories := router.Group("/categories")

	admin := categories.Group("/admin")
	admin.Get("", middleware.APIRateLimiter(), mid.CheckToken(), middleware.RoleOnly("admin"), categoryHandler.FindAllCategory)
	admin.Post("", middleware.APIRateLimiter(), mid.CheckToken(), middleware.RoleOnly("admin"), categoryHandler.CreateCategory)
	admin.Get("/:id", middleware.APIRateLimiter(), mid.CheckToken(), middleware.RoleOnly("admin"), categoryHandler.FindByIDCategory)
	admin.Put("/:id", middleware.APIRateLimiter(), mid.CheckToken(), middleware.RoleOnly("admin"), categoryHandler.UpdateCategory)
	admin.Delete("/:id", middleware.APIRateLimiter(), mid.CheckToken(), middleware.RoleOnly("admin"), categoryHandler.DeleteCategory)

}
