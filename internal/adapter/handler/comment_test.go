package handler

import (
	"bytes"
	"errors"
	"fmt"
	"go_blog/core/domain/entity"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCommentHandler_CreateComment(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()
	validBody := fmt.Sprintf(`{"user_id":"%s","post_id":1,"comment":"Great post"}`, validUserID.String())

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Post("/comments", h.CreateComment)

		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/comments", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("body parser error", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/comments", h.CreateComment)

		req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewBufferString(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/comments", h.CreateComment)

		req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewBufferString(`{"user_id":""}`))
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

		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/comments", h.CreateComment)

		req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/comments", h.CreateComment)

		svc.On("CreateComment", mock.Anything, entity.CommentEntity{
			UserID:  validUserID,
			PostID:  1,
			Comment: "Great post",
		}).Return(errors.New("db err")).Once()

		req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/comments", h.CreateComment)

		svc.On("CreateComment", mock.Anything, entity.CommentEntity{
			UserID:  validUserID,
			PostID:  1,
			Comment: "Great post",
		}).Return(nil).Once()

		req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestCommentHandler_DeleteComment(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Delete("/comments/:id", h.DeleteComment)

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/comments/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid id param", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Delete("/comments/:id", h.DeleteComment)

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/comments/abc", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Delete("/comments/:id", h.DeleteComment)

		svc.On("DeleteComment", mock.Anything, int64(1)).Return(errors.New("db err")).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/comments/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Delete("/comments/:id", h.DeleteComment)

		svc.On("DeleteComment", mock.Anything, int64(1)).Return(nil).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/comments/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestCommentHandler_UpdateComment(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()
	validBody := fmt.Sprintf(`{"user_id":"%s","post_id":1,"comment":"Updated"}`, validUserID.String())

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Put("/comments/:id", h.UpdateComment)

		resp, err := app.Test(httptest.NewRequest(http.MethodPut, "/comments/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid id param", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/comments/:id", h.UpdateComment)

		resp, err := app.Test(httptest.NewRequest(http.MethodPut, "/comments/abc", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("body parser error", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/comments/:id", h.UpdateComment)

		req := httptest.NewRequest(http.MethodPut, "/comments/1", bytes.NewBufferString(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/comments/:id", h.UpdateComment)

		req := httptest.NewRequest(http.MethodPut, "/comments/1", bytes.NewBufferString(`{"user_id":""}`))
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

		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/comments/:id", h.UpdateComment)

		req := httptest.NewRequest(http.MethodPut, "/comments/1", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/comments/:id", h.UpdateComment)

		svc.On("UpdateComment", mock.Anything, entity.CommentEntity{
			ID:      1,
			UserID:  validUserID,
			PostID:  1,
			Comment: "Updated",
		}).Return(errors.New("db err")).Once()

		req := httptest.NewRequest(http.MethodPut, "/comments/1", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockCommentService)
		h := NewCommentHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/comments/:id", h.UpdateComment)

		svc.On("UpdateComment", mock.Anything, entity.CommentEntity{
			ID:      1,
			UserID:  validUserID,
			PostID:  1,
			Comment: "Updated",
		}).Return(nil).Once()

		req := httptest.NewRequest(http.MethodPut, "/comments/1", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

