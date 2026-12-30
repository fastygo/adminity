# ADR-0001: Architecture and monorepo layout

Status: accepted
Date: 2026-12-30

## Context

Adminity is an admin panel with the product capabilities of Tungsten (tungstengo/tungsten), rebuilt on our stack: Laravel Go v0.7.0, github.com/fastygo/server (Entity v3 core) and github.com/fastygo/crm. Screens are generated at runtime from Entity v3 schemas instead of Go structs. The UI is Svelte 5 with UI8Kit primitives.

## Decision

- One Go module, `github.com/fastygo/adminity`, builds one binary, `cmd/adminity`, which embeds the built UI.
- The panel is a `net/http` handler mounted on the Laravel Go bare router at `ADMINITY_PATH` (default `/admin`) and at `<path>/{path...}`. `/admin` and `/admin/` both serve the UI; the served `index.html` gets `<base href="/admin/">` so relative asset URLs resolve under the panel path.
- The panel talks to the core in-process through the server `CoreService`. Panel-only state (sessions, trash, roles, users, activity, logs, backups) lives in a sidecar SQLite store under `ADMINITY_DATA` (default `data/`).
- Vertical slices live under `internal/`:
  - `internal/app`: Laravel Go wiring, dev mode, demo seed, console commands.
  - `internal/panel`: HTTP routes, sessions, records, roles, plugins.
  - `internal/schema`: Entity v3 to resource, column and control mapping.
  - `internal/auth`: authentication port.
  - `internal/meta`: sidecar store.
  - `internal/sanitize`: HTML sanitizing and upload checks.
- UI sources live in `web/` (Svelte 5 + Vite). Generated UI8Kit primitives live in `packages/ui`.

## Design deliverables owned by the design track

`docs/ui-contract.md` (Tungsten screens mapped to UI8Kit primitives), the final Sky, Minimal and Grafite skins, and the Iconoir solid icon mapping are owned by the design track. Engineering does not author `docs/ui-contract.md` or the final skin files, and does not overwrite design files once they land. The design track delivered these files and the selected semantic Iconoir icons in af1509c. ADRs live in `docs/adr/`.

Reserved paths, so design files can be dropped in without moving code:

| Deliverable | Path |
| --- | --- |
| Base shadcn-style tokens | `packages/tokens/tokens.css` |
| Sky skin | `packages/tokens/skins/sky.css` |
| Minimal skin | `packages/tokens/skins/minimal.css` |
| Grafite skin | `packages/tokens/skins/grafite.css` |
| Icon set (Iconoir solid SVG) | `packages/icons/` (files in `packages/icons/solid/<name>.svg`) |
| Iconoir regular fallbacks | `packages/icons/regular/<name>.svg`, used only when no proper solid icon exists |
| Icon name mapping | `packages/icons/mapping.json` (optional; UI falls back to built-in names) |
| UI contract | `docs/ui-contract.md` |

Contract for dropped files:

- Each skin file sets shadcn-style custom properties (`--background`, `--foreground`, `--card`, `--primary`, `--muted`, `--border`, `--ring`, `--radius`, sidebar tokens, chart tokens) under `[data-skin="<name>"]` for light and `.dark[data-skin="<name>"]` or `[data-skin="<name>"].dark` for dark.
- `web/src/styles/tokens.css` only imports the four token files, so replacing a skin file needs no code change.
- The theme bootstrap in `web/index.html` sets `data-skin` and the `dark` class before first paint (system, light, dark; no FOUC).
- Icons are raw SVG. The UI prefers `packages/icons/solid/<name>.svg`, then `packages/icons/regular/<name>.svg`, then `database`.
- If the design track adds `packages/icons/mapping.json`, it maps UI roles to Iconoir file names. Until then the UI uses the names in the components.
- Layout keeps Tungsten sections and behavior, with sizes on the UI8Kit 8+4 grid: controls 40px, compact controls 32px, and the kit radius scale (`--radius`).
- List pagination stays cursor-style previous/next. The core list API remains cursor based.

## Consequences

The repository contains the delivered Sky, Minimal and Grafite skins; changes to them belong to the design track.
