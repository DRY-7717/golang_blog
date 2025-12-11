package service

import (
	"context"
	"errors"
	"go_blog/core/domain/entity"
	"go_blog/core/service"
	"go_blog/utils/conv"

	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock Repository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) RegisterUser(ctx context.Context, request entity.UserEntity) error {
	args := m.Called(ctx, request)
	return args.Error(0)
}

func (m *MockUserRepository) GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.UserEntity), args.Error(1)
}

// Mock Password Hasher
type MockPasswordHasher struct {
	mock.Mock
}

func (m *MockPasswordHasher) GenerateHash(password string) (string, error) {
	args := m.Called(password)
	return args.String(0), args.Error(1)
}

func (m *MockPasswordHasher) VerifyPassword(password, encodedHash string) bool {
	args := m.Called(password, encodedHash)
	return args.Bool(0)
}

// Mock JWT Auth
type MockJwtAuth struct {
	mock.Mock
}

func (m *MockJwtAuth) GenerateToken(data *entity.JwtEntity) (string, int64, error) {
	args := m.Called(data)
	var exp int64
	if args.Get(1) != nil {
		exp = args.Get(1).(int64)
	}
	return args.String(0), exp, args.Error(2)
}

func (m *MockJwtAuth) VerifyAccessToken(token string) (*entity.JwtEntity, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.JwtEntity), args.Error(1)
}

// Test RegisterUser
func TestUserService_RegisterUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJwt := new(MockJwtAuth)

	service := service.NewUserService(mockRepo, mockJwt)

	ctx := context.Background()
	userRequest := entity.UserEntity{
		Email:    "test@example.com",
		Password: "password123",
		Name:     "Test User",
	}

	mockRepo.On("RegisterUser", ctx, userRequest).Return(nil)

	err := service.RegisterUser(ctx, userRequest)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUserService_RegisterUser_Failed(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJwt := new(MockJwtAuth)

	service := service.NewUserService(mockRepo, mockJwt)

	ctx := context.Background()
	userRequest := entity.UserEntity{
		Email:    "test@example.com",
		Password: "password123",
	}

	expectedErr := errors.New("[REPOSITORY] RegisterUser - 2")
	mockRepo.On("RegisterUser", ctx, userRequest).Return(expectedErr)

	err := service.RegisterUser(ctx, userRequest)

	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
	mockRepo.AssertExpectations(t)
}

// Test Login
func TestUserService_Login_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJwt := new(MockJwtAuth)
	mockPassword := new(MockPasswordHasher)

	service := service.NewUserService(mockRepo, mockJwt)

	ctx := context.Background()

	hashedPassword, _ := conv.GenerateHash("password123", conv.DefaultParams)

	userRequest := &entity.UserEntity{
		Email:    "test@example.com",
		Password: "password123",
	}

	userFromDB := &entity.UserEntity{
		ID:       uuid.New(),
		Email:    "test@example.com",
		Password: hashedPassword,
		Name:     "Test User",
	}

	mockRepo.On("GetUserByEmail", ctx, userRequest.Email).Return(userFromDB, nil)

	jwtData := &entity.JwtEntity{
		UserID: userFromDB.ID,
	}
	mockJwt.On("GenerateToken", jwtData).Return("token123", int64(1234567890), nil)

	mockPassword.On("VerifyPassword", userRequest.Password, userFromDB.Password).Return(true)

	token, err := service.Login(ctx, userRequest)

	assert.NoError(t, err)
	assert.Equal(t, "token123", token)
	mockRepo.AssertExpectations(t)
	mockJwt.AssertExpectations(t)
}

func TestUserService_Login_UserNotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJwt := new(MockJwtAuth)

	service := service.NewUserService(mockRepo, mockJwt)

	ctx := context.Background()
	userRequest := &entity.UserEntity{
		Email:    "notfound@example.com",
		Password: "password123",
	}

	expectedErr := errors.New("user not found")
	mockRepo.On("GetUserByEmail", ctx, userRequest.Email).Return(nil, expectedErr)

	token, err := service.Login(ctx, userRequest)

	assert.Error(t, err)
	assert.Empty(t, token)
	assert.Equal(t, expectedErr, err)
	mockRepo.AssertExpectations(t)
}

func TestUserService_Login_InvalidPassword(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJwt := new(MockJwtAuth)

	service := service.NewUserService(mockRepo, mockJwt)

	ctx := context.Background()

	hashedPassword := "$2a$10$validhash"

	userRequest := &entity.UserEntity{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	userFromDB := &entity.UserEntity{
		ID:       uuid.New(),
		Email:    "test@example.com",
		Password: hashedPassword,
	}

	mockRepo.On("GetUserByEmail", ctx, userRequest.Email).Return(userFromDB, nil)

	// NOTE: conv.VerifyPassword akan return false untuk password yang salah
	token, err := service.Login(ctx, userRequest)

	assert.Error(t, err)
	assert.Empty(t, token)
	mockRepo.AssertExpectations(t)
}
