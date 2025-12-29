package auth

import (
	"fmt"
	"go_blog/config"
	"go_blog/core/domain/entity"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JwtInterface interface {
	GenerateToken(data *entity.JwtEntity) (string, int64, error)
	VerifyAccessToken(token string) (*entity.JwtEntity, error)
}

type Options struct {
	SigninKey string
	Issuer    string
}

func NewJwt(config *config.Config) JwtInterface {
	return &Options{
		SigninKey: config.App.JwtSecretKey,
		Issuer:    config.App.JwtSecretKey,
	}
}

func (o *Options) GenerateToken(data *entity.JwtEntity) (string, int64, error) {
	now := time.Now().Local()
	expiredAt := now.Add(24 * time.Hour)
	// data.RegisteredClaims.ExpiresAt = jwt.NewNumericDate(expiredAt)
	// data.RegisteredClaims.Issuer = o.Issuer
	// data.RegisteredClaims.NotBefore = jwt.NewNumericDate(now)
	data.ExpiresAt = jwt.NewNumericDate(expiredAt)
	data.Issuer = o.Issuer
	data.NotBefore = jwt.NewNumericDate(now)
	acToken := jwt.NewWithClaims(jwt.SigningMethodHS256, data)
	token, err := acToken.SignedString([]byte(o.SigninKey))
	if err != nil {
		return "", 0, err
	}

	return token, expiredAt.Unix(), nil
}

func (o *Options) VerifyAccessToken(token string) (*entity.JwtEntity, error) {

	parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("signin method is invalid")
		}
		return []byte(o.SigninKey), nil
	})

	if err != nil {
		return nil, err
	}

	if parsedToken.Valid {
		claim, ok := parsedToken.Claims.(jwt.MapClaims)
		if !ok || !parsedToken.Valid {
			return nil, err
		}

		userIDStr, ok := claim["user_id"].(string)
		if !ok {
			return nil, fmt.Errorf("user_id not found or invalid type")
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			return nil, fmt.Errorf("invalid uuid format")
		}

		role, ok := claim["role"].(string)
		if !ok {
			return nil, fmt.Errorf("role not found or invalid type")
		}

		jwtData := &entity.JwtEntity{
			UserID: userID,
			Role:   role,
		}

		return jwtData, nil
	}

	return nil, fmt.Errorf("token is not valid")
}
