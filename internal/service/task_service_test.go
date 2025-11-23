package service

import (
	"context"
	"testing"
	"time"

	"EDU2/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockTaskRepo struct {
	mock.Mock
}

func (m *mockTaskRepo) Create(ctx context.Context, task *domain.Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *mockTaskRepo) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Task), args.Error(1)
}

func (m *mockTaskRepo) ListByListID(ctx context.Context, listID string, limit, offset int) ([]*domain.Task, int, error) {
	args := m.Called(ctx, listID, limit, offset)
	return args.Get(0).([]*domain.Task), args.Int(1), args.Error(2)
}

func (m *mockTaskRepo) Update(ctx context.Context, id string, req *domain.UpdateTaskRequest) error {
	args := m.Called(ctx, id, req)
	return args.Error(0)
}

func (m *mockTaskRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type mockListRepo struct {
	mock.Mock
}

func (m *mockListRepo) Create(ctx context.Context, list *domain.List) error {
	args := m.Called(ctx, list)
	return args.Error(0)
}

func (m *mockListRepo) GetByID(ctx context.Context, id string) (*domain.List, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.List), args.Error(1)
}

func (m *mockListRepo) GetAll(ctx context.Context, limit, offset int) ([]*domain.List, int, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*domain.List), args.Int(1), args.Error(2)
}

func (m *mockListRepo) Update(ctx context.Context, list *domain.List) error {
	args := m.Called(ctx, list)
	return args.Error(0)
}

func (m *mockListRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockListRepo) SearchByTitle(ctx context.Context, query string) ([]*domain.List, error) {
	args := m.Called(ctx, query)
	return args.Get(0).([]*domain.List), args.Error(1)
}

func TestTaskService_CreateTask_Success(t *testing.T) {
	taskRepo := new(mockTaskRepo)
	listRepo := new(mockListRepo)
	service := NewTaskService(taskRepo, listRepo)
	ctx := context.Background()

	listID := "list-123"
	text := "Купить молоко"

	listRepo.On("GetByID", ctx, listID).Return(&domain.List{
		ID:    listID,
		Title: "Покупки",
	}, nil)

	taskRepo.On("Create", ctx, mock.AnythingOfType("*domain.Task")).Return(nil)

	task, err := service.CreateTask(ctx, listID, text)

	assert.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, text, task.Text)
	assert.Equal(t, listID, task.ListID)
	assert.False(t, task.Completed)

	taskRepo.AssertExpectations(t)
	listRepo.AssertExpectations(t)
}

func TestTaskService_CreateTask_ListNotFound(t *testing.T) {
	taskRepo := new(mockTaskRepo)
	listRepo := new(mockListRepo)
	service := NewTaskService(taskRepo, listRepo)
	ctx := context.Background()

	listID := "non-existent-list"
	text := "Купить молоко"

	listRepo.On("GetByID", ctx, listID).Return(nil, ErrListNotFound)

	task, err := service.CreateTask(ctx, listID, text)

	assert.Error(t, err)
	assert.Nil(t, task)
	assert.Equal(t, ErrListNotFound, err)

	listRepo.AssertExpectations(t)
	taskRepo.AssertNotCalled(t, "Create")
}

func TestTaskService_CreateTask_InvalidText(t *testing.T) {
	taskRepo := new(mockTaskRepo)
	listRepo := new(mockListRepo)
	service := NewTaskService(taskRepo, listRepo)
	ctx := context.Background()

	testCases := []struct {
		name     string
		text     string
		expected error
	}{
		{"Empty text", "", ErrTextRequired},
		{"Too long text", string(make([]byte, 501)), ErrTextRequired},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			task, err := service.CreateTask(ctx, "list-123", tc.text)

			assert.Error(t, err)
			assert.Nil(t, task)
			assert.Equal(t, tc.expected, err)
		})
	}
}

func TestTaskService_GetTaskByID_Success(t *testing.T) {
	taskRepo := new(mockTaskRepo)
	listRepo := new(mockListRepo)
	service := NewTaskService(taskRepo, listRepo)
	ctx := context.Background()

	expectedTask := &domain.Task{
		ID:        "task-123",
		ListID:    "list-123",
		Text:      "Купить молоко",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	taskRepo.On("GetByID", ctx, "task-123").Return(expectedTask, nil)

	task, err := service.GetTaskByID(ctx, "task-123")

	assert.NoError(t, err)
	assert.Equal(t, expectedTask, task)
	taskRepo.AssertExpectations(t)
}

func TestTaskService_GetTaskByID_NotFound(t *testing.T) {
	taskRepo := new(mockTaskRepo)
	listRepo := new(mockListRepo)
	service := NewTaskService(taskRepo, listRepo)
	ctx := context.Background()

	taskRepo.On("GetByID", ctx, "non-existent-task").Return(nil, ErrTaskNotFound)

	task, err := service.GetTaskByID(ctx, "non-existent-task")

	assert.Error(t, err)
	assert.Nil(t, task)
	assert.Equal(t, ErrTaskNotFound, err)
	taskRepo.AssertExpectations(t)
}

func TestTaskService_GetTasksByListID_Success(t *testing.T) {
	taskRepo := new(mockTaskRepo)
	listRepo := new(mockListRepo)
	service := NewTaskService(taskRepo, listRepo)
	ctx := context.Background()

	listID := "list-123"
	expectedTasks := []*domain.Task{
		{
			ID:        "task-1",
			ListID:    listID,
			Text:      "Купить молоко",
			Completed: false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	listRepo.On("GetByID", ctx, listID).Return(&domain.List{ID: listID}, nil)
	taskRepo.On("ListByListID", ctx, listID, 20, 0).Return(expectedTasks, 1, nil)

	tasks, total, err := service.GetTasksByListID(ctx, listID, 20, 0)

	assert.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Equal(t, expectedTasks, tasks)
	taskRepo.AssertExpectations(t)
	listRepo.AssertExpectations(t)
}

func TestTaskService_UpdateTask_Success(t *testing.T) {
	taskRepo := new(mockTaskRepo)
	listRepo := new(mockListRepo)
	service := NewTaskService(taskRepo, listRepo)
	ctx := context.Background()

	taskID := "task-123"
	newText := "Купить хлеб"
	completed := true

	existingTask := &domain.Task{
		ID:        taskID,
		ListID:    "list-123",
		Text:      "Купить молоко",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	updateReq := &domain.UpdateTaskRequest{
		Text:      &newText,
		Completed: &completed,
	}

	taskRepo.On("GetByID", ctx, taskID).Return(existingTask, nil)
	taskRepo.On("Update", ctx, taskID, updateReq).Return(nil)
	taskRepo.On("GetByID", ctx, taskID).Return(&domain.Task{
		ID:        taskID,
		Text:      newText,
		Completed: completed,
	}, nil)

	task, err := service.UpdateTask(ctx, taskID, updateReq)

	assert.NoError(t, err)
	assert.Equal(t, newText, task.Text)
	assert.True(t, task.Completed)
	taskRepo.AssertExpectations(t)
}

func TestTaskService_DeleteTask_Success(t *testing.T) {
	taskRepo := new(mockTaskRepo)
	listRepo := new(mockListRepo)
	service := NewTaskService(taskRepo, listRepo)
	ctx := context.Background()

	taskID := "task-123"

	taskRepo.On("GetByID", ctx, taskID).Return(&domain.Task{ID: taskID}, nil)
	taskRepo.On("Delete", ctx, taskID).Return(nil)

	err := service.DeleteTask(ctx, taskID)

	assert.NoError(t, err)
	taskRepo.AssertExpectations(t)
}