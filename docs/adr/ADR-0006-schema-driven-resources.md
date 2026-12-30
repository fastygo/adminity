# ADR-0006: Schema-driven resources and panel state

> Paths updated after the switch to [fastygo/core](https://github.com/fastygo/core): the admin core and design system live there.

Status: accepted
Date: 2026-12-30

## Decision

- Resources, list columns, form controls and detail views are derived at runtime from Entity v3 schemas (`github.com/fastygo/core/schema`). String fields named `<collection>Id` whose target collection exists are treated as belongs-to relations, because CRM presets store references that way.
- The core list API filters by equality, orders by id and paginates by cursor.
- Fast path (b1af94d): when a list request is not for the trash and has no search, no range filters and no sorting other than ascending id, the panel requests a single page directly from the core. Exact equality filters, the active tab and the tenant filter are pushed down to that query. The response carries `nextCursor` and `hasMore`. On the first page, if there is no next page, the response also includes `total` and numeric totals; tab counts are included when no tab is selected. Otherwise the fast path omits the expensive total.
- Fallback path: search, range filters, other sorting and the trash use the panel's own processing. For live records, exact equality filters still go to the core; the panel then reads the matching records, applies the remaining conditions and sorting, computes totals and paginates with a keyset cursor.
- The core cursor API stays. The UI exposes First/Previous/Next navigation over that model and does not replace the core cursor with a different store pagination.
- Soft delete is panel trash: the record is copied to the sidecar store, then deleted in the core. If saving the trash copy fails, the core record is not deleted. The sidecar and core stores cannot share a transaction, so if the core deletion fails and the core record still exists, the panel restores the previous trash state, even when the request was canceled. If the core record cannot be confirmed to exist, the trash copy is kept to avoid data loss. Delete, restore and permanent-delete operations on panel trash are serialized within the process. Restore recreates the record with the same id. Force delete removes the trash entry.
- Fields managed by the CRM module (`deals.stage`, `deals.status`, `deals.pipeline`, `audit_log`) are shown read-only.
- Uploads are checked by content bytes and stored content-addressed by sha256.
