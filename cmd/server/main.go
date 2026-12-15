package main

import (
	"database/sql"
	"log"
	"net/http"
	"tasks-api/internal/config"
	"tasks-api/internal/handler"
	"tasks-api/internal/logger"
	"tasks-api/internal/storage"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("errors load config: %v", err)
	}

	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		log.Fatalf("errors open db: %v", err)
	}

	defer db.Close()

	dbStorage := storage.New(db)
	logger := logger.New()
	h := handler.New(dbStorage, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", h.GetTasks)
	mux.HandleFunc("GET /tasks/{id}", h.GetTaskByID)
	mux.HandleFunc("POST /tasks", h.CreateTask)
	mux.HandleFunc("PATCH /tasks/{id}", h.PatchTask)
	mux.HandleFunc("DELETE /tasks/{id}", h.Delete)

	logger.Info("Server started on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server errors: %v", err)
	}
}
