# ADR-0002: UI8Kit primitives generated into the monorepo

> Paths updated after the switch to [fastygo/core](https://github.com/fastygo/core): the admin core and design system live there.

Status: accepted
Date: 2026-12-30

## Decision

- ui8kit/codegen is vendored in `tools/codegen/` in fastygo/core (its own nested `go.mod` keeps its templ sources out of the core module). Nothing is published to a registry.
- `bun run generate` writes the Svelte runtime of every brick into `packages/ui/` (`@fastygo/core-ui`) in fastygo/core. `bun run generate:check` fails when `packages/ui` (`@fastygo/core-ui`) in fastygo/core differs from a fresh generation.
- `bun run verify:runtimes` generates each other runtime (react, vue, solid, webcomponent, templ, jinja2, twig, latte, minijinja, htmltemplate) one at a time into `temp/<runtime>/`, checks the output, and deletes it. `temp/` is gitignored.
- Generated Svelte `Input` does not support `bind:value`; components use `value` plus `oninput`.

## Consequences

Primitives stay reproducible from specs. Hand edits in `packages/ui` (`@fastygo/core-ui`) in fastygo/core are overwritten by generation.
