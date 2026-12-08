package repository

import (
	"context"
	"database/sql/driver"
	"errors"
	"go_blog/core/domain/entity"
	"go_blog/utils/conv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository_RegisterUser(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"id"},
				rows: [][]driver.Value{{userID.String()}},
			},
		})
		repo := NewUserRepository(db)

		err := repo.RegisterUser(ctx, entity.UserEntity{
			Name:     "Bima",
			Email:    "bima@example.com",
			Address:  "Jakarta",
			Password: "secret",
		})
		assert.NoError(t, err)
	})

	t.Run("hash generation error", func(t *testing.T) {
		origHash := generatePasswordHash
		defer func() { generatePasswordHash = origHash }()

		generatePasswordHash = func(password string, params *conv.Params) (string, error) {
			return "", errors.New("hash error")
		}

		db := newMockGormDB(t)
		repo := NewUserRepository(db)

		err := repo.RegisterUser(ctx, entity.UserEntity{Password: "secret"})
		assert.EqualError(t, err, "hash error")
	})

	t.Run("db create error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("duplicate email")},
		})
		repo := NewUserRepository(db)

		err := repo.RegisterUser(ctx, entity.UserEntity{
			Name:     "Bima",
			Email:    "bima@example.com",
			Address:  "Jakarta",
			Password: "secret",
		})
		assert.EqualError(t, err, "duplicate email")
	})
}

func TestUserRepository_GetUserByEmail(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"email", "name", "password", "id", "role"},
				rows: [][]driver.Value{{"bima@example.com", "Bima", "hashed", userID.String(), "user"}},
			},
		})
		repo := NewUserRepository(db)

		res, err := repo.GetUserByEmail(ctx, "bima@example.com")
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, userID, res.ID)
		assert.Equal(t, "Bima", res.Name)
		assert.Equal(t, "bima@example.com", res.Email)
		assert.Equal(t, "hashed", res.Password)
		assert.Equal(t, "user", res.Role)
	})

	t.Run("not found error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("record not found")},
		})
		repo := NewUserRepository(db)

		res, err := repo.GetUserByEmail(ctx, "missing@example.com")
		assert.EqualError(t, err, "record not found")
		assert.Nil(t, res)
	})
}

func TestUserRepository_GetUserLogin(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"id", "name", "email", "role", "address"},
				rows: [][]driver.Value{{userID.String(), "Bima", "bima@example.com", "admin", "Jakarta"}},
			},
		})
		repo := NewUserRepository(db)

		res, err := repo.GetUserLogin(ctx, userID)
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, userID, res.ID)
		assert.Equal(t, "admin", res.Role)
		assert.Equal(t, "Jakarta", res.Address)
	})

	t.Run("not found error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("record not found")},
		})
		repo := NewUserRepository(db)

		res, err := repo.GetUserLogin(ctx, userID)
		assert.EqualError(t, err, "record not found")
		assert.Nil(t, res)
	})
}

func TestUserRepository_UpdatePassword(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{rowsAffected: 1},
		})
		repo := NewUserRepository(db)

		err := repo.UpdatePassword(ctx, userID, "new-hash")
		assert.NoError(t, err)
	})

	t.Run("db error returns nil as implemented", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("update error")},
		})
		repo := NewUserRepository(db)

		err := repo.UpdatePassword(ctx, userID, "new-hash")
		assert.NoError(t, err)
	})
}

func TestUserRepository_FindRefreshToken(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	exp := time.Now().Add(time.Hour)

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"id", "user_id", "token", "expired_at"},
				rows: [][]driver.Value{{int64(1), userID.String(), "refresh-tok", exp}},
			},
		})
		repo := NewUserRepository(db)

		res, err := repo.FindRefreshToken(ctx, "refresh-tok")
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, int64(1), res.ID)
		assert.Equal(t, userID, res.UserID)
		assert.Equal(t, "refresh-tok", res.Token)
	})

	t.Run("not found error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("record not found")},
		})
		repo := NewUserRepository(db)

		res, err := repo.FindRefreshToken(ctx, "missing")
		assert.EqualError(t, err, "record not found")
		assert.Nil(t, res)
	})
}

func TestUserRepository_SaveRefreshToken(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{
				cols: []string{"id"},
				rows: [][]driver.Value{{int64(1)}},
			},
		})
		repo := NewUserRepository(db)

		err := repo.SaveRefreshToken(ctx, entity.RefreshTokenEntity{
			UserID:    uuid.New(),
			Token:     "tok",
			ExpiredAt: time.Now().Add(time.Hour),
		})
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("save failed")},
		})
		repo := NewUserRepository(db)

		err := repo.SaveRefreshToken(ctx, entity.RefreshTokenEntity{Token: "tok"})
		assert.EqualError(t, err, "save failed")
	})
}

func TestUserRepository_DeleteAllRefreshTokens(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{rowsAffected: 2},
		})
		repo := NewUserRepository(db)

		err := repo.DeleteAllRefreshTokens(ctx, userID)
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("delete all failed")},
		})
		repo := NewUserRepository(db)

		err := repo.DeleteAllRefreshTokens(ctx, userID)
		assert.EqualError(t, err, "delete all failed")
	})
}

func TestUserRepository_DeleteRefreshToken(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{rowsAffected: 1},
		})
		repo := NewUserRepository(db)

		err := repo.DeleteRefreshToken(ctx, "tok")
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		db := newMockGormDB(t, mockStep{
			resp: mockQueryResponse{err: errors.New("delete failed")},
		})
		repo := NewUserRepository(db)

		err := repo.DeleteRefreshToken(ctx, "tok")
		assert.EqualError(t, err, "delete failed")
	})
}

