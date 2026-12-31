# ADR-0011: Schema-first Svelte pipeline and thin app (supersedes ADR-0010)

- **Status:** Accepted (2026-12-31)
- **Supersedes:** [ADR-0010](ADR-0010-build-profiles.md) (`-tags html` runtime and `-tags cms` build profile)

## Context

The dual-runtime `html/template` profile (`-tags html`) and multi-module `cms` build profile added maintenance overhead and slowed 1:1 parity with Tungsten.

## Decision

1. **Single schema-first UI pipeline:** Adminity builds its admin UI exclusively from Entity v3 schemas and JSON screen specs via `fastygo/core`'s `fastygo-compose build` CLI: `generate → vite → go:embed`, producing a single self-contained binary.
2. **Thin app:** Adminity holds only its own CRM schemas, specs (`design/modules/crm/`), Go actions/wiring (`internal/app/`), and `en`/`ru` i18n. Primitives, skins, the generator, and the Go panel API live in `fastygo/core`.
3. **No committed generated screens:** `web/generated/` is gitignored and regenerated at build time. Custom UI logic uses a custom-component slot (`{ "custom": "Name", "src": "...", "props": {} }`) in the spec rather than editing generated code.
4. **No CMS profile, no `html/template` runtime:** The `-tags cms` and `-tags html` build profiles are removed. CI runs against the `sqlite` and `postgres` database matrix plus Playwright browser smoke/parity checks.

## Consequences

- Single runtime, single build pipeline, and clean separation between `fastygo/core` and thin apps.
- See `fastygo/core` `ADR-0006-schema-first-svelte-pipeline.md` for the core contract and compiler details.
