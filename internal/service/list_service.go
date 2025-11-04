// internal/service/list_service.go
package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"EDU2/internal/domain"
)

var (
	ErrTitleRequired    = errors.New("title must be 1..100 chars")
	ErrListNotFound     = errors.New("list not found")
)

type ListRepository interface {
	Create(ctx context.Context, list *domain.List) error
	GetByID(ctx context.Context, id string) (*domain.List, error)
	GetAll(ctx context.Context, limit, offset int) ([]*domain.List, int, error)
	Update(ctx context.Context, list *domain.List) error
	Delete(ctx context.Context, id string) error
	SearchByTitle(ctx context.Context, query string) ([]*domain.List, error)
}

type ListService interface {
	CreateList(ctx context.Context, title string, description *string) (*domain.List, error)
	GetListByID(ctx context.Context, id string) (*domain.List, error)
	GetAllLists(ctx context.Context, limit, offset int) ([]*domain.List, int, error)
	UpdateList(ctx context.Context, id string, title string, description *string) (*domain.List, error)
	DeleteList(ctx context.Context, id string) error
	SearchListsByTitle(ctx context.Context, query string) ([]*domain.List, error)
}

type listService struct {
	repo ListRepository
}

func NewListService(repo ListRepository) ListService {
	return &listService{repo: repo}
}

func (s *listService) CreateList(ctx context.Context, title string, description *string) (*domain.List, error) {
	if title == "" || len(title) > 100 {
		return nil, ErrTitleRequired
	}
	list := &domain.List{
		ID:          uuid.New().String(),
		Title:       title, 
		Description: description,
		CreatedAt:   time.Now(),
	}
	err := s.repo.Create(ctx, list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (s *listService) GetListByID(ctx context.Context, id string) (*domain.List, error) {
	if id == "" {
		return nil, ErrListNotFound
	}
	list, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if list == nil {
		return nil, ErrListNotFound
	}
	return list, nil
}

func (s *listService) GetAllLists(ctx context.Context, limit, offset int) ([]*domain.List, int, error) {
    if limit < 0 {
        limit = 20
    }
    if offset < 0 {
        offset = 0
    }
    list, total, err := s.repo.GetAll(ctx, limit, offset)
    if err != nil {
        return nil, 0, err
    }
    return list, total, nil
}

func (s *listService) UpdateList(ctx context.Context, id string, title string, description *string) (*domain.List, error) {
	if id == "" {
		return nil, ErrListNotFound
	}
	if title == "" || len(title) > 100 { 
		return nil, ErrTitleRequired
	}
	list, err := s.GetListByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if list == nil {
		return nil, ErrListNotFound
	}
	list.Title = title 
	list.Description = description
	err = s.repo.Update(ctx, list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (s *listService) DeleteList(ctx context.Context, id string) error {
	if id == "" {
		return ErrListNotFound
	}
	list, err := s.GetListByID(ctx, id)
	if err != nil {
		return err
	}
	if list == nil {
		return ErrListNotFound
	}
	err = s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	return nil
}

func (s *listService) SearchListsByTitle(ctx context.Context, query string) ([]*domain.List, error) {
	if query == "" {
		return nil, errors.New("search query cannot be empty")
	}
	
	lists, err := s.repo.SearchByTitle(ctx, query)
	if err != nil {
		return nil, err
	}
	
	return lists, nil
}