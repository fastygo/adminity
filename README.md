# Adminity

Adminity is a schema-driven admin panel for [fastygo/crm](https://github.com/fastygo/crm), built on [Laravel Go](https://go.laravel.com) v0.7.0 and [fastygo/server](https://github.com/fastygo/server). It aims for the product capabilities of Tungsten, with lists, forms and detail pages generated at runtime from Entity v3 schemas. The UI is Svelte 5 with UI8Kit primitives.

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
./adminity serve
```

The installer creates the CRM demo datasets. Every start, in production and development, mounts CRM on existing compatible datasets.

**There is no production sign-in until Authfly is connected.** Only the development login provider exists. In production, the server starts and logs a warning, and sign-in requests return HTTP 403. `adminity:make-user` assigns a role to a user but does not enable sign-in ([ADR-0004](docs/adr/ADR-0004-auth-port.md)).

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `ADMINITY_ENV` / `APP_ENV` | `production` | `dev`, `development` or `local` enables the development login and demo data |
| `ADMINITY_DATA` | `data` | Directory for databases, panel store, uploads and backups |
| `ADMINITY_DSN` | `sqlite://<data>/adminity.db` | Core database DSN |
| `ADMINITY_META_DSN` | follows `ADMINITY_DSN` | Panel metadata DSN. By default a PostgreSQL `ADMINITY_DSN` stores metadata in the same database (`panel_` tables; tables created earlier as `adminity_panel_` are renamed on open), and SQLite keeps `<data>/panel.db`. Supported engines: SQLite and PostgreSQL |
| `ADMINITY_DEMO` | `1` | Seed the CRM demo in development mode |
| `ADMINITY_PATH` | `/admin` | Panel mount path; nested paths such as `/a/b/admin` are supported |
| `ADMINITY_BRAND` | `Adminity` | Brand name |
| ADMINITY_INTAKE_RETENTION | 30d | How long un-promoted intake keeps personal data (7d, 72h, or 0 to disable). Overrides CRM_INTAKE_RETENTION. Promoted intake and permanently erased contacts are scrubbed immediately, including outbox and idempotency copies |
| ADMINITY_INTAKE_RETENTION_INTERVAL | 1h | Interval of the intake retention sweep; a sweep also runs at startup |
| ADMINITY_PII_UNFLAG | empty | Comma-separated dataset.collection.field entries approved for removing pii at startup. Without approval, startup fails if a stored PII field is no longer PII in the CRM EntityModel |
| ADMINITY_PII_UNFLAG_FILE | <data>/pii-unflag.txt | Migration file approving the same removals, one entry per line |

## Console

- `adminity:install`: create the data directory, databases and CRM demo datasets.
- `adminity:make-user`: assign a panel role to a user (does not create sign-in credentials).
- `adminity:backup`: write a backup of every dataset.

## Development

```sh
bun install       # links @fastygo/core-tokens, -icons, -fonts, -specs, -ui and -panel from the pinned core commit
bun run check:ui
bun run test:ui
bun run build:ui  # builds the panel from fastygo/core and copies it to cmd/adminity/dist
go test ./...
```

See [AGENTS.md](AGENTS.md), the ADRs in [docs/adr/](docs/adr/), [docs/slo.md](docs/slo.md) and the parity matrix [docs/parity-tungsten.md](docs/parity-tungsten.md).

The design system lives in fastygo/core: tokens in `@fastygo/core-tokens`, skins Sky, Minimal and Grafite in `@fastygo/core-tokens/skins/`, and Iconoir solid icons in `@fastygo/core-icons` ([ADR-0005](docs/adr/ADR-0005-skins-and-theme.md)). Specs live only in fastygo/core; Adminity keeps only `design/modules/<module>/` and an optional starter skin.

On start, uploads stored as files by earlier versions (`<data>/uploads/<digest>`) are migrated into the fastygo/server media store (fastygo/core ADR-0002). The old files and the meta `uploads` table are kept as a backup.

## Benchmark

```sh
go test github.com/fastygo/core/panel -bench . -benchtime=1s
```

## Acknowledgements

- [Tungsten](https://github.com/tungstengo/tungsten) (MIT) for the admin panel this project matches in capabilities and user experience.
- [Iconoir](https://iconoir.com/) (MIT) for the solid icon set.
- [UI8Kit](https://github.com/ui8kit) for the component primitives and codegen engine.
