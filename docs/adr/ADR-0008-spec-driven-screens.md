# ADR-0008: Spec-driven screens

> Paths updated after the switch to [fastygo/core](https://github.com/fastygo/core): the admin core and design system live there.

Status: accepted
Date: 2026-12-30

## Context

Only UI8Kit primitives are generated (ADR-0002). The screens in `web/src/components/` in fastygo/core are hand-written Svelte, and their
sizes, density and states live in `web/src/styles/app.css` in fastygo/core. Adminity needs the same screens for any runtime, including
Go `html/template` for a pure binary, React and Vue, following the specification approach of codegen-x/ui8kit.

## Decision

- `fastygo/core:packages/specs/` holds runtime-independent JSON specifications: design tokens, both densities, typography, component
  visuals, compositions, fields, layouts, screens, resource overrides, translations, icons and fixtures.
- `fastygo/core:packages/specs/spec.schema.json` and `fastygo/core:packages/specs/schema/` define the JSON Schema 2020-12 contracts.
- Figma Designer owns `fastygo/core:packages/specs/design/`. Engineering owns the other specifications and changes shared contracts
  together with the design track when visuals are affected.
- Visual values are token references or integer logical pixels on the 8+4 grid. Specifications contain no CSS or selectors.
- `bun run specs:check` and its tests run in CI.
- Scope of this step: the specification skeleton only. The generator, `tools/compose`, is the next step. It will generate
  Svelte directly into package folders without a registry; other runtimes will be generated into gitignored `temp/` for
  verification, starting with List, Form and TopBar.

## Consequences

Figma Designer can write the visual specifications now. Until the generator exists, the current screens remain as they are.
