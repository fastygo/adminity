# Adminity

Adminity is a schema-driven admin panel for [fastygo/crm](https://github.com/fastygo/crm), built on [Laravel Go](https://go.laravel.com) v0.7.0 and [fastygo/server](https://github.com/fastygo/server). It aims for the product capabilities of Tungsten, with lists, forms and detail pages generated at runtime from Entity v3 schemas. The UI is Svelte 5 with UI8Kit primitives.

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
| `ADMINITY_META_DSN` | follows `ADMINITY_DSN` | Panel metadata DSN. By default a PostgreSQL `ADMINITY_DSN` stores metadata in the same database (`adminity_panel_` tables), and SQLite keeps `<data>/panel.db`. Supported engines: SQLite and PostgreSQL |
| `ADMINITY_DEMO` | `1` | Seed the CRM demo in development mode |
| `ADMINITY_PATH` | `/admin` | Panel mount path; nested paths such as `/a/b/admin` are supported |
| `ADMINITY_BRAND` | `Adminity` | Brand name |

## Console

- `adminity:install`: create the data directory, databases and CRM demo datasets.
- `adminity:make-user`: assign a panel role to a user (does not create sign-in credentials).
- `adminity:backup`: write a backup of every dataset.

## Development

```sh
bun run generate        # regenerate packages/ui from UI8Kit specs
bun run generate:check
bun run verify:runtimes # other runtimes, written to temp/ and removed
bun run check:ui
go test ./...
```

See [AGENTS.md](AGENTS.md), the ADRs in [docs/adr/](docs/adr/), [docs/slo.md](docs/slo.md) and the parity matrix [docs/parity-tungsten.md](docs/parity-tungsten.md).

Design tokens live in `packages/tokens/`, skins in `packages/tokens/skins/{sky,minimal,grafite}.css`, and Iconoir solid icons in `packages/icons/`. The design skins are Sky, Minimal and Grafite ([ADR-0005](docs/adr/ADR-0005-skins-and-theme.md)).

## Benchmark

```sh
go test ./internal/panel -bench . -benchtime=1s
```

## Acknowledgements

- [Tungsten](https://github.com/tungstengo/tungsten) (MIT) for the admin panel this project matches in capabilities and user experience.
- [Iconoir](https://iconoir.com/) (MIT) for the solid icon set.
- [UI8Kit](https://github.com/ui8kit) for the component primitives and codegen engine.
