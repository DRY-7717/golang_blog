package handler

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func createMultipartImageRequest(t *testing.T, fieldName, fileName string, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(fieldName, fileName)
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestUploadImageHandler_UploadImage(t *testing.T) {
	t.Run("missing form file returns 400", func(t *testing.T) {
		store := new(mockSupabaseStorage)
		h := NewUploadImageHandler(store)
		app := fiber.New()
		app.Post("/upload", h.UploadImage)

		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/upload", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("open file error returns 400", func(t *testing.T) {
		origOpen := openMultipartFile
		defer func() { openMultipartFile = origOpen }()
		openMultipartFile = func(fh *multipart.FileHeader) (multipart.File, error) {
			return nil, errors.New("open failed")
		}

		store := new(mockSupabaseStorage)
		h := NewUploadImageHandler(store)
		app := fiber.New()
		app.Post("/upload", h.UploadImage)

		req := createMultipartImageRequest(t, "image", "photo.jpg", []byte("imgdata"))
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("copy buffer error returns 500", func(t *testing.T) {
		origCopy := copyBuffer
		defer func() { copyBuffer = origCopy }()
		copyBuffer = func(dst io.Writer, src io.Reader) (int64, error) {
			return 0, errors.New("copy failed")
		}

		store := new(mockSupabaseStorage)
		h := NewUploadImageHandler(store)
		app := fiber.New()
		app.Post("/upload", h.UploadImage)

		req := createMultipartImageRequest(t, "image", "photo.jpg", []byte("imgdata"))
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("storage upload error returns 500", func(t *testing.T) {
		store := new(mockSupabaseStorage)
		h := NewUploadImageHandler(store)
		app := fiber.New()
		app.Post("/upload", h.UploadImage)

		store.On("UploadImage", mock.AnythingOfType("string"), mock.Anything).Return("", errors.New("upload failed")).Once()

		req := createMultipartImageRequest(t, "image", "photo.jpg", []byte("imgdata"))
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		store.AssertExpectations(t)
	})

	t.Run("success", func(t *testing.T) {
		store := new(mockSupabaseStorage)
		h := NewUploadImageHandler(store)
		app := fiber.New()
		app.Post("/upload", h.UploadImage)

		store.On("UploadImage", mock.AnythingOfType("string"), mock.Anything).Return("https://cdn.example.com/photo.jpg", nil).Once()

		req := createMultipartImageRequest(t, "image", "photo.jpg", []byte("imgdata"))
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		store.AssertExpectations(t)
	})
}

