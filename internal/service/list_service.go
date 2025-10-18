package service

import (
	"github.com/google/uuid"
	"sprint1/internal/domain"
	"sprint1/internal/storage/mem"
	"time"
	"errors"
)

var (
	ErrTitleRequired    = errors.New("title must be 1..100 chars")
	ErrListNotFound     = errors.New("list not found")
)

type ListService interface {
	CreateList(title string) (*domain.List, error)
	GetListByID(id string) (*domain.List, error)
	GetAllLists(limit, offset int) ([]*domain.List, int, error)
	UpdateList(id string, title string) (*domain.List, error)
	DeleteList(id string) error
}

type listService struct {
	repo mem.ListRepository
}

func NewListService(repo mem.ListRepository) ListService {
	return &listService{repo: repo}
}

func (s *listService) CreateList(title string) (*domain.List, error) {
	if title == "" || len(title) > 100 {
		return nil, ErrTitleRequired
	}
	list := &domain.List{
		ID:        uuid.New().String(),
		Title:     title, 
		CreatedAt: time.Now(),
	}
	err := s.repo.Create(list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (s *listService) GetListByID(id string) (*domain.List, error) {
	if id == "" {
		return nil, ErrListNotFound
	}
	list, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if list == nil {
		return nil, ErrListNotFound
	}
	return list, nil
}

func (s *listService) GetAllLists(limit, offset int) ([]*domain.List, int, error) {
    if limit < 0 {
        limit = 20
    }
    if offset < 0 {
        offset = 0
    }
    list, total, err := s.repo.GetAll(limit, offset)
    if err != nil {
        return nil, 0, err
    }
    return list, total, nil
}

func (s *listService) UpdateList(id string, title string) (*domain.List, error) {
	if id == "" {
		return nil, ErrListNotFound
	}
	if title == "" || len(title) > 100 { 
		return nil, ErrTitleRequired
	}
	list, err := s.GetListByID(id)
	if err != nil {
		return nil, err
	}
	if list == nil {
		return nil, ErrListNotFound
	}
	list.Title = title 
	err = s.repo.Update(list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (s *listService) DeleteList(id string) error {
	if id == "" {
		return ErrListNotFound
	}
	list, err := s.GetListByID(id)
	if err != nil {
		return err
	}
	if list == nil {
		return ErrListNotFound
	}
	err = s.repo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}
