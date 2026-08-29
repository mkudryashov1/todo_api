package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"task-manager/todo"
)

type TaskStore interface {
	CreateTask(ctx context.Context, task todo.Task) (todo.Task, error)
	GetTask(ctx context.Context, id int64) (todo.Task, error)
	ListTasks(ctx context.Context) ([]todo.Task, error)
	CompleteTask(ctx context.Context, id int64) (todo.Task, error)
	ListUncompletedTasks(ctx context.Context) ([]todo.Task, error)
	UncompleteTask(ctx context.Context, id int64) (todo.Task, error)
	DeleteTask(ctx context.Context, id int64) error
}

type TaskRepository struct {
	db *sql.DB
}

var _ TaskStore = (*TaskRepository)(nil)

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{
		db: db,
	}
}

func (r *TaskRepository) CreateTask(ctx context.Context, task todo.Task) (todo.Task, error) {
	query := `
		INSERT INTO tasks (title, description)
		VALUES ($1, $2)
		RETURNING id, title, description, completed, created_at, completed_at
	`

	var createdTask todo.Task

	err := r.db.QueryRowContext(
		ctx,
		query,
		task.Title,
		task.Description,
	).Scan(
		&createdTask.ID,
		&createdTask.Title,
		&createdTask.Description,
		&createdTask.Completed,
		&createdTask.CreatedAt,
		&createdTask.CompletedAt,
	)
	if err != nil {
		return todo.Task{}, fmt.Errorf("create task: %w", err)
	}

	return createdTask, nil
}

func (r *TaskRepository) GetTask(ctx context.Context, id int64) (todo.Task, error) {
	query := `
		SELECT id, title, description, completed, created_at, completed_at
		FROM tasks
		WHERE id = $1
	`

	var task todo.Task

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.CompletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return todo.Task{}, todo.ErrTaskNotFound
		}

		return todo.Task{}, fmt.Errorf("get task: %w", err)
	}

	return task, nil
}

func (r *TaskRepository) ListTasks(ctx context.Context) ([]todo.Task, error) {
	query := `
        SELECT id, title, description, completed, created_at, completed_at
        FROM tasks
        ORDER BY id
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []todo.Task

	for rows.Next() {
		var task todo.Task

		if err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Completed,
			&task.CreatedAt,
			&task.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

	return tasks, nil
}

func (r *TaskRepository) CompleteTask(ctx context.Context, id int64) (todo.Task, error) {
	query := `
		UPDATE tasks
		SET completed = true,
		    completed_at = NOW()
		WHERE id = $1
		RETURNING id, title, description, completed, created_at, completed_at
	`

	var task todo.Task

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.CompletedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return todo.Task{}, todo.ErrTaskNotFound
		}

		return todo.Task{}, fmt.Errorf("complete task: %w", err)
	}

	return task, nil
}

func (r *TaskRepository) UncompleteTask(ctx context.Context, id int64) (todo.Task, error) {
	query := `
		UPDATE tasks
		SET completed = false,
		    completed_at = NULL
		WHERE id = $1
		RETURNING id, title, description, completed, created_at, completed_at
	`

	var task todo.Task

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.CompletedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return todo.Task{}, todo.ErrTaskNotFound
		}

		return todo.Task{}, fmt.Errorf("uncomplete task: %w", err)
	}

	return task, nil
}

func (r *TaskRepository) ListUncompletedTasks(ctx context.Context) ([]todo.Task, error) {
	query := `
		SELECT id, title, description, completed, created_at, completed_at
		FROM tasks
		WHERE completed = false
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list uncompleted tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]todo.Task, 0)

	for rows.Next() {
		var task todo.Task

		if err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Completed,
			&task.CreatedAt,
			&task.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate uncompleted tasks: %w", err)
	}

	return tasks, nil
}

func (r *TaskRepository) DeleteTask(ctx context.Context, id int64) error {
	query := `
		DELETE FROM tasks
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted task count: %w", err)
	}

	if rowsAffected == 0 {
		return todo.ErrTaskNotFound
	}

	return nil
}
