# ADR-0006: Schema-driven resources and panel state

Status: accepted
Date: 2026-12-30

## Decision

- Resources, list columns, form controls and detail views are derived at runtime from Entity v3 schemas (`internal/schema`). String fields named `<collection>Id` whose target collection exists are treated as belongs-to relations, because CRM presets store references that way.
- The core list API filters by equality, orders by id and paginates by cursor. Search, sort, ranges, tabs and totals are applied by the panel over the records it reads, which is acceptable for admin-sized datasets and is revisited if datasets grow. Cursor pagination of the core API stays; the panel exposes previous/next over that model and does not replace the core cursor with a different store pagination.
- Soft delete is panel trash: the record is copied to the sidecar store, then deleted in the core. Restore recreates it with the same id. Force delete removes the trash entry.
- Fields managed by the CRM module (`deals.stage`, `deals.status`, `deals.pipeline`, `audit_log`) are shown read-only.
- Uploads are checked by content bytes and stored content-addressed by sha256.
