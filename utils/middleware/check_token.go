package middleware

import (
	"go_blog/config"
	"go_blog/internal/adapter/handler/response"
	"go_blog/utils/auth"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type CheckTokenMiddleware interface {
	CheckToken() fiber.Handler
	CheckGuestAuth() fiber.Handler
}

type Options struct {
	AuthJwt auth.JwtInterface
}

func NewCheckTokenMiddleware(cfg *config.Config) CheckTokenMiddleware {
	opt := new(Options)
	opt.AuthJwt = auth.NewJwt(cfg)

	return opt
}

func (o *Options) CheckToken() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var respErr response.ErrorResponseDefault
		var tokenString string

		// Logic pencarian token sama (Header -> Cookie)
		authHeader := c.Get("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		}
		if tokenString == "" {
			tokenString = c.Cookies("access_token")
		}

		if tokenString == "" {
			respErr.Meta.Status = false
			respErr.Meta.Message = "Unauthorized"
			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
		}

		claims, err := o.AuthJwt.VerifyAccessToken(tokenString)
		if err != nil {
			respErr.Meta.Status = false
			respErr.Meta.Message = "Invalid token"
			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
		}

		c.Locals("user", claims)
		return c.Next()
	}
}

func (o *Options) CheckGuestAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var respErr response.ErrorResponseDefault

		var tokenString string

		authHeader := c.Get("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		}

		if tokenString == "" {
			tokenString = c.Cookies("access_token")
		}

		if tokenString == "" {
			c.Locals("user", nil)
			return c.Next()
		}

		claims, err := o.AuthJwt.VerifyAccessToken(tokenString)
		if err != nil {
			respErr.Meta.Status = false
			respErr.Meta.Message = "Invalid or expired token"
			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
		}

		c.Locals("user", claims)
		return c.Next()
	}
}

// ini buat yang web aja ga ada mobilenya

// func (o *Options) CheckToken() fiber.Handler {
// 	return func(c *fiber.Ctx) error {
// 		var respErr response.ErrorResponseDefault
// 		token := c.Cookies("access_token")
// 		if token == "" {
// 			respErr.Meta.Status = false
// 			respErr.Meta.Message = "Unauthorized"
// 			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
// 		}

// 		claims, err := o.AuthJwt.VerifyAccessToken(token)
// 		if err != nil {
// 			respErr.Meta.Status = false
// 			respErr.Meta.Message = "Invalid token"
// 			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
// 		}

// 		c.Locals("user", claims)
// 		return c.Next()
// 	}
// }

// ini check token auth versi pertama

// func (o *Options) CheckToken() fiber.Handler {
// 	return func(c *fiber.Ctx) error {
// 		var respErr response.ErrorResponseDefault

// 		authHeader := c.Get("Authorization")
// 		if authHeader == "" {
// 			respErr.Meta.Status = false
// 			respErr.Meta.Message = "Missing Authorization header"
// 			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
// 		}

// 		parts := strings.Split(authHeader, "Bearer ")
// 		if len(parts) != 2 {
// 			respErr.Meta.Status = false
// 			respErr.Meta.Message = "Invalid Authorization header format"
// 			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
// 		}

// 		tokenString := parts[1]

// 		claims, err := o.AuthJwt.VerifyAccessToken(tokenString)
// 		if err != nil {
// 			respErr.Meta.Status = false
// 			respErr.Meta.Message = "Invalid token"
// 			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
// 		}

// 		c.Locals("user", claims)

// 		return c.Next()
// 	}
// }

// ini check token guest auth versi pertama
// func (o *Options) CheckGuestAuth() fiber.Handler {
// 	return func(c *fiber.Ctx) error {
// 		var respErr response.ErrorResponseDefault

// 		authHeader := c.Get("Authorization")
// 		if authHeader == "" {
// 			c.Locals("user", nil)
// 			return c.Next()
// 		}

// 		parts := strings.Split(authHeader, "Bearer ")
// 		if len(parts) != 2 {
// 			respErr.Meta.Status = false
// 			respErr.Meta.Message = "Invalid Authorization header format"
// 			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
// 		}

// 		tokenString := parts[1]

// 		claims, err := o.AuthJwt.VerifyAccessToken(tokenString)
// 		if err != nil {
// 			respErr.Meta.Status = false
// 			respErr.Meta.Message = "Invalid token"
// 			return c.Status(fiber.StatusUnauthorized).JSON(respErr)
// 		}

// 		c.Locals("user", claims)
// 		return c.Next()
// 	}
// }
