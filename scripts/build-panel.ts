// Builds the panel from fastygo/core's web application (with composed module screens)
// and copies it into cmd/adminity/dist for embedding.
import { cpSync, existsSync, rmSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dir, "..");
const web = join(root, "node_modules", "@fastygo", "core-workspace", "web");
const screensEntry = join(root, "web", "generated", "crm", "registry.ts");
const withScreens = existsSync(screensEntry)
  ? { ...process.env, ADMINITY_SCREENS_ENTRY: screensEntry }
  : process.env;

const run = (args: string[], env: NodeJS.ProcessEnv = process.env) => {
  const p = Bun.spawnSync(args, { cwd: web, env, stdout: "inherit", stderr: "inherit" });
  if (p.exitCode !== 0) process.exit(p.exitCode ?? 1);
};
const mode = process.argv[2] ?? "build";
if (mode === "check") run(["bunx", "svelte-check", "--tsconfig", "./tsconfig.json"], withScreens);
else if (mode === "test") run(["bunx", "vitest", "run"], process.env);
else if (mode === "build") {
  run(["bunx", "vite", "build"], withScreens);
  const dist = join(root, "cmd", "adminity", "dist");
  if (!existsSync(join(web, "dist", "index.html"))) {
    console.error("core panel build did not produce web/dist/index.html");
    process.exit(1);
  }
  rmSync(dist, { recursive: true, force: true });
  cpSync(join(web, "dist"), dist, { recursive: true });
  console.log("Copied the core panel build to cmd/adminity/dist");
} else {
  console.error("usage: build-panel.ts [build|check|test]");
  process.exit(1);
}
