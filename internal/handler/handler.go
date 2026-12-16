package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"tasks-api/internal/models"
	"tasks-api/internal/storage"
	"time"
)

type StorageInterface interface {
	GetAll(ctx context.Context) ([]models.Task, error)
	GetByID(ctx context.Context, id int) (models.Task, error)
	Create(ctx context.Context, title string) (models.Task, error)
	Delete(ctx context.Context, id int) error
	Patch(ctx context.Context, id int, title *string, done *bool) (models.Task, error)
}

type Handler struct {
	storage StorageInterface
	logger  *slog.Logger
}

func New(s StorageInterface, l *slog.Logger) *Handler {
	return &Handler{storage: s, logger: l}
}

type TaskDone struct {
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}

func getID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func (h *Handler) responsedJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			h.logger.Warn("failed encoding json:", "error", err)
		}
	}
}

func (h *Handler) GetTasks(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	tasks, err := h.storage.GetAll(ctx)
	if err != nil {
		h.logger.Error("failed get tasks", "error", err)
		http.Error(w, "internal server errors", http.StatusInternalServerError)
		return
	}

	h.responsedJSON(w, http.StatusOK, tasks)
}

func (h *Handler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	id, err := getID(r)
	if err != nil {
		h.logger.Warn("failed get id for get tasks", "error", err, "id", id)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	task, err := h.storage.GetByID(ctx, id)
	if errors.Is(err, storage.ErrNotFound) {
		h.logger.Warn("tasks not found", "id", id)
		http.Error(w, "errors: not found", http.StatusNotFound)
		return
	}

	if err != nil {
		h.logger.Error("failed to get tasks", "error", err, "id", id)
		http.Error(w, "errors: internal server", http.StatusInternalServerError)
		return
	}

	h.responsedJSON(w, http.StatusOK, task)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var input struct {
		Title string `json:"title"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.logger.Warn("failed decode json", "error", err)
		http.Error(w, "errors: json decoding", http.StatusBadRequest)
		return
	}

	if input.Title == "" || len([]rune(input.Title)) > 100 {
		h.logger.Warn("invalid title")
		http.Error(w, "invalid title", http.StatusBadRequest)
		return
	}

	task, err := h.storage.Create(ctx, input.Title)
	if err != nil {
		h.logger.Error("failed create tasks", "error", err, "title", input.Title)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.responsedJSON(w, http.StatusCreated, task)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	id, err := getID(r)
	if err != nil {
		h.logger.Warn("failed get id for delete", "error", err, "id", id)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	err = h.storage.Delete(ctx, id)
	if errors.Is(err, storage.ErrNotFound) {
		h.logger.Warn("failed not found", "errors", err)
		http.Error(w, "errors: not found", http.StatusNotFound)
		return
	}

	if err != nil {
		h.logger.Error("failed delete task", "error", err, "id", id)
		http.Error(w, "errors internal server", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) PatchTask(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	id, err := getID(r)
	if err != nil {
		h.logger.Warn("failed get id", "errors", err)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var input TaskDone
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.logger.Warn("failed decode json", "errors", err)
		http.Error(w, "invalid json decoder", http.StatusBadRequest)
		return
	}

	if input.Title == nil && input.Done == nil {
		h.logger.Warn("nothing to update")
		http.Error(w, "nothing to update", http.StatusBadRequest)
		return
	}

	if input.Title != nil && len([]rune(*input.Title)) == 0 {
		h.logger.Warn("invalid title")
		http.Error(w, "invalid title", http.StatusBadRequest)
		return
	}

	task, err := h.storage.Patch(ctx, id, input.Title, input.Done)
	if errors.Is(err, storage.ErrNotFound) {
		h.logger.Warn("task not found", "id", id)
		http.Error(w, "not found errors", http.StatusNotFound)
		return
	}

	if err != nil {
		h.logger.Error("failed patch task", "error", err, "id", id)
		http.Error(w, "internal server errors", http.StatusInternalServerError)
		return
	}

	h.responsedJSON(w, http.StatusOK, task)
}
