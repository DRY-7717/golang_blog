package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGeneratedNewsContentHandler_GeneratedNewsContent(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		ai := new(mockGeminiAI)
		h := NewGeneratedNewsContentHandler(ai, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Post("/generate", h.GeneratedNewsContent)

		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/generate", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("body parser error", func(t *testing.T) {
		ai := new(mockGeminiAI)
		h := NewGeneratedNewsContentHandler(ai, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/generate", h.GeneratedNewsContent)

		req := httptest.NewRequest(http.MethodPost, "/generate", bytes.NewBufferString(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		ai := new(mockGeminiAI)
		h := NewGeneratedNewsContentHandler(ai, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/generate", h.GeneratedNewsContent)

		req := httptest.NewRequest(http.MethodPost, "/generate", bytes.NewBufferString(`{"title":""}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("success", func(t *testing.T) {
		ai := new(mockGeminiAI)
		h := NewGeneratedNewsContentHandler(ai, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/generate", h.GeneratedNewsContent)

		ai.On("GetGeneratedContentNews", mock.Anything, "Go 1.25").Return("# News\n**Released**").Once()

		req := httptest.NewRequest(http.MethodPost, "/generate", bytes.NewBufferString(`{"title":"Go 1.25"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		ai.AssertExpectations(t)
	})
}

