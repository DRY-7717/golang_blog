package handler

import (
	"bytes"
	"fmt"
	"go_blog/internal/adapter/handler/response"
	"go_blog/internal/adapter/storage"
	"io"
	"mime/multipart"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type UploadImageHandlerInterface interface {
	UploadImage(c *fiber.Ctx) error
}

type UploadImageHandler struct {
	storageInterface storage.SupaBaseInterface
}

func NewUploadImageHandler(storageInterface storage.SupaBaseInterface) UploadImageHandlerInterface {
	return &UploadImageHandler{
		storageInterface: storageInterface,
	}
}

var (
	openMultipartFile = func(fh *multipart.FileHeader) (multipart.File, error) {
		return fh.Open()
	}
	copyBuffer = io.Copy
)

// UploadImage implements UploadImageHandlerInterface.
func (u *UploadImageHandler) UploadImage(c *fiber.Ctx) error {
	var (
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
	)

	file, err := c.FormFile("image")

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UploadImage -1")
		respErr.Message = "Failed to get image from form"
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	src, err := openMultipartFile(file)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UploadImage -2")
		respErr.Message = "Failed to open image file"
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	defer func() { _ = src.Close() }()

	fileBuffer := new(bytes.Buffer)

	_, err = copyBuffer(fileBuffer, src)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UploadImage -3")
		respErr.Message = "Failed to copy image file"
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	newFileName := fmt.Sprintf("%s_%d%s", uuid.New().String(), time.Now().Unix(), getExtension(file.Filename))

	uploadPath := fmt.Sprintf("public/uploads/%s", newFileName)

	imageURL, err := u.storageInterface.UploadImage(uploadPath, fileBuffer)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UploadImage -4")
		respErr.Message = "Failed to upload image"
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "success upload image"
	resp.Meta.Status = true
	resp.Data = map[string]string{
		"image_url": imageURL,
	}
	resp.Pagination = nil

	return c.Status(fiber.StatusOK).JSON(resp)

}

func getExtension(fileName string) string {

	ext := filepath.Ext(fileName)
	return ext
}
