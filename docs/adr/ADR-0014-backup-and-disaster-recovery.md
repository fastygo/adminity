# ADR-0014: Per-Tenant Scheduled Backups and Config-Driven Disaster Recovery

- Status: Accepted
- Date: 2027-01-01

## Context

An independent production audit identified two data-recovery defects:

1. **Installation disaster backup (`adminity:disaster-backup`)** previously scanned only three fixed filenames inside `ADMINITY_DATA` (`adminity.db`, `panel.db`, `auth.db`) and silently skipped missing files. When `ADMINITY_DSN` pointed outside `ADMINITY_DATA` (for example `sqlite:///var/lib/crm/crm-company.db`), the main database was omitted while both backup and restore reported success. `tenants.json` was also omitted, and PostgreSQL DSNs were not explicitly rejected.
2. **Scheduled backups and retention** previously ran with a plain background context, causing `Panel.CreateBackup` to create a single JSON archive under `tenant=default` containing every tenant's datasets, and retention pruning only ran for `default`.

## Decision

### 1. Per-tenant scheduled backups and per-tenant retention

- `panel.Tenancy` exposes `All func(ctx context.Context) []Tenant` so background jobs enumerate all configured tenants without an interactive session.
- `Panel.WithTenant(ctx, tenant)` attaches the full tenant scope (tenant ID, allowed datasets, and column-isolation metadata) to background contexts.
- `Panel.CreateTenantBackups(ctx, kind)` and `Panel.StartBackupScheduler` back up every configured tenant independently in its own context. When tenancy is disabled, they back up `default`.
- `PruneAllTenantBackups` and `Panel.PruneBackups` apply retention limits (`ADMINITY_BACKUP_RETENTION_DAYS`, `ADMINITY_BACKUP_RETENTION_COUNT`) independently per tenant.
- Each tenant backup JSON contains only that tenant's datasets, panel metadata, and uploaded media blobs; cross-tenant restore is refused.

### 2. Config-driven SQLite installation disaster backup (manifest v2)

- `CreateDisasterBackup` derives the three required database roles (`core`, `meta`, `auth`) from the active configuration (`ADMINITY_DSN`, `ADMINITY_META_DSN`, `ADMINITY_AUTH_DSN`).
- Identical SQLite paths across roles are deduplicated into a single online `VACUUM INTO` snapshot with all covered roles recorded in `manifest.json`.
- Missing required SQLite databases fail immediately; no required database is ever silently skipped.
- Non-SQLite DSNs (PostgreSQL, MySQL/MariaDB) and in-memory SQLite DSNs fail with a clear error pointing PostgreSQL operators to `docs/disaster-recovery-postgres.md`.
- Installation configuration files (`tenants.json`, `auth.config.json`) are included in the archive with `sourcePath` and `targetRel` metadata. `.app_key` remains excluded by default (`--include-key` opts in).
- `RestoreDisasterBackup` verifies manifest version 2, SHA-256 checksums, SQLite `PRAGMA integrity_check`, and that all three required roles (`core`, `meta`, `auth`) are covered before atomically swapping files to their configured destinations with rollback on any error.

### 3. PostgreSQL disaster recovery

- PostgreSQL installations use native `pg_dump --format=custom` / `pg_restore --exit-on-error` as documented in `docs/disaster-recovery-postgres.md` and verified in CI.

## Consequences

- Restoring a single tenant from a scheduled JSON backup never leaks or mutates another tenant's records or attachments.
- Custom SQLite DSN layouts and multi-tenant `tenants.json` installations are backed up and restored completely, and unsupported configurations fail loudly instead of producing partial archives.
- CI runs `scripts/check-backups.sh` (SQLite default + custom DSN + live minute-boundary multi-tenant scheduler) and a PostgreSQL `pg_dump`/`pg_restore` verification step on every push.
