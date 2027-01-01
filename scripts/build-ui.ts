// Exports the core contract and module manifest list from Go, composes per-module screens,
// and validates or builds the panel bundle.
// usage: bun scripts/build-ui.ts <screens|build|check|test|starter>
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dir, "..");
const mode = process.argv[2];
if (!["screens", "build", "check", "test", "starter"].includes(mode)) {
  console.error("usage: bun scripts/build-ui.ts <screens|build|check|test|starter>");
  process.exit(1);
}

function run(cmd: string[]): number {
  const p = Bun.spawnSync(cmd, { cwd: root, env: process.env, stdout: "inherit", stderr: "inherit" });
  return p.exitCode ?? 1;
}

const cli = join(root, "node_modules", "@fastygo", "core-workspace", "tools", "compose", "cli.ts");

if (mode === "starter") {
  // Empty starter app: zero business module manifests, core panel only.
  process.exit(run(["bun", cli, "build", "--out", "cmd/starter/dist"]));
}

const tmp = mkdtempSync(join(tmpdir(), "adminity-build-"));
let code = 1;
try {
  const contract = join(tmp, "contract.json");
  const manifests = join(tmp, "manifests.json");
  code = run(["go", "run", "./cmd/contract", "--manifests", manifests, contract]);
  if (code === 0) {
    const common = ["--manifests-file", manifests, "--contract", contract];
    let args: string[];
    if (mode === "screens") args = ["screens", ...common, "--out", "web/generated/modules"];
    else if (mode === "build") args = ["build", ...common, "--out", "cmd/adminity/dist"];
    else args = ["build", ...common, "--mode", mode];
    code = run(["bun", cli, ...args]);
  }
} finally {
  rmSync(tmp, { recursive: true, force: true });
}
process.exit(code);
