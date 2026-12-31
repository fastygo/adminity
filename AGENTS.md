# AGENTS.md

Adminity: the CRM starter on Laravel Go v0.7.0, fastygo/server and fastygo/crm. The admin core and the design system live in [fastygo/core](https://github.com/fastygo/core), which Adminity depends on.

Dependency direction: `fastygo/server` <- `fastygo/core` <- Adminity + `fastygo/crm`.

## Rules

- English only in the repository.
- Commit to `main` only. Pull with rebase before pushing. No force-push, no tags, no releases.
- Read `docs/adr/` ADRs before changing architecture.
- `docs/parity-tungsten.md` is the parity matrix. Keep its single table (feature, Tungsten reference, Adminity status, commit) and update the status and commit when a feature lands.
- The admin core (panel, schema, auth, meta, sanitize, storage) and the design system (tokens, skins, icons, fonts, specs, generated UI, Svelte panel) live in fastygo/core. Do not copy them back into Adminity. Change them in fastygo/core, then bump the pinned core commit here (`go.mod` and the `@fastygo/core-workspace` git dependency in `package.json`).
- Design ownership: the UI contract, skins, shared component specs and the Iconoir mapping belong to the design track in fastygo/core. Specs live only in fastygo/core. Adminity keeps only `design/modules/<module>/` and an optional starter skin layered on the core tokens.
- After a core bump run `bun run build:ui` and commit `cmd/adminity/dist`.
- The development login `admin` / `admin@123` works only in development mode.
- Never commit secrets or `data/`.

## Commands

```sh
bun install          # also links the @fastygo/core-* packages from the pinned core commit
bun run check:ui
bun run test:ui
bun run build:ui     # builds the core panel and copies it to cmd/adminity/dist
go vet ./...
go test ./...
go build ./cmd/adminity
ADMINITY_ENV=dev ./adminity serve
```

Console: `adminity:install`, `adminity:make-user`, `adminity:backup`.

## Layout

- `cmd/adminity`: binary and embedded `dist/`, built from the fastygo/core panel.
- `internal/app`: CRM wiring, seeds, console commands, field policies and the upload migration.
- `design/modules/<module>/`: module screen specs of this starter.
- `scripts/link-core.ts`, `scripts/build-panel.ts`: link and build the core packages.

## Schema-first pipeline (ADR-0011)

- Adminity is a thin app: keep only schemas, specs (`design/modules/crm/`), Go actions/wiring, and `en`/`ru` i18n here.
- Build pipeline: `bun run build:ui` (exports the contract with `go run ./cmd/contract` and invokes `fastygo/core`'s `fastygo-compose build`: generate and validate against the exported core contract → Vite → `cmd/adminity/dist`) followed by `go build ./cmd/adminity`.
- Generated screens (`web/generated/`) are gitignored and never hand-edited. Use a custom-component slot (`{ "custom": "Name", "src": "...", "props": {} }`) in the spec for custom UI logic.
- No `html/template` runtime and no `cms` build profile. CI database matrix is `sqlite` and `postgres`.
