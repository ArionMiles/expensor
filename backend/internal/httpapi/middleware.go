package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/ArionMiles/expensor/backend/internal/observability"
)

const traceIDHeader = "X-Trace-ID"

// observabilityMiddleware records an access log, span, and metrics for each request.
func observabilityMiddleware(logger *slog.Logger, routes *http.ServeMux, next http.Handler) http.Handler {
	scope := observability.NewScope(logger, "github.com/ArionMiles/expensor/backend/internal/httpapi")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, span := scope.Start(r.Context(), "http.server.request")
		defer span.End()

		spanContext := span.SpanContext()
		if spanContext.IsValid() {
			w.Header().Set(traceIDHeader, spanContext.TraceID().String())
		}

		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		req := r.WithContext(ctx)
		next.ServeHTTP(rw, req)
		duration := time.Since(start)

		route := req.Pattern
		if route == "" {
			// Authentication can reject the request before routing or call the router with a copy.
			_, route = routes.Handler(req)
		}
		if route == "" {
			route = "unmatched"
		}
		span.SetAttributes(
			attribute.String("http.request.method", r.Method),
			attribute.String("http.route", route),
			attribute.Int("http.response.status_code", rw.status),
		)
		scope.RecordDuration(ctx, observability.DurationOperation{
			Namespace:  "http",
			Name:       "server.request",
			Duration:   duration,
			StatusCode: rw.status,
			Attributes: []attribute.KeyValue{
				attribute.String("method", r.Method),
				attribute.String("route", route),
			},
		})

		attrs := []slog.Attr{
			slog.String("request_id", requestIDFromContext(ctx)),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rw.status),
			slog.Int64("duration_ms", duration.Milliseconds()),
		}
		if spanContext.IsValid() {
			attrs = append(attrs,
				slog.String("trace_id", spanContext.TraceID().String()),
				slog.String("span_id", spanContext.SpanID().String()),
			)
		}
		logger.LogAttrs(ctx, slog.LevelInfo, "http request", attrs...)
	})
}

// corsMiddleware adds permissive CORS headers for local development (Vite dev server).
// In production the frontend is served by the same origin, so these headers are no-ops.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Expose-Headers", requestIDHeader+", "+traceIDHeader)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// recoveryMiddleware catches panics and returns a 500 response.
func recoveryMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				attrs := []slog.Attr{
					slog.String("request_id", requestIDFromContext(r.Context())),
					slog.Any("panic", rec),
				}
				if spanContext := trace.SpanFromContext(r.Context()).SpanContext(); spanContext.IsValid() {
					attrs = append(attrs,
						slog.String("trace_id", spanContext.TraceID().String()),
						slog.String("span_id", spanContext.SpanID().String()),
					)
				}
				logger.LogAttrs(r.Context(), slog.LevelError, "panic recovered", attrs...)
				writeErrorResponse(w, http.StatusInternalServerError, unexpectedErrorMessage)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
