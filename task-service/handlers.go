package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type TaskHandler struct {
	repo       *TaskRepository
	userClient *UserClient
}

func writeJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// GET /tasks
func (h *TaskHandler) list(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.repo.GetAll()
	if err != nil {
		http.Error(w, "Failed to query tasks", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, tasks)
}

// POST /tasks
func (h *TaskHandler) create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title  string `json:"title"`
		UserID int    `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if input.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}
	if input.UserID == 0 {
		http.Error(w, "UserID is required", http.StatusBadRequest)
		return
	}

	exists, err := h.userClient.UserExists(input.UserID)
	if err != nil {
		log.Printf("Failed to check user existence: %v", err)
		http.Error(w, "User service unavailable", http.StatusServiceUnavailable)
		return
	}
	if !exists {
		http.Error(w, "User not found", http.StatusBadRequest)
		return
	}

	task, err := h.repo.Create(input.Title, input.UserID)
	if err != nil {
		log.Printf("Failed to insert task: %v", err)
		http.Error(w, "Failed to create task", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusCreated, task)
}

// GET /tasks/{id}
func (h *TaskHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}
	task, err := h.repo.GetByID(id)
	if errors.Is(err, ErrNotFound) {
		log.Printf("Task with ID %d not found", id)
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Failed to get task: %v", err)
		http.Error(w, "Failed to get task", http.StatusInternalServerError)
		return
	}
	writeJson(w, http.StatusOK, task)
}

// PUT /tasks/{id}
func (h *TaskHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}
	var input struct {
		Title string `json:"title"`
		Done  bool   `json:"done"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	task, err := h.repo.Update(id, input.Title, input.Done)
	if errors.Is(err, ErrNotFound) {
		log.Printf("Task with ID %d not found for update", id)
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Failed to update task: %v", err)
		http.Error(w, "Failed to update task", http.StatusInternalServerError)
		return
	}
	writeJson(w, http.StatusOK, task)
}

// DELETE /tasks/{id}
func (h *TaskHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}
	err = h.repo.Delete(id)
	if errors.Is(err, ErrNotFound) {
		log.Printf("Task with ID %d not found for deletion", id)
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Failed to delete task: %v", err)
		http.Error(w, "Failed to delete task", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
