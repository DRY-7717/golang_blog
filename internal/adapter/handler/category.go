package handler

import (
	"fmt"
	"go_blog/core/domain/entity"
	"go_blog/core/service"
	"go_blog/internal/adapter/handler/request"
	"go_blog/internal/adapter/handler/response"
	"go_blog/utils/conv"
	"go_blog/utils/list"
	"go_blog/utils/pagination"
	"go_blog/utils/validation"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type CategoryHandlerInterface interface {
	CreateCategory(c *fiber.Ctx) error
	FindAllCategory(c *fiber.Ctx) error
	FindByIDCategory(c *fiber.Ctx) error
	UpdateCategory(c *fiber.Ctx) error
	DeleteCategory(c *fiber.Ctx) error
}

type CategoryHandler struct {
	CategoryServiceInterface service.CategoryServiceInterface
	Validator                *validator.Validate
}

func NewCategoryHandler(categoryServiceInterface service.CategoryServiceInterface, validator *validator.Validate) CategoryHandlerInterface {
	return &CategoryHandler{
		CategoryServiceInterface: categoryServiceInterface,
		Validator:                validator,
	}
}

// CreateCategory implements CategoryHandlerInterface.
func (ch *CategoryHandler) CreateCategory(c *fiber.Ctx) error {
	var (
		req     = request.CategoryRequest{}
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] CreateCategory - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreateCategory - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	if err := ch.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreateCategory - 3 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	reqEntity := entity.CategoryEntity{
		Name: req.Name,
	}

	err := ch.CategoryServiceInterface.CreateCategory(ctx, reqEntity)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] CreateCategory - 4 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "Create category successfully"
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusCreated).JSON(resp)

}

// FindAllCategory implements CategoryHandlerInterface.
func (ch *CategoryHandler) FindAllCategory(c *fiber.Ctx) error {
	var (
		respCategory = []response.CategoryResponse{}
		resp         = response.SuccessResponseDefault{}
		respErr      = response.ErrorResponseDefault{}
		ctx          = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] FindAllCategory - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	page, pageSize := pagination.GetPaginationParams(c)
	search := c.Query("search")

	results, total, err := ch.CategoryServiceInterface.FindAllCategory(ctx, search, page, pageSize)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] FindAllCategory - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	for _, result := range results {
		respCategory = append(respCategory, response.CategoryResponse{
			ID:        result.ID,
			Name:      result.Name,
			CreatedAt: result.CreatedAt.Format("02 Jan 2006 15:04:05"),
			PostCount: result.PostCount,
		})
	}

	fmt.Println("category", c.Cookies("access_token"))
	paginationMeta := pagination.CalculatePaginationMeta(page, pageSize, total)

	resp.Meta.Message = "Fetch all category successfully"
	resp.Meta.Status = true
	resp.Data = respCategory
	resp.Pagination = &paginationMeta
	return c.Status(fiber.StatusOK).JSON(resp)

}

// FindByIDCategory implements CategoryHandlerInterface.
func (ch *CategoryHandler) FindByIDCategory(c *fiber.Ctx) error {
	var (
		respCategory = response.CategoryResponse{}
		resp         = response.SuccessResponseDefault{}
		respErr      = response.ErrorResponseDefault{}
		ctx          = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] FindByIDCategory - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	idParam := c.Params("id")
	id, err := conv.StringToInt64(idParam)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] FindByIDCategory - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	result, err := ch.CategoryServiceInterface.FindByIDCategory(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] FindByIDCategory - 3 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	respCategory.ID = result.ID
	respCategory.Name = result.Name
	respCategory.CreatedAt = result.CreatedAt.Format("02 Jan 2006 15:04:05")
	respCategory.PostCount = result.PostCount
	respCategory.Posts = list.ToPostResponseList(result.Posts)

	resp.Meta.Message = "Fetch category by ID successfully"
	resp.Meta.Status = true
	resp.Data = respCategory
	resp.Pagination = nil
	return c.Status(fiber.StatusOK).JSON(resp)

}

// UpdateCategory implements CategoryHandlerInterface.
func (ch *CategoryHandler) UpdateCategory(c *fiber.Ctx) error {
	var (
		req     = request.CategoryRequest{}
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] UpdateCategory - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	idParam := c.Params("id")
	id, err := conv.StringToInt64(idParam)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateCategory - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateCategory - 3 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	if err := ch.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateCategory - 4 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	reqEntity := entity.CategoryEntity{
		ID:   id,
		Name: req.Name,
	}

	err = ch.CategoryServiceInterface.UpdateCategory(ctx, reqEntity)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UpdateCategory - 4 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "Update category successfully"
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusOK).JSON(resp)
}

// DeleteCategory implements CategoryHandlerInterface.
func (ch *CategoryHandler) DeleteCategory(c *fiber.Ctx) error {
	var (
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] DeleteCategory - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	idParam := c.Params("id")
	id, _ := strconv.ParseInt(idParam, 10, 64)

	err := ch.CategoryServiceInterface.DeleteCategory(ctx, id)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] DeleteCategory - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "Delete category successfully"
	resp.Meta.Status = true
	resp.Data = nil
	resp.Pagination = nil
	return c.Status(fiber.StatusOK).JSON(resp)
}
