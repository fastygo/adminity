# Parity: AdminitY vs Tungsten

<!-- GENERATED FILE — do not edit by hand. Edit docs/parity/tungsten.parity.json and run `bun run parity:render`. -->

- **Tungsten reference:** `admin/v0.1.0-alpha.57` (commit `cbf0bf0`, pinned in `e2e/parity/tungsten.ref`)
- **AdminitY commit:** `a91fcc9`
- **Updated:** 2027-01-01
- **Summary (61 rows):** 49 verified, 2 partial, 7 intentional-difference, 3 unverified

Status definitions:
- `verified`: behavior confirmed by an automated Playwright parity scenario passing in BOTH AdminitY and Tungsten.
- `partial`: part of the Tungsten behavior is implemented, with concrete gaps noted.
- `intentional-difference`: deliberate architecture or UX difference accepted by the owner.
- `unverified`: claimed or pending; no automated cross-app scenario confirms parity yet.

| ID | Area | Feature | Status | Scenarios | Verified at | Note |
| --- | --- | --- | --- | --- | --- | --- |
| `single-binary-with-embedded-panel` | core | Single binary with embedded panel | **verified** | `single-binary-embedded-panel` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via single-binary-embedded-panel. |
| `resource-lists-generated-from-schema` | lists | Resource lists generated from schema | **verified** | `resource-list-schema-crud` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via resource-list-schema-crud. |
| `list-search` | lists | List search | **verified** | `list-search` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via list-search. |
| `list-sorting` | lists | List sorting | **verified** | `list-sorting` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via list-sorting. |
| `list-filters` | lists | List filters | **verified** | `list-filters` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via list-filters. |
| `list-tabs` | lists | List tabs | **verified** | `list-tabs` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via list-tabs. |
| `inline-toggles` | lists | Inline toggles | **partial** | `inline-cell-save` | a91fcc9 / admin/v0.1.0-alpha.57 | adminity(inline-cell-save): AdminitY Cell.svelte currently supports inline boolean toggles only, not inline text/number/money/select cell editing. |
| `column-visibility` | lists | Column visibility | **verified** | `column-visibility` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via column-visibility. |
| `pagination` | lists | Pagination | **intentional-difference** | — | — | Deliberate UX/API difference: Tungsten uses offset pagination with last-page jump; AdminitY uses cursor/keyset pagination (First/Prev/Next) over Entity v3. |
| `forms-with-validation` | forms | Forms with validation | **verified** | `form-validation-roundtrip` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via form-validation-roundtrip. |
| `detail-pages` | forms | Detail pages | **verified** | `detail-page-view` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via detail-page-view. |
| `relation-fields-belongs-to-many-to-many` | forms | Relation fields (belongs to, many to many) | **verified** | `relation-options-and-links` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via relation-options-and-links. |
| `rich-field-types-rich-text-dates-money-options` | forms | Rich field types (rich text, dates, money, options) | **verified** | `rich-field-types` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via rich-field-types. |
| `media-library-and-uploads` | media | Media library and uploads | **verified** | `media-upload-and-list` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via media-upload-and-list. |
| `trash-and-soft-delete` | lists | Trash and soft delete | **verified** | `trash-soft-delete-restore` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via trash-soft-delete-restore. |
| `bulk-actions` | lists | Bulk actions | **verified** | `bulk-actions` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via bulk-actions. |
| `csv-export` | transfer | CSV export | **verified** | `csv-export` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via csv-export. |
| `excel-export` | transfer | Excel export | **verified** | `excel-export` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via excel-export. |
| `import` | transfer | Import | **verified** | `import-with-error` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via import-with-error. |
| `saved-views` | lists | Saved views | **verified** | `saved-views-crud` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via saved-views-crud. |
| `roles-and-permissions` | security | Roles and permissions | **verified** | `roles-matrix` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via roles-matrix. |
| `sign-in` | auth | Sign-in | **verified** | `auth-sign-in`, `auth-sign-out` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via auth-sign-in, auth-sign-out. |
| `two-factor-sign-in` | auth | Two-factor sign-in | **verified** | `two-factor-setup` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via two-factor-setup. |
| `social-sign-in-and-connected-accounts` | auth | Social sign-in and connected accounts | **intentional-difference** | — | — | AdminitY ships built-in per-tenant social sign-in and connected accounts (tested via browser-social.ts and browser-social-tenants.ts); Tungsten demo-app delegates social auth to host app middleware without panel OAuth routes. |
| `impersonation` | auth | Impersonation | **verified** | `impersonation-flow` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via impersonation-flow. |
| `dashboards-with-charts` | dashboards | Dashboards with charts | **verified** | `dashboard-charts` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via dashboard-charts. |
| `global-search-ctrl-k` | ui | Global search (Ctrl+K) | **verified** | `global-search` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via global-search. |
| `dark-theme` | ui | Dark theme | **verified** | `dark-theme-toggle` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via dark-theme-toggle. |
| `skins` | ui | Skins | **verified** | `theme-skins-density` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via theme-skins-density. |
| `mobile-layout-and-menu` | ui | Mobile layout and menu | **verified** | `mobile-responsive-layout` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via mobile-responsive-layout. |
| `i18n-en-ru` | ui | i18n (en, ru) | **intentional-difference** | — | — | Deliberate owner decision: AdminitY ships English and Russian only (never Arabic), while Tungsten ships additional locales. |
| `strict-csp` | security | Strict CSP | **verified** | `strict-csp-headers` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via strict-csp-headers. |
| `server-side-rich-text-sanitizing` | security | Server-side rich text sanitizing | **verified** | `rich-text-sanitizing` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via rich-text-sanitizing. |
| `upload-content-checks` | media | Upload content checks | **verified** | `upload-content-validation` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via upload-content-validation. |
| `installer-and-cli-make-user` | core | Installer and CLI (make-user) | **verified** | `cli-make-user-login` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via cli-make-user-login. |
| `queue-monitor-plugin` | plugins | Queue monitor plugin | **verified** | `plugin-queue-monitor` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via plugin-queue-monitor. |
| `system-health-plugin` | plugins | System health plugin | **unverified** | `plugin-system-health` | a91fcc9 / admin/v0.1.0-alpha.57 | tungsten(plugin-system-health): Tungsten system health failed: HTTP 429 |
| `log-viewer-plugin` | plugins | Log viewer plugin | **verified** | `plugin-log-viewer` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via plugin-log-viewer. |
| `backups-plugin` | plugins | Backups plugin | **intentional-difference** | `restore-attachment` | a91fcc9 / admin/v0.1.0-alpha.57 | AdminitY passes full self-describing backup + media attachment restore on fresh install (restore-attachment); Tungsten plugins/backup intentionally omits in-panel restore and backs up only the SQLite database. |
| `calendar-plugin` | plugins | Calendar plugin | **verified** | `plugin-calendar` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via plugin-calendar. |
| `ai-assistants-over-mcp` | plugins | AI assistants over MCP | **verified** | `plugin-mcp-endpoint` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via plugin-mcp-endpoint. |
| `plugin-mechanism` | plugins | Plugin mechanism | **verified** | `plugin-registry` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via plugin-registry. |
| `notifications` | ui | Notifications | **verified** | `notifications-list-and-read` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via notifications-list-and-read. |
| `profile-and-settings` | ui | Profile and settings | **verified** | `profile-update` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via profile-update. |
| `tenancy` | tenancy | Tenancy | **unverified** | `switch-organization` | a91fcc9 / admin/v0.1.0-alpha.57 | tungsten(switch-organization): Tungsten tenant switch failed: {"ok":true,"status":200,"before":"Amsterdam","target":"Berlin","after":"Amsterdam","count":8} |
| `demo-app` | core | Demo app | **verified** | `demo-app-seeded` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via demo-app-seeded. |
| `benchmark` | core | Benchmark | **intentional-difference** | — | — | Go testing.B microbenchmarks live in fastygo/core/panel and tungsten/bench respectively rather than in browser E2E scenarios. |
| `password-recovery` | auth | Password recovery | **verified** | `password-recovery-flow` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via password-recovery-flow. |
| `password-confirmation-and-idle-handling` | auth | Password confirmation and idle handling | **verified** | `auth-password-confirmation` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via auth-password-confirmation. |
| `user-dashboards` | dashboards | User dashboards | **verified** | `user-dashboards-crud` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via user-dashboards-crud. |
| `custom-pages` | dashboards | Custom pages | **unverified** | `custom-pages-render` | a91fcc9 / admin/v0.1.0-alpha.57 | tungsten(custom-pages-render): Tungsten custom pages failed: {"count":5,"pgOk":false,"slug":"","results":[{"slug":"reports","status":429},{"slug":"queue","status":429},{"slug":"health","status":429},{"slug":"backups","status":429},{"slug":"calendar","status":429}]} |
| `record-history-before-after` | forms | Record history (before/after) | **verified** | `record-history-audit` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via record-history-audit. |
| `mcp-api-keys` | plugins | MCP API keys | **verified** | `plugin-mcp-keys` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via plugin-mcp-keys. |
| `form-sections-tabs-wizards-and-repeaters` | forms | Form sections, tabs, wizards and repeaters | **verified** | `form-structured-layout` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via form-structured-layout. |
| `custom-row-and-header-actions` | lists | Custom row and header actions | **verified** | `custom-row-header-actions` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via custom-row-header-actions. |
| `markdown-fields-and-columns` | lists | Markdown fields and columns | **verified** | `markdown-field-render` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via markdown-field-render. |
| `media-galleries-and-private-files` | media | Media galleries and private files | **verified** | `media-gallery-private-access` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via media-gallery-private-access. |
| `translated-content-rtl-and-additional-languages` | ui | Translated content, RTL and additional languages | **intentional-difference** | — | — | Deliberate owner decision: AdminitY ships en/ru only by default and supports extra locales via Panel.AddLocale. |
| `application-settings` | ui | Application settings | **verified** | `app-settings-update` | a91fcc9 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a91fcc9) and Tungsten (admin/v0.1.0-alpha.57) via app-settings-update. |
| `auth-constructor-temporary` | auth | Auth constructor (temporary) | **intentional-difference** | — | — | AdminitY-specific temporary fastygo/auth config/export section; not a Tungsten feature. |
| `custom-external-widget` | extensibility | Runtime external custom field/column/widget registration | **partial** | `external-custom-widget` | a91fcc9 / admin/v0.1.0-alpha.57 | adminity(external-custom-widget): AdminitY compiles Svelte components at build time and does not expose runtime JS widget registration without rebuilding. |
