# ADR-0005: Skins, theme and icons

Status: accepted
Date: 2026-12-30

## Decision

- Tokens follow the shadcn variable names. Paths are fixed in ADR-0001: `packages/tokens/tokens.css` and `packages/tokens/skins/{sky,minimal,grafite}.css`.
- The current skin files are placeholders until the design track delivers the final skins. Sky and Minimal are adapted from the tweakcn presets in codegen-x (Apache-2.0). Grafite is a neutral grey placeholder.
- Theme is system, light or dark. An inline script with the CSP nonce applies theme, skin and locale before first paint.
- Icons are Iconoir solid only, from `packages/icons/solid/`.
- Spacing follows the UI8Kit 8+4 grid: 8px base step, 4px only inside controls.
