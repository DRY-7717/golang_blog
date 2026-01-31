package handler

import (
	"go_blog/core/domain/entity"
	"go_blog/core/service"
	"go_blog/internal/adapter/handler/request"
	"go_blog/internal/adapter/handler/response"
	"go_blog/utils/conv"
	"go_blog/utils/validation"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type UserHandlerInterface interface {
	RegisterUser(c *fiber.Ctx) error
	Login(c *fiber.Ctx) error
	GetUserLogin(c *fiber.Ctx) error
	ChangePassword(c *fiber.Ctx) error
	RefreshToken(c *fiber.Ctx) error
	Logout(c *fiber.Ctx) error
}

type UserHandler struct {
	UserServiceInterface service.UserServiceInterface
	Validator            *validator.Validate
}

func NewUserHandler(userServiceInterface service.UserServiceInterface, validator *validator.Validate) UserHandlerInterface {
	return &UserHandler{
		UserServiceInterface: userServiceInterface,
		Validator:            validator,
	}
}

// RegisterUser implements UserHandlerInterface.
func (u *UserHandler) RegisterUser(c *fiber.Ctx) error {
	var (
		req     = request.RegisterRequest{}
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	reqEntity := entity.UserEntity{
		Name:     req.Name,
		Email:    req.Email,
		Address:  req.Address,
		Password: req.Password,
	}

	err := u.UserServiceInterface.RegisterUser(ctx, reqEntity)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] RegisterUser - 3 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	resp.Meta.Message = "success register user"
	resp.Meta.Status = true
	resp.Data = nil
	return c.Status(fiber.StatusCreated).JSON(resp)

}

// Login implements UserHandlerInterface.
func (u *UserHandler) Login(c *fiber.Ctx) error {
	var (
		req       = request.LoginRequest{}
		resp      = response.SuccessResponseDefault{}
		respLogin = response.LoginResponse{}
		respErr   = response.ErrorResponseDefault{}
		ctx       = c.UserContext()
	)

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] Login - 1 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	if err := u.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] Login - 2 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	reqEntity := entity.UserEntity{
		Email:    req.Email,
		Password: req.Password,
	}

	accessToken, refreshToken, err := u.UserServiceInterface.Login(ctx, reqEntity)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] Login - 3 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	respLogin.AccessToken = accessToken
	respLogin.RefreshToken = refreshToken

	resp.Meta.Message = "success login user"
	resp.Meta.Status = true
	resp.Data = respLogin
	resp.Pagination = nil

	u.setCookies(c, accessToken, refreshToken, time.Now().Add(15*time.Minute), time.Now().Add(7*24*time.Hour))

	return c.Status(fiber.StatusOK).JSON(resp)

	// token, err := u.UserServiceInterface.Login(ctx, reqEntity)

	// if err != nil {
	// 	log.Error().Err(err).Msg("[HANDLER] Login - 3 ")
	// 	respErr.Message = err.Error()
	// 	respErr.Status = false
	// 	return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	// }

	// respLogin.Token = token

	// resp.Meta.Message = "success login user"
	// resp.Meta.Status = true
	// resp.Data = respLogin
	// resp.Pagination = nil
	// return c.Status(fiber.StatusOK).JSON(resp)

}

// GetUserLogin implements UserHandlerInterface.
func (u *UserHandler) GetUserLogin(c *fiber.Ctx) error {
	var (
		respUser = response.UserLogin{}
		resp     = response.SuccessResponseDefault{}
		respErr  = response.ErrorResponseDefault{}
		ctx      = c.UserContext()
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] GetUserLogin - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	result, err := u.UserServiceInterface.GetUserLogin(ctx, user)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] GetUserLogin - 1 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	respUser.ID = result.ID
	respUser.Name = result.Name
	respUser.Email = result.Email
	respUser.Address = result.Address
	respUser.Role = result.Role

	resp.Meta.Message = "Fetch user login successfully"
	resp.Meta.Status = true
	resp.Data = respUser
	return c.Status(fiber.StatusOK).JSON(resp)

}

// ChangePassword implements UserHandlerInterface.
func (u *UserHandler) ChangePassword(c *fiber.Ctx) error {
	var (
		req     = request.ChangePasswordRequest{}
		resp    = response.SuccessResponseDefault{}
		respErr = response.ErrorResponseDefault{}
		ctx     = c.UserContext()
	)

	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] ChangePassword - 1 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusUnprocessableEntity).JSON(respErr)
	}

	userID := conv.GetUserIDByContext(c)
	if userID == uuid.Nil {
		log.Error().Msg("[HANDLER] ChangePassword - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	if err := u.Validator.Struct(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] ChangePassword - 2 ")
		errors := validation.CustomValidator(err)
		respErr.Message = "Invalid request"
		respErr.Status = false
		respErr.Errors = errors
		return c.Status(fiber.StatusBadRequest).JSON(respErr)
	}

	err := u.UserServiceInterface.ChangePassword(ctx, userID, req.OldPassword, req.NewPassword)
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] ChangePassword - 3 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	// remove cookies
	u.setCookies(c, "", "", time.Now().Add(-time.Hour), time.Now().Add(-time.Hour))

	resp.Meta.Message = "Password has been changed. Please relogin!"
	resp.Meta.Status = true
	resp.Data = nil
	return c.Status(fiber.StatusCreated).JSON(resp)

}

// RefreshToken implements UserHandlerInterface.
func (u *UserHandler) RefreshToken(c *fiber.Ctx) error {

	var (
		req             = request.RefreshTokenRequest{}
		resp            = response.SuccessResponseDefault{}
		respLogin       = response.LoginResponse{}
		respErr         = response.ErrorResponseDefault{}
		ctx             = c.UserContext()
		oldRefreshToken = c.Cookies("refresh_token")
	)

	// user := conv.GetUserIDByContext(c)
	// if user == uuid.Nil {
	// 	log.Error().Msg("[HANDLER] RefreshToken - 2 ")
	// 	respErr.Meta.Message = "Unauthorized"
	// 	respErr.Meta.Status = false
	// 	return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	// }

	if oldRefreshToken == "" {
		if err := c.BodyParser(&req); err == nil {
			oldRefreshToken = req.RefreshToken
		}
	}

	if oldRefreshToken == "" {
		log.Error().Msg("[HANDLER] RefreshToken - 1 ")
		respErr.Meta.Message = "Refresh token required"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	accessToken, refreshToken, err := u.UserServiceInterface.RefreshToken(ctx, oldRefreshToken)

	if err != nil {
		u.setCookies(c, "", "", time.Now().Add(-time.Hour), time.Now().Add(-time.Hour))
		log.Error().Msg("[HANDLER] RefreshToken - 2 ")
		respErr.Meta.Message = "Invalid Session"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	respLogin.AccessToken = accessToken
	respLogin.RefreshToken = refreshToken

	resp.Meta.Message = "Token refreshed"
	resp.Meta.Status = true
	resp.Data = respLogin
	resp.Pagination = nil

	u.setCookies(c, accessToken, refreshToken, time.Now().Add(15*time.Minute), time.Now().Add(7*24*time.Hour))

	return c.Status(fiber.StatusOK).JSON(resp)

}

// Logout implements UserHandlerInterface.
func (u *UserHandler) Logout(c *fiber.Ctx) error {
	var (
		resp         = response.SuccessResponseDefault{}
		respErr      = response.ErrorResponseDefault{}
		ctx          = c.UserContext()
		refreshToken = c.Cookies("refresh_token")
	)

	user := conv.GetUserIDByContext(c)
	if user == uuid.Nil {
		log.Error().Msg("[HANDLER] Logout - 1 ")
		respErr.Meta.Message = "Unauthorized"
		respErr.Meta.Status = false
		return c.Status(fiber.StatusUnauthorized).JSON(respErr)
	}

	err := u.UserServiceInterface.Logout(ctx, refreshToken)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] Logout - 2 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	// remove cookies
	u.setCookies(c, "", "", time.Now().Add(-time.Hour), time.Now().Add(-time.Hour))

	resp.Meta.Message = "Logged out"
	resp.Meta.Status = true
	resp.Data = nil
	return c.Status(fiber.StatusOK).JSON(resp)

}

func (u *UserHandler) setCookies(c *fiber.Ctx, accessToken, refreshToken string, expiredAccess time.Time, expiredRefresh time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		HTTPOnly: true,
		Secure:   false,
		SameSite: "lax",
		Path:     "/",
		Expires:  expiredAccess,
	})
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		HTTPOnly: true,
		Secure:   false,
		SameSite: "lax",
		Path:     "/",
		Expires:  expiredRefresh,
	})
}
