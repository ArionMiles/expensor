---
title: Enable telemetry
description: Send Expensor traces, metrics, and logs to Grafana Cloud or an OpenTelemetry Collector.
---

Telemetry export is off by default. You can send traces, metrics, and application logs to one OTLP/HTTP destination. Choose [Grafana Cloud](#grafana-cloud) to view all three signals in Grafana, or [a local OpenTelemetry Collector](#local-opentelemetry-collector) to keep the data in your own stack. Expensor exports the application records at your configured log level.

## Find your configuration file

If you set `EXPENSOR_CONFIG_FILE` when starting Expensor, edit that file. For a native installation, use the default path for your platform.

| Platform                                | Default configuration file              |
| --------------------------------------- | --------------------------------------- |
| Linux and macOS                         | `~/.config/expensor/config.toml`        |
| Windows                                 | `%LOCALAPPDATA%\Expensor\config.toml`   |
| Any platform with `XDG_CONFIG_HOME` set | `$XDG_CONFIG_HOME/expensor/config.toml` |

For the published Docker Compose deployment, create `config.toml` next to your Compose file. Add this mount to the existing `expensor` service's `volumes` list alongside its data volume. The container user, UID `1000`, needs read access to the file.

```yaml
- ./config.toml:/app/data/expensor/config.toml:ro
```

Merge the settings for your chosen destination into any existing `[observability]` section. Environment variables take precedence over TOML values.

## Choose a destination

### Grafana Cloud

Open your stack in the Grafana Cloud Portal and choose **Configure** on the **OpenTelemetry** card. Copy the OTLP endpoint URL and the instance ID from that card. Create an ingest token with `traces:write`, `metrics:write`, and `logs:write` permissions for your stack. [Grafana Cloud OTLP setup](https://grafana.com/docs/grafana-cloud/send-data/otlp/send-data-otlp/) · [Find your OTLP instance ID](https://grafana.com/docs/learning-hub/intro-to-agent-observability/07-add-traces-and-metrics/31-two-instance-ids/) · [Token scopes](https://grafana.com/docs/grafana-cloud/observe-and-act/agent-observability/get-started/grafana-cloud/)

```toml
[observability]
enabled = true
exporter = "otlp"
otlp_endpoint = "https://<your-otlp-gateway>/otlp"

[observability.grafana]
instance_id = "<your-otlp-instance-id>"
token = "<your-ingest-token>"
```

Use the base URL from the card. Expensor adds the signal paths, such as `/v1/traces`, to that URL. To supply the token through the process environment, omit `token` from TOML and set `EXPENSOR_OBSERVABILITY_GRAFANA_TOKEN`.

### Local OpenTelemetry Collector

Use an existing collector with OTLP/HTTP inputs and pipelines for traces, metrics, and logs, or start Expensor's local stack from the root of a repository checkout. This stack uses Jaeger for traces, Prometheus for metrics, and the collector's container output for logs.

```bash
docker compose -f tests/docker-compose.local.yml --profile observability up -d jaeger otel-collector prometheus
```

If Expensor runs directly on the host that publishes the collector port, use these settings.

```toml
[observability]
enabled = true
exporter = "otlp"
otlp_endpoint = "http://localhost:4318"
```

For Expensor running in Docker with the collector port published on the Docker host, use `http://host.docker.internal:4318`. With Docker Engine on Linux, add `extra_hosts: ["host.docker.internal:host-gateway"]` to the `expensor` service. If both services share a Docker network, you can use the collector's service name, for example `http://otel-collector:4318`. [Docker Compose networking](https://docs.docker.com/compose/how-tos/networking/#custom-dns-with-extra_hosts)

## Restart and verify

Restart Expensor after saving the TOML. For Docker Compose, run `docker compose up -d` to apply a new mount or environment setting. For edits to an already-mounted TOML file, run `docker compose restart expensor`. Use the same Compose file options as your installation.

Send a health request to generate a trace, an access log, and an HTTP request count. Replace the base URL if Expensor runs elsewhere. On Windows, use `curl.exe`.

```bash
curl -i http://localhost:8080/api/health
```

Copy `X-Trace-ID` from the response headers. Logs and traces can take a few seconds to arrive, and metrics can take about a minute. To see the health request's access log, use `LOG_LEVEL=INFO` or `LOG_LEVEL=DEBUG`.

### Find the trace and log

- **Grafana Cloud.** In **Explore**, select the Tempo data source, choose **Trace ID**, and run the query with the copied ID. Open **Logs for this trace** if the link is available. You can also select the Loki data source and run the query below over a time range that includes the request. [Tempo trace ID lookup](https://grafana.com/docs/grafana/latest/datasources/tempo/query-editor/#trace-id-query) · [Trace-to-logs links](https://grafana.com/docs/grafana/latest/datasources/tempo/configure-tempo-data-source/configure-trace-to-logs/) · [Loki OTLP log fields](https://grafana.com/docs/grafana-cloud/send-data/otlp/adopt-new-logs-format/)
- **Local stack.** Open [Jaeger](http://localhost:16686) and look for the `http.server.request` operation under the `expensor` service. Find the matching ID in the collector output with `docker compose -f tests/docker-compose.local.yml logs otel-collector`.

```logql
{service_name="expensor"} | trace_id="<trace-id>"
```

### Check metrics

Run this query in Grafana Explore with your Prometheus data source or in the local stack's [Prometheus UI](http://localhost:9090). It shows the health request counter for the route. [Grafana Cloud metric mapping](https://grafana.com/docs/grafana-cloud/observe-and-act/send-data/otlp/otlp-format-considerations/#metrics)

```promql
http_operations_total{operation="server.request", route="GET /api/health"}
```

If the destination has no data, check the Expensor console or `docker compose logs expensor` for `OpenTelemetry export failed`. Check the collector URL from Expensor's network and, for Grafana Cloud, confirm the instance ID and token scopes. If the app starts with `observability.otlp_endpoint is required`, set the URL under `[observability]` in the TOML file Expensor loads.

## Include telemetry in a bug report

Reproduce the issue after enabling telemetry. Include the time and time zone, the steps you took, and the trace ID or relevant log excerpt. The sign-in and transaction-list error screens have a **Copy support ID** button. It copies the trace ID when available, or the request ID that you can look up as `request_id` in the application logs. When sharing log excerpts, remove credentials and any personal information unrelated to the issue.

## Turn off export

Set `enabled = false` under `[observability]` and restart Expensor. If you set `EXPENSOR_OBSERVABILITY_ENABLED` in the environment, set it to `false` or remove the override. Local application logs continue at the configured `LOG_LEVEL`.

## Develop with telemetry

`task dev` starts the local collector, Jaeger, and Prometheus and reads `tests/config.dev.toml`. To try Grafana Cloud in a source checkout, copy that file to `tests/config.dev.local.toml` and apply the Grafana Cloud settings above. `task dev` picks up the local copy on the next start.
