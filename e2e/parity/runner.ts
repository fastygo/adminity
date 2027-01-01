import { writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { runAdminityScenarios } from "./adapters/adminity.ts";
import { runTungstenScenarios } from "./adapters/tungsten.ts";
import {
  applyRunReportToMatrix,
  countByStatus,
  loadMatrix,
  readTungstenRef,
  saveMatrix,
  validateMatrix,
  writeRenderedMarkdown,
} from "./matrix.ts";
import { PARITY_SCENARIOS, SCENARIO_BY_ID } from "./scenarios.ts";
import type { ParityRunReport } from "./types.ts";

const repoRoot = resolve(import.meta.dir, "..", "..");

function parseArgs(argv: string[]) {
  const args = {
    app: "adminity" as "adminity" | "tungsten" | "both",
    tungstenRef: "",
    tungstenDir: "",
    scenario: "",
    output: "",
    updateMatrix: false,
    validate: false,
    render: false,
  };

  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--app") args.app = argv[++i] as "adminity" | "tungsten" | "both";
    else if (a === "--tungsten-ref") args.tungstenRef = argv[++i] ?? "";
    else if (a === "--tungsten-dir") args.tungstenDir = argv[++i] ?? "";
    else if (a === "--scenario") args.scenario = argv[++i] ?? "";
    else if (a === "--output") args.output = argv[++i] ?? "";
    else if (a === "--update-matrix") args.updateMatrix = true;
    else if (a === "--validate") args.validate = true;
    else if (a === "--render") args.render = true;
    else if (a === "--help" || a === "-h") {
      console.log(
        "Usage: bun run parity -- --app adminity|tungsten|both [--tungsten-ref <ref>] [--tungsten-dir <path>] [--scenario <id>] [--output <file.json>] [--update-matrix] [--validate] [--render]",
      );
      process.exit(0);
    }
  }
  return args;
}

const opts = parseArgs(process.argv.slice(2));

if (opts.render) {
  const matrix = loadMatrix(repoRoot);
  writeRenderedMarkdown(repoRoot, matrix);
  console.log("Rendered docs/parity/tungsten.md and docs/parity-tungsten.md");
  process.exit(0);
}

if (opts.validate) {
  const errs = validateMatrix(repoRoot);
  if (errs.length > 0) {
    console.error("Parity matrix validation failed:");
    for (const e of errs) console.error(" -", e);
    process.exit(1);
  }
  const matrix = loadMatrix(repoRoot);
  const counts = countByStatus(matrix.rows);
  console.log(`Parity matrix valid (${matrix.rows.length} rows): ${JSON.stringify(counts)}`);
  process.exit(0);
}

if (!["adminity", "tungsten", "both"].includes(opts.app)) {
  console.error(`Invalid --app value: ${opts.app}. Expected adminity|tungsten|both.`);
  process.exit(1);
}

const tungstenRef = opts.tungstenRef || readTungstenRef(repoRoot);
const scenarios = opts.scenario
  ? [SCENARIO_BY_ID.get(opts.scenario)].filter((s): s is NonNullable<typeof s> => Boolean(s))
  : [...PARITY_SCENARIOS];

if (scenarios.length === 0) {
  console.error(`Unknown scenario id: ${opts.scenario}`);
  process.exit(1);
}

const report: ParityRunReport = {
  runAt: new Date().toISOString(),
  mode: opts.app,
  tungstenRef,
};

if (opts.app === "adminity" || opts.app === "both") {
  console.log(`[parity] Running ${scenarios.length} scenarios on AdminitY...`);
  report.adminity = await runAdminityScenarios(repoRoot, scenarios);
  for (const o of report.adminity.outcomes) {
    console.log(`  [adminity] ${o.scenarioId}: ${o.status.toUpperCase()} (${o.durationMs}ms) — ${o.operationResult}`);
  }
}

if (opts.app === "tungsten" || opts.app === "both") {
  console.log(`[parity] Running ${scenarios.length} scenarios on Tungsten (${tungstenRef})...`);
  report.tungsten = await runTungstenScenarios(tungstenRef, scenarios, opts.tungstenDir || undefined);
  for (const o of report.tungsten.outcomes) {
    console.log(`  [tungsten] ${o.scenarioId}: ${o.status.toUpperCase()} (${o.durationMs}ms) — ${o.operationResult}`);
  }
}

const outPath = opts.output || join(tmpdir(), "adminity-parity-last-run.json");
writeFileSync(outPath, JSON.stringify(report, null, 2) + "\n");
console.log(`[parity] Wrote JSON report to ${outPath}`);

if (opts.updateMatrix) {
  const current = loadMatrix(repoRoot);
  const updated = applyRunReportToMatrix(current, report);
  saveMatrix(repoRoot, updated);
  writeRenderedMarkdown(repoRoot, updated);
  console.log(`[parity] Updated matrix and rendered markdown: ${JSON.stringify(countByStatus(updated.rows))}`);
}

// Exit non-zero only if a scenario expected to pass on the chosen app failed unexpectedly,
// OR if running adminity-only mode and any verified scenario regressed.
const matrix = loadMatrix(repoRoot);
const verifiedScenarioIds = new Set(
  matrix.rows.filter((r) => r.status === "verified").flatMap((r) => r.scenarioIds),
);

const regressions: string[] = [];
for (const o of report.adminity?.outcomes ?? []) {
  if (verifiedScenarioIds.has(o.scenarioId) && o.status !== "passed") {
    regressions.push(`adminity:${o.scenarioId}=${o.status}`);
  }
}
for (const o of report.tungsten?.outcomes ?? []) {
  if (verifiedScenarioIds.has(o.scenarioId) && o.status !== "passed") {
    regressions.push(`tungsten:${o.scenarioId}=${o.status}`);
  }
}

if (regressions.length > 0) {
  console.error(`[parity] Regressions in verified scenarios: ${regressions.join(", ")}`);
  process.exit(1);
}
