package observability

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	otellog "go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"

	"github.com/ArionMiles/expensor/backend/pkg/errors"
)

func newLoggerProvider(ctx context.Context, res *resource.Resource, d otlpDestination, level *slog.LevelVar) (*sdklog.LoggerProvider, error) {
	exporter, err := otlploghttp.New(ctx, otlploghttp.WithEndpointURL(d.signalURL("logs")), otlploghttp.WithHeaders(d.headers))
	if err != nil {
		return nil, errors.B.Op("observability.new_logger_provider").Text("creating OTLP log exporter").Err(err).Build()
	}
	processor := jsonLogProcessor{Processor: sdklog.NewBatchProcessor(exporter), level: level}
	return sdklog.NewLoggerProvider(sdklog.WithResource(res), sdklog.WithProcessor(processor)), nil
}

type jsonLogProcessor struct {
	sdklog.Processor
	level *slog.LevelVar
}

func (p jsonLogProcessor) Enabled(ctx context.Context, params sdklog.EnabledParameters) bool {
	return params.Severity >= otellog.SeverityInfo+otellog.Severity(p.level.Level()) && p.Processor.Enabled(ctx, params)
}

func (p jsonLogProcessor) OnEmit(ctx context.Context, record *sdklog.Record) error {
	if !p.Enabled(ctx, sdklog.EnabledParameters{Severity: record.Severity()}) {
		return nil
	}
	// Loki renders OTLP map bodies as JSON for Grafana's default trace-to-logs query.
	record.SetBody(attribute.MapValue(attribute.String("message", record.Body().AsString())))
	return p.Processor.OnEmit(ctx, record)
}
