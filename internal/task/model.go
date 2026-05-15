package task

import "time"

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Due       string    `json:"due"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateRequest struct {
	Title string `json:"title"`
	Due   string `json:"due"`
}

type UpdateRequest struct {
	Title *string `json:"title"`
	Due   *string `json:"due"`
	Done  *bool   `json:"done"`
}
