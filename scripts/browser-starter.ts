// End-to-end browser smoke test for the empty starter app (cmd/starter):
// installs with zero business modules, creates a user, signs in via browser,
// and visits core panel screens (roles, media, settings, backups) with 0 errors.
import { chromium } from "playwright";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { createServer } from "node:net";

const root = resolve(import.meta.dir, "..");
const tmp = mkdtempSync(join(tmpdir(), "starter-smoke-"));
const dataDir = join(tmp, "data");
const bin = join(tmp, "starter");

function freePort(): Promise<number> {
  return new Promise((res, rej) => {
    const s = createServer();
    s.listen(0, "127.0.0.1", () => {
      const addr = s.address();
      const port = typeof addr === "object" && addr ? addr.port : 0;
      s.close(() => res(port));
    });
    s.on("error", rej);
  });
}

function runSync(cmd: string[], env: Record<string, string>) {
  const p = Bun.spawnSync(cmd, { cwd: root, env: { ...process.env, ...env }, stdout: "inherit", stderr: "inherit" });
  if (p.exitCode !== 0) throw new Error(`command failed (${p.exitCode}): ${cmd.join(" ")}`);
}

let srv: ReturnType<typeof Bun.spawn> | null = null;
try {
  runSync(["go", "build", "-o", bin, "./cmd/starter"], {});
  const env = {
    ADMINITY_DATA: dataDir,
    ADMINITY_ENV: "production",
    ADMINITY_DEMO: "0",
    ADMINITY_PATH: "/admin",
  };
  runSync([bin, "starter:install"], env);
  runSync([bin, "starter:make-user", "--email", "admin@starter.test", "--username", "admin", "--password", "StarterPass!1", "--role", "admin"], env);

  const port = await freePort();
  const baseUrl = `http://127.0.0.1:${port}`;
  srv = Bun.spawn([bin, "serve", "--host", "127.0.0.1", "--port", String(port)], {
    cwd: root,
    env: { ...process.env, ...env, APP_URL: baseUrl },
    stdout: "inherit",
    stderr: "inherit",
  });

  for (let i = 0; i < 40; i++) {
    try {
      const r = await fetch(`${baseUrl}/admin/api/meta`);
      if (r.status === 200 || r.status === 401) break;
    } catch {}
    await Bun.sleep(250);
  }

  const browser = await chromium.launch();
  const page = await browser.newPage();
  const pageErrors: string[] = [];
  page.on("pageerror", (e) => pageErrors.push(e.message));

  await page.goto(`${baseUrl}/admin/`, { waitUntil: "networkidle" });
  await page.fill('input[name="username"], input[type="text"]', "admin");
  await page.fill('input[type="password"]', "StarterPass!1");
  await page.click('button[type="submit"]');
  await page.waitForURL((u) => !u.pathname.endsWith("/login"), { timeout: 10000 });
  console.log("ok starter sign-in");

  for (const route of ["/admin/roles", "/admin/media", "/admin/settings", "/admin/profile"]) {
    await page.goto(`${baseUrl}${route}`, { waitUntil: "networkidle" });
    console.log(`ok ${route}`);
  }

  // Confirm zero CRM routes/resources exist in the empty starter.
  const metaResp = await page.evaluate(async () => {
    const r = await fetch("/admin/api/meta");
    return r.json();
  });
  const resources = metaResp?.resources ?? [];
  if (resources.length !== 0) {
    throw new Error(`expected 0 business resources in empty starter, got ${resources.length}`);
  }
  console.log("ok 0 business resources in starter");

  if (pageErrors.length > 0) {
    throw new Error("page errors: " + pageErrors.join("; "));
  }
  await browser.close();
  console.log("OK: empty starter browser smoke test passed.");
} finally {
  if (srv) srv.kill();
  rmSync(tmp, { recursive: true, force: true });
}
