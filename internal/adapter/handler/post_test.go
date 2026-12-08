package handler

import (
	"bytes"
	"errors"
	"fmt"
	"go_blog/core/domain/entity"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestPostHandler_CreatePost(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()
	validBody := fmt.Sprintf(`{"user_id":"%s","category_id":1,"title":"Go","body":"Body","image_url":"img.png","is_active":true}`, validUserID.String())

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Post("/posts", h.CreatePost)

		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/posts", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("body parser error", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/posts", h.CreatePost)

		req := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/posts", h.CreatePost)

		req := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(`{"title":""}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("uuid parse error", func(t *testing.T) {
		origParse := parseUUID
		defer func() { parseUUID = origParse }()
		parseUUID = func(s string) (uuid.UUID, error) {
			return uuid.Nil, errors.New("parse error")
		}

		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/posts", h.CreatePost)

		req := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/posts", h.CreatePost)

		svc.On("CreatePost", mock.Anything, mock.AnythingOfType("entity.PostEntity")).Return(errors.New("db err")).Once()

		req := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/posts", h.CreatePost)

		svc.On("CreatePost", mock.Anything, entity.PostEntity{
			UserID:     validUserID,
			CategoryID: 1,
			Title:      "Go",
			Body:       "Body",
			ImageUrl:   "img.png",
			IsActive:   true,
		}).Return(nil).Once()

		req := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestPostHandler_FindAllPost(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("service error", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := fiber.New()
		app.Get("/posts", h.FindAllPost)

		svc.On("FindAllPost", mock.Anything, uuid.Nil, "go", 1, 10).Return(nil, int64(0), errors.New("db err")).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/posts?search=go", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Get("/posts", h.FindAllPost)

		svc.On("FindAllPost", mock.Anything, validUserID, "", 1, 10).Return([]entity.PostEntity{
			{ID: 1, Title: "Go", CreatedAt: time.Now()},
		}, int64(1), nil).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/posts", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestPostHandler_FindBySlugPost(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("service error", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := fiber.New()
		app.Get("/posts/:slug", h.FindBySlugPost)

		svc.On("FindBySlugPost", mock.Anything, "missing", uuid.Nil).Return(nil, errors.New("not found")).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/posts/missing", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Get("/posts/:slug", h.FindBySlugPost)

		svc.On("FindBySlugPost", mock.Anything, "go-post", validUserID).Return(&entity.PostEntity{
			ID:        1,
			Title:     "Go Post",
			Slug:      "go-post",
			CreatedAt: time.Now(),
		}, nil).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/posts/go-post", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestPostHandler_UpdatePost(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()
	validBody := fmt.Sprintf(`{"user_id":"%s","category_id":1,"title":"Updated","body":"Body","image_url":"img.png","is_active":false}`, validUserID.String())

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Put("/posts/:id", h.UpdatePost)

		resp, err := app.Test(httptest.NewRequest(http.MethodPut, "/posts/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid id param", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/posts/:id", h.UpdatePost)

		resp, err := app.Test(httptest.NewRequest(http.MethodPut, "/posts/abc", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("body parser error", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/posts/:id", h.UpdatePost)

		req := httptest.NewRequest(http.MethodPut, "/posts/1", bytes.NewBufferString(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/posts/:id", h.UpdatePost)

		req := httptest.NewRequest(http.MethodPut, "/posts/1", bytes.NewBufferString(`{"title":""}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("uuid parse error", func(t *testing.T) {
		origParse := parseUUID
		defer func() { parseUUID = origParse }()
		parseUUID = func(s string) (uuid.UUID, error) {
			return uuid.Nil, errors.New("parse error")
		}

		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/posts/:id", h.UpdatePost)

		req := httptest.NewRequest(http.MethodPut, "/posts/1", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/posts/:id", h.UpdatePost)

		svc.On("UpdatePost", mock.Anything, mock.AnythingOfType("entity.PostEntity")).Return(errors.New("db err")).Once()

		req := httptest.NewRequest(http.MethodPut, "/posts/1", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/posts/:id", h.UpdatePost)

		svc.On("UpdatePost", mock.Anything, entity.PostEntity{
			ID:         1,
			UserID:     validUserID,
			CategoryID: 1,
			Title:      "Updated",
			Body:       "Body",
			ImageUrl:   "img.png",
			IsActive:   false,
		}).Return(nil).Once()

		req := httptest.NewRequest(http.MethodPut, "/posts/1", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestPostHandler_DeletePost(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Delete("/posts/:id", h.DeletePost)

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/posts/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid id param", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Delete("/posts/:id", h.DeletePost)

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/posts/abc", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Delete("/posts/:id", h.DeletePost)

		svc.On("DeletePost", mock.Anything, int64(1)).Return(errors.New("db err")).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/posts/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockPostService)
		h := NewPostHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Delete("/posts/:id", h.DeletePost)

		svc.On("DeletePost", mock.Anything, int64(1)).Return(nil).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/posts/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

