package domain

import "time"

type List struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Description *string   `json:"description,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
}

type CreateListRequest struct {
    Title       string  `json:"title"`
    Description *string `json:"description,omitempty"`
}

type UpdateListRequest struct {
    Title       string  `json:"title"`
    Description *string `json:"description,omitempty"`
}