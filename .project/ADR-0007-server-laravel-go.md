# ADR-0007: Laravel Go 0.7.0 and fastygo/server

Status: accepted
Date: 2026-12-30

## Context

Adminity runs on Laravel Go v0.7.0. The question was whether fastygo/server, fastygo/crm and fastygo/cms need an upgrade for 0.7.0.

## Decision

No change in those repositories. At server 10a6126, crm c38733c and cms e6f9742, none of their `go.mod` files require `go.laravel.com`. Server exposes a framework-neutral `net/http` handler and a `MuxRegistrar` interface (`pkg/mount`), so Laravel Go compatibility is the host application's concern. Adminity depends on Laravel Go v0.7.0 directly and mounts the panel as a plain handler.
