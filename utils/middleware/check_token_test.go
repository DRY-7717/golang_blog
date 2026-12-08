package middleware

import (
	"encoding/json"
	"go_blog/config"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/handler/response"
	"go_blog/utils/auth"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTokenMiddleware() (CheckTokenMiddleware, auth.JwtInterface) {
	cfg := &config.Config{
		App: config.App{
			JwtSecretKey: "middleware-secret-key",
			JwtIssuer:    "go_blog",
		},
	}
	return NewCheckTokenMiddleware(cfg), auth.NewJwt(cfg)
}

func TestCheckTokenMiddleware_CheckToken(t *testing.T) {
	mw, jwtSvc := setupTokenMiddleware()
	userID := uuid.New()
	validToken, _, err := jwtSvc.GenerateToken(&entity.JwtEntity{
		UserID: userID,
		Role:   "user",
	})
	require.NoError(t, err)

	app := fiber.New()
	app.Get("/protected", mw.CheckToken(), func(c *fiber.Ctx) error {
		claims, ok := c.Locals("user").(*entity.JwtEntity)
		require.True(t, ok)
		return c.JSON(fiber.Map{"user_id": claims.UserID.String(), "role": claims.Role})
	})

	t.Run("success via Authorization Bearer header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("success via access_token cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.AddCookie(&http.Cookie{Name: "access_token", Value: validToken})

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("missing token returns 401 Unauthorized", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

		var errResp response.ErrorResponseDefault
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&errResp))
		assert.False(t, errResp.Meta.Status)
		assert.Equal(t, "Unauthorized", errResp.Meta.Message)
	})

	t.Run("invalid token returns 401 Invalid token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer invalid.jwt.token")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

		var errResp response.ErrorResponseDefault
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&errResp))
		assert.False(t, errResp.Meta.Status)
		assert.Equal(t, "Invalid token", errResp.Meta.Message)
	})
}

func TestCheckTokenMiddleware_CheckGuestAuth(t *testing.T) {
	mw, jwtSvc := setupTokenMiddleware()
	userID := uuid.New()
	validToken, _, err := jwtSvc.GenerateToken(&entity.JwtEntity{
		UserID: userID,
		Role:   "user",
	})
	require.NoError(t, err)

	app := fiber.New()
	app.Get("/guest", mw.CheckGuestAuth(), func(c *fiber.Ctx) error {
		user := c.Locals("user")
		if user == nil {
			return c.JSON(fiber.Map{"guest": true})
		}
		claims := user.(*entity.JwtEntity)
		return c.JSON(fiber.Map{"guest": false, "user_id": claims.UserID.String()})
	})

	t.Run("no token proceeds as guest", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/guest", nil)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var body map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.Equal(t, true, body["guest"])
	})

	t.Run("valid Bearer header sets user", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/guest", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var body map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.Equal(t, false, body["guest"])
		assert.Equal(t, userID.String(), body["user_id"])
	})

	t.Run("valid cookie sets user", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/guest", nil)
		req.AddCookie(&http.Cookie{Name: "access_token", Value: validToken})

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var body map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.Equal(t, false, body["guest"])
		assert.Equal(t, userID.String(), body["user_id"])
	})

	t.Run("invalid token returns 401 Invalid or expired token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/guest", nil)
		req.Header.Set("Authorization", "Bearer invalid.jwt.token")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

		var errResp response.ErrorResponseDefault
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&errResp))
		assert.False(t, errResp.Meta.Status)
		assert.Equal(t, "Invalid or expired token", errResp.Meta.Message)
	})
}

