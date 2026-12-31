// Exports the core contract, generates the screens and validates them against that contract.
// usage: bun scripts/build-ui.ts <screens|build|check|test>
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dir, "..");
const mode = process.argv[2];
if (!["screens", "build", "check", "test"].includes(mode)) {
  console.error("usage: bun scripts/build-ui.ts <screens|build|check|test>");
  process.exit(1);
}

function run(cmd: string[]): number {
  const p = Bun.spawnSync(cmd, { cwd: root, env: process.env, stdout: "inherit", stderr: "inherit" });
  return p.exitCode ?? 1;
}

const tmp = mkdtempSync(join(tmpdir(), "adminity-build-"));
let code = 1;
try {
  const contract = join(tmp, "contract.json");
  code = run(["go", "run", "./cmd/contract", contract]);
  if (code === 0) {
    const cli = join(root, "node_modules", "@fastygo", "core-workspace", "tools", "compose", "cli.ts");
    const common = ["--manifest", "design/modules/crm/manifest.json", "--contract", contract];
    let args: string[];
    if (mode === "screens") args = ["screens", ...common, "--out", "web/generated/crm"];
    else if (mode === "build") args = ["build", ...common, "--out", "cmd/adminity/dist"];
    else args = ["build", ...common, "--mode", mode];
    code = run(["bun", cli, ...args]);
  }
} finally {
  rmSync(tmp, { recursive: true, force: true });
}
process.exit(code);
