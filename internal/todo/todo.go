package todo

import "time"

type Todo struct {
	ID          int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	Title       string
	Description string
}
