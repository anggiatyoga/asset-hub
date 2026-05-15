package middleware

import (
	"net/http"
	"time"

	"github.com/anggiatyoga/asset-hub/backend/logger"
)

// responseWriter is a wrapper that captures the status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{w, http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// LoggingMiddleware logs every HTTP request in structured JSON format.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := newResponseWriter(w)

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start).Milliseconds()

		fields := map[string]interface{}{
			"method":     r.Method,
			"path":       r.URL.Path,
			"query":      r.URL.RawQuery,
			"status":     wrapped.statusCode,
			"latency_ms": duration,
			"remote_ip":  r.RemoteAddr,
			"user_agent": r.UserAgent(),
		}

		if wrapped.statusCode >= 500 {
			logger.Error("HTTP request completed with server error", nil, fields)
		} else if wrapped.statusCode >= 400 {
			logger.Warn("HTTP request completed with client error", fields)
		} else {
			logger.Info("HTTP request completed", fields)
		}
	})
}
