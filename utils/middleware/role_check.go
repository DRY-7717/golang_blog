package middleware

import (
	"go_blog/internal/adapter/handler/response"
	"go_blog/utils/conv"
	"github.com/gofiber/fiber/v2"
)

func RoleOnly(role string) fiber.Handler {

	return func(c *fiber.Ctx) error {
		var respErr response.ErrorResponseDefault
		userRole := conv.GetUserRoleByContext(c)

		if userRole != role {
			respErr.Meta.Status = false
			respErr.Meta.Message = "Access denied"
			return c.Status(fiber.StatusForbidden).JSON(respErr)
		}

		return c.Next()
	}

}
