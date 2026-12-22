<h1 align="center">
  <img src="frontend/public/brand/expensor-logo.svg" alt="Expensor" width="425">
</h1>

<p align="center">
  Email-driven personal finance tracking with a private SQLite database by default.
</p>

<p align="center">
  <a href="#quick-start">Quick Start</a> ·
  <a href="https://expensor.kanishk.io/">Documentation</a> ·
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

```bash
VERSION=v0.2.6
curl -fsSLO "https://github.com/ArionMiles/expensor/releases/download/$VERSION/install.sh"
EXPENSOR_VERSION="$VERSION" sh install.sh
~/.local/bin/expensor
```

Replace the example version with the [release](https://github.com/ArionMiles/expensor/releases) you want to install.

### Docker Compose

The default deployment starts one Expensor service with a persistent SQLite database.

```bash
# Download the Docker Compose file
curl -LO https://raw.githubusercontent.com/ArionMiles/expensor/refs/heads/main/deploy/docker-compose.yml

# Start the services
docker compose up -d
```

See the [PostgreSQL setup](docs/quick-start.md#with-postgresql) if you need a separate database service.

After installing with any method, open [http://localhost:8080](http://localhost:8080) and follow the onboarding wizard to connect Gmail or Thunderbird.

## Documentation

Visit the [Expensor documentation site](https://expensor.kanishk.io/) or browse the guides in this repository.

- [Quick Start](docs/quick-start.md) covers installation, upgrades, and onboarding.
- [Email providers](docs/providers.md) covers Gmail and Thunderbird setup.
- [Configuration](docs/configuration.md) covers deployment settings and environment variables.
- [Data and backups](docs/data-and-backups.md) covers database paths, backups, and encryption keys.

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
