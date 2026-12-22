package config_test

import (
	"bytes"
	"encoding/base64"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ArionMiles/expensor/backend/pkg/config"
)

func TestLoadLeavesDatabaseBackendEmptyWhenUnset(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("EXPENSOR_SECRET_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Database.Backend != "" {
		t.Fatalf("Database.Backend = %q, want empty", cfg.Database.Backend)
	}
}

func TestLoadRequiresPostgresConnectionFieldsWhenPostgresConfigured(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("EXPENSOR_DB_BACKEND", "postgres")
	t.Setenv("POSTGRES_DB", "expensor")
	t.Setenv("POSTGRES_USER", "expensor")

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "POSTGRES_HOST") {
		t.Fatalf("expected missing POSTGRES_HOST error, got %v", err)
	}
}

func TestLoadRejectsIncompleteGrafanaConfiguration(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("EXPENSOR_SECRET_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	path := filepath.Join(t.TempDir(), "config.toml")
	grafana := `[observability]
enabled = true
exporter = "otlp"
otlp_endpoint = "https://example.test/otlp"
[observability.grafana]
instance_id = "123"
`
	if err := os.WriteFile(path, []byte(grafana), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EXPENSOR_CONFIG_FILE", path)

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "observability.grafana.token") ||
		!strings.Contains(err.Error(), "EXPENSOR_OBSERVABILITY_GRAFANA_TOKEN") {
		t.Fatalf("Load() error = %v, want missing Grafana token and its environment override", err)
	}
}

func TestLoadGrafanaTokenEnvironmentOverride(t *testing.T) {
	for _, tc := range []struct {
		name string
		toml string
	}{
		{name: "overrides a TOML token", toml: "token = \"toml-token\"\n"},
		{name: "supplies an omitted TOML token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv("EXPENSOR_SECRET_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
			path := filepath.Join(t.TempDir(), "config.toml")
			grafana := `[observability]
enabled = true
exporter = "otlp"
otlp_endpoint = "https://example.test/otlp"
[observability.grafana]
instance_id = "123"
` + tc.toml
			if err := os.WriteFile(path, []byte(grafana), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("EXPENSOR_CONFIG_FILE", path)
			t.Setenv("EXPENSOR_OBSERVABILITY_GRAFANA_TOKEN", "env-token")

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Observability.Grafana.Token != "env-token" {
				t.Fatal("Grafana token was not set from the environment")
			}
		})
	}
}

func TestLoadRequiresOTLPEndpointWithNestedGrafanaEndpoint(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("EXPENSOR_SECRET_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	path := filepath.Join(t.TempDir(), "config.toml")
	legacy := `[observability]
enabled = true
exporter = "otlp"
[observability.grafana]
endpoint = "https://example.test/otlp"
instance_id = "123"
token = "test-token"
`
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EXPENSOR_CONFIG_FILE", path)

	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "observability.otlp_endpoint is required") {
		t.Fatalf("Load() error = %v, want missing OTLP endpoint", err)
	}

	t.Setenv("EXPENSOR_OBSERVABILITY_OTLP_ENDPOINT", "https://override.test/otlp")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Observability.OTLPEndpoint != "https://override.test/otlp" {
		t.Fatalf("endpoint = %q, want the environment override", cfg.Observability.OTLPEndpoint)
	}
}

func TestLoadUsesCollectorWithOnlyGrafanaTokenSet(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("EXPENSOR_SECRET_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	t.Setenv("EXPENSOR_OBSERVABILITY_GRAFANA_TOKEN", "env-token")
	path := filepath.Join(t.TempDir(), "config.toml")
	collector := "[observability]\nenabled = true\nexporter = \"otlp\"\notlp_endpoint = \"http://localhost:4318\"\n"
	if err := os.WriteFile(path, []byte(collector), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EXPENSOR_CONFIG_FILE", path)

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Observability.OTLPEndpoint != "http://localhost:4318" || cfg.Observability.Grafana.InstanceID != "" {
		t.Fatal("a Grafana token alone must leave the collector selected")
	}
}

func TestLoadRequiresEndpointOnlyForEnabledOTLPExport(t *testing.T) {
	for _, tc := range []struct {
		name     string
		enabled  string
		exporter string
		wantErr  bool
	}{
		{name: "disabled OTLP", enabled: "false", exporter: "otlp"},
		{name: "no exporter", enabled: "true", exporter: "none"},
		{name: "enabled OTLP", enabled: "true", exporter: "otlp", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setRequiredConfigEnv(t)
			t.Setenv("EXPENSOR_OBSERVABILITY_ENABLED", tc.enabled)
			t.Setenv("EXPENSOR_OBSERVABILITY_EXPORTER", tc.exporter)

			cfg, err := config.Load()
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), "observability.otlp_endpoint is required") {
					t.Fatalf("Load() error = %v, want missing OTLP endpoint", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Observability.OTLPEndpoint != "" {
				t.Fatalf("OTLP endpoint = %q, want an empty default", cfg.Observability.OTLPEndpoint)
			}
		})
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	setRequiredConfigEnv(t)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Port != 8080 || cfg.BaseURL != "http://localhost:8080" || cfg.FrontendURL != cfg.BaseURL {
		t.Fatalf("server defaults: got port=%d base=%q frontend=%q", cfg.Port, cfg.BaseURL, cfg.FrontendURL)
	}
	if cfg.ScanInterval != 60 || cfg.LookbackDays != 180 {
		t.Fatalf("application defaults: got scan=%d lookback=%d", cfg.ScanInterval, cfg.LookbackDays)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("shutdown timeout = %s, want 10s", cfg.ShutdownTimeout)
	}
	if cfg.Scheduler.PollInterval != 10*time.Second || cfg.Scheduler.BaseRetryDelay != time.Minute ||
		cfg.Scheduler.MaxRetryDelay != time.Hour {
		t.Fatalf("scheduler defaults: %#v", cfg.Scheduler)
	}
	if cfg.Database.Backend != config.DatabaseBackendPostgres || cfg.Database.BatchSize != 10 || cfg.Database.FlushInterval != 30*time.Second {
		t.Fatalf("database defaults: %#v", cfg.Database)
	}
	if cfg.Database.Postgres.Port != 5432 || cfg.Database.Postgres.SSLMode != "disable" || cfg.Database.Postgres.MaxPoolSize != 10 {
		t.Fatalf("postgres defaults: %#v", cfg.Database.Postgres)
	}
	if cfg.Community.URL != "https://raw.githubusercontent.com/ArionMiles/expensor/main/backend/internal/catalog/content" ||
		cfg.Community.SyncInterval != 24*time.Hour || cfg.Community.SyncTimeout != 2*time.Minute {
		t.Fatalf("community defaults: %#v", cfg.Community)
	}
	if cfg.Persisted.ReadTimeout != 3*time.Second {
		t.Fatalf("app config read timeout: got %s", cfg.Persisted.ReadTimeout)
	}
	if cfg.Security.SessionTTL != 168*time.Hour || cfg.Security.SetupTokenTTL != 24*time.Hour {
		t.Fatalf("security defaults: %#v", cfg.Security)
	}
	if cfg.Observability.LogLevel != slog.LevelInfo || cfg.Observability.LogJSON ||
		cfg.Observability.Enabled || cfg.Observability.Exporter != "none" || cfg.Observability.OTLPEndpoint != "" {
		t.Fatalf("observability defaults: %#v", cfg.Observability)
	}
}

func TestLoadAuthEncryptionKey(t *testing.T) {
	setRequiredConfigEnv(t)
	t.Setenv("EXPENSOR_SECRET_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if len(cfg.Security.SecretKey) != 32 {
		t.Fatalf("SecretKey length = %d, want 32", len(cfg.Security.SecretKey))
	}
}

func TestLoadPersistsDefaultEncryptionKey(t *testing.T) {
	setRequiredPostgresEnv(t)
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("EXPENSOR_SECRET_KEY", "") // Compose passes an empty value when unset.
	keyPath := filepath.Join(dir, "expensor", "secret.key")

	first, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if first.Security.SecretKeyFile != keyPath || len(first.Security.SecretKey) != 32 {
		t.Fatal("did not load the default key")
	}
	info, err := os.Stat(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("key file permissions = %o, want 600", info.Mode().Perm())
	}
	t.Setenv("EXPENSOR_CONFIG_FILE", "") // Disabling TOML loading keeps the default key location.
	second, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Security.SecretKey, second.Security.SecretKey) {
		t.Fatal("the default key changed on reload")
	}
	if err := os.WriteFile(keyPath, []byte("invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(); err == nil {
		t.Fatal("loaded a corrupt default key")
	}
	if contents, err := os.ReadFile(keyPath); err != nil || string(contents) != "invalid" {
		t.Fatal("replaced a corrupt default key")
	}
}

func TestLoadAuthEncryptionKeyFile(t *testing.T) {
	setRequiredPostgresEnv(t)
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "expensor_secret_key")
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{8}, 32))+"\n"), 0o600); err != nil {
		t.Fatalf("write key file: %v", err)
	}
	t.Setenv("EXPENSOR_SECRET_KEY_FILE", keyPath)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if len(cfg.Security.SecretKey) != 32 {
		t.Fatalf("SecretKey length = %d, want 32", len(cfg.Security.SecretKey))
	}
}

func TestLoadRejectsBothSecretKeyInputs(t *testing.T) {
	setRequiredConfigEnv(t)
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "expensor_secret_key")
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{8}, 32))), 0o600); err != nil {
		t.Fatalf("write key file: %v", err)
	}
	t.Setenv("EXPENSOR_SECRET_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)))
	t.Setenv("EXPENSOR_SECRET_KEY_FILE", keyPath)

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() succeeded with both EXPENSOR_SECRET_KEY and EXPENSOR_SECRET_KEY_FILE")
	}
}

func TestLoadUsesEnvironmentOverrides(t *testing.T) {
	setRequiredConfigEnv(t)
	t.Setenv("PORT", "9090")
	t.Setenv("BASE_URL", "https://api.example.com")
	t.Setenv("FRONTEND_URL", "https://app.example.com")
	t.Setenv("EXPENSOR_DB_BATCH_SIZE", "25")
	t.Setenv("EXPENSOR_DB_FLUSH_INTERVAL", "45s")
	t.Setenv("EXPENSOR_COMMUNITY_URL", "https://content.example.com")
	t.Setenv("EXPENSOR_CONTENT_SYNC_INTERVAL", "12h")
	t.Setenv("EXPENSOR_CONTENT_SYNC_TIMEOUT", "90s")
	t.Setenv("EXPENSOR_APP_CONFIG_READ_TIMEOUT", "7s")
	t.Setenv("EXPENSOR_SHUTDOWN_TIMEOUT", "20s")
	t.Setenv("EXPENSOR_SCHEDULER_POLL_INTERVAL", "15s")
	t.Setenv("EXPENSOR_SCHEDULER_BASE_RETRY_DELAY", "2m")
	t.Setenv("EXPENSOR_SCHEDULER_MAX_RETRY_DELAY", "3h")
	t.Setenv("EXPENSOR_SESSION_TTL", "72h")
	t.Setenv("EXPENSOR_SETUP_TOKEN_TTL", "12h")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_JSON", "true")
	t.Setenv("EXPENSOR_OBSERVABILITY_ENABLED", "true")
	t.Setenv("EXPENSOR_OBSERVABILITY_EXPORTER", "otlp")
	t.Setenv("EXPENSOR_OBSERVABILITY_OTLP_ENDPOINT", "http://collector:4318")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Port != 9090 || cfg.BaseURL != "https://api.example.com" || cfg.FrontendURL != "https://app.example.com" {
		t.Fatalf("server overrides: got port=%d base=%q frontend=%q", cfg.Port, cfg.BaseURL, cfg.FrontendURL)
	}
	if cfg.Database.BatchSize != 25 || cfg.Database.FlushInterval != 45*time.Second {
		t.Fatalf("database overrides: %#v", cfg.Database)
	}
	if cfg.Community.URL != "https://content.example.com" || cfg.Community.SyncInterval != 12*time.Hour ||
		cfg.Community.SyncTimeout != 90*time.Second {
		t.Fatalf("community overrides: %#v", cfg.Community)
	}
	if cfg.Persisted.ReadTimeout != 7*time.Second {
		t.Fatalf("app config read timeout: got %s", cfg.Persisted.ReadTimeout)
	}
	if cfg.ShutdownTimeout != 20*time.Second {
		t.Fatalf("shutdown timeout = %s, want 20s", cfg.ShutdownTimeout)
	}
	if cfg.Scheduler.PollInterval != 15*time.Second || cfg.Scheduler.BaseRetryDelay != 2*time.Minute ||
		cfg.Scheduler.MaxRetryDelay != 3*time.Hour {
		t.Fatalf("scheduler overrides: %#v", cfg.Scheduler)
	}
	if cfg.Security.SessionTTL != 72*time.Hour || cfg.Security.SetupTokenTTL != 12*time.Hour {
		t.Fatalf("security overrides: %#v", cfg.Security)
	}
	if cfg.Observability.LogLevel != slog.LevelDebug || !cfg.Observability.LogJSON ||
		!cfg.Observability.Enabled || cfg.Observability.Exporter != "otlp" ||
		cfg.Observability.OTLPEndpoint != "http://collector:4318" {
		t.Fatalf("observability overrides: %#v", cfg.Observability)
	}
}

func TestLoadRejectsInvalidObservabilityValues(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "log level", key: "LOG_LEVEL", value: "verbose"},
		{name: "JSON logging boolean", key: "LOG_JSON", value: "sometimes"},
		{name: "observability enabled boolean", key: "EXPENSOR_OBSERVABILITY_ENABLED", value: "sometimes"},
		{name: "OTLP endpoint without an HTTP scheme", key: "EXPENSOR_OBSERVABILITY_OTLP_ENDPOINT", value: "collector:4317"},
		{name: "OTLP endpoint with a query", key: "EXPENSOR_OBSERVABILITY_OTLP_ENDPOINT", value: "https://example.test/otlp?key=value"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			setRequiredConfigEnv(t)
			t.Setenv("EXPENSOR_OBSERVABILITY_ENABLED", "true")
			t.Setenv("EXPENSOR_OBSERVABILITY_EXPORTER", "otlp")
			t.Setenv("EXPENSOR_OBSERVABILITY_OTLP_ENDPOINT", "http://collector:4318")
			t.Setenv(tc.key, tc.value)

			if _, err := config.Load(); err == nil {
				t.Fatalf("Load accepted %s=%q", tc.key, tc.value)
			}
		})
	}
}

func TestLoadRejectsNegativePostgresMaxPoolSize(t *testing.T) {
	setRequiredConfigEnv(t)
	t.Setenv("POSTGRES_MAX_POOL_SIZE", "-1")

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "POSTGRES_MAX_POOL_SIZE") {
		t.Fatalf("expected invalid POSTGRES_MAX_POOL_SIZE error, got %v", err)
	}
}

func TestLoadRejectsNonPositiveIngestionSettings(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "batch size", key: "EXPENSOR_DB_BATCH_SIZE", value: "0"},
		{name: "flush interval", key: "EXPENSOR_DB_FLUSH_INTERVAL", value: "0s"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredConfigEnv(t)
			t.Setenv(tt.key, tt.value)

			if _, err := config.Load(); err == nil {
				t.Fatalf("Load accepted %s=%q", tt.key, tt.value)
			}
		})
	}
}

func TestLoadRejectsSchedulerRetryRange(t *testing.T) {
	setRequiredConfigEnv(t)
	t.Setenv("EXPENSOR_SCHEDULER_BASE_RETRY_DELAY", "2h")
	t.Setenv("EXPENSOR_SCHEDULER_MAX_RETRY_DELAY", "1h")

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "EXPENSOR_SCHEDULER_BASE_RETRY_DELAY") {
		t.Fatalf("expected invalid scheduler retry range error, got %v", err)
	}
}

func TestLoadReadsTOMLConfigFile(t *testing.T) {
	clearConfigEnv(t)
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	keyPath := filepath.Join(dir, "secret_key")
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32))), 0o600); err != nil {
		t.Fatalf("write key file: %v", err)
	}
	toml := `
port = 9091
base_url = "https://api.toml.example"
scan_interval = 120
shutdown_timeout = "30s"

[scheduler]
poll_interval = "20s"
base_retry_delay = "3m"
max_retry_delay = "2h"

[database]
backend = "postgres"
batch_size = 20
flush_interval = "15s"

[database.postgres]
host = "db"
database = "expensor_toml"
user = "toml_user"
password = "toml_password"

[security]
secret_key_file = "` + filepath.ToSlash(keyPath) + `"

[observability]
otlp_endpoint = "https://example.test/otlp"

[observability.grafana]
instance_id = "123"
token = "test-token"
`
	if err := os.WriteFile(configPath, []byte(toml), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}
	t.Setenv("EXPENSOR_CONFIG_FILE", configPath)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Port != 9091 || cfg.BaseURL != "https://api.toml.example" || cfg.ScanInterval != 120 {
		t.Fatalf("server TOML values not applied: %#v", cfg)
	}
	if cfg.ShutdownTimeout != 30*time.Second {
		t.Fatalf("ShutdownTimeout = %s, want 30s", cfg.ShutdownTimeout)
	}
	if cfg.Scheduler.PollInterval != 20*time.Second || cfg.Scheduler.BaseRetryDelay != 3*time.Minute ||
		cfg.Scheduler.MaxRetryDelay != 2*time.Hour {
		t.Fatalf("scheduler TOML values not applied: %#v", cfg.Scheduler)
	}
	if cfg.Database.Backend != config.DatabaseBackendPostgres || cfg.Database.BatchSize != 20 || cfg.Database.FlushInterval != 15*time.Second {
		t.Fatalf("database TOML values not applied: %#v", cfg.Database)
	}
	if cfg.Database.Postgres.Host != "db" || cfg.Database.Postgres.Database != "expensor_toml" || cfg.Database.Postgres.User != "toml_user" ||
		cfg.Database.Postgres.Password != "toml_password" {
		t.Fatalf("postgres TOML values not applied: %#v", cfg.Database.Postgres)
	}
	if cfg.Observability.OTLPEndpoint != "https://example.test/otlp" || cfg.Observability.Grafana.InstanceID != "123" ||
		cfg.Observability.Grafana.Token != "test-token" {
		t.Fatal("Grafana TOML values were not applied")
	}
}

func TestLoadEnvironmentOverridesTOMLConfigFile(t *testing.T) {
	clearConfigEnv(t)
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	keyPath := filepath.Join(dir, "secret_key")
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32))), 0o600); err != nil {
		t.Fatalf("write key file: %v", err)
	}
	toml := `
port = 9091

[database]
backend = "postgres"
batch_size = 20

[database.postgres]
host = "db"
database = "expensor_toml"
user = "toml_user"

[security]
secret_key_file = "` + filepath.ToSlash(keyPath) + `"
`
	if err := os.WriteFile(configPath, []byte(toml), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}
	t.Setenv("EXPENSOR_CONFIG_FILE", configPath)
	t.Setenv("PORT", "9092")
	t.Setenv("EXPENSOR_DB_BATCH_SIZE", "30")
	t.Setenv("POSTGRES_HOST", "env-db")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Port != 9092 {
		t.Fatalf("Port = %d, want env override 9092", cfg.Port)
	}
	if cfg.Database.BatchSize != 30 {
		t.Fatalf("Database.BatchSize = %d, want env override 30", cfg.Database.BatchSize)
	}
	if cfg.Database.Postgres.Host != "env-db" {
		t.Fatalf("Postgres.Host = %q, want env override env-db", cfg.Database.Postgres.Host)
	}
}

func TestLoadUsesXDGConfigHomeFallback(t *testing.T) {
	clearConfigEnv(t)
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "secret_key")
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32))), 0o600); err != nil {
		t.Fatalf("write key file: %v", err)
	}
	configDir := filepath.Join(dir, "xdg", "expensor")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	toml := `
[database]
backend = "postgres"

[database.postgres]
host = "xdg-db"
database = "expensor_xdg"
user = "xdg_user"

[security]
secret_key_file = "` + filepath.ToSlash(keyPath) + `"
`
	if err := os.WriteFile(filepath.Join(configDir, "config.toml"), []byte(toml), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg"))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Database.Postgres.Host != "xdg-db" {
		t.Fatalf("Postgres.Host = %q, want xdg-db", cfg.Database.Postgres.Host)
	}
}

func TestThunderbirdConfig_GetMailboxes(t *testing.T) {
	tests := []struct {
		name      string
		mailboxes string
		want      []string
	}{
		{name: "empty string returns empty slice", mailboxes: "", want: []string{}},
		{name: "single mailbox", mailboxes: "INBOX", want: []string{"INBOX"}},
		{name: "multiple mailboxes", mailboxes: "INBOX,Archives,Sent", want: []string{"INBOX", "Archives", "Sent"}},
		{name: "spaces around commas are trimmed", mailboxes: "INBOX , Archives , Sent", want: []string{"INBOX", "Archives", "Sent"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Thunderbird{Mailboxes: tc.mailboxes}
			got := cfg.GetMailboxes()
			if len(got) != len(tc.want) {
				t.Fatalf("len: got %d, want %d — got %v", len(got), len(tc.want), got)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("index %d: got %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func setRequiredConfigEnv(t *testing.T) {
	t.Helper()
	setRequiredPostgresEnv(t)
	t.Setenv("EXPENSOR_SECRET_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
}

func setRequiredPostgresEnv(t *testing.T) {
	t.Helper()
	clearConfigEnv(t)
	t.Setenv("EXPENSOR_DB_BACKEND", "postgres")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_DB", "expensor")
	t.Setenv("POSTGRES_USER", "expensor")
}

func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"PORT",
		"BASE_URL",
		"FRONTEND_URL",
		"EXPENSOR_SCAN_INTERVAL",
		"EXPENSOR_SHUTDOWN_TIMEOUT",
		"EXPENSOR_LOOKBACK_DAYS",
		"EXPENSOR_STATIC_DIR",
		"EXPENSOR_CONFIG_FILE",
		"EXPENSOR_DB_BACKEND",
		"EXPENSOR_DB_BATCH_SIZE",
		"EXPENSOR_DB_FLUSH_INTERVAL",
		"EXPENSOR_SQLITE_PATH",
		"EXPENSOR_SQLITE_BUSY_TIMEOUT",
		"EXPENSOR_COMMUNITY_URL",
		"EXPENSOR_CONTENT_SYNC_INTERVAL",
		"EXPENSOR_CONTENT_SYNC_TIMEOUT",
		"EXPENSOR_APP_CONFIG_READ_TIMEOUT",
		"EXPENSOR_SCHEDULER_POLL_INTERVAL",
		"EXPENSOR_SCHEDULER_BASE_RETRY_DELAY",
		"EXPENSOR_SCHEDULER_MAX_RETRY_DELAY",
		"EXPENSOR_SECRET_KEY",
		"EXPENSOR_SECRET_KEY_FILE",
		"EXPENSOR_SESSION_TTL",
		"EXPENSOR_SETUP_TOKEN_TTL",
		"LOG_LEVEL",
		"LOG_JSON",
		"EXPENSOR_OBSERVABILITY_ENABLED",
		"EXPENSOR_OBSERVABILITY_EXPORTER",
		"EXPENSOR_OBSERVABILITY_OTLP_ENDPOINT",
		"EXPENSOR_OBSERVABILITY_GRAFANA_TOKEN",
		"THUNDERBIRD_DATA_DIR",
		"POSTGRES_HOST",
		"POSTGRES_PORT",
		"POSTGRES_DB",
		"POSTGRES_USER",
		"POSTGRES_PASSWORD",
		"POSTGRES_SSLMODE",
		"POSTGRES_BATCH_SIZE",
		"POSTGRES_FLUSH_INTERVAL",
		"POSTGRES_MAX_POOL_SIZE",
	} {
		value, exists := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
		t.Cleanup(func() {
			if exists {
				_ = os.Setenv(key, value)
				return
			}
			_ = os.Unsetenv(key)
		})
	}
}
