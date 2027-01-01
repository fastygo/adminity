// Exports the core contract and module manifest list from Go, composes per-module screens,
// and validates or builds the panel bundle for Adminity, Starter, Cabinet, or Tasks.
// usage: bun scripts/build-ui.ts <screens|build|check|test|starter|cabinet|tasks>
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dir, "..");
const mode = process.argv[2];
if (!["screens", "build", "check", "test", "starter", "cabinet", "tasks"].includes(mode)) {
  console.error("usage: bun scripts/build-ui.ts <screens|build|check|test|starter|cabinet|tasks>");
  process.exit(1);
}

function run(cmd: string[]): number {
  const p = Bun.spawnSync(cmd, { cwd: root, env: process.env, stdout: "inherit", stderr: "inherit" });
  return p.exitCode ?? 1;
}

const cli = join(root, "node_modules", "@fastygo", "core-workspace", "tools", "compose", "cli.ts");

if (mode === "starter") {
  process.exit(run(["bun", cli, "build", "--out", "cmd/starter/dist"]));
}

const appTarget = mode === "cabinet" || mode === "tasks" ? mode : "adminity";
const tmp = mkdtempSync(join(tmpdir(), `${appTarget}-build-`));
let code = 1;
try {
  const contract = join(tmp, "contract.json");
  const manifests = join(tmp, "manifests.json");
  code = run(["go", "run", "./cmd/contract", "--app", appTarget, "--manifests", manifests, contract]);
  if (code === 0) {
    const common = ["--manifests-file", manifests, "--contract", contract];
    let args: string[];
    if (mode === "screens") args = ["screens", ...common, "--out", "web/generated/modules"];
    else if (mode === "build") args = ["build", ...common, "--out", "cmd/adminity/dist"];
    else if (mode === "cabinet") args = ["build", ...common, "--out", "cmd/cabinet/dist", "--generated", "web/generated/cabinet"];
    else if (mode === "tasks") args = ["build", ...common, "--out", "cmd/tasks/dist", "--generated", "web/generated/tasks"];
    else args = ["build", ...common, "--mode", mode];
    code = run(["bun", cli, ...args]);
  }
} finally {
  rmSync(tmp, { recursive: true, force: true });
}
process.exit(code);
