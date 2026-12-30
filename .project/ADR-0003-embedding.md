# ADR-0003: Embedding the built UI

Status: accepted
Date: 2026-12-30

## Decision

The Vite build writes to `cmd/adminity/dist`, which is committed and embedded with `//go:embed all:dist`. `go build ./cmd/adminity` then yields one binary with the panel inside, without Node on the build machine.

CI rebuilds the UI and fails if the committed `cmd/adminity/dist` differs, so the committed build stays reproducible from sources (`bun install --frozen-lockfile && bun run build:ui`).

`index.html` contains the nonce placeholder `__CSP_NONCE__`, replaced per request, including on the inline theme script.
