# PostgreSQL Disaster Backup and Restore

`adminity:disaster-backup` and `adminity:disaster-restore` operate on local SQLite file databases only and intentionally fail with an error when `ADMINITY_DSN`, `ADMINITY_META_DSN`, or `ADMINITY_AUTH_DSN` points to PostgreSQL.

For PostgreSQL deployments, use PostgreSQL's native logical backup tools (`pg_dump` and `pg_restore`) together with your installation configuration files and application key.

## What to back up

1. **PostgreSQL database(s):** By default, when `ADMINITY_DSN` is a PostgreSQL URL, AdminitY stores core data (including uploaded media blobs), panel metadata (`panel_*` tables), and auth system tables in that same PostgreSQL database. If you configured separate PostgreSQL databases via `ADMINITY_META_DSN` or `ADMINITY_AUTH_DSN`, dump each distinct database.
2. **Installation configuration files:** `tenants.json` (or `ADMINITY_TENANTS_CONFIG`) and `auth.config.json` (or `ADMINITY_AUTH_CONFIG`), if used.
3. **Application key (stored separately):** `APP_KEY` or `<ADMINITY_DATA>/.app_key` (permissions `0600`) in a restricted secret store.

## Backup procedure

```bash
umask 077
export ADMINITY_DSN="postgres://postgres:postgres@127.0.0.1:5432/adminity?sslmode=require"
BACKUP_DIR="/backups/adminity-$(date -u +%Y%m%d-%H%M%S)"
mkdir -p "$BACKUP_DIR"

# 1. Dump PostgreSQL in custom compressed format (consistent MVCC snapshot).
pg_dump --format=custom --no-owner --no-privileges --exclude-table-data=sessions --file="$BACKUP_DIR/adminity.dump" "$ADMINITY_DSN"

# 2. Verify the dump archive is readable and compute checksum.
pg_restore --list "$BACKUP_DIR/adminity.dump" > "$BACKUP_DIR/adminity.dump.toc"
sha256sum "$BACKUP_DIR/adminity.dump" > "$BACKUP_DIR/SHA256SUMS"

# 3. Copy installation configuration files (NOT .app_key).
for f in tenants.json auth.config.json; do
  if [ -f "$ADMINITY_DATA/$f" ]; then
    cp "$ADMINITY_DATA/$f" "$BACKUP_DIR/$f"
  fi
done
```

## Restore procedure (new database or server)

```bash
umask 077
RESTORE_DSN="postgres://postgres:postgres@127.0.0.1:5432/adminity_restored?sslmode=require"
RESTORE_DATA="/var/lib/adminity-restored"
mkdir -p "$RESTORE_DATA"

# 1. Verify dump checksum before restoring.
(cd "$BACKUP_DIR" && sha256sum -c SHA256SUMS)

# 2. Restore into a fresh empty PostgreSQL database.
pg_restore --clean --if-exists --no-owner --no-privileges --exit-on-error \
  --dbname="$RESTORE_DSN" "$BACKUP_DIR/adminity.dump"

# 3. Required immediately after pg_restore: clear sessions and remember-me tokens.
#    The command takes the single-process lock and refuses while serve is running.
ADMINITY_DATA="$RESTORE_DATA" ADMINITY_DSN="$RESTORE_DSN" ./adminity adminity:auth:reset-sessions

# 4. Restore installation configuration files and .app_key from your secret store.
for f in tenants.json auth.config.json; do
  if [ -f "$BACKUP_DIR/$f" ]; then
    cp "$BACKUP_DIR/$f" "$RESTORE_DATA/$f"
  fi
done
install -m 0600 /path/to/secret-store/.app_key "$RESTORE_DATA/.app_key"

# 5. Start AdminitY against the restored database and verify health + data.
ADMINITY_ENV=production ADMINITY_DEMO=0 \
  ADMINITY_DATA="$RESTORE_DATA" ADMINITY_DSN="$RESTORE_DSN" \
  ./adminity serve
```

## CI verification

The `database (postgres)` CI job executes this `pg_dump --format=custom` -> `pg_restore --exit-on-error` procedure against PostgreSQL 17, starts AdminitY on the restored database, and verifies the panel serves HTTP 200.
