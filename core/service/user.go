package service

import (
	"context"
	"errors"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/repository"
	"go_blog/utils/auth"
	"go_blog/utils/conv"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type UserServiceInterface interface {
	RegisterUser(ctx context.Context, request entity.UserEntity) error
	Login(ctx context.Context, request entity.UserEntity) (string, string, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, oldPass, newPass string) error
	RefreshToken(ctx context.Context, token string) (string, string, error)
	GetUserLogin(ctx context.Context, userID uuid.UUID) (*entity.UserEntity, error)
	Logout(ctx context.Context, token string) error
}

type UserService struct {
	UserRepoInterface repository.UserRepositoryInterface
	JwtAuth           auth.JwtInterface
}

func NewUserService(userRepoInterface repository.UserRepositoryInterface, jwtauth auth.JwtInterface) UserServiceInterface {
	return &UserService{
		UserRepoInterface: userRepoInterface,
		JwtAuth:           jwtauth,
	}
}

var generateHash = conv.GenerateHash

// RegisterUser implements UserServiceInterface.
func (u *UserService) RegisterUser(ctx context.Context, request entity.UserEntity) error {
	return u.UserRepoInterface.RegisterUser(ctx, request)
}

// Login implements UserServiceInterface.
func (u *UserService) Login(ctx context.Context, request entity.UserEntity) (string, string, error) {
	user, err := u.UserRepoInterface.GetUserByEmail(ctx, request.Email)

	if err != nil {
		log.Err(err).Msg("[SERVICE] Login - 1 ")
		return "", "", err
	}

	checkPass := conv.VerifyPassword(request.Password, user.Password)

	if !checkPass {
		err := errors.New("username or password is wrong")
		log.Err(err).Msg("[SERVICE] Login - 1 ~ Invalid Password")
		return "", "", err
	}

	return u.generateTokenAndSaveSession(ctx, user.ID, user.Role, "Login")

	// ini yang lama
	// token, _, err := u.JwtAuth.GenerateToken(jwtData)
	// if err != nil {
	// 	log.Err(err).Msg("[SERVICE] Login - 2 ~ Failed to generate token")
	// 	return "", "", err
	// }

	// return token, nil

}

// GetUserLogin implements UserServiceInterface.
func (u *UserService) GetUserLogin(ctx context.Context, userID uuid.UUID) (*entity.UserEntity, error) {
	return u.UserRepoInterface.GetUserLogin(ctx, userID)
}

// ChangePassword implements UserServiceInterface.
func (u *UserService) ChangePassword(ctx context.Context, userID uuid.UUID, oldPass string, newPass string) error {
	user, err := u.UserRepoInterface.GetUserLogin(ctx, userID)

	if err != nil {
		err := errors.New("data not found")
		log.Err(err).Msg("[SERVICE] ChangePassword - 1 ~ Data not found")
		return err
	}

	userByEmail, err := u.UserRepoInterface.GetUserByEmail(ctx, user.Email)
	if err != nil {
		err := errors.New("data user by email not found")
		log.Err(err).Msg("[SERVICE] ChangePassword - 2 ~ Data user by email not found")
		return err
	}

	if !conv.VerifyPassword(oldPass, userByEmail.Password) {
		err := errors.New("old password doesn't match")
		log.Err(err).Msg("[SERVICE] ChangePassword - 3 ~ Old password doesn't match")
		return err
	}

	newHash, err := generateHash(newPass, conv.DefaultParams)
	if err != nil {
		err := errors.New("error hashing password")
		log.Err(err).Msg("[SERVICE] ChangePassword - 4 ~ Error hashing password")
		return err
	}

	err = u.UserRepoInterface.UpdatePassword(ctx, userID, newHash)
	if err != nil {
		err := errors.New("error update password")
		log.Err(err).Msg("[SERVICE] ChangePassword - 5 ~ Error update password")
		return err
	}

	err = u.UserRepoInterface.DeleteAllRefreshTokens(ctx, userID)
	if err != nil {
		err := errors.New("error delete all refresh token")
		log.Err(err).Msg("[SERVICE] ChangePassword - 6 ~ Delete All Refresh Token")
		return err
	}

	return nil
}

// RefreshToken implements UserServiceInterface.
func (u *UserService) RefreshToken(ctx context.Context, token string) (string, string, error) {

	refreshToken, err := u.UserRepoInterface.FindRefreshToken(ctx, token)

	if err != nil {
		err := errors.New("session expired")
		log.Err(err).Msg("[SERVICE] RefreshToken - 1 ~ RefreshToken")
		return "", "", err
	}

	oldToken := refreshToken.Token

	user, _ := u.UserRepoInterface.GetUserLogin(ctx, refreshToken.UserID)

	_ = u.UserRepoInterface.DeleteRefreshToken(ctx, oldToken)

	return u.generateTokenAndSaveSession(ctx, user.ID, user.Role, "Refresh Token")

}

// Logout implements UserServiceInterface.
func (u *UserService) Logout(ctx context.Context, token string) error {
	return u.UserRepoInterface.DeleteRefreshToken(ctx, token)
}

func (u *UserService) generateTokenAndSaveSession(ctx context.Context, userID uuid.UUID, role string, service string) (string, string, error) {

	jwtData := &entity.JwtEntity{
		UserID: userID,
		Role:   role,
	}

	accessToken, _, err := u.JwtAuth.GenerateToken(jwtData)
	if err != nil {
		log.Err(err).Msg("[SERVICE] " + service + " - 2 ~ Failed to generate token")
		return "", "", err
	}

	refreshToken := uuid.New().String()

	reqEntity := entity.RefreshTokenEntity{
		UserID:    userID,
		Token:     refreshToken,
		ExpiredAt: time.Now().Add(7 * 24 * time.Hour),
	}

	_ = u.UserRepoInterface.SaveRefreshToken(ctx, reqEntity)

	return accessToken, refreshToken, nil

}
