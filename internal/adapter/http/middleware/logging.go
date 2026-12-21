package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

// responseWriter обёртка для перехвата статуса ответа.
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

// Logging логирует каждый запрос.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Оборачиваем response writer
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		// Выполняем запрос
		next.ServeHTTP(rw, r)

		// Логируем
		duration := time.Since(start)
		reqID := GetRequestID(r.Context())

		slog.Info("http request",
			"request_id", reqID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.status,
			"duration_ms", duration.Milliseconds(),
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(),
		)
	})
}
