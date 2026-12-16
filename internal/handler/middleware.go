package handler

import (
	"log/slog"
	"net/http"
	"time"
)

type loggingResponseWrite struct {
	http.ResponseWriter
	statusCode int
}

func (w *loggingResponseWrite) WriteHandler(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			lg := &loggingResponseWrite{ResponseWriter: w, statusCode: http.StatusOK}
			h.ServeHTTP(lg, r)

			logger.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", lg.statusCode,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		})
	}
}
