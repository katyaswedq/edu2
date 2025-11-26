package postgres

import (
	"context"
	"testing"
	"time"

	"EDU2/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskRepo_Create(t *testing.T) {
	ctx := context.Background()
	pool := getTestPool(t)
	repo := NewTaskRepo(pool)
	listRepo := NewListRepo(pool)

	list := &domain.List{
		ID:        uuid.New().String(),
		Title:     "Test List",
		CreatedAt: time.Now(),
	}
	err := listRepo.Create(ctx, list)
	require.NoError(t, err)

	task := &domain.Task{
		ID:        uuid.New().String(),
		ListID:    list.ID,
		Text:      "Test task",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = repo.Create(ctx, task)
	assert.NoError(t, err)
	assert.NotEmpty(t, task.ID)
}

func TestTaskRepo_GetByID(t *testing.T) {
	ctx := context.Background()
	pool := getTestPool(t)
	repo := NewTaskRepo(pool)
	listRepo := NewListRepo(pool)

	list := &domain.List{
		ID:        uuid.New().String(),
		Title:     "Test List",
		CreatedAt: time.Now(),
	}
	err := listRepo.Create(ctx, list)
	require.NoError(t, err)

	task := &domain.Task{
		ID:        uuid.New().String(),
		ListID:    list.ID,
		Text:      "Test task",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repo.Create(ctx, task)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, task.ID)
	assert.NoError(t, err)
	assert.Equal(t, task.ID, found.ID)
	assert.Equal(t, task.Text, found.Text)
}

func TestTaskRepo_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	pool := getTestPool(t)
	repo := NewTaskRepo(pool)

	_, err := repo.GetByID(ctx, uuid.New().String())
	assert.Equal(t, ErrNotFound, err)
}

func TestTaskRepo_ListByListID(t *testing.T) {
	ctx := context.Background()
	pool := getTestPool(t)
	repo := NewTaskRepo(pool)
	listRepo := NewListRepo(pool)

	list := &domain.List{
		ID:        uuid.New().String(),
		Title:     "Test List",
		CreatedAt: time.Now(),
	}
	err := listRepo.Create(ctx, list)
	require.NoError(t, err)

	task1 := &domain.Task{
		ID:        uuid.New().String(),
		ListID:    list.ID,
		Text:      "Task 1",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	task2 := &domain.Task{
		ID:        uuid.New().String(),
		ListID:    list.ID,
		Text:      "Task 2",
		Completed: true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = repo.Create(ctx, task1)
	require.NoError(t, err)
	err = repo.Create(ctx, task2)
	require.NoError(t, err)

	tasks, total, err := repo.ListByListID(ctx, list.ID, 10, 0)
	assert.NoError(t, err)
	assert.Equal(t, 2, total)
	assert.Len(t, tasks, 2)
}

func TestTaskRepo_Update(t *testing.T) {
	ctx := context.Background()
	pool := getTestPool(t)
	repo := NewTaskRepo(pool)
	listRepo := NewListRepo(pool)

	list := &domain.List{
		ID:        uuid.New().String(),
		Title:     "Test List",
		CreatedAt: time.Now(),
	}
	err := listRepo.Create(ctx, list)
	require.NoError(t, err)

	task := &domain.Task{
		ID:        uuid.New().String(),
		ListID:    list.ID,
		Text:      "Original text",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repo.Create(ctx, task)
	require.NoError(t, err)

	newText := "Updated text"
	completed := true
	updateReq := &domain.UpdateTaskRequest{
		Text:      &newText,
		Completed: &completed,
	}

	err = repo.Update(ctx, task.ID, updateReq)
	assert.NoError(t, err)

	updated, err := repo.GetByID(ctx, task.ID)
	assert.NoError(t, err)
	assert.Equal(t, newText, updated.Text)
	assert.True(t, updated.Completed)
}

func TestTaskRepo_Delete(t *testing.T) {
	ctx := context.Background()
	pool := getTestPool(t)
	repo := NewTaskRepo(pool)
	listRepo := NewListRepo(pool)

	list := &domain.List{
		ID:        uuid.New().String(),
		Title:     "Test List",
		CreatedAt: time.Now(),
	}
	err := listRepo.Create(ctx, list)
	require.NoError(t, err)

	task := &domain.Task{
		ID:        uuid.New().String(),
		ListID:    list.ID,
		Text:      "Task to delete",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repo.Create(ctx, task)
	require.NoError(t, err)

	err = repo.Delete(ctx, task.ID)
	assert.NoError(t, err)

	_, err = repo.GetByID(ctx, task.ID)
	assert.Equal(t, ErrNotFound, err)
}

func TestTaskRepo_CascadeDelete(t *testing.T) {
	ctx := context.Background()
	pool := getTestPool(t)
	repo := NewTaskRepo(pool)
	listRepo := NewListRepo(pool)

	list := &domain.List{
		ID:        uuid.New().String(),
		Title:     "Test List",
		CreatedAt: time.Now(),
	}
	err := listRepo.Create(ctx, list)
	require.NoError(t, err)

	task := &domain.Task{
		ID:        uuid.New().String(),
		ListID:    list.ID,
		Text:      "Task for cascade",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repo.Create(ctx, task)
	require.NoError(t, err)

	err = listRepo.Delete(ctx, list.ID)
	assert.NoError(t, err)

	_, err = repo.GetByID(ctx, task.ID)
	assert.Equal(t, ErrNotFound, err)
}

func getTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	
	pool, err := pgxpool.New(context.Background(), "postgresql://todo_user:todo_password@localhost:5432/todo_db?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	err = pool.Ping(context.Background())
	if err != nil {
		t.Fatalf("Failed to ping test database: %v", err)
	}

	return pool
}