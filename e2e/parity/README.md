# Tungsten Parity Harness

Functional parity harness comparing **AdminitY** against **Tungsten** (`github.com/tungstengo/tungsten`) using one shared set of Playwright business scenarios and two app adapters. The goal is no worse than Tungsten. Parity is a floor and a regression net for basic admin UX, not a ceiling. A divergence in our favor is normal and is marked intentional-difference in [DIFFERENCES.md](DIFFERENCES.md).

## Files

- `e2e/parity/tungsten.ref` — single-line pin for the Tungsten tag or commit ref (currently `admin/v0.1.0-alpha.58`, commit `b5616e2`).
- `e2e/parity/scenarios.ts` — shared business scenarios (role, input data, steps, expected operation result, available actions, state after reload).
- `e2e/parity/adapters/adminity.ts` — builds and runs AdminitY on SQLite in temp directories with synthetic data and `tenants.json`.
- `e2e/parity/adapters/tungsten.ts` — clones (or reuses `--tungsten-dir`) Tungsten at the pinned ref, builds `demo-app`, migrates and seeds SQLite in a temp directory with `DEMO_TENANCY=1`, and runs the same scenarios.
- `e2e/parity/matrix.ts` — validates `docs/parity/tungsten.parity.json`, renders `docs/parity/tungsten.md` and `docs/parity-tungsten.md`, and updates statuses from a `--app both` run.
- `e2e/parity/runner.ts` — CLI entry point.

## Running

Validate the matrix and generated markdown (no browser required):

```bash
bun run parity:validate
```

Run the AdminitY side (used in CI on every push):

```bash
bun run parity -- --app adminity
```

Run both apps against the pinned Tungsten ref (or override with `--tungsten-ref`):

```bash
bun run parity -- --app both --tungsten-ref $(cat e2e/parity/tungsten.ref)
```

Run a single scenario or reuse a local Tungsten checkout:

```bash
bun run parity -- --app both --tungsten-ref admin/v0.1.0-alpha.58 --tungsten-dir /path/to/tungsten --scenario import-with-error
```

## Updating Statuses

Pass `--update-matrix` with `--app both` to update `docs/parity/tungsten.parity.json` and regenerate `docs/parity/tungsten.md` and `docs/parity-tungsten.md`:

```bash
bun run parity -- --app both --tungsten-ref <tag-or-sha> --update-matrix
```

Status rules:
- `verified`: every linked scenario passed in **both** AdminitY and Tungsten.
- `partial`: Tungsten passed while AdminitY has a confirmed gap (with reason recorded in `note`).
- `unverified`: no automated scenario covers the row yet, or Tungsten cannot run the scenario (reason recorded in `note`).
- `intentional-difference`: deliberate architecture/UX difference, including a divergence in our favor; never downgraded automatically by the runner. Each such row must have an entry in [DIFFERENCES.md](DIFFERENCES.md) that records what differs, why our behavior is better, who decided it, and the test in our suite that covers it.

## Monthly Parity Routine

The both-app parity jobs run on the monthly schedule `0 5 1 * *` UTC (08:00 MSK on the 1st) and on manual dispatch. They do not run on every Tungsten release.

When reviewing a new Tungsten release:
1. Update `e2e/parity/tungsten.ref` to the new tag.
2. Run `bun run parity -- --app both --tungsten-ref <new-tag> --update-matrix`.
3. Run `bun run parity:validate` and review any status changes in `docs/parity/tungsten.md`.
