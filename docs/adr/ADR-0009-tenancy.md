# ADR-0009: Multi-Tenancy and Scoped Core Principals

- **Status:** Accepted
- **Date:** 2026-12-30

## Context

Adminity embeds a single-binary admin panel over `fastygo/server` datasets and a panel SQLite metadata store (`internal/meta`). Parity with Tungsten (`admin/docs/tenancy.md`, `admin/tenancy.go`) requires first-class multi-tenancy so one panel instance can serve multiple workspaces (teams, branches, shops) with strict server-side isolation on every read and write path, while preserving existing single-tenant installations and data.

In addition, an authorization audit highlighted four overlapping boundaries:
1. Core calls must use a real dataset-scoped user principal (`domain.ScopedPrincipal`) rather than `domain.OfflinePrincipal{}`, so `fastygo/server` dataset grants and PII masking apply on every read, export, and MCP path.
2. Relation label resolution, activity feeds, and media endpoints must enforce RBAC permissions.
3. User role changes must take effect on existing sessions immediately, and profile updates must never overwrite `users.role`.
4. Login rate limiting must key on the client IP address rather than `ip:port`.

## Decision

1. **Opt-in `Config.Tenancy`** (`internal/panel/tenancy.go`):
   - `Tenancy{Column, Of, Label}` mirrors Tungsten's tenancy model.
   - When `Config.Tenancy == nil`, the panel behaves as a single-tenant installation under `meta.DefaultTenant` (`"default"`).
   - When enabled, every authenticated request resolves the active tenant via `Tenancy.Of(ctx, session)`:
     - Users with zero tenants receive `403 no_tenant`.
     - `InTenant(r, id)` pins programmatic requests to a tenant and returns `403 forbidden_tenant` if the user does not belong to it.
     - `POST /admin/api/tenant` validates membership and persists `sessions.tenant_id`.
     - `CurrentTenant(ctx)` exposes the active tenant to built-in and external plugins; `WithTenantID(ctx, id)` scopes background calls (`Notify`, `WriteLog`, `CreateBackup`).

2. **Two complementary data isolation layers**:
   - **Dataset-level**: `Tenant.Datasets` intersects with `Config.Datasets`. Disallowed datasets are hidden from `/api/meta`, dashboard, search, calendar, queue, backups, and MCP, and direct resource access returns `404`.
   - **Column-level**: `Tenancy.Column` narrows records inside shared datasets for any Entity v3 collection that defines that field. The column is stripped from UI fields, pushed down into core queries, verified on direct GET/PATCH/DELETE/bulk/relation/dashboard/calendar/export/backup/MCP reads, stamped on create and CSV import, and ignored on PATCH so records cannot be moved across tenants.

3. **Metadata isolation and in-place legacy migration** (`internal/meta/meta.go`):
   - `trash`, `activity`, `logs`, `backups`, `views`, `uploads` (composite PK `(tenant_id, digest)`), and `notifications` carry `tenant_id TEXT NOT NULL DEFAULT 'default'`; `sessions` carries `tenant_id TEXT NOT NULL DEFAULT ''`.
   - `meta.Open` runs an idempotent migration upgrading pre-tenancy SQLite databases in place without losing rows (rebuilding `uploads` with the composite primary key and assigning existing rows to `'default'`).
   - Content-addressed upload files on disk are only removed when `UploadRefCount(digest) == 0`, so identical bytes uploaded by two tenants remain isolated.

4. **Desktop & mobile UI switcher** (`web/src/components/Sidebar.svelte`):
   - Rendered inside `Sidebar.svelte`, so it appears in both the desktop sidebar and the mobile `<dialog id="nav-sheet">` using existing `<select>` styling on the 8+4 grid, with zero changes to design-owned files.
   - Switching calls `POST /admin/api/tenant`, reloads `/api/meta`, increments `app.tenantSeq` (remounting routed views and reloading TopBar notifications), navigates to `/`, and closes the mobile sheet.

5. **Scoped core principal & authorization hardening**:
   - `Panel.principal(ctx, s)` constructs a `domain.ScopedPrincipal` narrowed to the effective dataset list, role level (`RoleAdmin`/`RoleWrite`/`RoleRead`), and PII capability (`pii` or `*` grant), backed by `stripPII` on trash and read/export/MCP responses.
   - Relation labels require `read` on the target resource; activity feeds filter by `datasetAllowed` and resource `read`; media list/get/upload/delete check `media` permissions.
   - `Panel.session(r)` refreshes `s.Role` from `meta.UserRole` on every request; `handleProfilePatch` uses `meta.UpdateUserName` without touching `users.role`.
   - `handleLogin` strips the port with `net.SplitHostPort` before rate-limiting.

## Consequences

- Existing single-tenant SQLite databases upgrade automatically to `"default"` on startup with zero data loss.
- No changes are required in `fastygo/server` or `fastygo/crm`.
- In development demo mode (`ADMINITY_DEMO=1`), two tenants (`Acme HQ` -> `sales` and `Acme Europe` -> `sales_eu`) are seeded so desktop and mobile switching can be verified out of the box.

## Interim tenant isolation for module actions (temporary)

Until fastygo/server enforces tenant isolation in the store, core checks tenant membership
before every module action, for both REST (`Panel.ExecuteModuleAction`) and MCP module tools.
The check and the action run in one store transaction: `CoreService.Atomic` opens the transaction,
and nested `Atomic` calls made by the module join it, so there is no window between the check and the write.

- A dataset outside the active tenant, or a record whose tenant column belongs to another tenant,
  returns 404 (`not found`), the same answer as a missing record. It does not return 403.
- The tenant column is removed from patch input, so a patch cannot move a record to another tenant.
- Results of dataset-wide module actions (for example stale scans) drop records of other tenants.
- List `total`, tab counts and pagination cursors are computed after the tenant filter is pushed
  into the store query, so they do not count other tenants' records. MCP `records.list` returns no
  total or cursor. No known total or cursor leak remains in the post-filtered paths.

This is temporary. RustBot's proposal for store-level isolation in fastygo/server is pending the
owner's approval: `Principal.TenantID`, `tenant_id = ?` in sqlstore/postgres for get, list, patch,
action and intake, a storetest contract case, `ListQuery{Filters []Eq, Cursor, Limit}`, and
`mcp.WithTools(ToolProvider)`. When that lands, the core check can be removed.
