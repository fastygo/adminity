# Parity: AdminitY vs Tungsten

<!-- GENERATED FILE — do not edit by hand. Edit docs/parity/tungsten.parity.json and run `bun run parity:render`. -->

- **Tungsten reference:** `admin/v0.1.0-alpha.57` (commit `cbf0bf0`, pinned in `e2e/parity/tungsten.ref`)
- **AdminitY commit:** `a199a7b`
- **Updated:** 2027-01-01
- **Summary (61 rows):** 39 verified, 3 partial, 5 intentional-difference, 14 unverified

Status definitions:
- `verified`: behavior confirmed by an automated Playwright parity scenario passing in BOTH AdminitY and Tungsten.
- `partial`: part of the Tungsten behavior is implemented, with concrete gaps noted.
- `intentional-difference`: deliberate architecture or UX difference accepted by the owner.
- `unverified`: claimed or pending; no automated cross-app scenario confirms parity yet.

| ID | Area | Feature | Status | Scenarios | Verified at | Note |
| --- | --- | --- | --- | --- | --- | --- |
| `single-binary-with-embedded-panel` | core | Single binary with embedded panel | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `resource-lists-generated-from-schema` | lists | Resource lists generated from schema | **verified** | `resource-list-schema-crud` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via resource-list-schema-crud. |
| `list-search` | lists | List search | **verified** | `list-search` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via list-search. |
| `list-sorting` | lists | List sorting | **verified** | `list-sorting` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via list-sorting. |
| `list-filters` | lists | List filters | **verified** | `list-filters` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via list-filters. |
| `list-tabs` | lists | List tabs | **verified** | `list-tabs` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via list-tabs. |
| `inline-toggles` | lists | Inline toggles | **partial** | `inline-cell-save` | a199a7b / admin/v0.1.0-alpha.57 | adminity(inline-cell-save): AdminitY Cell.svelte currently supports inline boolean toggles only, not inline text/number/money/select cell editing. |
| `column-visibility` | lists | Column visibility | **verified** | `column-visibility` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via column-visibility. |
| `pagination` | lists | Pagination | **intentional-difference** | — | — | Deliberate UX/API difference: Tungsten uses offset pagination with last-page jump; AdminitY uses cursor/keyset pagination (First/Prev/Next) over Entity v3. |
| `forms-with-validation` | forms | Forms with validation | **verified** | `form-validation-roundtrip` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via form-validation-roundtrip. |
| `detail-pages` | forms | Detail pages | **verified** | `detail-page-view` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via detail-page-view. |
| `relation-fields-belongs-to-many-to-many` | forms | Relation fields (belongs to, many to many) | **verified** | `relation-options-and-links` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via relation-options-and-links. |
| `rich-field-types-rich-text-dates-money-options` | forms | Rich field types (rich text, dates, money, options) | **verified** | `rich-field-types` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via rich-field-types. |
| `media-library-and-uploads` | media | Media library and uploads | **verified** | `media-upload-and-list` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via media-upload-and-list. |
| `trash-and-soft-delete` | lists | Trash and soft delete | **verified** | `trash-soft-delete-restore` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via trash-soft-delete-restore. |
| `bulk-actions` | lists | Bulk actions | **verified** | `bulk-actions` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via bulk-actions. |
| `csv-export` | transfer | CSV export | **verified** | `csv-export` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via csv-export. |
| `excel-export` | transfer | Excel export | **verified** | `excel-export` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via excel-export. |
| `import` | transfer | Import | **verified** | `import-with-error` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via import-with-error. |
| `saved-views` | lists | Saved views | **verified** | `saved-views-crud` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via saved-views-crud. |
| `roles-and-permissions` | security | Roles and permissions | **verified** | `roles-matrix` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via roles-matrix. |
| `sign-in` | auth | Sign-in | **verified** | `auth-sign-in`, `auth-sign-out` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via auth-sign-in, auth-sign-out. |
| `two-factor-sign-in` | auth | Two-factor sign-in | **verified** | `two-factor-setup` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via two-factor-setup. |
| `social-sign-in-and-connected-accounts` | auth | Social sign-in and connected accounts | **intentional-difference** | — | — | AdminitY ships built-in per-tenant social sign-in and connected accounts (tested via browser-social.ts and browser-social-tenants.ts); Tungsten demo-app delegates social auth to host app middleware without panel OAuth routes. |
| `impersonation` | auth | Impersonation | **verified** | `impersonation-flow` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via impersonation-flow. |
| `dashboards-with-charts` | dashboards | Dashboards with charts | **unverified** | `dashboard-charts` | a199a7b / admin/v0.1.0-alpha.57 | tungsten(dashboard-charts): evaluate: SyntaxError: Unexpected token '<', "<!DOCTYPE "... is not valid JSON |
| `global-search-ctrl-k` | ui | Global search (Ctrl+K) | **verified** | `global-search` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via global-search. |
| `dark-theme` | ui | Dark theme | **verified** | `dark-theme-toggle` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via dark-theme-toggle. |
| `skins` | ui | Skins | **partial** | `theme-skins-density` | a199a7b / admin/v0.1.0-alpha.57 | adminity(theme-skins-density): Theme skins controls not found on /admin/profile: Adminity Organization AC Acme Corp Dashboard CRM dashboard New dashboard CRM Reports SALES Activities Audit log Contacts Deals Intake Tasks SALES_EU Activities Audit log Contacts Deals Intake Tasks PL |
| `mobile-layout-and-menu` | ui | Mobile layout and menu | **verified** | `mobile-responsive-layout` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via mobile-responsive-layout. |
| `i18n-en-ru` | ui | i18n (en, ru) | **intentional-difference** | — | — | Deliberate owner decision: AdminitY ships English and Russian only (never Arabic), while Tungsten ships additional locales. |
| `strict-csp` | security | Strict CSP | **verified** | `strict-csp-headers` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via strict-csp-headers. |
| `server-side-rich-text-sanitizing` | security | Server-side rich text sanitizing | **verified** | `rich-text-sanitizing` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via rich-text-sanitizing. |
| `upload-content-checks` | media | Upload content checks | **verified** | `upload-content-validation` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via upload-content-validation. |
| `installer-and-cli-make-user` | core | Installer and CLI (make-user) | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 1174bda); no cross-app Playwright scenario yet. |
| `queue-monitor-plugin` | plugins | Queue monitor plugin | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at R7); no cross-app Playwright scenario yet. |
| `system-health-plugin` | plugins | System health plugin | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at R7); no cross-app Playwright scenario yet. |
| `log-viewer-plugin` | plugins | Log viewer plugin | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `backups-plugin` | plugins | Backups plugin | **unverified** | `restore-attachment` | a199a7b / admin/v0.1.0-alpha.57 | tungsten(restore-attachment): Tungsten plugins/backup README explicitly omits in-panel restore and backs up only the database, not uploaded attachments. |
| `calendar-plugin` | plugins | Calendar plugin | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 9e178a9); no cross-app Playwright scenario yet. |
| `ai-assistants-over-mcp` | plugins | AI assistants over MCP | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at R5); no cross-app Playwright scenario yet. |
| `plugin-mechanism` | plugins | Plugin mechanism | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at R7); no cross-app Playwright scenario yet. |
| `notifications` | ui | Notifications | **verified** | `notifications-list-and-read` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via notifications-list-and-read. |
| `profile-and-settings` | ui | Profile and settings | **verified** | `profile-update` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via profile-update. |
| `tenancy` | tenancy | Tenancy | **verified** | `switch-organization` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via switch-organization. |
| `demo-app` | core | Demo app | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `benchmark` | core | Benchmark | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 5df2f61); no cross-app Playwright scenario yet. |
| `password-recovery` | auth | Password recovery | **verified** | `password-recovery-flow` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via password-recovery-flow. |
| `password-confirmation-and-idle-handling` | auth | Password confirmation and idle handling | **verified** | `auth-password-confirmation` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via auth-password-confirmation. |
| `user-dashboards` | dashboards | User dashboards | **verified** | `user-dashboards-crud` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via user-dashboards-crud. |
| `custom-pages` | dashboards | Custom pages | **unverified** | `custom-pages-render` | a199a7b / admin/v0.1.0-alpha.57 | tungsten(custom-pages-render): Tungsten custom pages failed: {"count":5,"pgOk":false,"slug":"reports"} |
| `record-history-before-after` | forms | Record history (before/after) | **verified** | `record-history-audit` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via record-history-audit. |
| `mcp-api-keys` | plugins | MCP API keys | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 1174bda); no cross-app Playwright scenario yet. |
| `form-sections-tabs-wizards-and-repeaters` | forms | Form sections, tabs, wizards and repeaters | **verified** | `form-structured-layout` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via form-structured-layout. |
| `custom-row-and-header-actions` | lists | Custom row and header actions | **verified** | `custom-row-header-actions` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via custom-row-header-actions. |
| `markdown-fields-and-columns` | lists | Markdown fields and columns | **verified** | `markdown-field-render` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via markdown-field-render. |
| `media-galleries-and-private-files` | media | Media galleries and private files | **verified** | `media-gallery-private-access` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via media-gallery-private-access. |
| `translated-content-rtl-and-additional-languages` | ui | Translated content, RTL and additional languages | **intentional-difference** | — | — | Deliberate owner decision: AdminitY ships en/ru only by default and supports extra locales via Panel.AddLocale. |
| `application-settings` | ui | Application settings | **verified** | `app-settings-update` | a199a7b / admin/v0.1.0-alpha.57 | Verified in both AdminitY (a199a7b) and Tungsten (admin/v0.1.0-alpha.57) via app-settings-update. |
| `auth-constructor-temporary` | auth | Auth constructor (temporary) | **intentional-difference** | — | — | AdminitY-specific temporary fastygo/auth config/export section; not a Tungsten feature. |
| `custom-external-widget` | extensibility | Runtime external custom field/column/widget registration | **partial** | `external-custom-widget` | a199a7b / admin/v0.1.0-alpha.57 | adminity(external-custom-widget): AdminitY compiles Svelte components at build time and does not expose runtime JS widget registration without rebuilding. |
