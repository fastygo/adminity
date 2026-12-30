# ADR-0005: Skins, theme and icons

> Paths updated after the switch to [fastygo/core](https://github.com/fastygo/core): the admin core and design system live there.

Status: accepted
Date: 2026-12-30

## Decision

- Tokens follow the shadcn variable names. Paths are fixed in ADR-0001: `fastygo/core:packages/tokens/tokens.css` and `fastygo/core:packages/tokens/skins/{sky,minimal,grafite}.css`.
- The design track delivered the Sky, Minimal and Grafite skins in af1509c. Each defines light and dark tokens under `[data-skin="<name>"]`. Sky and Minimal originated from the tweakcn presets in codegen-x (Apache-2.0).
- Theme is system, light or dark. An inline script with the CSP nonce applies theme, skin and locale before first paint.
- Icons are Iconoir solid from `fastygo/core:packages/icons/solid/`, falling back to Iconoir regular in `fastygo/core:packages/icons/regular/` only where no proper solid icon exists (for example search, menu, edit-pencil, sun-light, half-moon).
- Spacing follows the UI8Kit 8+4 grid: 8px base step, 4px only inside controls. Controls are 40px tall, compact controls 32px. Corner radius uses the kit `--radius` scale.
- Tungsten sections and behavior are matched 1:1; sizes follow that grid rather than Tungsten pixel sizes.
