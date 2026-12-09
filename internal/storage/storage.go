package storage

import (
	"context"
	"database/sql"
	"errors"
	"tasks-api/internal/models"
)

type Storage struct {
	db *sql.DB
}

func New(db *sql.DB) *Storage {
	return &Storage{db: db}
}

var ErrNotFound = errors.New("task not found")

func (s *Storage) GetAll(ctx context.Context) ([]models.Task, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, title, done, created_at FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]models.Task, 0)

	for rows.Next() {
		var t models.Task
		err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.Created_at)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (s *Storage) GetByID(ctx context.Context, id int) (models.Task, error) {
	var t models.Task

	err := s.db.QueryRowContext(ctx, "SELECT id, title, done, created_at FROM tasks WHERE id = $1",
		id).Scan(
		&t.ID,
		&t.Title,
		&t.Done,
		&t.Created_at,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Task{}, ErrNotFound
	}
	if err != nil {
		return models.Task{}, err
	}

	return t, nil
}

func (s *Storage) Create(ctx context.Context, title string) (models.Task, error) {
	var t models.Task
	err := s.db.QueryRowContext(ctx, "INSERT INTO tasks (title) VALUES ($1) RETURNING id, title, done, created_at",
		title).Scan(&t.ID, &t.Title, &t.Done, &t.Created_at)

	if err != nil {
		return models.Task{}, err
	}

	return t, nil
}

func (s *Storage) Delete(ctx context.Context, id int) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Storage) Patch(ctx context.Context, id int, title *string, done *bool) (models.Task, error) {
	var t models.Task

	err := s.db.QueryRowContext(ctx,
		`UPDATE tasks 
		SET title = COALESCE($1, title),
			done = COALESCE($2, done)
		WHERE id = $3
		RETURNING id, title, done, created_at`, title, done, id,
	).Scan(&t.ID, &t.Title, &t.Done, &t.Created_at)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Task{}, ErrNotFound
	}
	if err != nil {
		return models.Task{}, err
	}

	return t, nil
}
