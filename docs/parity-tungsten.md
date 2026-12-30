# Parity: Adminity vs Tungsten

Tungsten reference: tungstengo/tungsten at bffb5eb. Status is one of: done, partial, stub, planned.

| Feature | Tungsten reference | Adminity status | Commit |
| --- | --- | --- | --- |
| Single binary with embedded panel | README, admin embed | done | 64a6d78 |
| Resource lists generated from schema | admin resources | done (Entity v3 at runtime) | 64a6d78 |
| List search | admin list search | done | 64a6d78 |
| List sorting | admin list sort | done (panel-side) | 64a6d78 |
| List filters | admin filters | done | 64a6d78 |
| List tabs | admin tabs | done | 64a6d78 |
| Inline toggles | admin inline edit | done (boolean fields) | 64a6d78 |
| Column visibility | admin columns | done | 64a6d78 |
| Pagination | admin pagination | done (page and per-page over panel reads) | 64a6d78 |
| Forms with validation | admin forms | done | 64a6d78 |
| Detail pages | admin detail | done (inline edit, related records) | 64a6d78 |
| Relation fields (belongs to, many to many) | admin relations | partial (belongs to labels and pickers; many to many basic) | 64a6d78 |
| Rich field types (markdown, repeater, key/value) | admin fields | planned | 64a6d78 |
| Media library and uploads | admin uploads | partial (uploads checked by bytes; no media library UI) | 64a6d78 |
| Trash and soft delete | admin trash | done (panel trash) | 64a6d78 |
| Bulk actions | admin bulk actions | done (delete, restore, force delete) | 64a6d78 |
| CSV export | admin export | done | 64a6d78 |
| Excel export | admin export | planned | 64a6d78 |
| Import | admin import | planned | 64a6d78 |
| Saved views | admin views | planned | 64a6d78 |
| Roles and permissions | admin roles | done (role matrix and user role assignment) | 64a6d78 |
| Sign-in | admin auth | done (development login admin / admin@123, dev mode only) | 64a6d78 |
| Two-factor sign-in | admin 2FA | stub (deferred until Authfly OIDC) | 64a6d78 |
| Impersonation | plugins/impersonation | done | 64a6d78 |
| Dashboards with charts | admin dashboard | done (stat cards, line chart, breakdown) | 64a6d78 |
| Global search (Ctrl+K) | admin search | done | 64a6d78 |
| Dark theme | admin theme | done (system, light, dark, no FOUC) | 64a6d78 |
| Skins | admin theme | partial (Sky, Minimal, Grafite placeholders) | 64a6d78 |
| Mobile layout and menu | admin responsive | partial (mobile sheet menu; needs device checks) | 64a6d78 |
| i18n (en, ru) | admin translations | partial (shell and common strings) | 64a6d78 |
| Strict CSP | admin security | done (per-request nonce) | 64a6d78 |
| Server-side rich text sanitizing | admin sanitizer | done | 64a6d78 |
| Upload content checks | admin uploads | done | 64a6d78 |
| Installer and CLI (make-user) | admin commands | done (install, make-user, backup) | 64a6d78 |
| Queue monitor plugin | plugins | done | 64a6d78 |
| System health plugin | plugins | done | 64a6d78 |
| Log viewer plugin | plugins | done | 64a6d78 |
| Backups plugin | plugins | done | 64a6d78 |
| Calendar plugin | plugins | done | 64a6d78 |
| AI assistants over MCP | plugins | partial (plugin page; server MCP with RBAC) | 64a6d78 |
| Plugin mechanism | plugins API | partial (built-in plugins; no external plugin registration) | 64a6d78 |
| Notifications | admin notifications | planned | 64a6d78 |
| Profile and settings | admin profile | planned | 64a6d78 |
| Tenancy | admin tenancy | planned | 64a6d78 |
| Demo app | examples | partial (CRM sales demo seeded in development) | 64a6d78 |
| Benchmark | benchmark | done (`go test ./internal/panel -bench .`) | 0927e1f |
