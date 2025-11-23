package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"EDU2/internal/domain"
)

var (
	ErrTextRequired = errors.New("text must be 1..500 chars")
	ErrTaskNotFound = errors.New("task not found")
)

type TaskRepository interface {
	Create(ctx context.Context, task *domain.Task) error
	GetByID(ctx context.Context, id string) (*domain.Task, error)
	ListByListID(ctx context.Context, listID string, limit, offset int) ([]*domain.Task, int, error)
	Update(ctx context.Context, id string, req *domain.UpdateTaskRequest) error
	Delete(ctx context.Context, id string) error
}

type TaskService interface {
	CreateTask(ctx context.Context, listID string, text string) (*domain.Task, error)
	GetTaskByID(ctx context.Context, id string) (*domain.Task, error)
	GetTasksByListID(ctx context.Context, listID string, limit, offset int) ([]*domain.Task, int, error)
	UpdateTask(ctx context.Context, id string, req *domain.UpdateTaskRequest) (*domain.Task, error)
	DeleteTask(ctx context.Context, id string) error
}

type taskService struct {
	taskRepo TaskRepository
	listRepo ListRepository
}

func NewTaskService(taskRepo TaskRepository, listRepo ListRepository) TaskService {
	return &taskService{
		taskRepo: taskRepo,
		listRepo: listRepo,
	}
}

func (s *taskService) CreateTask(ctx context.Context, listID string, text string) (*domain.Task, error) {
	if text == "" || len(text) > 500 {
		return nil, ErrTextRequired
	}

	_, err := s.listRepo.GetByID(ctx, listID)
	if err != nil {
		return nil, err
	}

	task := &domain.Task{
		ID:        uuid.New().String(),
		ListID:    listID,
		Text:      text,
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = s.taskRepo.Create(ctx, task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *taskService) GetTaskByID(ctx context.Context, id string) (*domain.Task, error) {
	if id == "" {
		return nil, ErrTaskNotFound
	}

	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *taskService) GetTasksByListID(ctx context.Context, listID string, limit, offset int) ([]*domain.Task, int, error) {
	if listID == "" {
		return nil, 0, ErrListNotFound
	}

	_, err := s.listRepo.GetByID(ctx, listID)
	if err != nil {
		return nil, 0, err
	}

	if limit < 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	tasks, total, err := s.taskRepo.ListByListID(ctx, listID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

func (s *taskService) UpdateTask(ctx context.Context, id string, req *domain.UpdateTaskRequest) (*domain.Task, error) {
	if id == "" {
		return nil, ErrTaskNotFound
	}

	existingTask, err := s.GetTaskByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Text != nil {
		if *req.Text == "" || len(*req.Text) > 500 {
			return nil, ErrTextRequired
		}
		existingTask.Text = *req.Text
	}

	if req.Completed != nil {
		existingTask.Completed = *req.Completed
	}

	err = s.taskRepo.Update(ctx, id, req)
	if err != nil {
		return nil, err
	}

	updatedTask, err := s.GetTaskByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return updatedTask, nil
}

func (s *taskService) DeleteTask(ctx context.Context, id string) error {
	if id == "" {
		return ErrTaskNotFound
	}

	_, err := s.GetTaskByID(ctx, id)
	if err != nil {
		return err
	}

	err = s.taskRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}