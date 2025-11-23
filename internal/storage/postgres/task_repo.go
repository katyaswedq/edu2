package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"EDU2/internal/domain"
)

type TaskRepo struct {
	pool *pgxpool.Pool
}

func NewTaskRepo(pool *pgxpool.Pool) *TaskRepo {
	return &TaskRepo{pool: pool}
}

func (r *TaskRepo) Create(ctx context.Context, task *domain.Task) error {
	query := `
		INSERT INTO tasks (id, list_id, text, completed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, list_id, text, completed, created_at, updated_at
	`
	
	err := r.pool.QueryRow(ctx, query, 
		task.ID, 
		task.ListID, 
		task.Text, 
		task.Completed, 
		task.CreatedAt, 
		task.UpdatedAt,
	).Scan(
		&task.ID,
		&task.ListID,
		&task.Text,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create task: %w", err)
	}
	
	return nil
}

func (r *TaskRepo) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	query := `
		SELECT id, list_id, text, completed, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`
	
	var task domain.Task
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&task.ID,
		&task.ListID,
		&task.Text,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get task by id: %w", err)
	}
	
	return &task, nil
}

func (r *TaskRepo) ListByListID(ctx context.Context, listID string, limit, offset int) ([]*domain.Task, int, error) {
	var total int
	countQuery := `SELECT COUNT(*) FROM tasks WHERE list_id = $1`
	err := r.pool.QueryRow(ctx, countQuery, listID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count tasks: %w", err)
	}

	query := `
		SELECT id, list_id, text, completed, created_at, updated_at
		FROM tasks
		WHERE list_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.pool.Query(ctx, query, listID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get tasks by list id: %w", err)
	}
	defer rows.Close()
	
	tasks := make([]*domain.Task, 0)
	for rows.Next() {
		var task domain.Task
		err := rows.Scan(
			&task.ID,
			&task.ListID,
			&task.Text,
			&task.Completed,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, &task)
	}
	
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}
	
	return tasks, total, nil
}

func (r *TaskRepo) Update(ctx context.Context, id string, req *domain.UpdateTaskRequest) error {
	query := `
		UPDATE tasks
		SET text = COALESCE($1, text),
		    completed = COALESCE($2, completed),
		    updated_at = NOW()
		WHERE id = $3
		RETURNING id, list_id, text, completed, created_at, updated_at
	`
	
	var task domain.Task
	err := r.pool.QueryRow(ctx, query, req.Text, req.Completed, id).Scan(
		&task.ID,
		&task.ListID,
		&task.Text,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("update task: %w", err)
	}
	
	return nil
}

func (r *TaskRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM tasks WHERE id = $1`
	
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	
	return nil
}