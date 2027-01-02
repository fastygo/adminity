# Parity: AdminitY vs Tungsten

<!-- GENERATED FILE — do not edit by hand. Edit docs/parity/tungsten.parity.json and run `bun run parity:render`. -->

- **Tungsten reference:** `admin/v0.1.0-alpha.59` (commit `22dc10a`, pinned in `e2e/parity/tungsten.ref`)
- **AdminitY commit:** `d0fb736`
- **Updated:** 2027-01-02
- **Summary (60 rows):** 54 verified, 0 partial, 6 intentional-difference, 0 unverified

Status definitions:
- `verified`: behavior confirmed by an automated Playwright parity scenario passing in BOTH AdminitY and Tungsten.
- `partial`: part of the Tungsten behavior is implemented, with concrete gaps noted.
- `intentional-difference`: deliberate architecture or UX difference accepted by the owner.
- `unverified`: claimed or pending; no automated cross-app scenario confirms parity yet.

| ID | Area | Feature | Status | Scenarios | Verified at | Note |
| --- | --- | --- | --- | --- | --- | --- |
| `single-binary-with-embedded-panel` | core | Single binary with embedded panel | **verified** | `single-binary-embedded-panel` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via single-binary-embedded-panel. |
| `resource-lists-generated-from-schema` | lists | Resource lists generated from schema | **verified** | `resource-list-schema-crud` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via resource-list-schema-crud. |
| `list-search` | lists | List search | **verified** | `list-search` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via list-search. |
| `list-sorting` | lists | List sorting | **verified** | `list-sorting` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via list-sorting. |
| `list-filters` | lists | List filters | **verified** | `list-filters` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via list-filters. |
| `list-tabs` | lists | List tabs | **verified** | `list-tabs` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via list-tabs. |
| `inline-toggles` | lists | Inline toggles | **verified** | `inline-cell-save` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via inline-cell-save. |
| `column-visibility` | lists | Column visibility | **verified** | `column-visibility` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via column-visibility. |
| `pagination` | lists | Pagination | **intentional-difference** | — | — | Both panels lack a last-page button. Tungsten shows "Page N of M" with Previous/Next (admin/ui/src/ResourceList.tsx). AdminitY uses cursors and shows the record count, "Page N of M" when the total is known, and First/Prev/Next. The difference is cursor versus offset paging, not a missing last page. |
| `forms-with-validation` | forms | Forms with validation | **verified** | `form-validation-roundtrip` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via form-validation-roundtrip. |
| `detail-pages` | forms | Detail pages | **verified** | `detail-page-view` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via detail-page-view. |
| `relation-fields-belongs-to-many-to-many` | forms | Relation fields (belongs to, many to many) | **verified** | `relation-options-and-links` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via relation-options-and-links. |
| `rich-field-types-rich-text-dates-money-options` | forms | Rich field types (rich text, dates, money, options) | **verified** | `rich-field-types` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via rich-field-types. |
| `media-library-and-uploads` | media | Media library and uploads | **verified** | `media-upload-and-list` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via media-upload-and-list. |
| `trash-and-soft-delete` | lists | Trash and soft delete | **verified** | `trash-soft-delete-restore` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via trash-soft-delete-restore. |
| `bulk-actions` | lists | Bulk actions | **verified** | `bulk-actions` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via bulk-actions. |
| `csv-export` | transfer | CSV export | **verified** | `csv-export` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via csv-export. |
| `excel-export` | transfer | Excel export | **verified** | `excel-export` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via excel-export. |
| `import` | transfer | Import | **verified** | `import-with-error` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via import-with-error. |
| `saved-views` | lists | Saved views | **verified** | `saved-views-crud` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via saved-views-crud. |
| `roles-and-permissions` | security | Roles and permissions | **verified** | `roles-matrix` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via roles-matrix. |
| `sign-in` | auth | Sign-in | **verified** | `auth-sign-in`, `auth-sign-out` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via auth-sign-in, auth-sign-out. |
| `two-factor-sign-in` | auth | Two-factor sign-in | **verified** | `two-factor-setup` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via two-factor-setup. |
| `social-sign-in-and-connected-accounts` | auth | Social sign-in and connected accounts | **intentional-difference** | — | — | AdminitY ships built-in per-tenant social sign-in and connected accounts with a two-factor challenge (browser-social.ts, browser-social-tenants.ts). Tungsten leaves social sign-in to the host application, but the Tungsten panel has its own two-factor authentication. |
| `impersonation` | auth | Impersonation | **verified** | `impersonation-flow` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via impersonation-flow. |
| `dashboards-with-charts` | dashboards | Dashboards with charts | **verified** | `dashboard-charts` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via dashboard-charts. |
| `global-search-ctrl-k` | ui | Global search (Ctrl+K) | **verified** | `global-search` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via global-search. |
| `dark-theme` | ui | Dark theme | **verified** | `dark-theme-toggle` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via dark-theme-toggle. |
| `skins` | ui | Skins | **verified** | `theme-skins-density` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via theme-skins-density. |
| `mobile-layout-and-menu` | ui | Mobile layout and menu | **verified** | `mobile-responsive-layout` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via mobile-responsive-layout. |
| `i18n-en-ru` | ui | i18n (en, ru) | **intentional-difference** | — | — | Owner decision: AdminitY ships English and Russian only. Tungsten ships seven built-in languages and does not include Russian. |
| `strict-csp` | security | Strict CSP | **verified** | `strict-csp-headers` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via strict-csp-headers. |
| `server-side-rich-text-sanitizing` | security | Server-side rich text sanitizing | **verified** | `rich-text-sanitizing` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via rich-text-sanitizing. |
| `upload-content-checks` | media | Upload content checks | **verified** | `upload-content-validation` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via upload-content-validation. |
| `installer-and-cli-make-user` | core | Installer and CLI (make-user) | **verified** | `cli-make-user-login` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via cli-make-user-login. |
| `queue-monitor-plugin` | plugins | Queue monitor plugin | **verified** | `plugin-queue-monitor` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via plugin-queue-monitor. |
| `system-health-plugin` | plugins | System health plugin | **verified** | `plugin-system-health` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via plugin-system-health. |
| `log-viewer-plugin` | plugins | Log viewer plugin | **verified** | `plugin-log-viewer` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via plugin-log-viewer. |
| `backups-plugin` | plugins | Backups plugin | **intentional-difference** | `restore-attachment` | d0fb736 / admin/v0.1.0-alpha.59 | AdminitY restores a full organization backup including media attachments on a fresh install (restore-attachment). The Tungsten backup plugin supports SQLite, PostgreSQL and MySQL databases, but it has no in-panel restore and does not restore media. |
| `calendar-plugin` | plugins | Calendar plugin | **verified** | `plugin-calendar` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via plugin-calendar. |
| `ai-assistants-over-mcp` | plugins | AI assistants over MCP | **verified** | `plugin-mcp-endpoint` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via plugin-mcp-endpoint. |
| `plugin-mechanism` | plugins | Plugin mechanism | **verified** | `plugin-registry` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via plugin-registry. |
| `notifications` | ui | Notifications | **verified** | `notifications-list-and-read` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via notifications-list-and-read. |
| `profile-and-settings` | ui | Profile and settings | **verified** | `profile-update` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via profile-update. |
| `tenancy` | tenancy | Tenancy | **verified** | `switch-organization` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via switch-organization. |
| `demo-app` | core | Demo app | **verified** | `demo-app-seeded` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via demo-app-seeded. |
| `benchmark` | core | Benchmark | **intentional-difference** | — | — | AdminitY measures dashboards with Go tests (internal/app/dashboard_bench_test.go, which fails on a value mismatch). Tungsten measures in the browser with bench/measure.mjs and under load with the k6 script bench/load.js; it has no Go benchmarks. The methods differ, so no shared browser scenario compares them. |
| `password-recovery` | auth | Password recovery | **verified** | `password-recovery-flow` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via password-recovery-flow. |
| `password-confirmation-and-idle-handling` | auth | Password confirmation and idle handling | **verified** | `auth-password-confirmation` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via auth-password-confirmation. |
| `user-dashboards` | dashboards | User dashboards | **verified** | `user-dashboards-crud` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via user-dashboards-crud. |
| `custom-pages` | dashboards | Custom pages | **verified** | `custom-pages-render` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via custom-pages-render. |
| `record-history-before-after` | forms | Record history (before/after) | **verified** | `record-history-audit` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via record-history-audit. |
| `mcp-api-keys` | plugins | MCP API keys | **verified** | `plugin-mcp-keys` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via plugin-mcp-keys. |
| `form-sections-tabs-wizards-and-repeaters` | forms | Form sections, tabs, wizards and repeaters | **verified** | `form-structured-layout` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via form-structured-layout. |
| `custom-row-and-header-actions` | lists | Custom row and header actions | **verified** | `custom-row-header-actions` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via custom-row-header-actions. |
| `markdown-fields-and-columns` | lists | Markdown fields and columns | **verified** | `markdown-field-render` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via markdown-field-render. |
| `media-galleries-and-private-files` | media | Media galleries and private files | **verified** | `media-gallery-private-access` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via media-gallery-private-access. |
| `translated-content-rtl-and-additional-languages` | ui | Translated content, RTL and additional languages | **intentional-difference** | — | — | Owner decision: shipped content locales are en and ru, and RTL layout is supported. Extra interface languages can be registered with Panel.AddLocale; the UI locale list, profile, appearance and translatable fields follow the server list (scripts/browser-locales.ts registers the RTL test locale he). Tungsten has seven built-in languages and translated content. |
| `application-settings` | ui | Application settings | **verified** | `app-settings-update` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via app-settings-update. |
| `custom-external-widget` | extensibility | Runtime external custom field/column/widget registration | **verified** | `external-custom-widget` | d0fb736 / admin/v0.1.0-alpha.59 | Verified in both AdminitY (d0fb736) and Tungsten (admin/v0.1.0-alpha.59) via external-custom-widget. |

## AdminitY extensions (not parity rows)

| ID | Feature | Note |
| --- | --- | --- |
| `auth-constructor-temporary` | Auth constructor (temporary) | AdminitY extension for fastygo/auth configuration and export. Tungsten has no equivalent, so this is not a parity row. Its independent browser test is scripts/browser-auth.ts. |
