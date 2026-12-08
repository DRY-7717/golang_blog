package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/handler/response"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLikeHandler_ToggleLike(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()
	validBody := fmt.Sprintf(`{"user_id":"%s","post_id":"10"}`, validUserID.String())

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockLikeService)
		h := NewLikeHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Post("/likes", h.ToggleLike)

		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/likes", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("body parser error", func(t *testing.T) {
		svc := new(mockLikeService)
		h := NewLikeHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/likes", h.ToggleLike)

		req := httptest.NewRequest(http.MethodPost, "/likes", bytes.NewBufferString(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		svc := new(mockLikeService)
		h := NewLikeHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/likes", h.ToggleLike)

		req := httptest.NewRequest(http.MethodPost, "/likes", bytes.NewBufferString(`{"user_id":""}`))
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

		svc := new(mockLikeService)
		h := NewLikeHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/likes", h.ToggleLike)

		req := httptest.NewRequest(http.MethodPost, "/likes", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("invalid post_id integer", func(t *testing.T) {
		svc := new(mockLikeService)
		h := NewLikeHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/likes", h.ToggleLike)

		body := fmt.Sprintf(`{"user_id":"%s","post_id":"abc"}`, validUserID.String())
		req := httptest.NewRequest(http.MethodPost, "/likes", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("create like success", func(t *testing.T) {
		svc := new(mockLikeService)
		h := NewLikeHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/likes", h.ToggleLike)

		svc.On("LikePostUser", mock.Anything, entity.LikeEntity{
			UserID: validUserID,
			PostId: 10,
		}).Return("create", nil).Once()

		req := httptest.NewRequest(http.MethodPost, "/likes", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var okResp response.SuccessResponseDefault
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&okResp))
		assert.Equal(t, "Like post successfully", okResp.Meta.Message)
		svc.AssertExpectations(t)
	})

	t.Run("unlike success", func(t *testing.T) {
		svc := new(mockLikeService)
		h := NewLikeHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/likes", h.ToggleLike)

		svc.On("LikePostUser", mock.Anything, entity.LikeEntity{
			UserID: validUserID,
			PostId: 10,
		}).Return("delete", nil).Once()

		req := httptest.NewRequest(http.MethodPost, "/likes", bytes.NewBufferString(validBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var okResp response.SuccessResponseDefault
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&okResp))
		assert.Equal(t, "Unlike post successfully", okResp.Meta.Message)
		svc.AssertExpectations(t)
	})
}

