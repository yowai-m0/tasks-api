package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"tasks-api/internal/config"
	"tasks-api/internal/handler"
	"tasks-api/internal/logger"
	"tasks-api/internal/storage"
	"time"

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

	middleweare := handler.LoggingMiddleware(logger)
	handlerWithLogging := middleweare(mux)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: handlerWithLogging,
	}

	go func() {
		logger.Info("Server started on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
	logger.Info("server stopped")
}
