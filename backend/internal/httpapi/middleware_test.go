package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestHTTPResponseObservability(t *testing.T) {
	const traceHeader = "X-Trace-ID"
	for _, tc := range []struct {
		name, method, path, route string
		tracing                   bool
		status                    int
	}{
		{"session", http.MethodPost, "/api/session", "POST /api/session", true, http.StatusBadRequest},
		{"transactions", http.MethodGet, "/api/transactions", "GET /api/transactions", true, http.StatusUnauthorized},
		{"tracing disabled", http.MethodGet, "/api/transactions", "GET /api/transactions", false, http.StatusUnauthorized},
		{"health", http.MethodGet, "/api/health", "GET /api/health", true, http.StatusOK},
		{"protected parameterized route", http.MethodGet, "/api/transactions/123", "GET /api/transactions/{id}", true, http.StatusUnauthorized},
		{"unknown route", http.MethodGet, "/api/not-registered", "unmatched", true, http.StatusUnauthorized},
		{"preflight", http.MethodOptions, "/api/transactions", "unmatched", true, http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := tracetest.NewSpanRecorder()
			if tc.tracing {
				provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
				otel.SetTracerProvider(provider)
				t.Cleanup(func() { _ = provider.Shutdown(t.Context()) })
			} else {
				otel.SetTracerProvider(noop.NewTracerProvider())
			}
			t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })
			reader := sdkmetric.NewManualReader()
			meters := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
			previousMeters := otel.GetMeterProvider()
			otel.SetMeterProvider(meters)
			t.Cleanup(func() {
				otel.SetMeterProvider(previousMeters)
				_ = meters.Shutdown(t.Context())
			})

			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))
			h := newTestHandlers(t, &mockStore{}, nil)
			server := NewServer(0, h, "", logger)
			req := httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, strings.NewReader("{"))
			req.Header.Set("Origin", "http://localhost:5173")
			rr := httptest.NewRecorder()
			server.httpServer.Handler.ServeHTTP(rr, req)
			if rr.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", rr.Code, tc.status, rr.Body)
			}
			headers := rr.Result().Header
			traceID := headers.Get(traceHeader)
			if tc.tracing {
				spans := recorder.Ended()
				if len(spans) != 1 || traceID != spans[0].SpanContext().TraceID().String() {
					t.Fatalf("trace header %q does not match the recorded server span", traceID)
				}
				if !slices.Contains(spans[0].Attributes(), attribute.String("http.route", tc.route)) {
					t.Errorf("span did not record route %q: %v", tc.route, spans[0].Attributes())
				}
			} else if traceID != "" {
				t.Fatalf("unexpected trace header %q", traceID)
			}
			exposed := strings.Split(headers.Get("Access-Control-Expose-Headers"), ",")
			if !slices.ContainsFunc(exposed, func(header string) bool {
				return strings.EqualFold(strings.TrimSpace(header), traceHeader)
			}) {
				t.Fatalf("trace header missing from CORS exposure: %v", exposed)
			}
			requestID := headers.Get(requestIDHeader)
			if tc.status >= 400 {
				var failure ErrorResponse
				decodeJSON(t, rr.Body.String(), &failure)
				if failure.RequestID == "" || requestID != failure.RequestID {
					t.Fatalf("request ID header does not match error body: %q", failure.RequestID)
				}
			}
			var requestLog struct {
				RequestID string `json:"request_id"`
				TraceID   string `json:"trace_id"`
				Status    int    `json:"status"`
			}
			if err := json.NewDecoder(&logs).Decode(&requestLog); err != nil {
				t.Fatal(err)
			}
			if requestID == "" || requestLog.RequestID != requestID || requestLog.TraceID != traceID || requestLog.Status != tc.status {
				t.Fatalf("log correlation IDs do not match response: %+v", requestLog)
			}
			var metrics metricdata.ResourceMetrics
			if err := reader.Collect(t.Context(), &metrics); err != nil {
				t.Fatal(err)
			}
			assertHTTPRequestMetric(t, metrics, tc.route, tc.status)
		})
	}
}

func assertHTTPRequestMetric(t *testing.T, metrics metricdata.ResourceMetrics, route string, status int) {
	t.Helper()
	for _, scope := range metrics.ScopeMetrics {
		for _, metric := range scope.Metrics {
			if metric.Name != "http.operations" {
				continue
			}
			sum, ok := metric.Data.(metricdata.Sum[int64])
			if !ok || len(sum.DataPoints) != 1 {
				t.Fatalf("HTTP operation counter should have one point: %+v", metric.Data)
			}
			point := sum.DataPoints[0]
			gotRoute, _ := point.Attributes.Value("route")
			gotStatus, _ := point.Attributes.Value("status_code")
			if point.Value != 1 || gotRoute.AsString() != route || gotStatus.AsInt64() != int64(status) {
				t.Errorf("HTTP operation count and labels do not match response: %+v", point)
			}
			return
		}
	}
	t.Fatal("HTTP operation counter is missing")
}

func TestRecoveryMiddlewareContentType(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))

	handler := recoveryMiddleware(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	}))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", rr.Code)
	}

	ct := rr.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var body ErrorResponse
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("response body is not valid JSON: %v", err)
	}
	if body.Message != "Something went wrong." {
		t.Errorf("message = %q", body.Message)
	}
	if body.RequestID == "" {
		t.Error("request_id is empty")
	}
}

func TestObservabilityMiddlewareCreatesHTTPRequestSpan(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		_ = provider.Shutdown(t.Context())
		otel.SetTracerProvider(noop.NewTracerProvider())
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/transactions/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := observabilityMiddleware(logger, mux, mux)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/transactions/123", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusAccepted)
	}
	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("ended spans = %d, want 1", len(spans))
	}
	if spans[0].Name() != "http.server.request" {
		t.Fatalf("span name = %q, want http.server.request", spans[0].Name())
	}
	attrs := spans[0].Attributes()
	wantAttrs := map[string]string{
		"http.request.method": "GET",
		"http.route":          "GET /api/transactions/{id}",
	}
	for key, want := range wantAttrs {
		found := false
		for _, attr := range attrs {
			if string(attr.Key) == key && attr.Value.AsString() == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("span attributes missing %s=%q: %#v", key, want, attrs)
		}
	}
}
