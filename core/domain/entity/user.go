package entity

import "github.com/google/uuid"

type UserEntity struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Address  string    `json:"address"`
	Password string    `json:"password"`
	Role     string    `json:"role"`
}
