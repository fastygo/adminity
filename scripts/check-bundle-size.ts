// Runs the pinned fastygo/core bundle budget check against every embedded application.
// usage: bun scripts/check-bundle-size.ts
import { existsSync, mkdtempSync, mkdirSync, rmSync, symlinkSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dir, "..");
const checker = join(root, "node_modules", "@fastygo", "core-workspace", "scripts", "check-bundle-size.ts");
const apps = ["adminity", "starter", "cabinet", "tasks"];

if (!existsSync(checker)) {
  console.error("Core bundle check not found; run bun install");
  process.exit(1);
}

const tmp = mkdtempSync(join(tmpdir(), "adminity-bundle-"));
let failed = false;
try {
  for (const app of apps) {
    console.log("bundle:check — " + app);
    const dist = join(root, "cmd", app, "dist");
    if (!existsSync(join(dist, "index.html"))) {
      console.error("FAIL: " + app + " embedded UI is missing");
      failed = true;
      continue;
    }
    const cwd = join(tmp, app);
    mkdirSync(join(cwd, "web"), { recursive: true });
    symlinkSync(dist, join(cwd, "web", "dist"), "dir");
    const p = Bun.spawnSync(["bun", checker], { cwd, env: process.env, stdout: "inherit", stderr: "inherit" });
    if (p.exitCode !== 0) failed = true;
  }
} finally {
  rmSync(tmp, { recursive: true, force: true });
}
process.exit(failed ? 1 : 0);
