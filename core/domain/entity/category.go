package entity

import "time"

type CategoryEntity struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	CreatedAt time.Time    `json:"created_at"`
	PostCount int64        `json:"post_count"`
	Posts     []PostEntity `json:"posts"`
}


