# AGENTS.md

Adminity: a schema-driven admin panel on Laravel Go v0.7.0, fastygo/server and fastygo/crm, with a Svelte 5 UI built from UI8Kit primitives.

## Rules

- English only in the repository.
- Commit to `main` only. Pull with rebase before pushing. No force-push, no tags, no releases.
- Read `docs/adr/` ADRs before changing architecture.
- `docs/parity-tungsten.md` is the parity matrix. Keep its single table (feature, Tungsten reference, Adminity status, commit) and update the status and commit when a feature lands.
- Design ownership: `docs/ui-contract.md`, the final skins in `packages/tokens/skins/{sky,minimal,grafite}.css`, and the Iconoir mapping belong to the design track. Do not author `docs/ui-contract.md`. Placeholder skins are marked `PLACEHOLDER`.
- Do not edit `packages/ui` by hand; regenerate with `bun run generate`.
- After UI changes run `bun run build:ui` and commit `cmd/adminity/dist`.
- Screen specifications live in `packages/specs/` (see its README and `docs/adr/ADR-0008-spec-driven-screens.md`). `packages/specs/design/` belongs to Figma Designer. Run `bun run specs:check` after changing specs.
- Icons: Iconoir solid only, from `packages/icons/solid/`.
- The development login `admin` / `admin@123` works only in development mode.
- Never commit secrets or `data/`.

## Commands

```sh
bun install
bun run generate:check
bun run check:ui
bun run build:ui
go vet ./...
go test ./...
go build ./cmd/adminity
ADMINITY_ENV=dev ./adminity serve
```

Console: `adminity:install`, `adminity:make-user`, `adminity:backup`.

## Layout

- `cmd/adminity`: binary and embedded `dist/`.
- `internal/app`, `internal/panel`, `internal/schema`, `internal/auth`, `internal/meta`, `internal/sanitize`.
- `web/`: Svelte app.
- `packages/specs`: runtime-independent screen and design specifications.
- `packages/ui`: generated primitives. `packages/tokens`: tokens and skins. `packages/icons`: Iconoir solid.
- `tools/codegen`: vendored UI8Kit codegen.
