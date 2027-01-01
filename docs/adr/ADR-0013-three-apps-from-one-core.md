# ADR-0013: Three Applications Built From One Pinned `fastygo/core` Version

- Status: Accepted
- Date: 2027-01-01

## Context

Stage 3 proves universality of `fastygo/core` + `fastygo/core/appkit`: three distinct applications — Sales CRM, Client Cabinet with Support Tickets, and Project/Task Manager — must build and run from one pinned `fastygo/core` commit without modifying `fastygo/core` source.

## Decision

We co-locate all three applications (plus the empty starter) inside `fastygo/adminity` under a uniform layout:

- **App 1 — Sales CRM**: `cmd/adminity`, `internal/app/crm_module.go`, `design/modules/crm/manifest.json`
- **App 2 — Client Cabinet**: `cmd/cabinet`, `internal/modules/cabinet/`, `design/modules/cabinet/manifest.json`
- **App 3 — Project/Task Manager**: `cmd/tasks`, `internal/modules/tasks/`, `design/modules/tasks/manifest.json`
- **Empty Starter**: `cmd/starter` (`Modules: nil`)

Why co-locate in `fastygo/adminity` rather than three new repositories:
- One `go.mod` and one `package.json` guarantee that all three apps pin the exact same `fastygo/core` commit (verified by `scripts/check-core-pins.sh`).
- CI builds all four binaries, validates all three module manifests with `specs-check.ts` and `manifestcheck`, and runs Playwright end-to-end smoke tests against each app on every push.
- Extracting any module to its own repository later requires only copying `internal/modules/<name>`, `design/modules/<name>`, and `cmd/<name>` — none of them import `internal/app` or `fastygo/crm`.

## Core Seams Observed

Zero modifications to `fastygo/core` were needed to build Client Cabinet or Project/Task Manager:
- `appkit.Module` (`Schemas`, `Dashboards`, `FieldPresentations`, `Migrations`, `RegisterPanel`, `SeedDemo`) covered every domain requirement.
- Client-scoped RBAC in Client Cabinet (clients see only their own tickets, clients, and non-internal messages) worked directly via `panel.Panel.AddRecordPolicy` + a `client` role seeded in a module migration.
- `tools/compose/cli.ts --manifests-file` composed each app's screens.

## Follow-up: Initial Bundle Budget

The original Sales CRM bundle exceeded the core's 600 KB initial-load budget according to the actual `bundle:check` metric. Core commit `1ee27782d5b6b59d3be1d6d0c9f46d822dff3a3d` added the optional manifest field `lazyScreens`, because only the core emitter generates and validates module screen registries. The CRM dashboard, pipeline board, and deal details now load on demand, as does the generic form with its rich editor. CI rebuilds all four apps and runs the pinned core's bundle check against each one.
