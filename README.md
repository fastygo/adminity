# Adminity

Adminity is a schema-driven admin panel for [fastygo/crm](https://github.com/fastygo/crm), built on [Laravel Go](https://go.laravel.com) v0.7.0 and [fastygo/server](https://github.com/fastygo/server). It aims for the product capabilities of the reference admin panel, with lists, forms and detail pages generated at runtime from Entity v3 schemas. The UI is Svelte 5 with UI8Kit primitives.

The admin core and the design system live in [fastygo/core](https://github.com/fastygo/core). Adminity is the starter: it depends on a pinned fastygo/core commit, wires the CRM module, and embeds the panel built from core.

## Quick start

```sh
bun install
bun run build:ui
go build -o adminity ./cmd/adminity
ADMINITY_ENV=dev ./adminity serve
```

Open http://localhost:8000/admin/ and sign in with `admin` / `admin@123`. The test login works only when `ADMINITY_ENV` (or `APP_ENV`) is `dev`, `development` or `local`. Production is the default and disables it.

## Production

```sh
./adminity adminity:install
./adminity adminity:make-user --email admin@example.com --password 'change-this-password' --role admin
./adminity serve
```

By default in production (`ADMINITY_ENV=production`, `ADMINITY_DEMO` unset or `0`), `adminity:install` creates the empty CRM dataset (`sales`, or all datasets declared in `tenants.json`) and mounts the CRM module without seeding demo contacts or deals. Pass `--demo` (or set `ADMINITY_DEMO=1`) only when you explicitly want sample demo data. Every start, in production and development, mounts CRM on existing compatible datasets.

`adminity:make-user` creates or updates a local user account (password hash + panel role) so you can sign in immediately at `/admin/`. Outgoing mail (such as password-reset links) uses the built-in `log` mail transport by default and writes messages to `ADMINITY_MAIL_LOG` (default `<data>/mail.log`); configure a real mail transport before relying on email delivery in production.


## Applications built from one `fastygo/core`

All four binaries share one pinned `fastygo/core` version and require zero changes to `fastygo/core`:

| App | Binary | Module & Manifest | Demo Seed | Browser Smoke |
| --- | --- | --- | --- | --- |
| Sales CRM | `./cmd/adminity` | `internal/app/crm_module.go`, `design/modules/crm/manifest.json` | `adminity:install --demo` | `bun run test:browser` |
| Client Cabinet (Support Tickets) | `./cmd/cabinet` | `internal/modules/cabinet`, `design/modules/cabinet/manifest.json` | `cabinet:install --demo` | `bun run test:browser:cabinet` |
| Project / Task Manager | `./cmd/tasks` | `internal/modules/tasks`, `design/modules/tasks/manifest.json` | `tasks:install --demo` | `bun run test:browser:tasks` |
| Empty Starter (Auth/Roles/Media/Backups) | `./cmd/starter` | none (`Modules: nil`) | — | `bun run test:browser:starter` |

Run `bun run bundle:check` to enforce the pinned core's 600 KB (614,400 bytes) initial JavaScript and CSS budget for all four embedded applications. CI rebuilds all four applications before running this check.

Example — running Client Cabinet or Project/Task Manager in production mode:

```sh
# Client Cabinet (Support Tickets)
bun run build:cabinet
go build -o cabinet ./cmd/cabinet
./cabinet cabinet:install                 # add --demo or ADMINITY_DEMO=1 for sample tickets
./cabinet cabinet:make-user --email admin@example.com --password 'change-this' --role admin
./cabinet serve

# Project / Task Manager
bun run build:tasks
go build -o tasks ./cmd/tasks
./tasks tasks:install                     # add --demo or ADMINITY_DEMO=1 for sample projects/tasks
./tasks tasks:make-user --email admin@example.com --password 'change-this' --role admin
./tasks serve
```

## Backup and restore

Create a backup from the panel (Plugins → Backups) or via CLI (`./adminity adminity:backup`). Backups are self-describing JSON files written to `<data>/backups/` with a SHA-256 checksum that detects file corruption, not tampering (HMAC signing is a follow-up after the tag), all active-tenant datasets, panel metadata (roles, users, settings, views, notifications, activity), and uploaded media files.

To restore on a fresh installation:

1. Run `./adminity adminity:install` and `./adminity adminity:make-user ...` on the new server.
2. Copy the backup `.json` file into `<data>/backups/` on the new server.
3. Start `./adminity serve`, open Plugins → Backups (or call `GET /admin/api/plugins/backups`), and restore the backup.

## Multi-tenancy in production

To run multiple isolated organizations in production, place a `tenants.json` file in `ADMINITY_DATA` (or point `ADMINITY_TENANTS_CONFIG` to it) before running `adminity:install` and `serve`:

```json
{
  "label": "Organization",
  "tenants": [
    { "id": "org-a", "name": "Org A", "datasets": ["sales_org_a"] },
    { "id": "org-b", "name": "Org B", "datasets": ["sales_org_b"] }
  ],
  "memberships": {
    "alice": ["org-a"],
    "bob": ["org-b"],
    "ops@example.com": ["org-a", "org-b"]
  }
}
```

Memberships match by username or email (case-insensitive). Users without a membership entry are denied access (HTTP 403). Each organization is isolated across datasets, uploads, settings, imports, and backups.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `ADMINITY_ENV` / `APP_ENV` | `production` | `dev`, `development` or `local` enables the development login and demo data |
| `ADMINITY_DATA` | `data` | Directory for databases, panel store, uploads and backups |
| `ADMINITY_DSN` | `sqlite://<data>/adminity.db` | Core database DSN |
| `ADMINITY_META_DSN` | follows `ADMINITY_DSN` | Panel metadata DSN. By default a PostgreSQL `ADMINITY_DSN` stores metadata in the same database (`panel_` tables; tables created earlier as `adminity_panel_` are renamed on open), and SQLite keeps `<data>/panel.db`. Supported engines: SQLite and PostgreSQL |
| `ADMINITY_DEMO` | `1` in dev, `0` in production | Seed sample CRM demo records (`adminity:install --demo` or `ADMINITY_DEMO=1`) |
| `ADMINITY_TENANTS_CONFIG` | `<data>/tenants.json` | Optional JSON file defining production organizations and per-user tenant memberships |
| `ADMINITY_MAIL_LOG` | `<data>/mail.log` | Log file path for the default `log` mail transport |
| `ADMINITY_PATH` | `/admin` | Panel mount path; nested paths such as `/a/b/admin` are supported |
| `ADMINITY_BRAND` | `Adminity` | Brand name |
| `ADMINITY_MAX_REQUEST_BYTES` | `1MB` (1 MiB) | Maximum body of panel API, module and MCP requests. Bytes, or a size with a KB, MB or GB suffix. Media uploads keep their own upload limit |
| `ADMINITY_MAX_SNAPSHOT_BYTES` | `256MB` (256 MiB) | Maximum body of CSV imports |
| `ADMINITY_MAX_SNAPSHOT_IMPORTS` | `1` | Maximum number of CSV imports running at the same time. Another import is rejected with HTTP 503, `Retry-After: 1` and `snapshot_import_busy` |
| `ADMINITY_SNAPSHOT_EXPORT_WAIT` | `5s` | How long a snapshot export may wait for a slot in fastygo/server. The panel does not mount that endpoint; startup still rejects a negative or invalid value |
| `ADMINITY_REQUEST_BODY_IDLE_TIMEOUT` | `10s` | Maximum stall while reading an ordinary request body. Applies to streamed request bodies; a stalled body gets HTTP 408 |
| `ADMINITY_REQUEST_BODY_WINDOW` | `20s` | Window used to check minimum throughput of an ordinary request body |
| `ADMINITY_REQUEST_BODY_MIN_BYTES` | `128KB` (128 KiB) | Minimum bytes required in each complete ordinary-body window |
| `ADMINITY_SNAPSHOT_IMPORT_IDLE_TIMEOUT` | `30s` | Maximum stall while reading a large import body |
| `ADMINITY_SNAPSHOT_IMPORT_WINDOW` | `40s` | Window used to check minimum throughput of a large import |
| `ADMINITY_SNAPSHOT_IMPORT_MIN_BYTES` | `256KB` (256 KiB) | Minimum bytes required in each complete large-import window |
| `GOMEMLIMIT` | unset | Go soft memory limit. When unset on Linux, startup sets it to about 90% of the cgroup v2 memory limit (the Incus container limit) and logs the chosen value; it does nothing when the cgroup has no limit |
| CRM_INTAKE_RETENTION | 30d | Single retention setting for un-promoted intake, read by the CRM module (7d, 72h, or 0 to disable). Adminity passes the environment through to CRM. The former ADMINITY_INTAKE_RETENTION is removed; startup fails if it is set. Promoted intake and permanently erased contacts are scrubbed immediately, including outbox and idempotency copies |
| ADMINITY_INTAKE_RETENTION_INTERVAL | 1h | Interval of the intake retention sweep; a sweep also runs at startup |
| ADMINITY_PII_UNFLAG | empty | Fallback used only when no migration file exists. Comma-separated specific collection.field entries, such as contacts.phone. Each approval is one-time |
| ADMINITY_PII_UNFLAG_FILE | <data>/pii-unflag.txt | Primary path for one-time approvals to remove pii flags. A migration file with one collection.field entry per line, such as contacts.phone. See Removing PII flags |

## Caddy in front

When Caddy terminates client connections, set `read_header`, `read_body` and `idle` timeouts, and limit request bodies.

Use a moderate global `read_body` timeout and `request_body` `max_size` of 1 MiB. Put snapshot and import endpoints in a separate route block with `max_size` 256 MiB and no hard total read time. Slow clients on those routes are cut by the server progress deadlines, so an honest large import is not cut by a proxy total-read timeout.

## Social sign-in

Social sign-in is disabled unless `auth.config.json` or a tenant's saved auth constructor configuration configures providers. Copy `auth.config.example.json` to `auth.config.json` in the working directory or in `ADMINITY_DATA`, or set `ADMINITY_AUTH_CONFIG` to the file's path. The working-directory file takes precedence over the data-directory file. Restart the server after changing the configuration.

Each provider names environment variables in `clientIdEnv` and `clientSecretEnv`; the credentials themselves are read only from those variables. Supported kinds are `builtin` (Google, GitHub and Microsoft) and `oidc` (a custom OAuth2 provider with explicit endpoints). The default callback is `/auth/<provider>/callback`; set `redirectUrl` to use another URL.

Social sign-in never creates users. By default it never links accounts by email; a tenant administrator can enable `social.linkByVerifiedEmail` only by saving that tenant's auth constructor configuration. Users are created by an administrator or with `adminity:make-user`. A user signs in with a password and connects a provider under Connected accounts on the profile page, after confirming the password. Two-factor authentication still applies to social sign-in.

### Per-tenant social sign-in

Each tenant's saved auth constructor configuration selects its social.providers and social.linkByVerifiedEmail. A tenant without a saved configuration uses the static providers from auth.config.json and never links accounts by email (linkByVerifiedEmail: false). Tenants can enable linking by verified email only in their own saved constructor configuration.

Social callbacks are bound to the tenant resolved by the panel (Hooks.TenantFor), even when several tenants share one Host. A callback in another tenant is rejected with social_invalid_state. Leave redirectUrl empty to use /auth/{provider}/callback, or set it to {prefix}/api/auth/social/{provider}/callback. Both routes serve every provider without a restart. Other custom callback paths are mounted when the application starts; tenant configurations cannot use reserved panel API paths.

At startup, the application registers the static custom OIDC providers together with the custom OIDC providers saved by all tenants. Laravel Go v0.7.0 registers custom providers only at startup, so adding a custom OIDC provider or changing its endpoints, issuer or scopes requires a restart. The auth constructor shows a warning for these providers, and they stay hidden until the restart. Google, GitHub and Microsoft, as well as changes to credentials or the standard callback routes of a registered provider, apply immediately. Static providers take precedence, followed by tenant providers in tenant ID order. If two custom OIDC providers have the same name but different endpoints, only the first is registered; use distinct names for such tenants. A tenant-only custom provider with missing credentials is logged and skipped at startup. Hosts that register social providers before creating the panel can load the same set with panel.TenantSocialAuth; after creating the panel, use Panel.Social().

#### Credentials and endpoints of tenant providers
Every social provider, whether configured by the operator in auth.config.json or added in the auth constructor, must use clientIdEnv and clientSecretEnv names that start with FASTYGO_AUTH_SOCIAL_ followed by a name (use uppercase letters, digits or underscores), for example FASTYGO_AUTH_SOCIAL_GOOGLE_CLIENT_ID and FASTYGO_AUTH_SOCIAL_GOOGLE_CLIENT_SECRET. Set only OAuth credentials in variables with this prefix. To separate tenants, the operator can give each tenant distinct variables, for example FASTYGO_AUTH_SOCIAL_ACME_GOOGLE_CLIENT_SECRET; the panel itself enforces the common prefix only.

Custom OIDC authorizeUrl, tokenUrl and userinfoUrl values must be HTTPS URLs without a username or password. In development and test mode only, HTTP is also allowed for localhost, 127.0.0.1 and ::1, so a local fake provider can be used. An operator auth.config.json with an HTTP endpoint is rejected outside development. In development, the constructor export also allows these loopback HTTP endpoints and matches fastygo-auth export --allow-loopback-http; the exported application uses the same option. Without that option, both require HTTPS.

These rules are enforced by github.com/fastygo/auth; the panel enables its loopback HTTP option only in development and test mode. The constructor rejects violations on validation and saving and identifies the invalid field. Previously saved tenant providers that fail any provider validation, including later duplicates of a provider name, are not registered at startup, are ignored at runtime and are omitted from the constructor, while the rest of the saved configuration remains in effect. Credential lookup refuses environment variables outside the allowed namespace.

Breaking change: rename social credential environment variables before upgrading. An operator auth.config.json that still uses an old name, such as AUTHFLY_CLIENT_ID or AUTHFLY_CLIENT_SECRET, is rejected and the application does not start. Create the same credentials under the prefixed names, such as FASTYGO_AUTH_SOCIAL_AUTHFLY_CLIENT_ID and FASTYGO_AUTH_SOCIAL_AUTHFLY_CLIENT_SECRET. Update clientIdEnv and clientSecretEnv in auth.config.json and update the variable names in deployment, CI and test settings. Removed tenant providers must be added again in the auth constructor with the new names. Restart the application, then remove the old environment variables. Embedded hosts that use HTTP loopback providers in development must pass true as the optional last argument to panel.NewSocialAuth and panel.LoadSocialAuth.

Run `bun run test:browser:social` for the Playwright end-to-end test with a fake provider.

## Removing PII flags

At startup, Adminity adds PII flags from the CRM EntityModel to existing sales datasets. If a stored field is PII but the EntityModel no longer marks it as PII, startup fails unless a one-time approval names that field.

The primary way to approve removal is the migration file <data>/pii-unflag.txt, or the file named by ADMINITY_PII_UNFLAG_FILE:

```text
# actor: alice
contacts.phone
```

Only specific collection.field entries are accepted; wildcards and boolean values fail startup. An entry applies to that field in every synchronized sales dataset (sales and sales_eu). The optional actor comment records who approved the change; otherwise the operating system user is recorded. The audit source also records the administrator who confirmed and applied the removal.

If no migration file exists, Adminity falls back to ADMINITY_PII_UNFLAG=contacts.phone. When a migration file exists, this environment variable is ignored.

At startup, approved removals remain pending and the fields stay protected. An administrator applies them under Settings; the server requires a recent password confirmation.

Each approved removal is recorded once in the core database table _entity_meta, with the dataset, field, actor, source and UTC time. Later startups do not repeat or reuse recorded approvals. If the field is marked PII again, the old approval does not remove it again and startup fails.

## Console

- `adminity:install`: create the data directory, databases and initial CRM datasets (add `--demo` or `ADMINITY_DEMO=1` for sample records).
- `adminity:make-user`: create or update a local user account with password and panel role.
- `adminity:backup`: write a backup of every dataset.

## Development

```sh
bun install
bun run check:ui
bun run test:ui
bun run build:ui  # builds the panel from fastygo/core and copies it to cmd/adminity/dist
go test ./...
```

See [AGENTS.md](AGENTS.md), the ADRs in [docs/adr/](docs/adr/), [docs/slo.md](docs/slo.md) and the parity matrix [docs/parity-tungsten.md](docs/parity-tungsten.md).

The design system lives in fastygo/core: tokens in `@fastygo/ui/tokens.css`, skins Sky, Minimal and Grafite in `@fastygo/ui/skins/`, and Iconoir solid icons in `@fastygo/ui/icons` ([ADR-0005](docs/adr/ADR-0005-skins-and-theme.md)). Specs live only in fastygo/core; Adminity keeps only `design/modules/<module>/` and an optional starter skin.

On start, uploads stored as files by earlier versions (`<data>/uploads/<digest>`) are migrated into the fastygo/server media store (fastygo/core ADR-0002). The old files and the meta `uploads` table are kept as a backup.

## Benchmark

```sh
go test github.com/fastygo/core/panel -bench . -benchtime=1s
```

## Schema-first build pipeline

Adminity is a thin app built on [fastygo/core](https://github.com/fastygo/core) ([ADR-0011](docs/adr/ADR-0011-schema-first-svelte-pipeline.md)). It keeps only its schemas, screen specs (`design/modules/crm/`), actions, and `en`/`ru` i18n.

```sh
bun install
bun run build   # export core contract -> generate and validate screens -> Vite bundle -> go:embed single binary
```

Generated screens (`web/generated/`) are created at build time and gitignored. Custom UI logic plugs into specs via a custom-component slot (`{ "custom": "Name", "src": "path/to/Component.svelte", "props": {} }`).

## Acknowledgements

- [Tungsten](https://github.com/tungstengo/tungsten) (MIT) for the admin panel this project uses as a floor for basic admin UX. Parity is a regression net, not a ceiling: AdminitY may differ in its favor, and those differences are recorded as intentional-difference in e2e/parity/DIFFERENCES.md.
- [Iconoir](https://iconoir.com/) (MIT) for the solid icon set.
- [UI8Kit](https://github.com/ui8kit) for the component primitives and codegen engine.


## Mail transport (SMTP)

In development, Adminity uses the `log` transport and writes outgoing emails to `<ADMINITY_DATA>/mail.log` (or `ADMINITY_MAIL_LOG`).

For production delivery, configure SMTP through 12-factor environment variables:

| Variable | Default | Description |
|---|---|---|
| `MAIL_MAILER` | `log` (or `smtp` when `MAIL_HOST` is set) | Mail transport (`smtp` or `log`) |
| `MAIL_HOST` | — | SMTP server hostname |
| `MAIL_PORT` | `587` | SMTP server port (`465` implicit TLS, `587` STARTTLS, `25`/`1025` plain) |
| `MAIL_USERNAME` | — | Optional SMTP AUTH PLAIN username |
| `MAIL_PASSWORD` | — | Optional SMTP AUTH PLAIN password |
| `MAIL_ENCRYPTION` | auto by port | `starttls`, `tls`, or `none` |
| `MAIL_FROM_ADDRESS` | `noreply@localhost` | Default sender address |
| `MAIL_FROM_NAME` | `Adminity` | Default sender display name |

## Automatic backups and retention

Adminity supports both in-process scheduled tenant backups and external cron execution:

- **In-process scheduler:** set `ADMINITY_BACKUP_SCHEDULE="03:00"` (daily UTC `HH:MM`). When multi-tenancy is configured via `tenants.json`, the scheduler creates one isolated JSON backup **per tenant** in that tenant's context.
- **Retention pruning:** set `ADMINITY_BACKUP_RETENTION_DAYS="14"` and/or `ADMINITY_BACKUP_RETENTION_COUNT="30"` to automatically prune expired or excess backups **independently per tenant**.
- **External CLI cron:** run `./adminity adminity:backup` from systemd timers or cron (creates one backup per configured tenant, or `default` when tenancy is disabled).

## Installation disaster backup vs tenant export

Tenant backups (`adminity:backup`, the scheduler, and the panel Backups UI) export **one tenant's** datasets, panel metadata (roles, users, settings, views, notifications, activity), and uploaded media blobs as a portable JSON file. They do **not** include the authentication database (`auth.db`), installation configuration (`tenants.json`, `auth.config.json`), or the application key (`.app_key`).

For full server disaster recovery on **SQLite**, use the dedicated installation commands. They derive the required databases (`core`, `meta`, `auth`) from the active configuration (`ADMINITY_DSN`, `ADMINITY_META_DSN`, `ADMINITY_AUTH_DSN`), deduplicate identical paths, include `tenants.json` and `auth.config.json` when present, record source-to-destination mappings in `manifest.json`, and fail clearly if a required database is missing or an unsupported engine (such as PostgreSQL) is configured:

```sh
# Create a consistent online snapshot (VACUUM INTO + PRAGMA integrity_check + SHA-256 manifest)
# of all configured SQLite databases and installation config. By default .app_key is NOT embedded.
./adminity adminity:disaster-backup --output /backups/adminity-disaster.tar.gz

# Back up .app_key (mode 0600) or APP_KEY separately in a restricted secret store.

# Verify checksums and integrity, then atomically restore onto an empty data directory:
./adminity adminity:disaster-restore \
  --input /backups/adminity-disaster.tar.gz \
  --target /var/lib/adminity \
  --key-file /secrets/adminity.app_key

# To restore a custom external SQLite DSN layout onto a specific target path:
./adminity adminity:disaster-restore \
  --input /backups/adminity-disaster.tar.gz \
  --target /var/lib/adminity/data \
  --dsn sqlite:///var/lib/adminity/storage/crm-company.db \
  --key-file /secrets/adminity.app_key
```

For **PostgreSQL** disaster recovery (`pg_dump` / `pg_restore`), see [docs/disaster-recovery-postgres.md](docs/disaster-recovery-postgres.md) and [ADR-0014](docs/adr/ADR-0014-backup-and-disaster-recovery.md).
