package handler

import (
	"bytes"
	"errors"
	"go_blog/core/domain/entity"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUserHandler_RegisterUser(t *testing.T) {
	v := validator.New()

	t.Run("service error", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := fiber.New()
		app.Post("/register", h.RegisterUser)

		svc.On("RegisterUser", mock.Anything, entity.UserEntity{}).Return(errors.New("register err")).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/register", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := fiber.New()
		app.Post("/register", h.RegisterUser)

		svc.On("RegisterUser", mock.Anything, entity.UserEntity{}).Return(nil).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/register", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestUserHandler_Login(t *testing.T) {
	v := validator.New()

	t.Run("body parser error", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := fiber.New()
		app.Post("/login", h.Login)

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := fiber.New()
		app.Post("/login", h.Login)

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":""}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := fiber.New()
		app.Post("/login", h.Login)

		svc.On("Login", mock.Anything, entity.UserEntity{
			Email:    "bima@example.com",
			Password: "password123",
		}).Return("", "", errors.New("invalid credentials")).Once()

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"bima@example.com","password":"password123"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := fiber.New()
		app.Post("/login", h.Login)

		svc.On("Login", mock.Anything, entity.UserEntity{
			Email:    "bima@example.com",
			Password: "password123",
		}).Return("access-tok", "refresh-tok", nil).Once()

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"bima@example.com","password":"password123"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestUserHandler_GetUserLogin(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Get("/me", h.GetUserLogin)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/me", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Get("/me", h.GetUserLogin)

		svc.On("GetUserLogin", mock.Anything, validUserID).Return(nil, errors.New("not found")).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/me", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Get("/me", h.GetUserLogin)

		svc.On("GetUserLogin", mock.Anything, validUserID).Return(&entity.UserEntity{
			ID:      validUserID,
			Name:    "Bima",
			Email:   "bima@example.com",
			Address: "Jakarta",
			Role:    "user",
		}, nil).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/me", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestUserHandler_ChangePassword(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()
	validBody := `{"old_password":"oldpass1","new_password":"newpass1","new_password_confirm":"newpass1"}`

	t.Run("body parser error", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/change-password", h.ChangePassword)

		req := httptest.NewRequest(http.MethodPut, "/change-password", bytes.NewBufferString(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Put("/change-password", h.ChangePassword)

		req := httptest.NewRequest(http.MethodPut, "/change-password", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/change-password", h.ChangePassword)

		req := httptest.NewRequest(http.MethodPut, "/change-password", bytes.NewBufferString(`{"old_password":"1"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/change-password", h.ChangePassword)

		svc.On("ChangePassword", mock.Anything, validUserID, "oldpass1", "newpass1").Return(errors.New("mismatch")).Once()

		req := httptest.NewRequest(http.MethodPut, "/change-password", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/change-password", h.ChangePassword)

		svc.On("ChangePassword", mock.Anything, validUserID, "oldpass1", "newpass1").Return(nil).Once()

		req := httptest.NewRequest(http.MethodPut, "/change-password", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestUserHandler_RefreshToken(t *testing.T) {
	v := validator.New()

	t.Run("missing refresh token returns 401", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := fiber.New()
		app.Post("/refresh", h.RefreshToken)

		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/refresh", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid session from cookie returns 401", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := fiber.New()
		app.Post("/refresh", h.RefreshToken)

		svc.On("RefreshToken", mock.Anything, "bad-tok").Return("", "", errors.New("expired")).Once()

		req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "bad-tok"})
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success from json body", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := fiber.New()
		app.Post("/refresh", h.RefreshToken)

		svc.On("RefreshToken", mock.Anything, "body-tok").Return("new-access", "new-refresh", nil).Once()

		req := httptest.NewRequest(http.MethodPost, "/refresh", bytes.NewBufferString(`{"refresh_token":"body-tok"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestUserHandler_Logout(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Post("/logout", h.Logout)

		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/logout", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/logout", h.Logout)

		svc.On("Logout", mock.Anything, "tok").Return(errors.New("db err")).Once()

		req := httptest.NewRequest(http.MethodPost, "/logout", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "tok"})
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockUserService)
		h := NewUserHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/logout", h.Logout)

		svc.On("Logout", mock.Anything, "tok").Return(nil).Once()

		req := httptest.NewRequest(http.MethodPost, "/logout", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "tok"})
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

