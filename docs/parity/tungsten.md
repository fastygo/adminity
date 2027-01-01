# Parity: AdminitY vs Tungsten

<!-- GENERATED FILE — do not edit by hand. Edit docs/parity/tungsten.parity.json and run `bun run parity:render`. -->

- **Tungsten reference:** `admin/v0.1.0-alpha.57` (commit `cbf0bf0`, pinned in `e2e/parity/tungsten.ref`)
- **AdminitY commit:** `e09dbb7`
- **Updated:** 2027-01-01
- **Summary (61 rows):** 10 verified, 2 partial, 5 intentional-difference, 44 unverified

Status definitions:
- `verified`: behavior confirmed by an automated Playwright parity scenario passing in BOTH AdminitY and Tungsten.
- `partial`: part of the Tungsten behavior is implemented, with concrete gaps noted.
- `intentional-difference`: deliberate architecture or UX difference accepted by the owner.
- `unverified`: claimed or pending; no automated cross-app scenario confirms parity yet.

| ID | Area | Feature | Status | Scenarios | Verified at | Note |
| --- | --- | --- | --- | --- | --- | --- |
| `single-binary-with-embedded-panel` | core | Single binary with embedded panel | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `resource-lists-generated-from-schema` | lists | Resource lists generated from schema | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `list-search` | lists | List search | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `list-sorting` | lists | List sorting | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at b1af94d); no cross-app Playwright scenario yet. |
| `list-filters` | lists | List filters | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 9e178a9); no cross-app Playwright scenario yet. |
| `list-tabs` | lists | List tabs | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at ef34761); no cross-app Playwright scenario yet. |
| `inline-toggles` | lists | Inline toggles | **partial** | `inline-cell-save` | e09dbb7 / admin/v0.1.0-alpha.57 | adminity(inline-cell-save): AdminitY Cell.svelte currently supports inline boolean toggles only, not inline text/number/money/select cell editing. |
| `column-visibility` | lists | Column visibility | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `pagination` | lists | Pagination | **intentional-difference** | — | — | Deliberate UX/API difference: Tungsten uses offset pagination with last-page jump; AdminitY uses cursor/keyset pagination (First/Prev/Next) over Entity v3. |
| `forms-with-validation` | forms | Forms with validation | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at R5); no cross-app Playwright scenario yet. |
| `detail-pages` | forms | Detail pages | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 84002cb); no cross-app Playwright scenario yet. |
| `relation-fields-belongs-to-many-to-many` | forms | Relation fields (belongs to, many to many) | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 84002cb); no cross-app Playwright scenario yet. |
| `rich-field-types-rich-text-dates-money-options` | forms | Rich field types (rich text, dates, money, options) | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `media-library-and-uploads` | media | Media library and uploads | **unverified** | `restore-attachment` | e09dbb7 / admin/v0.1.0-alpha.57 | tungsten(restore-attachment): Tungsten plugins/backup README explicitly omits in-panel restore and backs up only the database, not uploaded attachments. |
| `trash-and-soft-delete` | lists | Trash and soft delete | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `bulk-actions` | lists | Bulk actions | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at ef34761); no cross-app Playwright scenario yet. |
| `csv-export` | transfer | CSV export | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 9e178a9); no cross-app Playwright scenario yet. |
| `excel-export` | transfer | Excel export | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 9e178a9); no cross-app Playwright scenario yet. |
| `import` | transfer | Import | **verified** | `import-with-error` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via import-with-error. |
| `saved-views` | lists | Saved views | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 4ed270b); no cross-app Playwright scenario yet. |
| `roles-and-permissions` | security | Roles and permissions | **verified** | `roles-matrix` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via roles-matrix. |
| `sign-in` | auth | Sign-in | **verified** | `auth-sign-in`, `auth-sign-out` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via auth-sign-in, auth-sign-out. |
| `two-factor-sign-in` | auth | Two-factor sign-in | **verified** | `two-factor-setup` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via two-factor-setup. |
| `social-sign-in-and-connected-accounts` | auth | Social sign-in and connected accounts | **intentional-difference** | — | — | AdminitY ships built-in per-tenant social sign-in and connected accounts (tested via browser-social.ts and browser-social-tenants.ts); Tungsten demo-app delegates social auth to host app middleware without panel OAuth routes. |
| `impersonation` | auth | Impersonation | **verified** | `impersonation-flow` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via impersonation-flow. |
| `dashboards-with-charts` | dashboards | Dashboards with charts | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `global-search-ctrl-k` | ui | Global search (Ctrl+K) | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `dark-theme` | ui | Dark theme | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `skins` | ui | Skins | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at d30ac9b); no cross-app Playwright scenario yet. |
| `mobile-layout-and-menu` | ui | Mobile layout and menu | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 65071f9); no cross-app Playwright scenario yet. |
| `i18n-en-ru` | ui | i18n (en, ru) | **intentional-difference** | — | — | Deliberate owner decision: AdminitY ships English and Russian only (never Arabic), while Tungsten ships additional locales. |
| `strict-csp` | security | Strict CSP | **verified** | `strict-csp-headers` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via strict-csp-headers. |
| `server-side-rich-text-sanitizing` | security | Server-side rich text sanitizing | **verified** | `rich-text-sanitizing` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via rich-text-sanitizing. |
| `upload-content-checks` | media | Upload content checks | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 84002cb); no cross-app Playwright scenario yet. |
| `installer-and-cli-make-user` | core | Installer and CLI (make-user) | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 1174bda); no cross-app Playwright scenario yet. |
| `queue-monitor-plugin` | plugins | Queue monitor plugin | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at R7); no cross-app Playwright scenario yet. |
| `system-health-plugin` | plugins | System health plugin | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at R7); no cross-app Playwright scenario yet. |
| `log-viewer-plugin` | plugins | Log viewer plugin | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `backups-plugin` | plugins | Backups plugin | **unverified** | `restore-attachment` | e09dbb7 / admin/v0.1.0-alpha.57 | tungsten(restore-attachment): Tungsten plugins/backup README explicitly omits in-panel restore and backs up only the database, not uploaded attachments. |
| `calendar-plugin` | plugins | Calendar plugin | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 9e178a9); no cross-app Playwright scenario yet. |
| `ai-assistants-over-mcp` | plugins | AI assistants over MCP | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at R5); no cross-app Playwright scenario yet. |
| `plugin-mechanism` | plugins | Plugin mechanism | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at R7); no cross-app Playwright scenario yet. |
| `notifications` | ui | Notifications | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `profile-and-settings` | ui | Profile and settings | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 1174bda); no cross-app Playwright scenario yet. |
| `tenancy` | tenancy | Tenancy | **verified** | `switch-organization` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via switch-organization. |
| `demo-app` | core | Demo app | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 64a6d78); no cross-app Playwright scenario yet. |
| `benchmark` | core | Benchmark | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 5df2f61); no cross-app Playwright scenario yet. |
| `password-recovery` | auth | Password recovery | **verified** | `password-recovery-flow` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via password-recovery-flow. |
| `password-confirmation-and-idle-handling` | auth | Password confirmation and idle handling | **verified** | `auth-password-confirmation` | e09dbb7 / admin/v0.1.0-alpha.57 | Verified in both AdminitY (e09dbb7) and Tungsten (admin/v0.1.0-alpha.57) via auth-password-confirmation. |
| `user-dashboards` | dashboards | User dashboards | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `custom-pages` | dashboards | Custom pages | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `record-history-before-after` | forms | Record history (before/after) | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `mcp-api-keys` | plugins | MCP API keys | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 1174bda); no cross-app Playwright scenario yet. |
| `form-sections-tabs-wizards-and-repeaters` | forms | Form sections, tabs, wizards and repeaters | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `custom-row-and-header-actions` | lists | Custom row and header actions | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at ef34761); no cross-app Playwright scenario yet. |
| `markdown-fields-and-columns` | lists | Markdown fields and columns | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `media-galleries-and-private-files` | media | Media galleries and private files | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at 84002cb); no cross-app Playwright scenario yet. |
| `translated-content-rtl-and-additional-languages` | ui | Translated content, RTL and additional languages | **intentional-difference** | — | — | Deliberate owner decision: AdminitY ships en/ru only by default and supports extra locales via Panel.AddLocale. |
| `application-settings` | ui | Application settings | **unverified** | — | — | Migrated from legacy docs/parity-tungsten.md (previously claimed 'done' at Phase 4); no cross-app Playwright scenario yet. |
| `auth-constructor-temporary` | auth | Auth constructor (temporary) | **intentional-difference** | — | — | AdminitY-specific temporary fastygo/auth config/export section; not a Tungsten feature. |
| `custom-external-widget` | extensibility | Runtime external custom field/column/widget registration | **partial** | `external-custom-widget` | e09dbb7 / admin/v0.1.0-alpha.57 | adminity(external-custom-widget): AdminitY compiles Svelte components at build time and does not expose runtime JS widget registration without rebuilding. |
