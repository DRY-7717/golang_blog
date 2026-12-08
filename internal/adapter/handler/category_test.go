package handler

import (
	"bytes"
	"errors"
	"go_blog/core/domain/entity"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCategoryHandler_CreateCategory(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized when userID is nil", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Post("/categories", h.CreateCategory)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`{"name":"Tech"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("body parser error", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/categories", h.CreateCategory)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`{invalid`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/categories", h.CreateCategory)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`{"name":""}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/categories", h.CreateCategory)

		svc.On("CreateCategory", mock.Anything, entity.CategoryEntity{Name: "Tech"}).Return(errors.New("db err")).Once()

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`{"name":"Tech"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Post("/categories", h.CreateCategory)

		svc.On("CreateCategory", mock.Anything, entity.CategoryEntity{Name: "Tech"}).Return(nil).Once()

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`{"name":"Tech"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestCategoryHandler_FindAllCategory(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Get("/categories", h.FindAllCategory)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/categories", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Get("/categories", h.FindAllCategory)

		svc.On("FindAllCategory", mock.Anything, "go", 1, 10).Return(nil, int64(0), errors.New("db err")).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/categories?search=go", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Get("/categories", h.FindAllCategory)

		svc.On("FindAllCategory", mock.Anything, "", 1, 10).Return([]entity.CategoryEntity{
			{ID: 1, Name: "Tech", CreatedAt: time.Now(), PostCount: 2},
		}, int64(1), nil).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/categories", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestCategoryHandler_FindByIDCategory(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Get("/categories/:id", h.FindByIDCategory)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/categories/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid id param", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Get("/categories/:id", h.FindByIDCategory)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/categories/abc", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Get("/categories/:id", h.FindByIDCategory)

		svc.On("FindByIDCategory", mock.Anything, int64(1)).Return(nil, errors.New("not found")).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/categories/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Get("/categories/:id", h.FindByIDCategory)

		svc.On("FindByIDCategory", mock.Anything, int64(1)).Return(&entity.CategoryEntity{
			ID:        1,
			Name:      "Tech",
			CreatedAt: time.Now(),
			PostCount: 1,
		}, nil).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/categories/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestCategoryHandler_UpdateCategory(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Put("/categories/:id", h.UpdateCategory)

		resp, err := app.Test(httptest.NewRequest(http.MethodPut, "/categories/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid id param", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/categories/:id", h.UpdateCategory)

		resp, err := app.Test(httptest.NewRequest(http.MethodPut, "/categories/abc", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("body parser error", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/categories/:id", h.UpdateCategory)

		req := httptest.NewRequest(http.MethodPut, "/categories/1", bytes.NewBufferString(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/categories/:id", h.UpdateCategory)

		req := httptest.NewRequest(http.MethodPut, "/categories/1", bytes.NewBufferString(`{"name":""}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/categories/:id", h.UpdateCategory)

		svc.On("UpdateCategory", mock.Anything, entity.CategoryEntity{ID: 1, Name: "New"}).Return(errors.New("db err")).Once()

		req := httptest.NewRequest(http.MethodPut, "/categories/1", bytes.NewBufferString(`{"name":"New"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Put("/categories/:id", h.UpdateCategory)

		svc.On("UpdateCategory", mock.Anything, entity.CategoryEntity{ID: 1, Name: "New"}).Return(nil).Once()

		req := httptest.NewRequest(http.MethodPut, "/categories/1", bytes.NewBufferString(`{"name":"New"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

func TestCategoryHandler_DeleteCategory(t *testing.T) {
	v := validator.New()
	validUserID := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(uuid.Nil)
		app.Delete("/categories/:id", h.DeleteCategory)

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/categories/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("service error", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Delete("/categories/:id", h.DeleteCategory)

		svc.On("DeleteCategory", mock.Anything, int64(1)).Return(errors.New("db err")).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/categories/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		svc.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		svc := new(mockCategoryService)
		h := NewCategoryHandler(svc, v)
		app := newTestAppWithUser(validUserID)
		app.Delete("/categories/:id", h.DeleteCategory)

		svc.On("DeleteCategory", mock.Anything, int64(1)).Return(nil).Once()

		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/categories/1", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		svc.AssertExpectations(t)
	})
}

