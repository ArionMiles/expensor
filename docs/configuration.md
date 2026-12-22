---
title: Configuration
description: Find your configuration file and look up Expensor's deployment, database, logging, and telemetry settings.
---

Most setup happens in the web UI. Use TOML and environment variables for deployment settings such as the server URL, database, and logging. Environment variables take precedence over TOML.

## Configuration file

Native installations read `~/.config/expensor/config.toml` on Linux and macOS and `%LOCALAPPDATA%\Expensor\config.toml` on Windows. If `XDG_CONFIG_HOME` is set, Expensor uses `$XDG_CONFIG_HOME/expensor/config.toml`. The published Docker image uses `/app/data/expensor/config.toml` in the persistent data volume.

Set `EXPENSOR_CONFIG_FILE` if your deployment uses a different file. Restart Expensor after changing its runtime configuration. If your deployment uses an automatically generated encryption key, see [Data and backups](/data-and-backups#encryption-key) before moving its configuration file.

## Server and reader settings

| Environment variable | Use |
| --- | --- |
| `EXPENSOR_CONFIG_FILE` | Path to the TOML configuration file. |
| `PORT` | HTTP port. Defaults to `8080`. |
| `BASE_URL` | Public URL used for OAuth redirects. Set it when users reach Expensor at a different URL from `http://localhost:8080`. |
| `FRONTEND_URL` | Post-authentication redirect target. Set it when running the frontend separately. |
| `THUNDERBIRD_DATA_DIR` | Directory to scan for Thunderbird profiles. See [Email providers](/providers#thunderbird). |

## Database settings

| Environment variable | Use |
| --- | --- |
| `EXPENSOR_DB_BACKEND` | Database backend. Choose `sqlite` or `postgres`. The default is `sqlite`. |
| `EXPENSOR_SQLITE_PATH` | SQLite database path. When omitted, Expensor uses the platform data directory. |
| `EXPENSOR_SQLITE_BUSY_TIMEOUT` | SQLite lock wait timeout. Defaults to `5s`. |
| `POSTGRES_HOST` | PostgreSQL host. Required when PostgreSQL is selected. |
| `POSTGRES_PORT` | PostgreSQL port. Defaults to `5432`. |
| `POSTGRES_DB` | PostgreSQL database name. |
| `POSTGRES_USER` | PostgreSQL user. |
| `POSTGRES_PASSWORD` | PostgreSQL password. |
| `POSTGRES_SSLMODE` | PostgreSQL TLS mode. Defaults to `disable`. |

See [Data and backups](/data-and-backups) for platform paths and how to preserve your configuration and encryption key with the database.

## Encryption settings

| Environment variable | Use |
| --- | --- |
| `EXPENSOR_SECRET_KEY` | Base64-encoded 32-byte key. When both key settings are omitted, Expensor creates and reuses `secret.key` in its configuration directory. |
| `EXPENSOR_SECRET_KEY_FILE` | Path to a file containing the base64-encoded key. Use one key setting at a time. |

## Logging and telemetry

| Environment variable | Use |
| --- | --- |
| `LOG_LEVEL` | Minimum application log level. Use `DEBUG`, `INFO`, `WARN`, or `ERROR`. Defaults to `INFO`. |
| `LOG_JSON` | Set to `true` for structured JSON logs. Defaults to `false`. |
| `EXPENSOR_OBSERVABILITY_ENABLED` | Enable OpenTelemetry export for traces, metrics, and logs. Defaults to `false`. |
| `EXPENSOR_OBSERVABILITY_EXPORTER` | Exporter. Use `none` or `otlp`. Defaults to `none`. |
| `EXPENSOR_OBSERVABILITY_OTLP_ENDPOINT` | OTLP/HTTP base URL. Required when OTLP export is enabled. |
| `EXPENSOR_OBSERVABILITY_GRAFANA_TOKEN` | Grafana Cloud ingest token. Overrides `observability.grafana.token` in TOML. |

Follow [Enable telemetry](/telemetry) to configure Grafana Cloud or a local collector and verify the export.
