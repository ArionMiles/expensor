package observability

import (
	"testing"

	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"

	"github.com/ArionMiles/expensor/backend/pkg/config"
)

func TestNewResourceKeepsSDKSchemaAndServiceIdentity(t *testing.T) {
	res, err := newResource()
	if err != nil {
		t.Fatalf("newResource() error = %v", err)
	}
	if got, want := res.SchemaURL(), resource.Default().SchemaURL(); got != want {
		t.Errorf("schema URL = %q, want %q", got, want)
	}
	if got, ok := res.Set().Value(semconv.ServiceNameKey); !ok || got.AsString() != config.ServiceName {
		t.Errorf("service name = %v, want %q", got, config.ServiceName)
	}
	if got, ok := res.Set().Value(semconv.ServiceVersionKey); !ok || got.AsString() != config.Version {
		t.Errorf("service version = %v, want %q", got, config.Version)
	}
}
