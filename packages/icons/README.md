# Adminity icons

Iconoir 7.12.2 icons for Adminity, following [ADR-0001](../../docs/adr/ADR-0001-architecture-and-layout.md). See [the icon mapping](../../docs/icons-map.md) for the complete correspondence with Tungsten.

- `solid/<name>.svg`: Iconoir solid icons, including Adminity semantic names.
- `regular/<name>.svg`: Iconoir regular icons, used only when no good solid icon exists.
- `mapping.json`: Adminity semantic name to `iconoir`, `variant` (`solid` or `regular`), Tungsten `lucide` name, relative `path`, and optional Tungsten menu `aliases`.
- `LICENSE-iconoir`: Iconoir's MIT license, Copyright (c) 2021 Luca Burgio. Retain it when redistributing these icons.

There are 147 semantic icons: 73 solid and 74 regular. The `solid/` directory also retains the full set of 288 Iconoir solid icons under their original names, and `regular/` retains the existing regular icons used by `web/src/lib/Icon.svelte`. That loader looks in `solid/` first, then `regular/`, and falls back to `database`.

Every mapped SVG has a 24x24 viewBox and uses `currentColor`. White and black occur only as mask or clipping geometry and do not paint a visible color.

```js
import mapping from "./mapping.json";
const user = mapping["user"]; // user.path === "regular/user.svg"
```

Use semantic names with `web/src/lib/Icon.svelte`, for example `<Icon name="delete" />`. To resolve a Tungsten menu name such as `home`, look for that name in each entry's `aliases`.

This directory contains static assets and needs no separate build step.
