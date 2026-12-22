---
title: Quick Start
description: Install Expensor on macOS, Windows, or Linux, or run it with Docker Compose.
---

Expensor turns expense emails from Gmail or Thunderbird into transactions. Choose an installation method below, then open the web UI to connect your email source. Expensor uses SQLite by default.

## macOS with Homebrew

```bash
brew tap arionmiles/tap
brew trust --formula arionmiles/tap/expensor
brew install arionmiles/tap/expensor
expensor init
expensor
```

To upgrade, run `brew upgrade arionmiles/tap/expensor` and restart Expensor.

## Windows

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

To upgrade, stop Expensor, rerun the installer, and start the installed executable again.

You can also download the script with `curl.exe --fail --location --output $installer "https://github.com/ArionMiles/expensor/releases/latest/download/install.ps1"`. The bare `curl` command is an alias for `Invoke-WebRequest` in Windows PowerShell 5.1. [Microsoft’s curl documentation](https://learn.microsoft.com/en-us/windows/curl/)

## Linux and macOS without Homebrew

Release archives support Linux and macOS on amd64 and arm64. The installer verifies the archive checksum and preserves existing keys and configuration files.

```bash
VERSION=v0.2.6
curl -fsSLO "https://github.com/ArionMiles/expensor/releases/download/$VERSION/install.sh"
EXPENSOR_VERSION="$VERSION" sh install.sh
~/.local/bin/expensor
```

Replace the example version with the one you want to install. The installer creates configuration under `${XDG_CONFIG_HOME:-$HOME/.config}/expensor`. Each release includes a checksum manifest for manual verification. [Expensor releases](https://github.com/ArionMiles/expensor/releases)

## Docker Compose

The default deployment starts one Expensor service and stores the SQLite database in the `expensor_data` volume.

```bash
curl -LO https://raw.githubusercontent.com/ArionMiles/expensor/refs/heads/main/deploy/docker-compose.yml
docker compose up -d
```

### With PostgreSQL

Use the PostgreSQL Compose file when you need a separate database service. Set `EXPENSOR_POSTGRES_PASSWORD` before the first start to set your own database password.

```bash
curl -LO https://raw.githubusercontent.com/ArionMiles/expensor/refs/heads/main/deploy/docker-compose.postgres.yml
docker compose -f docker-compose.postgres.yml up -d
```

## Connect your email source

Open [http://localhost:8080](http://localhost:8080), follow the onboarding wizard, and connect Gmail or Thunderbird. Then start scanning from the web UI.

See the [email provider guide](/providers) for Thunderbird in Docker and the [configuration reference](/configuration) for deployment settings.
