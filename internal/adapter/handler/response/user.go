package response

import "github.com/google/uuid"

type UserLogin struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	Address string    `json:"address"`
	Role    string    `json:"role"`
}
