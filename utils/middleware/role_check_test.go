package middleware

import (
	"encoding/json"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/handler/response"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoleOnly(t *testing.T) {
	setupApp := func(userRole string) *fiber.App {
		app := fiber.New()
		app.Use(func(c *fiber.Ctx) error {
			c.Locals("user", &entity.JwtEntity{
				UserID: uuid.New(),
				Role:   userRole,
			})
			return c.Next()
		})
		app.Get("/admin", RoleOnly("admin"), func(c *fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		})
		return app
	}

	t.Run("allowed when role matches", func(t *testing.T) {
		app := setupApp("admin")
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/admin", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("forbidden when role does not match", func(t *testing.T) {
		app := setupApp("user")
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/admin", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)

		var errResp response.ErrorResponseDefault
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&errResp))
		assert.False(t, errResp.Meta.Status)
		assert.Equal(t, "Access denied", errResp.Meta.Message)
	})
}

