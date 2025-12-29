package service

import (
	"context"
	"errors"
	"go_blog/core/domain/entity"
	"go_blog/internal/adapter/repository"
	"go_blog/utils/auth"
	"go_blog/utils/conv"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type UserServiceInterface interface {
	RegisterUser(ctx context.Context, request entity.UserEntity) error
	Login(ctx context.Context, request *entity.UserEntity) (string, error)
	GetUserLogin(ctx context.Context, userID uuid.UUID) (*entity.UserEntity, error)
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

// RegisterUser implements UserServiceInterface.
func (u *UserService) RegisterUser(ctx context.Context, request entity.UserEntity) error {
	return u.UserRepoInterface.RegisterUser(ctx, request)
}

// Login implements UserServiceInterface.
func (u *UserService) Login(ctx context.Context, request *entity.UserEntity) (string, error) {
	user, err := u.UserRepoInterface.GetUserByEmail(ctx, request.Email)

	if err != nil {
		log.Err(err).Msg("[SERVICE] Login - 1 ")
		return "", err
	}

	checkPass := conv.VerifyPassword(request.Password, user.Password)

	if !checkPass {
		err := errors.New("username or password is wrong")
		log.Err(err).Msg("[SERVICE] Login - 1 ~ Invalid Password")
		return "", err
	}

	jwtData := &entity.JwtEntity{
		UserID: user.ID,
		Role:   user.Role,
	}

	token, _, err := u.JwtAuth.GenerateToken(jwtData)
	if err != nil {
		log.Err(err).Msg("[SERVICE] Login - 2 ~ Failed to generate token")
		return "", err
	}

	return token, nil

}

// GetUserLogin implements UserServiceInterface.
func (u *UserService) GetUserLogin(ctx context.Context, userID uuid.UUID) (*entity.UserEntity, error) {
	return u.UserRepoInterface.GetUserLogin(ctx, userID)
}
