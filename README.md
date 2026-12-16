<h1 align="center">
  <img src="frontend/public/brand/expensor-logo.svg" alt="Expensor" width="425">
</h1>

<p align="center">
  Email-driven personal finance tracking with a private SQLite database by default.
</p>

<p align="center">
  <a href="#quick-start">Quick Start</a> ·
  <a href="https://kanishk.io/posts/expensor/">Read the Blog Post</a> ·
  <a href="https://github.com/ArionMiles/expensor/releases">Releases</a>
</p>

<p align="center">
  <img src="docs/screenshots/transactions-light.png" alt="Expensor transactions page in light mode" width="100%">
</p>

More screenshots are available in [`docs/screenshots`](docs/screenshots/).

Expensor reads expense-related emails from Gmail or Thunderbird and extracts transaction details with configurable rules. It uses SQLite by default and also supports PostgreSQL. The server includes the production web UI in one binary.

## Quick Start

### macOS

```bash
brew tap arionmiles/tap
brew trust --formula arionmiles/tap/expensor
brew install arionmiles/tap/expensor
expensor init
expensor
```

Open [http://localhost:8080](http://localhost:8080) and follow the onboarding wizard. Upgrade with `brew upgrade arionmiles/tap/expensor`, then restart Expensor to use the new version.

### Windows

Use Windows PowerShell 5.1 or PowerShell 7 on a 64-bit Windows PC (x64 or Arm64).

```powershell
$installer = Join-Path $env:TEMP "install-expensor.ps1"
Invoke-WebRequest -UseBasicParsing -ErrorAction Stop -Uri "https://github.com/ArionMiles/expensor/releases/latest/download/install.ps1" -OutFile $installer
```

Review the downloaded script, then run it and start Expensor.

```powershell
Unblock-File -LiteralPath $installer
powershell.exe -NoProfile -ExecutionPolicy RemoteSigned -File $installer
if ($LASTEXITCODE -ne 0) { throw "Expensor installation failed." }

$expensor = Join-Path $env:LOCALAPPDATA "Expensor\bin\expensor.exe"
& $expensor init
if ($LASTEXITCODE -ne 0) { throw "Expensor initialization failed." }
& $expensor
```

### Linux and macOS (without Homebrew)

Release archives support Linux and macOS on amd64 and arm64. The installer verifies the archive checksum and does not replace an existing key or configuration file.

```bash
VERSION=v0.2.6
curl -fsSLO "https://github.com/ArionMiles/expensor/releases/download/$VERSION/install.sh"
EXPENSOR_VERSION="$VERSION" sh install.sh
~/.local/bin/expensor
```

Replace the version with the required release. The installer creates configuration under `${XDG_CONFIG_HOME:-$HOME/.config}/expensor`. Every release also includes a checksum manifest for manual verification.

### Docker Compose

The default deployment starts one Expensor service with a persistent SQLite database.

```bash
# Download the Docker Compose file
curl -LO https://raw.githubusercontent.com/ArionMiles/expensor/refs/heads/main/deploy/docker-compose.yml

# Start the services
docker compose up -d
```

Open `http://localhost:8080` and follow the onboarding wizard.

This starts the UI and API on port `8080`. The `expensor_data` volume stores the SQLite database and the automatically generated encryption key.

#### With PostgreSQL

Use the explicit PostgreSQL Compose file when you need a separate database service:

```bash
curl -LO https://raw.githubusercontent.com/ArionMiles/expensor/refs/heads/main/deploy/docker-compose.postgres.yml
docker compose -f docker-compose.postgres.yml up -d
```

The `postgres_data` volume stores the database. The `expensor_config` volume stores the automatically generated encryption key. Set `EXPENSOR_POSTGRES_PASSWORD` before the first start to replace the local default password.

#### Encryption Secret

Expensor creates `secret.key` on first startup and reuses it for reader credentials, OAuth tokens, and AI provider credentials. The Docker image stores it at `/app/data/expensor/secret.key`. With plain `docker run`, mount a persistent volume at `/app/data` and set `EXPENSOR_SQLITE_PATH=/app/data/expensor/expensor.db` if you use SQLite. Back up the key and restore it with the database.

If an existing installation used `EXPENSOR_SECRET_KEY`, keep the original value in `.env` next to the Compose file. Native installations can also reference an existing key file through `EXPENSOR_SECRET_KEY_FILE`. All Expensor instances sharing one PostgreSQL database must use the same key. If the original key is lost, upload the provider credentials again and reauthorize OAuth connections.

Open [http://localhost:8080](http://localhost:8080) and follow the onboarding wizard. To upgrade, stop Expensor and rerun the installer. To start it again, run the installed executable.

You can also download the script with `curl.exe --fail --location --output $installer "https://github.com/ArionMiles/expensor/releases/latest/download/install.ps1"`. The bare `curl` command is an alias for `Invoke-WebRequest` in Windows PowerShell 5.1. [Microsoft’s curl documentation](https://learn.microsoft.com/en-us/windows/curl/)

### SQLite Data And Backups

Native installations use these default database paths:

- Linux: `${XDG_DATA_HOME:-$HOME/.local/share}/expensor/expensor.db`
- macOS: `$HOME/Library/Application Support/Expensor/expensor.db`
- Windows: `%LOCALAPPDATA%\Expensor\expensor.db`

The default native configuration and `secret.key` live in `${XDG_CONFIG_HOME:-$HOME/.config}/expensor` on Linux and macOS, and `%LOCALAPPDATA%\Expensor` on Windows.

Set `EXPENSOR_SQLITE_PATH` to use a different path. Stop Expensor before you copy the database, `-wal`, and `-shm` files for a backup. Back up the encryption key with the database.

SQLite is suitable for one Expensor process. Use PostgreSQL when several application processes must share one database or when external database operations are required.

## Provider specific notes

### Thunderbird

For Thunderbird, mount your profile directory read-only and set `THUNDERBIRD_DATA_DIR` to the mount point if discovery needs a hint:

```yaml
services:
  expensor:
    environment:
      THUNDERBIRD_DATA_DIR: /thunderbird-profile
    volumes:
      - /path/to/Thunderbird/Profiles/your.profile:/thunderbird-profile:ro
```

The onboarding wizard can then discover the mounted profile and save the selected profile and mailboxes.

## Features

- Gmail API and Thunderbird MBOX readers
- Web onboarding for reader selection, credentials upload, OAuth, and reader config
- SQLite storage by default, with PostgreSQL as an explicit option
- Dashboard summaries, charts, heatmaps, and transaction drill-downs
- Transaction search, filters, labeling, muting, and edit flows
- Predefined extraction rules plus user-managed rules in the UI
- Backup/restore, diagnostics, OpenAPI contract checks, component tests, and Playwright smoke coverage

## How It Works

1. Open the web UI and complete onboarding.
2. Start the daemon from the UI.
3. Expensor polls Gmail or Thunderbird on the configured interval.
4. Messages are matched against predefined and user-managed rules.
5. Regex extractors derive amount, currency, merchant, date, and source.
6. Transactions and processing state are written to the selected database.
7. The UI reads from the API for dashboard, transaction, settings, labels, and rules workflows.

## Architecture

```mermaid
flowchart LR
    subgraph Sources["Email Sources"]
        Gmail([Gmail API])
        TB([Thunderbird MBOX])
    end

    subgraph Daemon
        direction TB
        Reader[Reader Plugin] --> Runner[Daemon Runner] --> Writer[Store]
    end

    subgraph App["Expensor :8080"]
        direction TB
        API[REST API] --- Static[Static Assets]
    end

    Gmail --> Reader
    TB --> Reader
    Writer --> DB[(SQLite or PostgreSQL)]
    DB <--> API
    DB -. runtime state .-> Runner
    Static --> UI[Web UI]
    UI -- /api/* --> API
```

## Configuration

Most setup happens in the web UI. Environment variables are only needed for deployment wiring and a few runtime defaults.

| Variable                               | Use                                                                                                                                   |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `BASE_URL`                             | Public URL used for OAuth redirects. Set this if Expensor is not reached at `http://localhost:8080`.                                  |
| `FRONTEND_URL`                         | Post-auth redirect target. Usually leave unset unless running the Vite dev server separately.                                         |
| `EXPENSOR_DB_BACKEND`                  | Database backend: `sqlite` or `postgres`. Empty values use SQLite.                                                                    |
| `EXPENSOR_SQLITE_PATH`                 | SQLite database path. Empty values use the platform data directory.                                                                   |
| `EXPENSOR_SQLITE_BUSY_TIMEOUT`         | SQLite lock wait timeout. Defaults to `5s`.                                                                                           |
| `POSTGRES_HOST`                        | PostgreSQL host. Required outside the bundled Compose setup.                                                                          |
| `POSTGRES_DB`                          | PostgreSQL database name.                                                                                                             |
| `POSTGRES_USER`                        | PostgreSQL user.                                                                                                                      |
| `POSTGRES_PASSWORD`                    | PostgreSQL password.                                                                                                                  |
| `POSTGRES_PORT`                        | PostgreSQL port. Defaults to `5432`.                                                                                                  |
| `POSTGRES_SSLMODE`                     | PostgreSQL SSL mode. Defaults to `disable`.                                                                                           |
| `EXPENSOR_SECRET_KEY`                  | Optional base64-encoded 32-byte key. When neither key setting is supplied, Expensor creates and reuses `secret.key` in its configuration directory. |
| `EXPENSOR_SECRET_KEY_FILE`             | Optional path to an existing file containing the base64-encoded encryption key. Use one key setting at a time.                     |
| `LOG_LEVEL`                            | Minimum log level: `DEBUG`, `INFO`, `WARN`, or `ERROR`. Defaults to `INFO`.                                                           |
| `LOG_JSON`                             | Set to `true` for structured JSON logs. Defaults to `false`.                                                                          |
| `EXPENSOR_OBSERVABILITY_ENABLED`       | Enable OpenTelemetry traces and metrics. Defaults to `false`.                                                                         |
| `EXPENSOR_OBSERVABILITY_EXPORTER`      | Telemetry exporter. Supported values are `none` and `otlp`.                                                                           |
| `EXPENSOR_OBSERVABILITY_OTLP_ENDPOINT` | OTLP gRPC collector endpoint.                                                                                                         |
| `EXPENSOR_OBSERVABILITY_OTLP_INSECURE` | Set to `true` for an insecure OTLP gRPC connection.                                                                                   |

## Releases

| Channel | Image                                   | Updated                  |
| ------- | --------------------------------------- | ------------------------ |
| Stable  | `ghcr.io/arionmiles/expensor:<version>` | On git tag push          |
| Tip     | `ghcr.io/arionmiles/expensor:tip`       | On every merge to `main` |

Tip builds are also published with a pinnable tag: `ghcr.io/arionmiles/expensor:tip-<sha7>`.

Stable releases include native archives for Linux, macOS, and Windows, SHA-256 checksums, and `install.sh` and `install.ps1`. See [Releases](https://github.com/ArionMiles/expensor/releases).

The release workflow publishes the latest stable macOS formula to [ArionMiles/homebrew-tap](https://github.com/ArionMiles/homebrew-tap). Set the `TAP_GITHUB_TOKEN` Actions secret in Expensor to a fine-grained token with **Contents: Read and write** access to the tap repository.

## Contributing

Repository structure, local development commands, testing guidance, internationalization notes, and contribution workflow live in [CONTRIBUTING.md](.github/CONTRIBUTING.md).

## Third-Party Notices

The Gmail and Thunderbird icons used in this project are trademarks of their respective owners, Google LLC and MZLA Technologies Corporation. They are used solely to identify the services Expensor integrates with. See [NOTICE](NOTICE) for full attribution.

## AI Usage

We use LLM-assisted coding tools across parts of this codebase. Nothing ships that a maintainer has not read and understood: every change goes through a pull request, is reviewed and tested, and has a human who can answer for it. "The AI wrote that" is not an answer any of us would accept from ourselves.
