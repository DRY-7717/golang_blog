package conv

import (
	"go_blog/core/domain/entity"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func GetUserIDByContext(c *fiber.Ctx) uuid.UUID {
	user := c.Locals("user")
	claims := user.(*entity.JwtEntity)
	return claims.UserID
}

func GetUserRoleByContext(c *fiber.Ctx) string {
	user := c.Locals("user")
	claims := user.(*entity.JwtEntity)
	return claims.Role
}
