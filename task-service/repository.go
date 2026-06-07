package main

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("task not found")

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// GetAll
func (r *TaskRepository) GetAll() ([]Task, error) {
	rows, err := r.db.Query("SELECT id, title, done, user_id, created_at FROM tasks ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.UserID, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}

// GetByID
func (r *TaskRepository) GetByID(id int) (*Task, error) {
	var t Task
	err := r.db.QueryRow("SELECT id, title, done, user_id, created_at FROM tasks WHERE id = ?", id).Scan(&t.ID, &t.Title, &t.Done, &t.UserID, &t.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Create
func (r *TaskRepository) Create(title string, userID int) (*Task, error) {
	result, err := r.db.Exec("INSERT INTO tasks (title, done, user_id) VALUES (?, ?, ?)", title, false, userID)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return r.GetByID(int(id))
}

// Update
func (r *TaskRepository) Update(id int, title string, done bool) (*Task, error) {
	res, err := r.db.Exec("UPDATE tasks SET title = ?, done = ? WHERE id = ?", title, done, id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(id)
}

// Delete
func (r *TaskRepository) Delete(id int) error {
	res, err := r.db.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
