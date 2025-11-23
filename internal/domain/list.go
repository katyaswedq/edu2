package domain

import "time"

type List struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Description *string   `json:"description,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
}

type Task struct {
    ID        string    `json:"id" db:"id"`
    ListID    string    `json:"list_id" db:"list_id"`
    Text      string    `json:"text" db:"text"`
    Completed bool      `json:"completed" db:"completed"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CreateListRequest struct {
    Title       string  `json:"title"`
    Description *string `json:"description,omitempty"`
}

type UpdateListRequest struct {
    Title       string  `json:"title"`
    Description *string `json:"description,omitempty"`
}

type CreateTaskRequest struct {
    Text string `json:"text"`
}

type UpdateTaskRequest struct {
    Text      *string `json:"text,omitempty"`
    Completed *bool   `json:"completed,omitempty"`
}