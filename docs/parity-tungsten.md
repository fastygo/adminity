# Parity: Adminity vs Tungsten

Tungsten reference: tungstengo/tungsten at bffb5eb. Status is one of: done, partial, stub, planned.

| Feature | Tungsten reference | Adminity status | Commit |
| --- | --- | --- | --- |
| Single binary with embedded panel | README, admin embed | done | 64a6d78 |
| Resource lists generated from schema | admin resources | done (Entity v3 at runtime) | 64a6d78 |
| List search | admin list search | done | 64a6d78 |
| List sorting | admin list sort | done | b1af94d |
| List filters | admin filters | done (exact filters pushed down to core) | b1af94d |
| List tabs | admin tabs | done | 64a6d78 |
| Inline toggles | admin inline edit | done (boolean fields) | 64a6d78 |
| Column visibility | admin columns | done | 64a6d78 |
| Pagination | admin pagination | done (cursor/keyset API with First/Prev/Next) | b1af94d |
| Forms with validation | admin forms | done (CRM-managed fields read-only) | 0927e1f |
| Detail pages | admin detail | done (inline edit, related records) | 64a6d78 |
| Relation fields (belongs to, many to many) | admin relations | done (Combobox single + multiple chips) | 65071f9 |
| Rich field types (rich text, dates, money, options) | admin fields | done (RichText toolbar sanitized server-side, dates, money, options) | 65071f9 |
| Media library and uploads | admin uploads | done (Media library UI + uploads checked by bytes) | 4ed270b |
| Trash and soft delete | admin trash | done (panel trash) | 64a6d78 |
| Bulk actions | admin bulk actions | done (delete, restore, force delete) | 64a6d78 |
| CSV export | admin export | done | 64a6d78 |
| Excel export | admin export | done (OOXML .xlsx export) | 4ed270b |
| Import | admin import | done (CSV import with schema validation) | 4ed270b |
| Saved views | admin views | done (create, apply, delete per resource) | 4ed270b |
| Roles and permissions | admin roles | done (role matrix and user role assignment) | 64a6d78 |
| Sign-in | admin auth | done (development login admin / admin@123, dev mode only) | 64a6d78 |
| Two-factor sign-in | admin 2FA | stub (deferred behind auth port until Authfly OIDC) | 64a6d78 |
| Impersonation | plugins/impersonation | done | 64a6d78 |
| Dashboards with charts | admin dashboard | done (stat cards, line chart, breakdown) | 64a6d78 |
| Global search (Ctrl+K) | admin search | done | 64a6d78 |
| Dark theme | admin theme | done (system, light, dark, no FOUC) | 64a6d78 |
| Skins | admin theme | done (Sky, Minimal, Grafite + comfortable/compact density) | d30ac9b |
| Mobile layout and menu | admin responsive | done (mobile Sheet below 1024px, Playwright verified) | 65071f9 |
| i18n (en, ru) | admin translations | done (en and ru across shell, lists, forms, media, profile, notifications) | 4ed270b |
| Strict CSP | admin security | done (per-request nonce) | 64a6d78 |
| Server-side rich text sanitizing | admin sanitizer | done | 64a6d78 |
| Upload content checks | admin uploads | done | 64a6d78 |
| Installer and CLI (make-user) | admin commands | done (install, make-user, backup) | 64a6d78 |
| Queue monitor plugin | plugins | done | 64a6d78 |
| System health plugin | plugins | done | 64a6d78 |
| Log viewer plugin | plugins | done | 64a6d78 |
| Backups plugin | plugins | done | 64a6d78 |
| Calendar plugin | plugins | done | 64a6d78 |
| AI assistants over MCP | plugins | done (RBAC-checked MCP tool runner + server MCP endpoint) | 4ed270b |
| Plugin mechanism | plugins API | done (RegisterPlugin / ExternalPlugins API + built-in plugins) | 4ed270b |
| Notifications | admin notifications | done (TopBar bell, unread count, mark read) | 4ed270b |
| Profile and settings | admin profile | done (display name, email, locale, timezone, 2FA stub note) | 4ed270b |
| Tenancy | admin tenancy | done (dataset & column scoping, desktop/mobile switcher, SQLite migration) | 75585c5 |
| Demo app | examples | done (CRM sales preset demo seeded in development) | 64a6d78 |
| Benchmark | benchmark | done (`go test ./internal/panel -bench .`) | 5df2f61 |
