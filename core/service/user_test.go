package service

import (
	"context"
	"errors"
	"go_blog/core/domain/entity"
	"go_blog/utils/conv"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUserService_RegisterUser(t *testing.T) {
	ctx := context.Background()
	repo := new(mockUserRepo)
	jwtMock := new(mockJwtAuth)
	svc := NewUserService(repo, jwtMock)

	req := entity.UserEntity{Name: "Bima", Email: "bima@example.com", Password: "secret"}
	repo.On("RegisterUser", ctx, req).Return(nil).Once()

	err := svc.RegisterUser(ctx, req)
	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestUserService_Login(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	hashedPass, err := conv.GenerateHash("secret123", conv.DefaultParams)
	require.NoError(t, err)

	t.Run("success", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserByEmail", ctx, "bima@example.com").Return(&entity.UserEntity{
			ID:       userID,
			Email:    "bima@example.com",
			Password: hashedPass,
			Role:     "user",
		}, nil).Once()
		jwtMock.On("GenerateToken", mock.MatchedBy(func(j *entity.JwtEntity) bool {
			return j.UserID == userID && j.Role == "user"
		})).Return("access-token", int64(12345), nil).Once()
		repo.On("SaveRefreshToken", ctx, mock.MatchedBy(func(rt entity.RefreshTokenEntity) bool {
			return rt.UserID == userID && rt.Token != ""
		})).Return(nil).Once()

		access, refresh, err := svc.Login(ctx, entity.UserEntity{
			Email:    "bima@example.com",
			Password: "secret123",
		})
		assert.NoError(t, err)
		assert.Equal(t, "access-token", access)
		assert.NotEmpty(t, refresh)
		repo.AssertExpectations(t)
		jwtMock.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserByEmail", ctx, "missing@example.com").Return(nil, errors.New("not found")).Once()

		access, refresh, err := svc.Login(ctx, entity.UserEntity{Email: "missing@example.com"})
		assert.EqualError(t, err, "not found")
		assert.Empty(t, access)
		assert.Empty(t, refresh)
		repo.AssertExpectations(t)
	})

	t.Run("wrong password", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserByEmail", ctx, "bima@example.com").Return(&entity.UserEntity{
			ID:       userID,
			Email:    "bima@example.com",
			Password: hashedPass,
			Role:     "user",
		}, nil).Once()

		access, refresh, err := svc.Login(ctx, entity.UserEntity{
			Email:    "bima@example.com",
			Password: "wrong-password",
		})
		assert.EqualError(t, err, "username or password is wrong")
		assert.Empty(t, access)
		assert.Empty(t, refresh)
		repo.AssertExpectations(t)
	})

	t.Run("generate token error", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserByEmail", ctx, "bima@example.com").Return(&entity.UserEntity{
			ID:       userID,
			Email:    "bima@example.com",
			Password: hashedPass,
			Role:     "user",
		}, nil).Once()
		jwtMock.On("GenerateToken", mock.Anything).Return("", int64(0), errors.New("jwt error")).Once()

		access, refresh, err := svc.Login(ctx, entity.UserEntity{
			Email:    "bima@example.com",
			Password: "secret123",
		})
		assert.EqualError(t, err, "jwt error")
		assert.Empty(t, access)
		assert.Empty(t, refresh)
		repo.AssertExpectations(t)
		jwtMock.AssertExpectations(t)
	})
}

func TestUserService_GetUserLogin(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	repo := new(mockUserRepo)
	jwtMock := new(mockJwtAuth)
	svc := NewUserService(repo, jwtMock)

	expected := &entity.UserEntity{ID: userID, Name: "Bima"}
	repo.On("GetUserLogin", ctx, userID).Return(expected, nil).Once()

	res, err := svc.GetUserLogin(ctx, userID)
	assert.NoError(t, err)
	assert.Equal(t, expected, res)
	repo.AssertExpectations(t)
}

func TestUserService_ChangePassword(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	oldHash, err := conv.GenerateHash("oldpass", conv.DefaultParams)
	require.NoError(t, err)

	t.Run("success", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserLogin", ctx, userID).Return(&entity.UserEntity{ID: userID, Email: "bima@example.com"}, nil).Once()
		repo.On("GetUserByEmail", ctx, "bima@example.com").Return(&entity.UserEntity{ID: userID, Email: "bima@example.com", Password: oldHash}, nil).Once()
		repo.On("UpdatePassword", ctx, userID, mock.AnythingOfType("string")).Return(nil).Once()
		repo.On("DeleteAllRefreshTokens", ctx, userID).Return(nil).Once()

		err := svc.ChangePassword(ctx, userID, "oldpass", "newpass")
		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("get user login error", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserLogin", ctx, userID).Return(nil, errors.New("db err")).Once()

		err := svc.ChangePassword(ctx, userID, "oldpass", "newpass")
		assert.EqualError(t, err, "Data not found")
		repo.AssertExpectations(t)
	})

	t.Run("get user by email error", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserLogin", ctx, userID).Return(&entity.UserEntity{ID: userID, Email: "bima@example.com"}, nil).Once()
		repo.On("GetUserByEmail", ctx, "bima@example.com").Return(nil, errors.New("db err")).Once()

		err := svc.ChangePassword(ctx, userID, "oldpass", "newpass")
		assert.EqualError(t, err, "Data user by email not found")
		repo.AssertExpectations(t)
	})

	t.Run("old password mismatch", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserLogin", ctx, userID).Return(&entity.UserEntity{ID: userID, Email: "bima@example.com"}, nil).Once()
		repo.On("GetUserByEmail", ctx, "bima@example.com").Return(&entity.UserEntity{ID: userID, Email: "bima@example.com", Password: oldHash}, nil).Once()

		err := svc.ChangePassword(ctx, userID, "wrong-oldpass", "newpass")
		assert.EqualError(t, err, "Old password doesn't match")
		repo.AssertExpectations(t)
	})

	t.Run("hash generation error", func(t *testing.T) {
		origHash := generateHash
		defer func() { generateHash = origHash }()
		generateHash = func(password string, params *conv.Params) (string, error) {
			return "", errors.New("hash failure")
		}

		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserLogin", ctx, userID).Return(&entity.UserEntity{ID: userID, Email: "bima@example.com"}, nil).Once()
		repo.On("GetUserByEmail", ctx, "bima@example.com").Return(&entity.UserEntity{ID: userID, Email: "bima@example.com", Password: oldHash}, nil).Once()

		err := svc.ChangePassword(ctx, userID, "oldpass", "newpass")
		assert.EqualError(t, err, "Error hashing password")
		repo.AssertExpectations(t)
	})

	t.Run("update password error", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserLogin", ctx, userID).Return(&entity.UserEntity{ID: userID, Email: "bima@example.com"}, nil).Once()
		repo.On("GetUserByEmail", ctx, "bima@example.com").Return(&entity.UserEntity{ID: userID, Email: "bima@example.com", Password: oldHash}, nil).Once()
		repo.On("UpdatePassword", ctx, userID, mock.AnythingOfType("string")).Return(errors.New("update err")).Once()

		err := svc.ChangePassword(ctx, userID, "oldpass", "newpass")
		assert.EqualError(t, err, "Error update password")
		repo.AssertExpectations(t)
	})

	t.Run("delete all refresh tokens error", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("GetUserLogin", ctx, userID).Return(&entity.UserEntity{ID: userID, Email: "bima@example.com"}, nil).Once()
		repo.On("GetUserByEmail", ctx, "bima@example.com").Return(&entity.UserEntity{ID: userID, Email: "bima@example.com", Password: oldHash}, nil).Once()
		repo.On("UpdatePassword", ctx, userID, mock.AnythingOfType("string")).Return(nil).Once()
		repo.On("DeleteAllRefreshTokens", ctx, userID).Return(errors.New("delete err")).Once()

		err := svc.ChangePassword(ctx, userID, "oldpass", "newpass")
		assert.EqualError(t, err, "Error Delete All Refresh Token")
		repo.AssertExpectations(t)
	})
}

func TestUserService_RefreshToken(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("FindRefreshToken", ctx, "old-refresh").Return(&entity.RefreshTokenEntity{
			ID:     1,
			UserID: userID,
			Token:  "old-refresh",
		}, nil).Once()
		repo.On("GetUserLogin", ctx, userID).Return(&entity.UserEntity{
			ID:   userID,
			Role: "user",
		}, nil).Once()
		repo.On("DeleteRefreshToken", ctx, "old-refresh").Return(nil).Once()
		jwtMock.On("GenerateToken", mock.MatchedBy(func(j *entity.JwtEntity) bool {
			return j.UserID == userID && j.Role == "user"
		})).Return("new-access", int64(99999), nil).Once()
		repo.On("SaveRefreshToken", ctx, mock.AnythingOfType("entity.RefreshTokenEntity")).Return(nil).Once()

		access, refresh, err := svc.RefreshToken(ctx, "old-refresh")
		assert.NoError(t, err)
		assert.Equal(t, "new-access", access)
		assert.NotEmpty(t, refresh)
		repo.AssertExpectations(t)
		jwtMock.AssertExpectations(t)
	})

	t.Run("session expired", func(t *testing.T) {
		repo := new(mockUserRepo)
		jwtMock := new(mockJwtAuth)
		svc := NewUserService(repo, jwtMock)

		repo.On("FindRefreshToken", ctx, "expired-tok").Return(nil, errors.New("not found")).Once()

		access, refresh, err := svc.RefreshToken(ctx, "expired-tok")
		assert.EqualError(t, err, "Session Expired")
		assert.Empty(t, access)
		assert.Empty(t, refresh)
		repo.AssertExpectations(t)
	})
}

func TestUserService_Logout(t *testing.T) {
	ctx := context.Background()
	repo := new(mockUserRepo)
	jwtMock := new(mockJwtAuth)
	svc := NewUserService(repo, jwtMock)

	repo.On("DeleteRefreshToken", ctx, "tok").Return(nil).Once()

	err := svc.Logout(ctx, "tok")
	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

