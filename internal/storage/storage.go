package storage

import (
	"EDU2/internal/domain"
	"context"
)

// ListRepository — интерфейс для работы со списками
type ListRepository interface {
    Create(title string) (domain.List, error)
    GetByID(id string) (domain.List, error)
    UpdateTitle(id, title string) (domain.List, error)
    Delete(id string) error
    List(limit, offset int) ([]domain.List, int, error)
}

type TaskRepository interface {
    Create(ctx context.Context, task *domain.Task) error
    GetByID(ctx context.Context, id string) (*domain.Task, error)
    ListByListID(ctx context.Context, listID string, limit, offset int) ([]*domain.Task, int, error)
    Update(ctx context.Context, id string, req *domain.UpdateTaskRequest) error
    Delete(ctx context.Context, id string) error
}