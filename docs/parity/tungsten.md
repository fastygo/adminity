# Parity: AdminitY vs Tungsten

<!-- GENERATED FILE — do not edit by hand. Edit docs/parity/tungsten.parity.json and run `bun run parity:render`. -->

- **Tungsten reference:** `admin/v0.1.0-alpha.58` (commit `b5616e2`, pinned in `e2e/parity/tungsten.ref`)
- **AdminitY commit:** `081da28`
- **Updated:** 2027-01-01
- **Summary (60 rows):** 54 verified, 0 partial, 6 intentional-difference, 0 unverified

Status definitions:
- `verified`: behavior confirmed by an automated Playwright parity scenario passing in BOTH AdminitY and Tungsten.
- `partial`: part of the Tungsten behavior is implemented, with concrete gaps noted.
- `intentional-difference`: deliberate architecture or UX difference accepted by the owner.
- `unverified`: claimed or pending; no automated cross-app scenario confirms parity yet.

| ID | Area | Feature | Status | Scenarios | Verified at | Note |
| --- | --- | --- | --- | --- | --- | --- |
| `single-binary-with-embedded-panel` | core | Single binary with embedded panel | **verified** | `single-binary-embedded-panel` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via single-binary-embedded-panel. |
| `resource-lists-generated-from-schema` | lists | Resource lists generated from schema | **verified** | `resource-list-schema-crud` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via resource-list-schema-crud. |
| `list-search` | lists | List search | **verified** | `list-search` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via list-search. |
| `list-sorting` | lists | List sorting | **verified** | `list-sorting` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via list-sorting. |
| `list-filters` | lists | List filters | **verified** | `list-filters` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via list-filters. |
| `list-tabs` | lists | List tabs | **verified** | `list-tabs` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via list-tabs. |
| `inline-toggles` | lists | Inline toggles | **verified** | `inline-cell-save` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via inline-cell-save. |
| `column-visibility` | lists | Column visibility | **verified** | `column-visibility` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via column-visibility. |
| `pagination` | lists | Pagination | **intentional-difference** | — | — | Both panels lack a last-page button. Tungsten shows "Page N of M" with Previous/Next (admin/ui/src/ResourceList.tsx). AdminitY uses cursors and shows the record count, "Page N of M" when the total is known, and First/Prev/Next. The difference is cursor versus offset paging, not a missing last page. |
| `forms-with-validation` | forms | Forms with validation | **verified** | `form-validation-roundtrip` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via form-validation-roundtrip. |
| `detail-pages` | forms | Detail pages | **verified** | `detail-page-view` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via detail-page-view. |
| `relation-fields-belongs-to-many-to-many` | forms | Relation fields (belongs to, many to many) | **verified** | `relation-options-and-links` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via relation-options-and-links. |
| `rich-field-types-rich-text-dates-money-options` | forms | Rich field types (rich text, dates, money, options) | **verified** | `rich-field-types` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via rich-field-types. |
| `media-library-and-uploads` | media | Media library and uploads | **verified** | `media-upload-and-list` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via media-upload-and-list. |
| `trash-and-soft-delete` | lists | Trash and soft delete | **verified** | `trash-soft-delete-restore` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via trash-soft-delete-restore. |
| `bulk-actions` | lists | Bulk actions | **verified** | `bulk-actions` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via bulk-actions. |
| `csv-export` | transfer | CSV export | **verified** | `csv-export` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via csv-export. |
| `excel-export` | transfer | Excel export | **verified** | `excel-export` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via excel-export. |
| `import` | transfer | Import | **verified** | `import-with-error` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via import-with-error. |
| `saved-views` | lists | Saved views | **verified** | `saved-views-crud` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via saved-views-crud. |
| `roles-and-permissions` | security | Roles and permissions | **verified** | `roles-matrix` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via roles-matrix. |
| `sign-in` | auth | Sign-in | **verified** | `auth-sign-in`, `auth-sign-out` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via auth-sign-in, auth-sign-out. |
| `two-factor-sign-in` | auth | Two-factor sign-in | **verified** | `two-factor-setup` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via two-factor-setup. |
| `social-sign-in-and-connected-accounts` | auth | Social sign-in and connected accounts | **intentional-difference** | — | — | AdminitY ships built-in per-tenant social sign-in and connected accounts with a two-factor challenge (browser-social.ts, browser-social-tenants.ts). Tungsten leaves social sign-in to the host application, but the Tungsten panel has its own two-factor authentication. |
| `impersonation` | auth | Impersonation | **verified** | `impersonation-flow` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via impersonation-flow. |
| `dashboards-with-charts` | dashboards | Dashboards with charts | **verified** | `dashboard-charts` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via dashboard-charts. |
| `global-search-ctrl-k` | ui | Global search (Ctrl+K) | **verified** | `global-search` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via global-search. |
| `dark-theme` | ui | Dark theme | **verified** | `dark-theme-toggle` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via dark-theme-toggle. |
| `skins` | ui | Skins | **verified** | `theme-skins-density` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via theme-skins-density. |
| `mobile-layout-and-menu` | ui | Mobile layout and menu | **verified** | `mobile-responsive-layout` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via mobile-responsive-layout. |
| `i18n-en-ru` | ui | i18n (en, ru) | **intentional-difference** | — | — | Owner decision: AdminitY ships English and Russian only. Tungsten ships seven built-in languages and does not include Russian. |
| `strict-csp` | security | Strict CSP | **verified** | `strict-csp-headers` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via strict-csp-headers. |
| `server-side-rich-text-sanitizing` | security | Server-side rich text sanitizing | **verified** | `rich-text-sanitizing` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via rich-text-sanitizing. |
| `upload-content-checks` | media | Upload content checks | **verified** | `upload-content-validation` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via upload-content-validation. |
| `installer-and-cli-make-user` | core | Installer and CLI (make-user) | **verified** | `cli-make-user-login` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via cli-make-user-login. |
| `queue-monitor-plugin` | plugins | Queue monitor plugin | **verified** | `plugin-queue-monitor` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via plugin-queue-monitor. |
| `system-health-plugin` | plugins | System health plugin | **verified** | `plugin-system-health` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via plugin-system-health. |
| `log-viewer-plugin` | plugins | Log viewer plugin | **verified** | `plugin-log-viewer` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via plugin-log-viewer. |
| `backups-plugin` | plugins | Backups plugin | **intentional-difference** | `restore-attachment` | 081da28 / admin/v0.1.0-alpha.58 | AdminitY restores a full organization backup including media attachments on a fresh install (restore-attachment). The Tungsten backup plugin supports SQLite, PostgreSQL and MySQL databases, but it has no in-panel restore and does not restore media. |
| `calendar-plugin` | plugins | Calendar plugin | **verified** | `plugin-calendar` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via plugin-calendar. |
| `ai-assistants-over-mcp` | plugins | AI assistants over MCP | **verified** | `plugin-mcp-endpoint` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via plugin-mcp-endpoint. |
| `plugin-mechanism` | plugins | Plugin mechanism | **verified** | `plugin-registry` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via plugin-registry. |
| `notifications` | ui | Notifications | **verified** | `notifications-list-and-read` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via notifications-list-and-read. |
| `profile-and-settings` | ui | Profile and settings | **verified** | `profile-update` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via profile-update. |
| `tenancy` | tenancy | Tenancy | **verified** | `switch-organization` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via switch-organization. |
| `demo-app` | core | Demo app | **verified** | `demo-app-seeded` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via demo-app-seeded. |
| `benchmark` | core | Benchmark | **intentional-difference** | — | — | AdminitY measures dashboards with Go tests (internal/app/dashboard_bench_test.go, which fails on a value mismatch). Tungsten measures in the browser with bench/measure.mjs and under load with the k6 script bench/load.js; it has no Go benchmarks. The methods differ, so no shared browser scenario compares them. |
| `password-recovery` | auth | Password recovery | **verified** | `password-recovery-flow` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via password-recovery-flow. |
| `password-confirmation-and-idle-handling` | auth | Password confirmation and idle handling | **verified** | `auth-password-confirmation` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via auth-password-confirmation. |
| `user-dashboards` | dashboards | User dashboards | **verified** | `user-dashboards-crud` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via user-dashboards-crud. |
| `custom-pages` | dashboards | Custom pages | **verified** | `custom-pages-render` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via custom-pages-render. |
| `record-history-before-after` | forms | Record history (before/after) | **verified** | `record-history-audit` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via record-history-audit. |
| `mcp-api-keys` | plugins | MCP API keys | **verified** | `plugin-mcp-keys` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via plugin-mcp-keys. |
| `form-sections-tabs-wizards-and-repeaters` | forms | Form sections, tabs, wizards and repeaters | **verified** | `form-structured-layout` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via form-structured-layout. |
| `custom-row-and-header-actions` | lists | Custom row and header actions | **verified** | `custom-row-header-actions` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via custom-row-header-actions. |
| `markdown-fields-and-columns` | lists | Markdown fields and columns | **verified** | `markdown-field-render` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via markdown-field-render. |
| `media-galleries-and-private-files` | media | Media galleries and private files | **verified** | `media-gallery-private-access` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via media-gallery-private-access. |
| `translated-content-rtl-and-additional-languages` | ui | Translated content, RTL and additional languages | **intentional-difference** | — | — | Owner decision: shipped content locales are en and ru, and RTL layout is supported. Extra interface languages can be registered with Panel.AddLocale; the UI locale list, profile, appearance and translatable fields follow the server list (scripts/browser-locales.ts registers the RTL test locale he). Tungsten has seven built-in languages and translated content. |
| `application-settings` | ui | Application settings | **verified** | `app-settings-update` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via app-settings-update. |
| `custom-external-widget` | extensibility | Runtime external custom field/column/widget registration | **verified** | `external-custom-widget` | 081da28 / admin/v0.1.0-alpha.58 | Verified in both AdminitY (081da28) and Tungsten (admin/v0.1.0-alpha.58) via external-custom-widget. |

## AdminitY extensions (not parity rows)

| ID | Feature | Note |
| --- | --- | --- |
| `auth-constructor-temporary` | Auth constructor (temporary) | AdminitY extension for fastygo/auth configuration and export. Tungsten has no equivalent, so this is not a parity row. Its independent browser test is scripts/browser-auth.ts. |
