# ADR-0012: Universal Application Factory (`fastygo/core/appkit`) and Multi-Module Composition

- Status: Accepted
- Date: 2027-01-01

## Context

Adminity previously coupled application initialization (database stores, auth store, social login, tenancy, mail transport, CLI commands, and panel wiring) with CRM-specific logic inside `adminity/internal/app`, and `scripts/build-ui.ts` hardcoded a single CRM screen manifest.

Stage 2 ("Universality") requires that three distinct applications — a sales CRM, a client cabinet with support tickets, and a project/task manager — can be built from one pinned `fastygo/core` version without modifying `fastygo/core` source.

## Decision

### 1. Public factory package in `github.com/fastygo/core/appkit`

We place the reusable application factory in `github.com/fastygo/core/appkit` rather than `fastygo/adminity/pkg/...`:

- **Zero transitive domain coupling**: a client cabinet or task manager imports only `github.com/fastygo/core/appkit` and never imports `fastygo/adminity` or `fastygo/crm`.
- **Zero new external dependencies**: `fastygo/core` already depends on `fastygo/auth`, `fastygo/server`, `go.laravel.com`, `pgx/v5`, and `modernc.org/sqlite`.
- **Thin starter apps**: `adminity` becomes a thin consumer that passes `CRMModule()` to `appkit.Options(AppConfig(ui))`, and `cmd/starter` is a ~25-line empty app passing `Modules: nil`.

### 2. `Module` interface and startup collision validation

`appkit.Module` declares:
- `Name`, `ManifestPath`
- `Schemas` (Entity v3 dataset + optional server `ModuleID`)
- `Routes` (panel-relative HTTP routes)
- `Permissions`, `Actions`, `CustomActions`
- `Pages`, `Dashboards`, `FieldPolicies`, `FieldPresentations`, `Settings`, `Plugins`
- `TenantScoped` (column-tenancy policies)
- `Migrations` (idempotent install/startup hooks) and `Jobs` (background workers stopped on `Runtime.Close`)
- Optional lifecycle hooks (`WrapStore`, `RegisterServer`, `Mount`, `SeedDemo`, `RegisterPanel`, `ErasureHook`, `RestoreHook`, `DemoTenants`).

`appkit.ValidateModules` runs on `OpenStores`, `Open`, `Install`, and `Options` and rejects collisions of module names, routes, actions, permissions, pages, dashboards, datasets, migrations, and jobs with explicit errors.

### 3. Single module list for Go and UI + Multi-manifest composition

- `appkit.ManifestPaths(mods)` extracts the ordered `ManifestPath` list directly from the Go module slice.
- `cmd/contract --manifests manifests.json contract.json` exports both the panel contract and the ordered manifest list so **one module list in Go drives both the Go server and the UI build**.
- `fastygo/core/tools/compose` supports zero, one, or multiple `--manifest` / `--manifests-file` inputs via `compileManifestsScreens`, rejecting cross-manifest collisions of module names, screen IDs, routes, workflow actions, and entity datasets, and emitting a single composed `registry.ts`.

### 4. Opt-in demo data per module

`SeedDemo` on each module runs only when demo mode is explicitly enabled (`--demo` or `ADMINITY_DEMO=1` on install, or dev mode with `ADMINITY_DEMO=1`). Production installs provision empty schemas and mount modules with zero demo records.

### 5. Seam for standalone auth widgets (AuthFlyBot)

Auth widgets (`core/packages/auth-widgets` and auth UI screens) are owned by AuthFlyBot and can plug into any `appkit` app as an ordinary `appkit.Module` supplying `ManifestPath`, `Routes`, and `Pages` without changing `appkit` or `fastygo/auth`.

## Consequences

- New apps (starter, CRM, client cabinet, task manager) compose modules in Go and build their UI from the same module list without touching `fastygo/core`.
- Empty starter apps (`cmd/starter`) install, authenticate, and serve roles, settings, media, and backups with zero business modules.
- Production multi-tenancy (`TenancyProvider` / `tenants.json`) works identically across dataset-isolated and `column: true` tenants on SQLite and PostgreSQL.
