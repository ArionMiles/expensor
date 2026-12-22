package observability

import (
	"context"
	"encoding/base64"
	"log/slog"
	"strings"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/ArionMiles/expensor/backend/pkg/config"
	"github.com/ArionMiles/expensor/backend/pkg/errors"
)

// Exporter identifies the telemetry exporter backend.
type Exporter string

const (
	ExporterNone Exporter = "none"
	ExporterOTLP Exporter = "otlp"
)

// Shutdown releases observability resources.
type Shutdown func(context.Context) error

// SetupResult contains initialized observability runtime dependencies.
type SetupResult struct {
	Shutdown Shutdown
	Logger   *slog.Logger
	LogLevel *slog.LevelVar
}

// Setup initializes logging and telemetry providers.
func Setup(ctx context.Context, cfg config.Observability) (SetupResult, error) {
	logLevel := new(slog.LevelVar)
	logLevel.Set(cfg.LogLevel)
	localLogger := setupLogger(cfg, logLevel)

	exporter := Exporter(cfg.Exporter)
	if !cfg.Enabled || exporter == ExporterNone {
		slog.SetDefault(localLogger)
		return SetupResult{Shutdown: noopShutdown, Logger: localLogger, LogLevel: logLevel}, nil
	}
	if exporter != ExporterOTLP {
		return SetupResult{}, errors.B.Op("observability.setup").KindInvalidArgument().Textf("unsupported observability exporter %q", cfg.Exporter).Build()
	}

	res, err := newResource()
	if err != nil {
		return SetupResult{}, err
	}
	var shutdowns []Shutdown
	shutdown := func(ctx context.Context) error {
		var joined error
		for _, stop := range shutdowns {
			joined = errors.Join(joined, stop(ctx))
		}
		return joined
	}

	destination := newOTLPDestination(cfg)
	if cfg.Grafana.InstanceID != "" {
		res, err = resource.Merge(res, resource.NewSchemaless(attribute.String("deployment.environment.name", "observability-pilot")))
		if err != nil {
			return SetupResult{}, errors.B.Op("observability.setup").Err(err).Build()
		}
	}

	lp, err := newLoggerProvider(ctx, res, destination, logLevel)
	if err != nil {
		return SetupResult{}, err
	}
	shutdowns = append(shutdowns, lp.Shutdown)
	tp, err := newTracerProvider(ctx, res, destination)
	if err != nil {
		return SetupResult{}, errors.Join(err, shutdown(ctx))
	}
	shutdowns = append(shutdowns, tp.Shutdown)
	mp, err := newMeterProvider(ctx, res, destination)
	if err != nil {
		return SetupResult{}, errors.Join(err, shutdown(ctx))
	}
	shutdowns = append(shutdowns, mp.Shutdown)

	// Keep exporter diagnostics on the local sink to avoid feeding failures back into the exporter.
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		localLogger.Error("OpenTelemetry export failed", "error", err)
	}))
	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	logger := slog.New(slog.NewMultiHandler(localLogger.Handler(), otelslog.NewHandler(config.ServiceName, otelslog.WithLoggerProvider(lp))))
	slog.SetDefault(logger)
	return SetupResult{
		Shutdown: shutdown,
		Logger:   logger,
		LogLevel: logLevel,
	}, nil
}

func setupLogger(cfg config.Observability, logLevel *slog.LevelVar) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: logLevel,
	}
	if cfg.LogJSON {
		return slog.New(slog.NewJSONHandler(cfg.Output, opts))
	}
	return slog.New(slog.NewTextHandler(cfg.Output, opts))
}

func noopShutdown(context.Context) error {
	return nil
}

func newResource() (*resource.Resource, error) {
	res, err := resource.Merge(
		resource.Default(),
		// Keep the SDK's schema when adding the application's service identity.
		resource.NewSchemaless(
			semconv.ServiceName(config.ServiceName),
			semconv.ServiceVersion(config.Version),
		),
	)
	if err != nil {
		return nil, errors.B.Op("observability.new_resource").Text("creating telemetry resource").Err(err).Build()
	}
	return res, nil
}

type otlpDestination struct {
	endpoint string
	headers  map[string]string
}

func newOTLPDestination(cfg config.Observability) otlpDestination {
	destination := otlpDestination{endpoint: strings.TrimRight(cfg.OTLPEndpoint, "/")}
	if cfg.Grafana.InstanceID != "" {
		credentials := base64.StdEncoding.EncodeToString([]byte(cfg.Grafana.InstanceID + ":" + cfg.Grafana.Token))
		destination.headers = map[string]string{"Authorization": "Basic " + credentials}
	}
	return destination
}

func (d otlpDestination) signalURL(signal string) string {
	return d.endpoint + "/v1/" + signal
}

func newTracerProvider(ctx context.Context, res *resource.Resource, d otlpDestination) (*sdktrace.TracerProvider, error) {
	exporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(d.signalURL("traces")), otlptracehttp.WithHeaders(d.headers))
	if err != nil {
		return nil, errors.B.Op("observability.new_tracer_provider").Text("creating OTLP trace exporter").Err(err).Build()
	}
	return sdktrace.NewTracerProvider(sdktrace.WithResource(res), sdktrace.WithBatcher(exporter)), nil
}

func newMeterProvider(ctx context.Context, res *resource.Resource, d otlpDestination) (*sdkmetric.MeterProvider, error) {
	exporter, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpointURL(d.signalURL("metrics")), otlpmetrichttp.WithHeaders(d.headers))
	if err != nil {
		return nil, errors.B.Op("observability.new_meter_provider").Text("creating OTLP metric exporter").Err(err).Build()
	}
	return sdkmetric.NewMeterProvider(sdkmetric.WithResource(res), sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter))), nil
}

// Scope groups telemetry instruments and logging for a package or subsystem.
type Scope struct {
	logger *slog.Logger
	tracer trace.Tracer
	meter  metric.Meter
}

// NewScope creates an observability scope.
func NewScope(logger *slog.Logger, name string) *Scope {
	if logger == nil {
		logger = slog.Default()
	}
	return &Scope{
		logger: logger,
		tracer: otel.Tracer(name),
		meter:  otel.Meter(name),
	}
}

// Start starts a span in the scope.
func (s *Scope) Start(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	return s.tracer.Start(ctx, name, opts...)
}
