# Service level objectives

| Objective | Target | How it is checked |
| --- | --- | --- |
| Panel API availability | 99.9% of authenticated requests succeed (non-5xx) | HTTP status in server logs |
| List page latency | p95 under 300 ms for datasets up to 10,000 records on SQLite | `go test -bench` in `internal/panel` |
| Dashboard latency | p95 under 500 ms | benchmark |
| UI first load | built JS + CSS under 400 KB gzip is not required; raw bundle under 600 KB | size of `cmd/adminity/dist/assets` |
| Security headers | every panel response carries CSP with a per-request nonce | `internal/panel` tests |
| Dev login | never enabled unless development mode is explicit | `internal/panel` tests |
| Generated UI | `packages/ui` matches the generator | `bun run generate:check` in CI |
| Embedded UI | committed `cmd/adminity/dist` matches a fresh build | CI diff |
