package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type UserHandler struct {
	repo *UserRepository
}

func writeJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// GET /users
func (h *UserHandler) list(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.GetAll()
	if err != nil {
		http.Error(w, "Failed to query users", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, users)
}

// POST /users
func (h *UserHandler) create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if input.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}
	if input.Email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	user, err := h.repo.Create(input.Name, input.Email)
	if errors.Is(err, ErrDuplicateEmail) {
		http.Error(w, "Email already exists", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("Failed to insert user: %v", err)
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusCreated, user)
}

// GET /users/{id}
func (h *UserHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.repo.GetByID(id)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if err != nil {
		log.Printf("Failed to query user with ID %d: %v", id, err)
		http.Error(w, "Failed to query user", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, user)
}

// PUT /users/{id}
func (h *UserHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var input struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if input.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}
	if input.Email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	user, err := h.repo.Update(id, input.Name, input.Email)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	if errors.Is(err, ErrDuplicateEmail) {
		http.Error(w, "Email already exists", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("Failed to update user with ID %d: %v", id, err)
		http.Error(w, "Failed to update user", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, user)
}

// DELETE /users/{id}
func (h *UserHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	err = h.repo.Delete(id)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if err != nil {
		log.Printf("Failed to delete user with ID %d: %v", id, err)
		http.Error(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
