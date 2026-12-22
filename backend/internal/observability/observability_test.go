package observability_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
	collectorlog "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	otlpcommon "go.opentelemetry.io/proto/otlp/common/v1"
	otlplogs "go.opentelemetry.io/proto/otlp/logs/v1"
	"google.golang.org/protobuf/proto"

	"github.com/ArionMiles/expensor/backend/internal/observability"
	"github.com/ArionMiles/expensor/backend/pkg/config"
	apperrors "github.com/ArionMiles/expensor/backend/pkg/errors"
)

func TestSetupInstallsSlogLoggerWithExportDisabled(t *testing.T) {
	var out bytes.Buffer
	result, err := observability.Setup(context.Background(), config.Observability{
		LogLevel: slog.LevelInfo,
		Output:   &out,
		Enabled:  false,
		Exporter: string(observability.ExporterOTLP),
	})
	if err != nil {
		t.Fatalf("Setup() error = %v", err)
	}
	defer func() {
		if err := result.Shutdown(context.Background()); err != nil {
			t.Fatalf("shutdown: %v", err)
		}
	}()

	result.Logger.Info("hello", "component", "test")
	slog.Default().Info("from default", "component", "slog")

	got := out.String()
	if !strings.Contains(got, "hello") || !strings.Contains(got, "component=test") {
		t.Fatalf("log output = %q, want returned logger message and component", got)
	}
	if !strings.Contains(got, "from default") || !strings.Contains(got, "component=slog") {
		t.Fatalf("log output = %q, want default slog logger message and component", got)
	}
}

func TestSetupSupportsDisabledTelemetry(t *testing.T) {
	result, err := observability.Setup(context.Background(), config.Observability{
		LogLevel: slog.LevelInfo,
		Output:   &bytes.Buffer{},
		Exporter: string(observability.ExporterNone),
	})
	if err != nil {
		t.Fatalf("Setup() error = %v", err)
	}
	if result.Logger == nil {
		t.Fatal("logger is nil")
	}
	if err := result.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

func TestOTLPExportsSignalsOverHTTP(t *testing.T) {
	for _, tc := range []struct {
		name    string
		prefix  string
		enabled bool
	}{
		{name: "collector", enabled: true},
		{name: "Grafana", prefix: "/otlp", enabled: true},
		{name: "disabled with Grafana configured", prefix: "/otlp"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			preserveTelemetryGlobals(t)
			authenticated := tc.prefix != ""
			requests := make(chan string, 12)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				user, password, basicAuth := r.BasicAuth()
				if (authenticated && (!basicAuth || user != "123" || password != "test-token")) ||
					(!authenticated && r.Header.Get("Authorization") != "") {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				requests <- r.URL.Path
				w.Header().Set("Content-Type", "application/x-protobuf")
			}))
			t.Cleanup(server.Close)
			cfg := config.Observability{
				Output:       io.Discard,
				Enabled:      tc.enabled,
				Exporter:     string(observability.ExporterOTLP),
				OTLPEndpoint: server.URL + tc.prefix,
				Grafana:      config.Grafana{Token: "test-token"},
			}
			if authenticated {
				cfg.Grafana.InstanceID = "123"
			}
			result, err := observability.Setup(t.Context(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			scope := observability.NewScope(result.Logger, "test")
			ctx, span := scope.Start(t.Context(), "test.request")
			result.Logger.InfoContext(ctx, "test log")
			scope.RecordDuration(ctx, observability.DurationOperation{Namespace: "http", Name: "server.request", StatusCode: 200})
			span.End()
			shutdownCtx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if err := result.Shutdown(shutdownCtx); err != nil {
				t.Fatal(err)
			}

			var want []string
			if tc.enabled {
				want = []string{tc.prefix + "/v1/logs", tc.prefix + "/v1/metrics", tc.prefix + "/v1/traces"}
			}
			close(requests)
			var received []string
			for path := range requests {
				received = append(received, path)
			}
			slices.Sort(received)
			if !slices.Equal(received, want) {
				t.Errorf("OTLP requests = %v, want %v", received, want)
			}
		})
	}
}

func preserveTelemetryGlobals(t *testing.T) {
	t.Helper()
	logger, handler := slog.Default(), otel.GetErrorHandler()
	tracer, meter := otel.GetTracerProvider(), otel.GetMeterProvider()
	t.Cleanup(func() {
		slog.SetDefault(logger)
		otel.SetErrorHandler(handler)
		otel.SetTracerProvider(tracer)
		otel.SetMeterProvider(meter)
	})
}

func TestOTLPExportsApplicationLogsAtConfiguredLevel(t *testing.T) {
	preserveTelemetryGlobals(t)
	requests := make(chan *collectorlog.ExportLogsServiceRequest, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()
		if !ok || username != "123" || password != "test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/x-protobuf")
		if r.URL.Path != "/otlp/v1/logs" {
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var request collectorlog.ExportLogsServiceRequest
		if err := proto.Unmarshal(body, &request); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests <- &request
	}))
	t.Cleanup(server.Close)

	var local bytes.Buffer
	result, err := observability.Setup(t.Context(), config.Observability{
		LogLevel:     slog.LevelInfo,
		Output:       &local,
		Enabled:      true,
		Exporter:     string(observability.ExporterOTLP),
		OTLPEndpoint: server.URL + "/otlp",
		Grafana:      config.Grafana{InstanceID: "123", Token: "test-token"},
	})
	if err != nil {
		t.Fatal(err)
	}
	tracer := sdktrace.NewTracerProvider().Tracer("test")
	ctx, span := tracer.Start(t.Context(), "http.server.request")
	traceID := span.SpanContext().TraceID()
	span.End()
	logger := result.Logger.With("component", "http")
	logger.DebugContext(ctx, "below configured level")
	logger.InfoContext(ctx, "http request", "method", "POST", "path", "/api/session", "status", 401, "request_id", "req-1")
	logger.WarnContext(ctx, "reader warning", "subject", "example subject", slog.Group("mailbox", "name", "inbox"))
	result.LogLevel.Set(slog.LevelDebug)
	logger.DebugContext(t.Context(), "debug enabled", "path", "/api/health")
	result.LogLevel.Set(slog.LevelInfo)
	scope := observability.NewScope(result.Logger, "test")
	scope.RecordOperation(ctx, observability.Operation{
		Namespace: "daemon",
		Name:      "run",
		Err:       apperrors.B.Op("daemon.run").KindInternal().Text("sensitive details").Build(),
	})

	shutdownCtx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := result.Shutdown(shutdownCtx); err != nil {
		t.Fatal(err)
	}
	close(requests)
	records := make(map[string]*otlplogs.LogRecord)
	for request := range requests {
		for _, resourceLogs := range request.GetResourceLogs() {
			for _, scopeLogs := range resourceLogs.GetScopeLogs() {
				for _, record := range scopeLogs.GetLogRecords() {
					body := record.GetBody().GetKvlistValue().GetValues()
					if len(body) != 1 || body[0].GetKey() != "message" {
						t.Fatalf("log body = %v, want an object with the log message", record.GetBody())
					}
					records[body[0].GetValue().GetStringValue()] = record
				}
			}
		}
	}
	if len(records) != 4 || records["below configured level"] != nil || records["debug enabled"].GetSeverityText() != "DEBUG" {
		t.Errorf("exported records did not follow the configured level: %v", records)
	}
	if strings.Contains(local.String(), "below configured level") || !strings.Contains(local.String(), "debug enabled") {
		t.Fatal("local records did not follow the configured level")
	}
	if request := records["http request"]; !bytes.Equal(request.GetTraceId(), traceID[:]) ||
		otlpLogAttrs(request.GetAttributes())["request_id"].GetStringValue() != "req-1" {
		t.Errorf("HTTP log lost the correlation IDs: %v", request)
	}
	readerAttrs := otlpLogAttrs(records["reader warning"].GetAttributes())
	if readerAttrs["component"].GetStringValue() != "http" || readerAttrs["subject"].GetStringValue() != "example subject" ||
		otlpLogAttrs(readerAttrs["mailbox"].GetKvlistValue().GetValues())["name"].GetStringValue() != "inbox" {
		t.Errorf("reader log lost its fields: %v", readerAttrs)
	}
	daemonAttrs := otlpLogAttrs(records["operation failed"].GetAttributes())
	if got := daemonAttrs["error_kind"].GetStringValue(); got != "internal" {
		t.Errorf("exported error_kind = %q, want internal", got)
	}
	if ops := daemonAttrs["error_ops"].GetArrayValue().GetValues(); len(ops) != 1 || ops[0].GetStringValue() != "daemon.run" {
		t.Errorf("exported error_ops = %v, want [daemon.run]", ops)
	}
	if got := daemonAttrs["exception.message"].GetStringValue(); got != "daemon.run: sensitive details" {
		t.Errorf("exported exception.message = %q, want the complete error text", got)
	}
}

func otlpLogAttrs(attrs []*otlpcommon.KeyValue) map[string]*otlpcommon.AnyValue {
	byKey := make(map[string]*otlpcommon.AnyValue, len(attrs))
	for _, attr := range attrs {
		byKey[attr.GetKey()] = attr.GetValue()
	}
	return byKey
}

func TestOperationRecorderAcceptsSuccessAndError(t *testing.T) {
	logs := &bytes.Buffer{}
	result, err := observability.Setup(context.Background(), config.Observability{
		LogLevel: slog.LevelDebug,
		Output:   logs,
		Enabled:  true,
		Exporter: string(observability.ExporterNone),
	})
	if err != nil {
		t.Fatalf("Setup() error = %v", err)
	}
	defer func() {
		if err := result.Shutdown(context.Background()); err != nil {
			t.Fatalf("shutdown: %v", err)
		}
	}()

	scope := observability.NewScope(result.Logger, "test")
	ctx, span := scope.Start(context.Background(), "store.test.success")
	scope.RecordOperation(ctx, observability.Operation{
		Namespace: "store",
		Name:      "test.success",
		Err:       nil,
	})
	span.End()

	scope.RecordOperation(context.Background(), observability.Operation{
		Namespace: "store",
		Name:      "test.error",
		Err:       errors.New("boom"),
	})
	if strings.Contains(logs.String(), "duration_ms") {
		t.Fatalf("operation logs should not include duration_ms, got %q", logs.String())
	}
}

func TestSetupReturnsMutableLogLevel(t *testing.T) {
	var out bytes.Buffer
	result, err := observability.Setup(context.Background(), config.Observability{
		LogLevel: slog.LevelInfo,
		Output:   &out,
		Exporter: string(observability.ExporterNone),
	})
	if err != nil {
		t.Fatalf("Setup() error = %v", err)
	}
	defer func() {
		if err := result.Shutdown(context.Background()); err != nil {
			t.Fatalf("shutdown: %v", err)
		}
	}()

	result.Logger.Debug("before")
	if strings.Contains(out.String(), "before") {
		t.Fatalf("debug log emitted before level change: %q", out.String())
	}

	result.LogLevel.Set(slog.LevelDebug)
	result.Logger.Debug("after")
	if !strings.Contains(out.String(), "after") {
		t.Fatalf("debug log missing after level change: %q", out.String())
	}
}

func TestOperationRecorderDoesNotExportRawErrorToSpan(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	otel.SetTracerProvider(provider)
	defer otel.SetTracerProvider(noop.NewTracerProvider())

	scope := observability.NewScope(slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), "test")
	ctx, span := scope.Start(context.Background(), "store.test.error")
	scope.RecordOperation(ctx, observability.Operation{
		Namespace: "store",
		Name:      "test.error",
		Err:       errors.New("processed message key sensitive-key-123"),
	})
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("ended spans = %d, want 1", len(spans))
	}
	if got := spans[0].Status().Description; got != "error" {
		t.Fatalf("span status description = %q, want sanitized error class", got)
	}
	if events := spans[0].Events(); len(events) != 0 {
		t.Fatalf("span events = %d, want 0 to avoid exporting raw error details", len(events))
	}
}
