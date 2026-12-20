# Database migrations

SQLite file `%APPDATA%\NVRViewer\nvr.db`. Migrations live in
`internal/store/store.go`, are applied in order inside a transaction, and
are recorded in `schema_version`. Rules: only add tables/columns with
defaults; never drop or rename; an older build opening a newer database
skips unknown versions and ignores new tables.

| v | Change |
|---|---|
| 1 | devices, cameras, groups, layouts |
| 2 | devices.tls_pin (TLS trust on first use) |
| 3 | users, audit |
| 4 | health_reports, settings |
| 5 | schedule_backups |
| 6 | events |
| 7 | connection_profiles (SCM). Backfill done in Go at start-up and on device save (`scm.Repo.EnsureDefaults` / `SyncDevice`), one `origin='device'` profile per device. |

Rollback: install the previous release; the database keeps working (new
tables are ignored). Encrypted backups record the schema version and are
refused by an older build if newer than it understands.
