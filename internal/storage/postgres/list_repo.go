package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"EDU2/internal/domain"
)

var ErrNotFound = errors.New("list not found")

type ListRepo struct {
	pool *pgxpool.Pool
}

func NewListRepo(pool *pgxpool.Pool) *ListRepo {
	return &ListRepo{pool: pool}
}

func (r *ListRepo) Create(ctx context.Context, list *domain.List) error {
	query := `
		INSERT INTO lists (id, title, description, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, title, description, created_at
	`
	
	err := r.pool.QueryRow(ctx, query, list.ID, list.Title, list.Description, list.CreatedAt).Scan(
		&list.ID,
		&list.Title,
		&list.Description,
		&list.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create list: %w", err)
	}
	
	return nil
}

func (r *ListRepo) GetByID(ctx context.Context, id string) (*domain.List, error) {
	query := `
		SELECT id, title, description, created_at
		FROM lists
		WHERE id = $1
	`
	
	var list domain.List
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&list.ID,
		&list.Title,
		&list.Description,
		&list.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get list by id: %w", err)
	}
	
	return &list, nil
}

func (r *ListRepo) GetAll(ctx context.Context, limit, offset int) ([]*domain.List, int, error) {
	var total int
	countQuery := `SELECT COUNT(*) FROM lists`
	err := r.pool.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count lists: %w", err)
	}
	query := `
		SELECT id, title, description, created_at
		FROM lists
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get all lists: %w", err)
	}
	defer rows.Close()
	
	lists := make([]*domain.List, 0)
	for rows.Next() {
		var list domain.List
		err := rows.Scan(
			&list.ID,
			&list.Title,
			&list.Description,
			&list.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("scan list: %w", err)
		}
		lists = append(lists, &list)
	}
	
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}
	
	return lists, total, nil
}

func (r *ListRepo) Update(ctx context.Context, list *domain.List) error {
	query := `
		UPDATE lists
		SET title = $2, description = $3
		WHERE id = $1
		RETURNING id, title, description, created_at
	`
	
	err := r.pool.QueryRow(ctx, query, list.ID, list.Title, list.Description).Scan(
		&list.ID,
		&list.Title,
		&list.Description,
		&list.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("update list: %w", err)
	}
	
	return nil
}

func (r *ListRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM lists WHERE id = $1`
	
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete list: %w", err)
	}
	
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	
	return nil
}

func (r *ListRepo) SearchByTitle(ctx context.Context, query string) ([]*domain.List, error) {
	sqlQuery := `
		SELECT id, title, description, created_at
		FROM lists 
		WHERE title ILIKE $1
		ORDER BY created_at DESC
	`
	
	rows, err := r.pool.Query(ctx, sqlQuery, "%"+query+"%")
	if err != nil {
		return nil, fmt.Errorf("search lists by title: %w", err)
	}
	defer rows.Close()
	
	lists := make([]*domain.List, 0)
	for rows.Next() {
		var list domain.List
		err := rows.Scan(
			&list.ID,
			&list.Title,
			&list.Description,
			&list.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan list: %w", err)
		}
		lists = append(lists, &list)
	}
	
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	
	return lists, nil
}