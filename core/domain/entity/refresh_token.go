package entity

import (
	"time"

	"github.com/google/uuid"
)

type RefreshTokenEntity struct {
	ID        int64     `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Token     string    `json:"token"`
	ExpiredAt time.Time `json:"expired_at"`
}
