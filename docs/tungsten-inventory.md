# Tungsten UI inventory

Source: [tungstengo/tungsten](https://github.com/tungstengo/tungsten), commit `bffb5eb`. License: MIT.
Tungsten is a Go admin panel for Laravel for Go, with a React 19 frontend and Tailwind CSS v4. The frontend reads and writes through the JSON API under `/admin/api` (`admin/docs/testing.md`, `admin/ui/src/api.ts`).

All repository paths below are relative to the Tungsten repository. `ui/` is shorthand for `admin/ui/src/`. This is a source review; the application was not run.

## Shell and application screens

| Section | What Tungsten provides | Files |
| --- | --- | --- |
| Admin shell | Sidebar 240px wide from `md` (768px) upward: brand, notification bell, tenant picker, search trigger, grouped resource/page menu, counts, user menu at the bottom. | `ui/App.tsx`, `ui/menu.ts`, `ui/Brand.tsx`, `ui/Breadcrumbs.tsx`, `ui/PageTitle.tsx`, `admin/menu.go`, `admin/brand.go` |
| Mobile navigation | Below 768px the sidebar is hidden. A top bar contains a native `<select>` navigation menu, search, notifications and user menu. It is not a sheet. | `ui/App.tsx` (lines 138, 342 onward) |
| Login and account recovery | Sign-in at `/admin/login`, two-factor challenge, forgot/reset password, idle timeout, password confirmation for sensitive actions. | `ui/Login.tsx`, `ui/PasswordPages.tsx`, `ui/idle.ts`, `admin/auth.go`, `admin/twofactor.go`, `admin/reset.go`, `admin/idle.go`, `admin/docs/access.md`, `admin/docs/security.md` |
| Home dashboard | Stat cards, line and bar charts, multiple series, half-width charts, latest five records per resource. | `ui/Dashboard.tsx`, `ui/Widgets.tsx`, `ui/ticks.ts`, `admin/dashboard.go`, `admin/widgets.go`, `admin/widget/widget.go`, `admin/docs/dashboard.md` |
| User dashboards | Users build their own dashboards from visible lists and share them within a tenant. | `ui/DashboardsPage.tsx`, `admin/dashboards.go`, `admin/docs/user-dashboards.md` |
| Resource list and table | Search, sorting, typed cells, column visibility, inline editing, totals across filtered rows, row action menu, pagination with current and last page numbers. | `ui/ResourceList.tsx`, `ui/TableTools.tsx`, `ui/cells.tsx`, `ui/InlineEdit.tsx`, `ui/listState.ts`, `admin/columns.go`, `admin/column/`, `admin/rows.go`, `admin/docs/tables.md` |
| Filters and tabs | Filter chips: select, boolean, belongs-to, date range, number range, text, tags. Fixed tabs with counts, starting with All. | `ui/Filters.tsx`, `admin/filters.go`, `admin/filter/filter.go`, `admin/tabs.go`, `admin/docs/filters-and-tabs.md` |
| Saved views | Each user saves filters, search and sorting as a named view. | `ui/Views.tsx`, `admin/views.go`, `admin/docs/pages-and-settings.md` |
| Create and edit form | Validated create/edit forms, sections, columns, tabs, wizard steps, conditional fields, repeaters, uploads, unsaved-change guard. | `ui/RecordForm.tsx`, `ui/fields.tsx`, `ui/fields-extra.tsx`, `ui/fields-repeater.tsx`, `ui/fields-rich.tsx`, `ui/conditions.ts`, `admin/form.go`, `admin/field/`, `admin/docs/forms.md` |
| Record detail and relations | `/admin/r/{resource}/{id}`: values grouped into cards, inline editing, HasMany lists, BelongsTo links, many-to-many links, history. Related records open in dialogs. | `ui/RecordView.tsx`, `ui/DetailEdit.tsx`, `ui/RelatedForm.tsx`, `admin/relation.go`, `admin/pivot.go`, `admin/docs/detail-and-relations.md` |
| Actions and bulk actions | Bulk action bar for selected rows, row actions, header actions; confirmation, input forms, password re-entry; built-in bulk delete. | `ui/Actions.tsx`, `ui/ActionForm.tsx`, `ui/ConfirmDialog.tsx`, `admin/actions.go`, `admin/action/action.go`, `admin/docs/actions.md` |
| Trash | Per-resource soft delete with `Meta.SoftDeletes`; restore, permanently delete, and trash-specific actions, each permission-controlled. | `admin/trash.go`, `ui/ResourceList.tsx`, `ui/Actions.tsx`, `admin/docs/resources.md`, `admin/docs/actions.md` |
| Export CSV / Excel | Streamed CSV and Excel downloads respecting filters, search, sort and visible columns; requires `OpExport`; neutralizes spreadsheet formulas. | `admin/export.go`, `admin/xlsx.go`, `ui/TableTools.tsx`, `admin/docs/tables.md` |
| Import CSV | Atomic CSV import with dry-run validation errors. | `ui/Import.tsx`, `admin/import.go`, `admin/docs/filters-and-tabs.md` |
| Global search / Ctrl+K | Command palette searches across resources within the user's permissions. Keyboard shortcut help dialog. | `ui/CommandPalette.tsx`, `ui/Shortcuts.tsx`, `admin/search.go`, `admin/commands.go` |
| Media | File and gallery uploads, media library fields, alt text, thumbnails, private files, lightbox. | `ui/fields-media.tsx`, `ui/Lightbox.tsx`, `ui/uploads.ts`, `admin/media.go`, `admin/upload.go`, `admin/files.go`, `admin/docs/media.md` |
| Users | No separate built-in user-management screen was found: the application exposes users as an ordinary resource, as in the demo. Profile editing is optional. | `demo-app/panel/users.go`, `admin/profile.go`, `ui/Pages.tsx`, `admin/docs/access.md`, `admin/docs/roles.md` |
| Roles | Permission matrix: role by resource by operation. | `ui/RolesPage.tsx`, `admin/roles.go`, `admin/docs/roles.md` |
| Profile and security | Profile name, email and password; two-factor security settings; one-time secret reveal dialog. | `ui/Pages.tsx`, `ui/SecurityPage.tsx`, `ui/Reveal.tsx`, `admin/profile.go`, `admin/twofactor.go` |
| Settings | App-wide settings form built from ordinary form fields. | `ui/Pages.tsx`, `admin/settings.go`, `admin/docs/pages-and-settings.md` |
| Custom pages | Pages at `/admin/p/{slug}` composed of widgets, Markdown, tables and forms. | `ui/CustomPage.tsx`, `admin/pages.go`, `admin/page/`, `admin/docs/pages-and-settings.md` |
| Activity log | Global activity feed with cursor-style previous/next navigation, and per-record history with before/after values. | `ui/Activity.tsx`, `admin/activity.go`, `admin/docs/events.md` |
| Notifications and toasts | Notification bell with unread count; success/error toasts in a polite live region; warning banners. | `ui/Bell.tsx`, `admin/notifications.go`, `ui/App.tsx`, `ui/ErrorBanner.tsx` |
| Tenancy | Tenant switcher; resources, roles and data narrowed to the active tenant. | `ui/App.tsx`, `admin/tenancy.go`, `admin/docs/tenancy.md` |
| Localization and translations | English, Arabic, German, Spanish, French, Brazilian Portuguese, Turkish; RTL support; translated content and tags. | `ui/i18n.ts`, `ui/locales/`, `ui/contentLocale.ts`, `admin/locale.go`, `admin/tags.go`, `admin/docs/languages.md`, `admin/docs/tags-and-translations.md` |
| Theme and appearance | Appearance page: choose theme, System/Light/Dark mode and comfortable/compact density; immediate changes stored in localStorage. | `ui/AppearancePage.tsx`, `ui/UserMenu.tsx`, `ui/theme.ts`, `ui/themes.css`, `admin/theme.go`, `admin/docs/themes.md`, `admin/docs/branding.md` |
| Errors and loading | Loading spinner, error banner and retry state, not-found page. | `ui/App.tsx`, `ui/ErrorBanner.tsx`, `ui/wording.ts` |

## Official plugins

Plugin extension points: `admin/plugin.go`, `ui/extensions.tsx`, `admin/docs/plugins.md`, `admin/docs/custom-components.md`. There are seven official plugins.

| Plugin | UI and behavior | Files |
| --- | --- | --- |
| Backups | Daily and on-demand database backups, retention list, download. Restoration is manual; there is intentionally no one-click restore. | `plugins/backup/backup.go`, `plugins/backup/page.go`, `plugins/backup/dump.go`, `admin/docs/backups.md` |
| Calendar | Month, week and list views; single-day and multi-day records; tones; links to records; create from a day; truncation notice for large ranges. | `plugins/calendar/calendar.go`, `plugins/calendar/events.go`, `plugins/calendar/assets/calendar.js`, `admin/docs/calendar.md` |
| Health | Checks database, cache, storage, queue, scheduler and production settings whenever opened. | `plugins/health/health.go`, `plugins/health/checks.go`, `plugins/health/page.go`, `admin/docs/system-health.md` |
| Impersonation | "Sign in as" after confirmation; persistent banner with "Back to my account"; audited start and end. | `plugins/impersonate/impersonate.go`, `ui/App.tsx`, `admin/docs/impersonation.md` |
| Log viewer | Application warnings and errors: level, message, fields, host; search, level and date filters, detail view, delete. Separate from the user activity log. | `plugins/logs/logs.go`, `plugins/logs/resource.go`, `plugins/logs/capture.go`, `admin/docs/log-viewer.md` |
| MCP / AI assistants | Read-only assistant access; create keys (shown once), expiration and revocation; access logging. | `plugins/mcp/mcp.go`, `plugins/mcp/keys.go`, `plugins/mcp/access.go`, `admin/docs/mcp.md` |
| Queue monitor | Pending, delayed, running and failed jobs; hourly charts; per-job statistics; retry one or many failed jobs; delete; scheduler task history retained 14 days. | `plugins/queue/queue.go`, `plugins/queue/page.go`, `plugins/queue/resources.go`, `plugins/queue/record.go`, `admin/docs/queue-monitor.md` |

## Form and column types

- Form fields (`admin/docs/forms.md`, `admin/field/field.go`, `admin/field/more.go`): `field.Text`, `field.Textarea`, `field.Email`, `field.Password`, `field.Number`, `field.Money`, `field.Select`, `field.Radio`, `field.CheckboxList`, `field.Toggle`, `field.Date`, `field.DateTime`, `field.Time`, `field.Color`, `field.Slug`, `field.Tags`, `field.BelongsTo`, `field.BelongsToMany`, `field.File`, `field.Media`, `field.Markdown`, `field.RichText`, `field.KeyValue`, `field.Repeater`, `field.Hidden`.
- Table columns (`admin/docs/tables.md`, `admin/column/column.go`): `column.Text`, `column.Number`, `column.Money`, `column.Badge`, `column.Boolean`, `column.Toggle`, `column.Date`, `column.BelongsTo`, `column.BelongsToMany`, `column.Image`, `column.Media`, `column.Tags`, `column.Color`, `column.KeyValue`, `column.Repeater`, `column.Markdown`.

## Design tokens

Sources: `admin/ui/src/styles.css`, `admin/ui/src/themes.css`, `admin/docs/themes.md`, `admin/ui/src/theme.ts`.

### Colors

Each cell is light / dark. Colors use CSS `light-dark()`; an unset or inherited token keeps the Classic value.

| Token | Classic | Slate | Contrast |
| --- | --- | --- | --- |
| `--color-canvas` | `#f7f6f3` / `#141413` | `#f4f5f7` / `#0e1116` | `#ffffff` / `#000000` |
| `--color-surface` | `#ffffff` / `#1c1b1a` | `#ffffff` / `#161a21` | `#ffffff` / `#0b0b0b` |
| `--color-surface-sunken` | `#f1efea` / `#252422` | `#eef0f3` / `#1d222b` | `#f0f0f0` / `#1a1a1a` |
| `--color-line` | `#e5e2db` / `#302e2b` | `#e1e4e9` / `#262c36` | `#8a8a8a` / `#6e6e6e` |
| `--color-line-strong` | `#d3cfc6` / `#423f3b` | `#c9ced7` / `#353d4a` | `#4d4d4d` / `#a3a3a3` |
| `--color-ink` | `#1c1b19` / `#eceae5` | `#141922` / `#e7eaf0` | `#000000` / `#ffffff` |
| `--color-ink-muted` | `#625e56` / `#aaa59c` | `#4f5867` / `#a3abb8` | `#2e2e2e` / `#e0e0e0` |
| `--color-ink-faint` | `#6c6861` / `#98938e` | `#636b78` / `#8b929f` | `#575757` / `#b8b8b8` |
| `--color-accent` | `#3b5bdb` / `#8ea4ff` | `#4f46e5` / `#9295ff` | `#0040c1` / `#9cc2ff` |
| `--color-accent-soft` | `#e8ecfc` / `#232a45` | `#eceeff` / `#23264a` | `#e3ecff` / `#0d2550` |
| `--color-on-accent` | `#ffffff` / `#10142a` | Inherited | Inherited |
| `--color-positive` | `#237a4b` / `#6cc893` | `#0f7a5a` / `#5fd0a6` | `#005c2e` / `#7ff0b0` |
| `--color-positive-soft` | `#e3f2e8` / `#1a2e22` | `#e2f4ee` / `#122b24` | `#ddf5e7` / `#04301a` |
| `--color-warning` | `#94590a` / `#e7b464` | Inherited | `#6b3d00` / `#ffd27a` |
| `--color-warning-soft` | `#fbf0dc` / `#33291a` | Inherited | `#fff0d6` / `#3a2600` |
| `--color-danger` | `#b42318` / `#f28b82` | Inherited | `#a10f05` / `#ffaaa3` |
| `--color-danger-soft` | `#fdecea` / `#3a1f1d` | Inherited | `#ffe5e2` / `#45100c` |
| `--color-on-danger` | `#ffffff` / `#2b0b08` | Inherited | Inherited |
| `--color-sidebar` | `#f2f1ed` / `#181817` | `#eceef2` / `#12151b` | `#f5f5f5` / `#000000` |
| `--color-positive-on-ink` | `#7fd3a1` / `#1f6b42` | Inherited | Inherited |
| `--color-danger-on-ink` | `#fca5a5` / `#b42318` | Inherited | Inherited |
| `--color-series-1` | `#257de0` / `#338ced` | Inherited | Inherited |
| `--color-series-2` | `#f47230` / `#e76624` | Inherited | Inherited |
| `--color-series-3` | `#00b894` / `#00a888` | Inherited | Inherited |
| `--color-series-4` | `#f2a600` / `#d28e05` | Inherited | Inherited |
| `--color-series-5` | `#ee7fac` / `#e24d8b` | Inherited | Inherited |
| `--color-series-6` | `#008a17` / `#0aac23` | Inherited | Inherited |

Tungsten's accent is its brand primary color. In shadcn, `--primary` serves that purpose, whereas `--accent` is the hover/selected surface; map Tungsten accent to shadcn primary and Tungsten accent-soft to shadcn accent.
Tungsten defines six chart series and does not cycle them; charts include a legend, hover values and an accessible table.

### Typography, radii, shadows

| Token / property | Value |
| --- | --- |
| Sans and headings | IBM Plex Sans, self-hosted variable font, weights 100-900, SIL OFL 1.1; fallback ui-sans-serif, system-ui, sans-serif. Latin and Latin Extended subsets. |
| Monospace | ui-monospace, Cascadia Code, SF Mono, Consolas, monospace |
| Body text | Mainly `text-sm` (14px / 20px); also `text-xs` (12px / 16px), `text-base` (16px / 24px), and arbitrary 8, 10, 11, 13, 15 and 28px sizes |
| Weights and numbers | 400 normal, 500 medium, 600 semibold; tabular figures in tables and definition lists |
| Classic radii | Tailwind defaults: `rounded` 4px, `rounded-md` 6px, `rounded-lg` 8px, `rounded-xl` 12px; also 3px and full rounding |
| Slate radii | md 4px, lg 5px (0.3125rem), xl 7px (0.4375rem) |
| Contrast radii | Inherits Classic radii |
| Shadows | `--shadow-card`, `--shadow-lift`, `--shadow-pop`; separate dark values. Slate and Contrast use hairlines instead of card shadows. |
| Focus | 2px solid accent outline, 2px offset; Contrast theme uses 3px |
| Motion | Pop 180-200ms, rise 260ms, easing `cubic-bezier(0.16, 1, 0.3, 1)`; reduced-motion override |

### Density and responsive layout

- Comfortable density uses Tailwind's default `--spacing: 0.25rem` (4px per step).
- Compact density sets `--spacing: 0.215rem` (3.44px per step, 86% of default), scaling every padding and size derived from it (`admin/ui/src/styles.css`).
- Mode, theme and density are independent browser preferences (`admin:mode`, `admin:theme`, `admin:density`). `admin/views/shell.html` applies them in a nonce-protected inline script before first paint.
- Sidebar: 240px (`w-60`); brand row: 56px (`h-14`). Common button/input height: 36px (`h-9`); smaller controls 32px (`h-8`). Icons are mostly 16px, with 14px, 18px, 20px and 24px also used.
- List header on desktop: 32px horizontal padding; below 768px: 16px. Table scrolls horizontally and pins the action column to the inline end.
- Responsive classes primarily switch at Tailwind `md` (768px), often using desktop-style `max-md:` and `max-sm:` overrides.

### Grid conflicts

Scanned Tailwind spacing and sizing classes in `admin/ui/src` and plugin sources. Counts are textual occurrences, not a rendered audit. Adminity follows the approved rule: 8px layout grid, 4px steps only inside small controls.

| Comfortable size | Compact size | Occurrences | Example classes | Example file | Adminity replacement |
| ---: | ---: | ---: | --- | --- | --- |
| 1px | 0.86px | 11 | `-mb-px`, `w-px`, `h-px`, `py-px` | `admin/ui/src/Views.tsx` | Only hairlines / borders |
| 2px | 1.72px | 64 | `mt-0.5`, `py-0.5`, `gap-0.5`, `p-0.5` | `admin/ui/src/PasswordPages.tsx` | 0px layout; 4px inside small controls |
| 4px | 3.44px | 114 | `gap-1`, `mt-1`, `py-1`, `px-1` | `admin/ui/src/Filters.tsx` | Keep only inside small controls; otherwise 0px or 8px |
| 4.5px | 3.87px | 1 | `start-[4.5px]` | `admin/ui/src/Activity.tsx` | 0px layout; 4px inside small controls |
| 6px | 5.16px | 109 | `gap-1.5`, `px-1.5`, `py-1.5`, `mt-1.5` | `admin/ui/src/fields-extra.tsx` | 0px layout; 4px inside small controls |
| 8px | 6.88px | 175 | `gap-2`, `py-2`, `px-2`, `mt-2` | `admin/ui/src/RecordForm.tsx` | Keep |
| 10px | 8.60px | 59 | `px-2.5`, `gap-2.5`, `py-2.5`, `size-2.5` | `admin/ui/src/App.tsx` | 8px |
| 12px | 10.32px | 205 | `px-3`, `gap-3`, `py-3`, `p-3` | `admin/ui/src/UserMenu.tsx` | Keep only inside small controls; otherwise 8px or 16px |
| 14px | 12.04px | 54 | `size-3.5`, `px-3.5`, `py-3.5`, `h-3.5` | `admin/ui/src/UserMenu.tsx` | 16px |
| 16px | 13.76px | 242 | `size-4`, `px-4`, `gap-4`, `mt-4` | `admin/ui/src/App.tsx` | Keep |
| 18px | 15.48px | 2 | `size-[18px]` | `admin/ui/src/App.tsx` | 16px |
| 20px | 17.20px | 117 | `px-5`, `size-5`, `p-5`, `pt-5` | `admin/ui/src/CustomPage.tsx` | Keep only inside small controls; otherwise 16px or 24px |
| 24px | 20.64px | 50 | `size-6`, `mb-6`, `p-6`, `mt-6` | `admin/ui/src/fields-media.tsx` | Keep |
| 28px | 24.08px | 17 | `size-7`, `h-7`, `mb-7`, `w-7` | `admin/ui/src/DashboardsPage.tsx` | Keep only inside small controls; otherwise 24px or 32px |
| 32px | 27.52px | 88 | `h-8`, `size-8`, `px-8`, `pt-8` | `admin/ui/src/Filters.tsx` | Keep |
| 36px | 30.96px | 68 | `h-9`, `ps-9`, `pe-9`, `size-9` | `admin/ui/src/App.tsx` | 40px comfortable; 32px compact |
| 40px | 34.40px | 21 | `h-10`, `mt-10`, `p-10`, `w-10` | `admin/ui/src/Login.tsx` | Keep |
| 44px | 37.84px | 7 | `h-11`, `size-11` | `admin/ui/src/RolesPage.tsx` | 40px or 48px |
| 48px | 41.28px | 8 | `py-12`, `w-12`, `h-12` | `admin/ui/src/Login.tsx` | Keep |
| 56px | 48.16px | 4 | `size-14`, `h-14`, `top-14` | `admin/ui/src/fields.tsx` | Keep |
| 64px | 55.04px | 11 | `pb-16` | `admin/ui/src/DashboardsPage.tsx` | Keep |
| 72px | 61.92px | 1 | `w-[4.5rem]` | `admin/ui/src/AppearancePage.tsx` | Keep numeric size; replace arbitrary syntax with a token |
| 80px | 68.80px | 1 | `h-20` | `admin/ui/src/fields-media.tsx` | Keep |
| 96px | 82.56px | 2 | `w-24`, `size-24` | `admin/ui/src/Dashboard.tsx` | Keep |
| 112px | 96.32px | 2 | `h-28`, `min-w-28` | `admin/ui/src/DashboardsPage.tsx` | Keep |
| 128px | 110.08px | 2 | `min-w-32` | `admin/ui/src/fields-extra.tsx` | Keep |
| 144px | 123.84px | 2 | `w-36`, `min-h-36` | `admin/ui/src/fields-extra.tsx` | Keep |
| 160px | 137.60px | 6 | `max-w-40`, `h-40` | `admin/ui/src/Filters.tsx` | Keep |
| 176px | 151.36px | 2 | `min-w-44`, `size-44` | `admin/ui/src/Actions.tsx` | Keep |
| 184px | 158.24px | 2 | `min-h-[11.5rem]` | `admin/ui/src/fields-extra.tsx` | Keep numeric size; replace arbitrary syntax with a token |
| 208px | 178.88px | 1 | `min-w-52` | `admin/ui/src/UserMenu.tsx` | Keep |
| 224px | 192.64px | 2 | `min-w-56`, `w-56` | `admin/ui/src/Filters.tsx` | Keep |
| 240px | 206.40px | 4 | `max-h-60`, `w-60` | `admin/ui/src/fields.tsx` | Keep |
| 256px | 220.16px | 2 | `max-w-64` | `admin/ui/src/Breadcrumbs.tsx` | Keep |
| 288px | 247.68px | 3 | `max-h-72`, `w-72` | `admin/ui/src/Filters.tsx` | Keep |
| 320px | 275.20px | 3 | `max-w-80`, `w-80` | `admin/ui/src/cells.tsx` | Keep |
| 384px | 330.24px | 3 | `max-w-96`, `max-h-96` | `admin/ui/src/cells.tsx` | Keep |

Every nonzero compact-density value derived from the 3.44px unit conflicts with the 8+4 grid, including values that are aligned in comfortable density. For example, a compact 36px control becomes 30.96px and compact 16px padding becomes 13.76px.

Additional differences: Classic uses a 6px control radius, and Slate uses 5px and 7px radii. Adminity uses the UI8Kit radius scale (0, 4, 8, 12, 16px). One-pixel borders and focus rings are allowed exceptions; shadows are decorative.

Behavioral differences from the requested Adminity design: Tungsten switches to its mobile menu below 768px and uses a native select; Adminity uses a Sheet below 1024px. Tungsten resource lists use numbered pages; Adminity's backend uses cursor pagination.

## Icons

Tungsten uses **Lucide**, locked at `lucide-react` 1.94.0 (ISC). See `admin/ui/package.json`, `admin/ui/package-lock.json`, `admin/ui/src/icons.ts` and `admin/icons.go`. Mapping and verification: [icons-map.md](icons-map.md).

### Lucide components (147)

| Lucide icon | Source files |
| --- | --- |
| `Activity` | `ui/icons.ts` |
| `ArrowDown` | `ui/DashboardsPage.tsx`, `ui/ResourceList.tsx`, `ui/fields-repeater.tsx` |
| `ArrowDownRight` | `ui/Widgets.tsx` |
| `ArrowRight` | `ui/Dashboard.tsx` |
| `ArrowUp` | `ui/DashboardsPage.tsx`, `ui/ResourceList.tsx`, `ui/fields-repeater.tsx` |
| `ArrowUpRight` | `ui/Widgets.tsx` |
| `Award` | `ui/icons.ts` |
| `Banknote` | `ui/icons.ts` |
| `BedDouble` | `ui/icons.ts` |
| `Bell` | `ui/Bell.tsx`, `ui/icons.ts` |
| `Bold` | `ui/fields-extra.tsx`, `ui/fields-rich.tsx` |
| `BookOpen` | `ui/icons.ts` |
| `Bookmark` | `ui/Views.tsx`, `ui/icons.ts` |
| `BookmarkPlus` | `ui/Views.tsx` |
| `Box` | `ui/icons.ts` |
| `Briefcase` | `ui/icons.ts` |
| `Bug` | `ui/icons.ts` |
| `Building2` | `ui/icons.ts` |
| `Calendar` | `ui/icons.ts` |
| `CalendarCheck` | `ui/icons.ts` |
| `CalendarDays` | `ui/icons.ts` |
| `Camera` | `ui/icons.ts` |
| `Car` | `ui/icons.ts` |
| `ChartColumn` | `ui/App.tsx`, `ui/icons.ts` |
| `ChartPie` | `ui/icons.ts` |
| `Check` | `ui/AppearancePage.tsx`, `ui/Filters.tsx`, `ui/RecordForm.tsx`, `ui/Reveal.tsx` and 3 more |
| `CheckCheck` | `ui/Bell.tsx` |
| `ChevronDown` | `ui/Filters.tsx` |
| `ChevronLeft` | `ui/Activity.tsx`, `ui/Lightbox.tsx`, `ui/RecordForm.tsx`, `ui/ResourceList.tsx` and 3 more |
| `ChevronRight` | `ui/Activity.tsx`, `ui/Breadcrumbs.tsx`, `ui/Lightbox.tsx`, `ui/RecordForm.tsx` and 4 more |
| `ChevronsUpDown` | `ui/App.tsx`, `ui/ResourceList.tsx`, `ui/UserMenu.tsx`, `ui/fields.tsx` |
| `Circle` | `ui/icons.ts` |
| `CircleAlert` | `ui/App.tsx`, `ui/Bell.tsx` |
| `CircleCheck` | `ui/App.tsx`, `ui/Bell.tsx`, `ui/ErrorBanner.tsx`, `ui/Import.tsx` and 1 more |
| `CircleQuestionMark` | `ui/Hint.tsx` |
| `ClipboardList` | `ui/icons.ts` |
| `Clock` | `ui/Login.tsx`, `ui/icons.ts` |
| `Cloud` | `ui/icons.ts` |
| `Code` | `ui/icons.ts` |
| `Coffee` | `ui/icons.ts` |
| `Columns3` | `ui/TableTools.tsx` |
| `Copy` | `ui/Reveal.tsx`, `ui/SecurityPage.tsx` |
| `CornerDownLeft` | `ui/CommandPalette.tsx` |
| `CreditCard` | `ui/icons.ts` |
| `Database` | `ui/icons.ts` |
| `DoorOpen` | `ui/icons.ts` |
| `Dot` | `ui/Actions.tsx` |
| `Download` | `ui/SecurityPage.tsx`, `ui/TableTools.tsx` |
| `Dumbbell` | `ui/icons.ts` |
| `Ellipsis` | `ui/Actions.tsx` |
| `ExternalLink` | `ui/Lightbox.tsx` |
| `Eye` | `ui/Login.tsx` |
| `EyeOff` | `ui/Login.tsx` |
| `FileText` | `ui/fields-media.tsx`, `ui/fields.tsx`, `ui/icons.ts` |
| `FileUp` | `ui/Import.tsx` |
| `Flag` | `ui/icons.ts` |
| `Folder` | `ui/icons.ts` |
| `Gauge` | `ui/icons.ts` |
| `Gift` | `ui/icons.ts` |
| `Globe` | `ui/icons.ts` |
| `GraduationCap` | `ui/icons.ts` |
| `Hammer` | `ui/icons.ts` |
| `Heading2` | `ui/fields-extra.tsx`, `ui/fields-rich.tsx` |
| `Headphones` | `ui/icons.ts` |
| `Heart` | `ui/icons.ts` |
| `History` | `ui/Activity.tsx`, `ui/App.tsx` |
| `Hotel` | `ui/icons.ts` |
| `House` | `ui/icons.ts` |
| `Image` | `ui/icons.ts` |
| `ImageIcon` | `ui/cells.tsx` |
| `ImagePlus` | `ui/fields-media.tsx`, `ui/fields-rich.tsx` |
| `ImageUp` | `ui/fields.tsx` |
| `Inbox` | `ui/icons.ts` |
| `Info` | `ui/Bell.tsx` |
| `Italic` | `ui/fields-extra.tsx`, `ui/fields-rich.tsx` |
| `Key` | `ui/icons.ts` |
| `KeyRound` | `ui/Pages.tsx`, `ui/SecurityPage.tsx` |
| `Keyboard` | `ui/UserMenu.tsx` |
| `Landmark` | `ui/icons.ts` |
| `Languages` | `ui/UserMenu.tsx` |
| `Layers` | `ui/icons.ts` |
| `LayoutDashboard` | `ui/App.tsx`, `ui/CommandPalette.tsx` |
| `LayoutGrid` | `ui/DashboardsPage.tsx`, `ui/icons.ts` |
| `Leaf` | `ui/icons.ts` |
| `LifeBuoy` | `ui/icons.ts` |
| `Link2` | `ui/fields-extra.tsx`, `ui/fields-rich.tsx` |
| `List` | `ui/fields-extra.tsx`, `ui/fields-rich.tsx`, `ui/icons.ts` |
| `ListChecks` | `ui/icons.ts` |
| `ListOrdered` | `ui/fields-rich.tsx` |
| `LoaderCircle` | `ui/ActionForm.tsx`, `ui/Activity.tsx`, `ui/App.tsx`, `ui/CommandPalette.tsx` and 19 more |
| `Lock` | `ui/icons.ts` |
| `LogOut` | `ui/UserMenu.tsx` |
| `Mail` | `ui/icons.ts` |
| `MailCheck` | `ui/PasswordPages.tsx` |
| `Map` | `ui/icons.ts` |
| `MapPin` | `ui/icons.ts` |
| `Megaphone` | `ui/icons.ts` |
| `MessageCircle` | `ui/icons.ts` |
| `MessageSquare` | `ui/icons.ts` |
| `Minus` | `ui/cells.tsx` |
| `Monitor` | `ui/AppearancePage.tsx`, `ui/UserMenu.tsx` |
| `Moon` | `ui/AppearancePage.tsx`, `ui/UserMenu.tsx` |
| `Newspaper` | `ui/icons.ts` |
| `Package` | `ui/icons.ts` |
| `Palette` | `ui/UserMenu.tsx`, `ui/icons.ts` |
| `Pencil` | `ui/Actions.tsx`, `ui/DashboardsPage.tsx`, `ui/DetailEdit.tsx`, `ui/InlineEdit.tsx` and 1 more |
| `Percent` | `ui/icons.ts` |
| `Phone` | `ui/icons.ts` |
| `Plane` | `ui/icons.ts` |
| `Plus` | `ui/CommandPalette.tsx`, `ui/Dashboard.tsx`, `ui/DashboardsPage.tsx`, `ui/ResourceList.tsx` and 2 more |
| `Puzzle` | `ui/icons.ts` |
| `Quote` | `ui/fields-rich.tsx` |
| `Receipt` | `ui/icons.ts` |
| `RemoveFormatting` | `ui/fields-rich.tsx` |
| `Search` | `ui/App.tsx`, `ui/CommandPalette.tsx`, `ui/Filters.tsx`, `ui/ResourceList.tsx` and 1 more |
| `Server` | `ui/icons.ts` |
| `Settings` | `ui/App.tsx`, `ui/icons.ts` |
| `Share2` | `ui/DashboardsPage.tsx` |
| `Shield` | `ui/icons.ts` |
| `ShieldCheck` | `ui/App.tsx`, `ui/RolesPage.tsx`, `ui/SecurityPage.tsx`, `ui/UserMenu.tsx` |
| `ShieldOff` | `ui/SecurityPage.tsx` |
| `Ship` | `ui/icons.ts` |
| `ShoppingBag` | `ui/icons.ts` |
| `ShoppingCart` | `ui/icons.ts` |
| `Sparkles` | `ui/icons.ts` |
| `Star` | `ui/icons.ts` |
| `Stethoscope` | `ui/icons.ts` |
| `Store` | `ui/icons.ts` |
| `Sun` | `ui/AppearancePage.tsx`, `ui/UserMenu.tsx` |
| `Tag` | `ui/icons.ts` |
| `Tags` | `ui/icons.ts` |
| `Terminal` | `ui/icons.ts` |
| `Ticket` | `ui/icons.ts` |
| `Trash2` | `ui/Actions.tsx`, `ui/DashboardsPage.tsx`, `ui/fields-extra.tsx`, `ui/fields-repeater.tsx` |
| `TrendingUp` | `ui/icons.ts` |
| `TriangleAlert` | `ui/Bell.tsx`, `ui/CustomPage.tsx`, `ui/ErrorBanner.tsx`, `ui/Import.tsx` and 3 more |
| `Truck` | `ui/icons.ts` |
| `Upload` | `ui/Import.tsx`, `ui/fields-media.tsx`, `ui/fields.tsx` |
| `User` | `ui/icons.ts` |
| `UserRound` | `ui/UserMenu.tsx` |
| `Users` | `ui/icons.ts` |
| `Utensils` | `ui/icons.ts` |
| `Video` | `ui/icons.ts` |
| `Wallet` | `ui/icons.ts` |
| `Warehouse` | `ui/icons.ts` |
| `Wrench` | `ui/icons.ts` |
| `X` | `ui/Actions.tsx`, `ui/DashboardsPage.tsx`, `ui/Filters.tsx`, `ui/Import.tsx` and 8 more |

### Configurable menu names (114)

`activity`, `award`, `banknote`, `bar-chart`, `bed`, `bed-double`, `bell`, `book`, `book-open`, `bookmark`, `box`, `briefcase`, `bug`, `building`, `building-2`, `calendar`, `calendar-check`, `calendar-days`, `camera`, `campaign`, `car`, `chart`, `chart-column`, `chart-pie`, `clipboard`, `clock`, `cloud`, `code`, `coffee`, `coupon`, `credit-card`, `database`, `discount`, `door`, `door-open`, `dumbbell`, `file`, `file-text`, `flag`, `folder`, `gauge`, `gift`, `globe`, `graduation-cap`, `grid`, `hammer`, `headphones`, `heart`, `home`, `hotel`, `house`, `image`, `inbox`, `invoice`, `key`, `landmark`, `layers`, `layout-grid`, `leaf`, `life-buoy`, `list`, `list-checks`, `lock`, `mail`, `map`, `map-pin`, `megaphone`, `message`, `message-circle`, `message-square`, `money`, `news`, `newspaper`, `order`, `package`, `palette`, `percent`, `phone`, `pie-chart`, `plane`, `plugin`, `puzzle`, `receipt`, `report`, `restaurant`, `school`, `server`, `settings`, `shield`, `ship`, `shipping`, `shop`, `shopping-bag`, `shopping-cart`, `sparkles`, `star`, `stethoscope`, `store`, `support`, `tag`, `tags`, `tasks`, `terminal`, `ticket`, `tool`, `trending-up`, `truck`, `user`, `users`, `utensils`, `video`, `wallet`, `warehouse`, `wrench`.

Unknown menu names fall back to `Circle`. Literal icon assignments in demo data and plugins use the same registry. Other SVGs are brand logos, charts, QR codes and density previews.
