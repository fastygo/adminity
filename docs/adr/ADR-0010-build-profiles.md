# ADR-0010 (Superseded by [ADR-0011](ADR-0011-schema-first-svelte-pipeline.md)): Build profiles

> **Update (core switch-over):** the admin core and the design system now live in [fastygo/core](https://github.com/fastygo/core) (Go module `github.com/fastygo/core`, npm packages `@fastygo/core-*`). Adminity depends on a pinned core commit and is the starter. Paths below that name `internal/panel`, `internal/schema`, `internal/auth`, `internal/meta`, `internal/sanitize`, `internal/storage`, `web/`, `packages/*` or `tools/codegen` now refer to the matching packages in fastygo/core. Specs live only in fastygo/core; Adminity keeps only `design/modules/<module>/` and an optional starter skin. PostgreSQL panel tables use the `panel_` prefix; tables created as `adminity_panel_` are renamed on open. Uploads are stored in the fastygo/server media store (fastygo/core ADR-0002).


Status: accepted
Date: 2026-12-30

Extends ADR-0001, ADR-0002, ADR-0003 and ADR-0008. Preserves the tenant isolation of ADR-0009.

## Context

The owner wants Laravel Go to build Adminity for different scenarios, all with feature parity to Tungsten, so that a new
Tungsten feature is easy to add to Adminity. This is a planning decision; implementation follows the phases of the epic.
Findings below are from fastygo/adminity f2d62e2, fastygo/server 10a6126, fastygo/crm c38733c and fastygo/cms e6f9742.

## Axes

| Axis | Values | Selected by |
| --- | --- | --- |
| Domain module | `crm` (CRM/cabinet, fastygo/crm) or `cms` (content, fastygo/cms); later scenario modules use the same contract | Go build tags |
| UI runtime | `svelte` or `html` (Go `html/template`) | Go build tags |
| Database | SQLite or PostgreSQL | `ADMINITY_DSN` at startup |

## Selection: one entry point, build tags for compiled parts, DSN for the database

Keep `cmd/adminity` as the only entry point. Use additive Go build tags:

- No tags: CRM + Svelte, preserving today's `go build ./cmd/adminity`.
- `-tags cms`: CMS instead of CRM.
- `-tags html`: Go `html/template` instead of Svelte.
- `-tags cms,html`: both.

The selections are implemented only at wiring points: small tagged files in `internal/app/` choose the module and its
preset, and small tagged files in `cmd/adminity/` embed either `cmd/adminity/dist` or the generated template bundle.
Common handlers receive an `fs.FS` and a module descriptor and contain no build tags. A Bun script,
`bun run build --module cms --runtime html`, generates the chosen UI and runs the corresponding `go build`. The binary
reports its profile in the startup log. Startup fails if the database contains datasets mounted to a
module that this binary does not include; it never silently converts them.

The database stays a runtime setting because both SQLite and PostgreSQL are pure Go and already selected by
`ADMINITY_DSN`. `ADMINITY_META_DSN` optionally separates panel metadata; by default PostgreSQL stores metadata in the same
PostgreSQL database under `adminity_panel_` table prefixes, and SQLite keeps the existing `panel.db`.

This is the simplest option. One entry point keeps one CLI (`adminity:install`, `adminity:make-user`, `adminity:backup`).
Build tags leave unused modules and UI assets out of the binary, and the HTML build needs no Svelte bundle. Runtime
configuration for all axes would put every module and both UIs into every binary. Separate entry points would need four
`cmd/` copies of the same wiring. There are no contradictory tags because each axis has one optional tag; the build script accepts only these four pairs.

## Shared parts

- **Feature specifications:** `packages/specs/` holds shared screens, fields, layouts, icons and translations. Module
  contributions are presentation overrides and actions for that module. Figma Designer owns `packages/specs/design/`.
- **API:** one OpenAPI document covers panel REST under `ADMINITY_PATH`. The same operations back Svelte, HTML forms and
  JSON-RPC MCP. Errors are translated through stable error codes.
- **Permissions:** one server-side permission model, extended by module action capabilities. Every handler checks the
  current user's permissions, tenant and PII visibility, whichever runtime or database is used.
- **Metadata store adapter:** `internal/meta` exposes one interface for sessions, roles, users, trash, activity, logs,
  backups, uploads and notifications, implemented for SQLite and PostgreSQL, with one migration path from existing
  `panel.db`, preserving tenant columns. Uploads and backups are stored through one storage adapter.
- **Styling:** one generated stylesheet, the same tokens, fonts and Iconoir icons for both runtimes.

## Core vs modules

Adminity is a flexible admin constructor for PIM, CRM, CMS, Panel, Dashboard and Metrics. It treats Tungsten as a floor for basic admin UX, not a ceiling, and preserves the UI8Kit and Entity v3 contracts. A divergence in our favor is normal and is marked intentional-difference.

- **Core** is domain-agnostic and carries Tungsten parity: lists, forms, RBAC, tenancy, trash, import/export, media,
  notifications, plugins, MCP, saved views and custom dashboards. The core works with any Entity v3 schema and contains
  no CRM-, CMS- or other domain-specific rules.
- **Modules** define scenarios. Each module consists of Entity v3 schemas, workflows and screen specifications, described
  by a module manifest that declares its name, version, default dataset, schemas, actions, required permissions,
  navigation and screen specs.
- **Placement rule:** a feature that every scenario needs goes into the core and into `docs/parity-tungsten.md`.
  A domain-specific feature goes into a module. When a module feature becomes necessary for every scenario, move it
  into the core as a generic feature.

CRM is the first module extracted from the current core code (audit #9); CMS follows with the same contract.
Dashboard and Metrics need a generic aggregation API, used by custom dashboards.
Whether PIM product variants and attribute sets can be expressed with the current Entity v3 schema is unverified [?];
check this before promising a PIM module.

Shared component design specs live in `packages/specs/design/components/`. Design specs used only by one module live in
`packages/specs/design/modules/<name>/`. Both locations use the same design-component schema, and both belong to
Figma Designer.

### Core extraction (done: fastygo/core)

The owner approved the separate repository [fastygo/core](https://github.com/fastygo/core) as the target. It contains the Go module `github.com/fastygo/core` and the packages for tokens, icons, specs and the UI core. Adminity will switch to depend on it after Phase 1 and remains the starter; CRM becomes a module on top of the core. The core uses semantic versioning, and tags are created only with the owner's approval.

The original plan was to extract the core first inside the adminity monorepo (Go module `core/` with its own `go.mod` and public API, and the UI core as an npm package), and then move it to a separate repository once the boundary had settled after CRM extraction and the first spec screens. With the separate repository approved, Adminity proceeds directly to switching over to fastygo/core.

The design system goes with the core: `packages/tokens` (including skins), `packages/icons`, `packages/specs/design/components`, and the shared spec schemas and validator. The starter keeps only `design/modules/<module>/` and an optional app skin layered on the core tokens.

## Databases

Current support in fastygo/server `pkg/store/factory`: memory, SQLite (`modernc.org/sqlite`) and PostgreSQL (`pgx`).
The supported Adminity profiles are SQLite and PostgreSQL. Existing memory code is not removed by this decision, but
that store is outside the supported matrix. Adminity's core can already use PostgreSQL;
`internal/meta/meta.go` opens only SQLite.

Both supported stores use the existing `pkg/store/sqlstore` dialect interface: placeholders, DDL, upserts and unique
violations. Transactions use `WithinTx`:

- SQLite serializes writers by updating `fastygo_transaction_lock`; it uses WAL and a single connection.
- PostgreSQL locks datasets through `FOR SHARE` on the global lock and writes to `fastygo_dataset_locks`; unscoped
  transactions use `SELECT ... FOR UPDATE`.
- Queue workers on PostgreSQL claim jobs with `FOR UPDATE SKIP LOCKED` in a read-committed transaction. SQLite serializes
  queue claims with its writer lock. Claimed jobs have leases.

No change to fastygo/server is required to run on these two databases. The metadata adapter reuses the same placeholder
rebinding (`sqlstore.Rebind`) and needs its own DDL for auto-increment columns. If the core and metadata share one
database, trash copy and record deletion can later share a transaction; until then the trash copy must be written first.

RocksDB, which the owner mentioned as "Rocket", is rejected: it is a key-value store, its common Go bindings need CGO, and
it has no SQL, so it would break the Entity v3 SQL tables.

## Domain modules

CMS can be registered and mounted the same way as CRM. Both `crm.NewModule` and `cms.NewModule` implement
`ports.Module` and dataset binding through `Bind`, and both presets expose `Profile()` and `EntityModel()`
(`crm/pkg/presets/sales`, `cms/pkg/presets/site`). Actions run through `CoreService.ExecuteAction`.

Adminity is nevertheless hard-wired to CRM: `internal/app/app.go` registers CRM, seeds and mounts `sales`;
`internal/app/commands.go` and `internal/app/seed.go` install CRM data; `internal/schema/schema.go` marks CRM fields as
managed. Replace this with one small module descriptor per build: module name, default dataset, schema, constructor,
seeding, managed fields, presentations and actions.

CMS actions are publish, unpublish, transition, rollback, slug.rename, routes.resolve and tree.build.
`cms.routes.resolve` resolves published content, so drafts need a separate authenticated preview.

The CMS module needs four components:

- **RichText**, sourced from ui8kit/editory. When EditorY is embedded, theme it with Adminity's tokens, Iconoir icons
  and the 8+4 scale, replacing its Tabler icons, Istok Web font, 18/1.8 body text and off-grid 3px/28px values.
- **Media library** (grid and file picker), built on Adminity's own Media screen (`web/src/components/Media.svelte`) and
  the Entity v3 `media` collection. EditorY has no media library or file picker; it inserts images by URL.
  The picker passes the selected file's URL and alt text into EditorY's image dialog.
- **Taxonomy tree**, derived from the current Entity v3 schema. The hierarchy uses `parent` (a self-reference) and
  `position`. The server must reject cycles, including self-parenting and indirect cycles, on create, update, import
  and restore, with tests for each write path.
- **Preview** of the current draft, rendered with sanitized content in an authenticated, non-cached page.

Figma Designer has started the design files for these components in f2d62e2 and aligned them in a9694a7.

Describe these components in the shared spec format in `packages/specs/` and bind them to Adminity's API.
Fields, relations and taxonomies are derived from the current Entity v3 schema.
Figma Designer owns their `packages/specs/design/` files.

## Runtimes

### Current state

Svelte is a Vite single-page application. The committed build in `cmd/adminity/dist` is embedded by
`//go:embed all:dist` and served by `Panel.serveUI`, with a per-request CSP nonce and a `<base>` for `ADMINITY_PATH`.
There is no Bun or Node production server. Bun and Vite are used to build, and Vite proxies API calls during development.

### Svelte serving

Keep embedded static Svelte as the default Svelte delivery: one process, same origin, no production JavaScript server.
Also support the owner's Bun/Node mode with a small static server that serves the same Svelte build and proxies API, login and MCP requests to the Go backend. Authentication and permissions remain in Go. Server-side
rendering of Svelte is not required. Bun remains a build-time tool for generating both runtimes.

### Go html/template

`tools/compose` generates Svelte into package folders (ADR-0002, ADR-0008) and generates the other runtimes into
`temp/`. The HTML build command copies the generated templates, shared CSS, fonts and icons into `cmd/adminity/htmldist`
and then runs `go build -tags html`. This directory is gitignored; CI and the build command regenerate it. The default
Svelte build continues to use the committed `cmd/adminity/dist`. `tools/codegen/runtime/go-htmltemplate` already provides primitive runtime support.

The HTML handler renders screens from view models produced by the same application services and permission checks as the
OpenAPI operations. It does not make loopback HTTP requests. Generation compiles bindings into typed view fields.

- GET pages read lists, details and forms. Filters, tabs and cursor pagination are ordinary links or GET forms.
- Mutations are POST forms with the session's CSRF token as a hidden field. The REST API currently checks
  `X-CSRF-Token` (`internal/panel/panel.go`); only the HTML form adapter accepts the form field, with the same
  constant-time comparison and origin checks.
- Invalid input re-renders the form with status 422, preserving entered values and showing field errors. Success
  redirects with 303 (post/redirect/get). Uploads use `multipart/form-data` and the existing byte checks and sanitizer.

Every interactive component spec declares its no-JavaScript behavior in a structured field of the shared component
schema; the current descriptions written by Figma Designer are the source for that field:

- As recorded by Figma Designer, the Sheet menu is a native `<dialog>` rendered open by the server when the URL carries
  `?menu=open` or `?filters=open`; open, close and backdrop controls are links. Dropdowns use native `<details>`.
- The server reads the theme, skin and density from cookies and writes them into the first HTML response, avoiding a
  flash. System theme uses a CSS `prefers-color-scheme` rule. Changing a preference is a form POST that sets the cookie.
  Svelte writes the same cookies so switching keeps preferences; while migrating, it reads existing localStorage values.
- Tabs and pagination are plain links.
- RichText falls back to a textarea with sanitized server rendering; media upload falls back to file inputs; taxonomy
  uses nested `<details>` and links; preview is a link.

A small optional same-origin script may enhance these controls. The HTML runtime must work with JavaScript disabled and
does not require Bun or Node in production.

The HTML binary must look identical to the Svelte build. Both use the same generated CSS, fonts, icons, tokens and
markup semantics. Shared fixtures render in both runtimes, and browser tests compare screenshots across skins, light and
dark mode, both densities, desktop and mobile.

## Feature parity rule