# Parity: Adminity vs Tungsten

Tungsten reference: tungstengo/tungsten at bffb5eb. Status is one of: done, partial, stub, planned.

| Feature | Tungsten reference | Adminity status | Commit |
| --- | --- | --- | --- |
| Single binary with embedded panel | README, admin embed | done | pending |
| Resource lists generated from schema | admin resources | done (Entity v3 at runtime) | pending |
| List search | admin list search | done | pending |
| List sorting | admin list sort | done (panel-side) | pending |
| List filters | admin filters | done | pending |
| List tabs | admin tabs | done | pending |
| Inline toggles | admin inline edit | done (boolean fields) | pending |
| Column visibility | admin columns | done | pending |
| Pagination | admin pagination | done (page and per-page over panel reads) | pending |
| Forms with validation | admin forms | done | pending |
| Detail pages | admin detail | done (inline edit, related records) | pending |
| Relation fields (belongs to, many to many) | admin relations | partial (belongs to labels and pickers; many to many basic) | pending |
| Rich field types (markdown, repeater, key/value) | admin fields | planned | pending |
| Media library and uploads | admin uploads | partial (uploads checked by bytes; no media library UI) | pending |
| Trash and soft delete | admin trash | done (panel trash) | pending |
| Bulk actions | admin bulk actions | done (delete, restore, force delete) | pending |
| CSV export | admin export | done | pending |
| Excel export | admin export | planned | pending |
| Import | admin import | planned | pending |
| Saved views | admin views | planned | pending |
| Roles and permissions | admin roles | done (role matrix and user role assignment) | pending |
| Sign-in | admin auth | done (development login admin / admin@123, dev mode only) | pending |
| Two-factor sign-in | admin 2FA | stub (deferred until Authfly OIDC) | pending |
| Impersonation | plugins/impersonation | done | pending |
| Dashboards with charts | admin dashboard | done (stat cards, line chart, breakdown) | pending |
| Global search (Ctrl+K) | admin search | done | pending |
| Dark theme | admin theme | done (system, light, dark, no FOUC) | pending |
| Skins | admin theme | partial (Sky, Minimal, Grafite placeholders) | pending |
| Mobile layout and menu | admin responsive | partial (mobile sheet menu; needs device checks) | pending |
| i18n (en, ru) | admin translations | partial (shell and common strings) | pending |
| Strict CSP | admin security | done (per-request nonce) | pending |
| Server-side rich text sanitizing | admin sanitizer | done | pending |
| Upload content checks | admin uploads | done | pending |
| Installer and CLI (make-user) | admin commands | done (install, make-user, backup) | pending |
| Queue monitor plugin | plugins | done | pending |
| System health plugin | plugins | done | pending |
| Log viewer plugin | plugins | done | pending |
| Backups plugin | plugins | done | pending |
| Calendar plugin | plugins | done | pending |
| AI assistants over MCP | plugins | partial (plugin page; server MCP with RBAC) | pending |
| Plugin mechanism | plugins API | partial (built-in plugins; no external plugin registration) | pending |
| Notifications | admin notifications | planned | pending |
| Profile and settings | admin profile | planned | pending |
| Tenancy | admin tenancy | planned | pending |
| Demo app | examples | partial (CRM sales demo seeded in development) | pending |
| Benchmark | benchmark | planned | pending |
