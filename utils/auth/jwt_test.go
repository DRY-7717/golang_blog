package auth

import (
	"go_blog/config"
	"go_blog/core/domain/entity"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestJwtService() JwtInterface {
	cfg := &config.Config{
		App: config.App{
			JwtSecretKey: "super-secret-test-key",
			JwtIssuer:    "go_blog_test",
		},
	}
	return NewJwt(cfg)
}

func TestJwt_GenerateAndVerifyToken_Success(t *testing.T) {
	jwtSvc := newTestJwtService()
	userID := uuid.New()
	claims := &entity.JwtEntity{
		UserID: userID,
		Role:   "admin",
	}

	token, exp, err := jwtSvc.GenerateToken(claims)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Greater(t, exp, time.Now().Unix())

	parsed, err := jwtSvc.VerifyAccessToken(token)
	require.NoError(t, err)
	require.NotNil(t, parsed)
	assert.Equal(t, userID, parsed.UserID)
	assert.Equal(t, "admin", parsed.Role)
}

func TestJwt_VerifyAccessToken_Errors(t *testing.T) {
	jwtSvc := newTestJwtService()
	secret := []byte("super-secret-test-key")

	t.Run("invalid signing method (none)", func(t *testing.T) {
		tok := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
			"user_id": uuid.New().String(),
			"role":    "user",
		})
		tokenStr, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
		require.NoError(t, err)

		res, err := jwtSvc.VerifyAccessToken(tokenStr)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "signin method is invalid")
	})

	t.Run("wrong signing key", func(t *testing.T) {
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": uuid.New().String(),
			"role":    "user",
		})
		tokenStr, err := tok.SignedString([]byte("wrong-secret"))
		require.NoError(t, err)

		res, err := jwtSvc.VerifyAccessToken(tokenStr)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("malformed token", func(t *testing.T) {
		res, err := jwtSvc.VerifyAccessToken("not.a.jwt")
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("missing or non-string user_id", func(t *testing.T) {
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": 12345,
			"role":    "user",
		})
		tokenStr, err := tok.SignedString(secret)
		require.NoError(t, err)

		res, err := jwtSvc.VerifyAccessToken(tokenStr)
		assert.EqualError(t, err, "user_id not found or invalid type")
		assert.Nil(t, res)
	})

	t.Run("invalid uuid format for user_id", func(t *testing.T) {
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "not-a-valid-uuid",
			"role":    "user",
		})
		tokenStr, err := tok.SignedString(secret)
		require.NoError(t, err)

		res, err := jwtSvc.VerifyAccessToken(tokenStr)
		assert.EqualError(t, err, "invalid uuid format")
		assert.Nil(t, res)
	})

	t.Run("missing or non-string role", func(t *testing.T) {
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": uuid.New().String(),
			"role":    999,
		})
		tokenStr, err := tok.SignedString(secret)
		require.NoError(t, err)

		res, err := jwtSvc.VerifyAccessToken(tokenStr)
		assert.EqualError(t, err, "role not found or invalid type")
		assert.Nil(t, res)
	})
}
