# Intentional differences from Tungsten

Parity with Tungsten is a floor and a regression net for basic admin UX, not a ceiling.
A difference in AdminitY's favor is normal and is recorded here as `intentional-difference`.

Every `intentional-difference` row in `docs/parity/tungsten.parity.json` must have one entry below.
Each entry records what differs, why our behavior is better, who decided it, and the test in our suite that covers our behavior instead of the Tungsten comparison.

## pagination

- What differs: AdminitY uses cursor pagination with First, Previous and Next, and shows the record count. Tungsten uses offset pagination with Previous and Next.
- Why ours is better: cursor pages stay stable when records are inserted or deleted, and the First control returns to the start without stepping back page by page.
- Decided by: owner, accepted as an intentional architecture difference in the parity matrix.
- Test: `core/panel/panel_test.go` `TestCursorPaginationAndPushedDownFilters`

## social-sign-in-and-connected-accounts

- What differs: AdminitY ships built-in per-tenant social sign-in and connected accounts, with a two-factor challenge. Tungsten leaves social sign-in to the host application.
- Why ours is better: operators can configure social sign-in per tenant without writing host code, and linked accounts stay behind password confirmation and the two-factor challenge.
- Decided by: owner, accepted as an intentional product difference in the parity matrix.
- Test: `scripts/browser-social.ts` and `scripts/browser-social-tenants.ts`

## i18n-en-ru

- What differs: AdminitY ships English and Russian. Tungsten ships seven built-in languages and does not include Russian.
- Why ours is better: the shipped locales match the product's users, including Russian, instead of carrying unused language packs.
- Decided by: owner decision recorded in the parity matrix.
- Test: `scripts/browser-locales.ts`

## backups-plugin

- What differs: AdminitY restores a full organization backup, including media attachments, from the panel. The Tungsten backup plugin has no in-panel restore and does not restore media.
- Why ours is better: a restore brings back records and attachment bytes together, including on a fresh install.
- Decided by: owner, accepted as an intentional product difference in the parity matrix.
- Test: `e2e/parity/scenarios.ts` scenario `restore-attachment`

## benchmark

- What differs: AdminitY measures dashboards with Go tests. Tungsten measures in the browser and under k6 load.
- Why ours is better: the Go benchmark fails the suite on a value mismatch, so a dashboard regression is caught without a separate browser measurement.
- Decided by: owner, accepted as an intentional measurement difference in the parity matrix.
- Test: `internal/app/dashboard_bench_test.go` `TestDashboardScaleBenchmark`

## translated-content-rtl-and-additional-languages

- What differs: AdminitY ships English and Russian, supports RTL layout, and lets extra interface languages be registered at runtime. Tungsten ships seven built-in languages and translated content.
- Why ours is better: RTL and runtime locale registration cover additional languages without shipping unused built-in packs, while the shipped locales stay English and Russian.
- Decided by: owner decision recorded in the parity matrix.
- Test: `scripts/browser-locales.ts`
