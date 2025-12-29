package repository

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"
	"go_blog/utils/conv"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type UserRepositoryInterface interface {
	RegisterUser(ctx context.Context, request entity.UserEntity) error
	GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error)
	GetUserLogin(ctx context.Context, userID uuid.UUID) (*entity.UserEntity, error)
}

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepositoryInterface {
	return &UserRepository{
		DB: db,
	}
}

// RegisterUser implements UserRepositoryInterface.
func (u *UserRepository) RegisterUser(ctx context.Context, request entity.UserEntity) error {

	password, err := conv.GenerateHash(request.Password, conv.DefaultParams)

	if err != nil {
		log.Error().Err(err).Msg("[REPOSITORY] RegisterUser - 1 ")
		return err
	}

	modelUser := model.User{
		Name:     request.Name,
		Email:    request.Email,
		Address:  request.Address,
		Password: password,
	}

	if err := u.DB.Create(&modelUser).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] RegisterUser - 2 ")
		return err
	}

	return err
}

func (u *UserRepository) GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error) {
	var user model.User

	err := u.DB.Select("email", "name", "password", "id", "role").Where("email = ?", email).First(&user).Error

	if err != nil {
		log.Err(err).Msg("[REPOSITORY] GetUserByEmail - 1 ~ Failed to get user by email: " + email)
		return nil, err
	}

	return &entity.UserEntity{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
		Role:     user.Role,
	}, nil
}

// GetUserLogin implements UserRepositoryInterface.
func (u *UserRepository) GetUserLogin(ctx context.Context, userID uuid.UUID) (*entity.UserEntity, error) {
	var user model.User

	err := u.DB.Select("id", "name", "email", "role", "address").Where("id = ?", userID).First(&user).Error

	if err != nil {
		log.Err(err).Msg("[REPOSITORY] GetUserLogin - 1 ~ Failed to get user by id")
		return nil, err
	}

	return &entity.UserEntity{
		ID:      user.ID,
		Name:    user.Name,
		Email:   user.Email,
		Role:    user.Role,
		Address: user.Address,
	}, nil
}
