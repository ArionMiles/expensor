---
title: Data and backups
description: Locate your SQLite data and preserve your encryption key when backing up or restoring Expensor.
---

## SQLite data

Expensor uses SQLite by default. Native installations use the following database paths.

| Platform | Default database path |
| --- | --- |
| Linux | `${XDG_DATA_HOME:-$HOME/.local/share}/expensor/expensor.db` |
| macOS | `~/Library/Application Support/Expensor/expensor.db` |
| Windows | `%LOCALAPPDATA%\Expensor\expensor.db` |

Set `EXPENSOR_SQLITE_PATH` to use a different file. With the default Docker Compose deployment, the `expensor_data` volume persists the SQLite database and the encryption key. For plain `docker run`, mount a persistent volume at `/app/data` and set `EXPENSOR_SQLITE_PATH=/app/data/expensor/expensor.db`.

SQLite is suitable for one Expensor process. Use PostgreSQL when multiple Expensor processes must share a database or you need external database operations. In the PostgreSQL Compose deployment, `postgres_data` stores the database and `expensor_config` stores the automatically generated encryption key.

## Encryption key

Expensor uses an encryption key for email reader credentials, OAuth tokens, and AI provider credentials. By default it creates `secret.key` on first startup and reuses it. The key lives beside `config.toml`, normally in `${XDG_CONFIG_HOME:-$HOME/.config}/expensor` on Linux and macOS, `%LOCALAPPDATA%\Expensor` on Windows, or `/app/data/expensor` in the Docker image.

If your deployment already uses `EXPENSOR_SECRET_KEY`, preserve its value when changing Compose settings. You can also reference an existing key file through `EXPENSOR_SECRET_KEY_FILE`. All Expensor instances that share one PostgreSQL database must use the same key.

Back up the key with the database and restore them together. If you lose the original key, upload the affected provider credentials again and reauthorize OAuth connections.

## Back up and restore

For a manual SQLite backup, stop Expensor before copying the database file and any associated `-wal` and `-shm` files. Include the configuration file and encryption key in your backup. Preserve the SQLite files together when restoring the database while Expensor is stopped.

For PostgreSQL, use your database's backup and restore process and preserve the Expensor encryption key separately with that backup.
