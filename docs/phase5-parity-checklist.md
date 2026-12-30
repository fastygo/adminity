# Phase 5 Spec-Driven Runtime — Parity & Acceptance Checklist

This checklist tracks Phase 5 visual and behavioral parity for Figma Designer review.

## 1. Design Spec Gaps Closed (`web/src/styles/composed.css`, generated from `packages/specs/design/`)

- [x] **Dialog & Sheet backdrop**: reads `color.overlay` (`var(--overlay)`) from `dialog.json` / `sheet.json` / `tokens.json`.
- [x] **Page padding**: `32px` desktop comfortable, `16px` mobile and compact (`density.json`).
- [x] **Card padding**: `24px` comfortable `md+`, `16px` mobile and compact (`density.json`, `card.json`).
- [x] **Body typography**: `14px / 24px` (`typography.json`).
- [x] **Small buttons (`button.sm`)**: `32px` height, `4px 8px` padding, `12px / 16px` weight `500`; `48px` minimum touch target under `pointer: coarse` (`button.json`).
- [x] **Charts**: `240px` plot height with `16×8` legend swatches in `chart-1`..`chart-5` (`tokens.json`, `chart.json`, `dashboard-widget.json`).
- [x] **DashboardWidget**: `role="region"` + `aria-labelledby`, loading skeletons (`skeleton-block` / `skeleton-table`), error alert + retry, empty state (`dashboard-widget.json`, `skeleton.json`).
- [x] **History**: `role="region"` + `aria-labelledby`, count badge, skeleton rows while loading, desktop (`>= 1024px`) column headers (`Field`, `Before`, `After`, `Who`, `When` in `en`/`ru`/`ar`), and `lock` icon (`16×16`) + screen-reader label on PII-redacted cells (`history.json`).

## 2. Phase 4 Follow-Up P3 Fixes Folded In

- [x] **Lightbox Close button**: uses standard `40px` button in comfortable density with a mouse (removed `class="sm"` in `Lightbox.svelte`).
- [x] **Arabic labels**: added `Done` (`مكتمل`) and `Occurred at` (`وقت الحدوث`) to `arFields` (and `ruFields`) in `web/src/lib/i18n.ts`.
- [x] **Arabic money formatting**: `formatMoney` uses `Intl.NumberFormat` with `currencyDisplay: "narrowSymbol"` and Unicode LRI/PDI isolation (`\u2066...\u2069`) on mixed-script currency tokens so `ar` USD never flips `US$` into `$US`.

## 3. Spec-Driven Screens Compiled by `tools/compose` (`web/generated/crm/`)

All 5 CRM screens in `design/modules/crm/` are now compiled from their `specVersion: 2` JSON specs into Svelte 5 components and registered in `App.svelte` via `ADMINITY_SCREENS_ENTRY`:

- [x] `deals-list` (`/r/sales/deals`) -> `DealsListScreen.svelte`
- [x] `deal-detail` (`/r/sales/deals/:id`) -> `DealDetailScreen.svelte`
- [x] `contacts-list` (`/r/sales/contacts`) -> `ContactsListScreen.svelte`
- [x] `pipeline-board` (`/r/sales/deals-board`) -> `PipelineBoardScreen.svelte`
- [x] `crm-dashboard` (`/d/crm`) -> `CrmDashboardScreen.svelte`

## 4. Spec Gaps Found for Figma Designer

None of the spec files were modified by code. The following gaps were noted while compiling the 5 CRM specs:

1. **`deal-detail.json` has no `History` node**: record change history is rendered by `History.svelte` on generic `Detail.svelte`, but `deal-detail.json` does not yet declare a `History` block.
2. **`crm-dashboard.json` responsive grid**: screen specs cannot yet declare responsive column counts; `columns: 2` relies on runtime collapsing to 1 column below `1024px`.
3. **`crm-dashboard.json` chart nodes**: `DashboardWidget` uses `variant: "chart"` / `"trend"` with text/list children rather than a `Chart` node with `plot` / `legend` parts.
4. **`deals-list.json` & `contacts-list.json` pagination / modals**: `Pagination` nodes have no cursor/page `bind` yet, and `importCsv` / `openTrash` are `event` actions without dialog/file-picker nodes in the spec.
5. **`design/modules/crm/manifest.json` i18n**: has `en.json` and `ru.json`, but no `ar.json` yet (falls back to `en.json` / core `i18n.ts` until added).
