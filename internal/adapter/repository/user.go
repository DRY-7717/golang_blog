package repository

import (
	"context"
	"go_blog/core/domain/entity"
	"go_blog/core/domain/model"
	"go_blog/utils/conv"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type UserRepositoryInterface interface {
	RegisterUser(ctx context.Context, request entity.UserEntity) error
	GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error)
	GetUserLogin(ctx context.Context, userID uuid.UUID) (*entity.UserEntity, error)
	UpdatePassword(ctx context.Context, userID uuid.UUID, hash string) error
	SaveRefreshToken(ctx context.Context, req entity.RefreshTokenEntity) error
	DeleteRefreshToken(ctx context.Context, token string) error
	DeleteAllRefreshTokens(ctx context.Context, userID uuid.UUID) error
	FindRefreshToken(ctx context.Context, token string) (*entity.RefreshTokenEntity, error)
}

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepositoryInterface {
	return &UserRepository{
		DB: db,
	}
}

var generatePasswordHash = conv.GenerateHash

// RegisterUser implements UserRepositoryInterface.
func (u *UserRepository) RegisterUser(ctx context.Context, request entity.UserEntity) error {

	password, err := generatePasswordHash(request.Password, conv.DefaultParams)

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

// UpdatePassword implements UserRepositoryInterface.
func (u *UserRepository) UpdatePassword(ctx context.Context, userID uuid.UUID, hash string) error {

	err := u.DB.Model(&model.User{}).Where("id = ?", userID).Update("password", hash).Error

	if err != nil {
		log.Err(err).Msg("[REPOSITORY] UpdatePassword - 1")
		return nil
	}

	return nil

}

// FindRefreshToken implements UserRepositoryInterface.
func (u *UserRepository) FindRefreshToken(ctx context.Context, token string) (*entity.RefreshTokenEntity, error) {
	var modelRefreshToken model.RefreshToken

	err := u.DB.Where("token = ? and expired_at > ?", token, time.Now()).First(&modelRefreshToken).Error

	if err != nil {
		log.Err(err).Msg("[REPOSITORY] FindRefreshToken - 1")
		return nil, err
	}

	return &entity.RefreshTokenEntity{
		ID:        modelRefreshToken.ID,
		UserID:    modelRefreshToken.UserID,
		Token:     modelRefreshToken.Token,
		ExpiredAt: modelRefreshToken.ExpiredAt,
	}, nil
}

// SaveRefreshToken implements UserRepositoryInterface.
func (u *UserRepository) SaveRefreshToken(ctx context.Context, req entity.RefreshTokenEntity) error {

	modelRefreshToken := model.RefreshToken{
		UserID:    req.UserID,
		Token:     req.Token,
		ExpiredAt: req.ExpiredAt,
	}

	if err := u.DB.Create(&modelRefreshToken).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] CreatePost - 1 ")
		return err
	}
	return nil
}

// DeleteAllRefreshTokens implements UserRepositoryInterface.
func (u *UserRepository) DeleteAllRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	modelRefreshToken := model.RefreshToken{}

	if err := u.DB.Where("user_id = ?", userID).Delete(&modelRefreshToken).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] DeleteAllRefreshTokens - 2 ")
		return err
	}

	return nil
}

// DeleteRefreshToken implements UserRepositoryInterface.
func (u *UserRepository) DeleteRefreshToken(ctx context.Context, token string) error {

	modelRefreshToken := model.RefreshToken{}
	if err := u.DB.Where("token = ?", token).Delete(&modelRefreshToken).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] DeleteRefreshToken - 1 ")
		return err
	}

	return nil
}
