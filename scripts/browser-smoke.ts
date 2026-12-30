// Browser smoke test: signs in through the login form and opens the default generated CRM screens.
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createServer } from "node:net";
import { chromium } from "playwright";

const root = join(import.meta.dir, "..");
const port: number = await new Promise((resolve) => {
  const s = createServer();
  s.listen(0, "127.0.0.1", () => {
    const a = s.address();
    const p = typeof a === "object" && a ? a.port : 18092;
    s.close(() => resolve(p));
  });
});
const base = `http://localhost:${port}`;
const dataDir = mkdtempSync(join(tmpdir(), "adminity-smoke-"));
const bin = join(dataDir, "adminity");
const env = { ...process.env, ADMINITY_DATA: dataDir, ADMINITY_ENV: "dev", ADMINITY_DEMO: "1", SERVER_PORT: String(port) };
function fail(msg: string): never {
  console.error("SMOKE FAIL:", msg);
  process.exit(1);
}
if (Bun.spawnSync(["go", "build", "-o", bin, "./cmd/adminity"], { cwd: root, stdout: "inherit", stderr: "inherit" }).exitCode !== 0) fail("build");
if (Bun.spawnSync([bin, "adminity:install"], { cwd: root, env, stdout: "inherit", stderr: "inherit" }).exitCode !== 0) fail("install");
const server = Bun.spawn([bin, "serve"], { cwd: root, env, stdout: "inherit", stderr: "inherit" });
try {
  let ready = false;
  for (let i = 0; i < 60 && !ready; i++) {
    try { ready = (await fetch(base + "/admin/")).ok; } catch {}
    if (!ready) await new Promise((r) => setTimeout(r, 250));
  }
  if (!ready) fail("server not ready");
  const browser = await chromium.launch({ headless: true }).catch(() => chromium.launch({ headless: true, executablePath: "/usr/bin/google-chrome" }));
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  await page.goto(base + "/admin/");
  await page.fill('input[name="username"], input[type="text"]', "admin");
  await page.fill('input[type="password"]', "admin@123");
  await page.click('button[type="submit"]');
  await page.waitForSelector(".content", { timeout: 15000 });
  for (const [path, marker] of [["/admin/r/sales/deals", "Deals"], ["/admin/r/sales/deals-board", "Pipeline board"], ["/admin/d/crm", "View all"]] as const) {
    await page.goto(base + path);
    await page.waitForSelector(".content");
    await page.waitForTimeout(800);
    const text = await page.locator(".content").innerText();
    if (!text.includes(marker) || /Not found/i.test(text)) fail(`${path} did not render ${marker}`);
    console.log("ok", path);
  }
  await page.goto(base + "/admin/r/sales/deals-board?gen=0");
  await page.waitForSelector(".spec-kanban-column", { timeout: 10000 });
  console.log("ok fallback ?gen=0");
  await browser.close();
} finally {
  server.kill();
  rmSync(dataDir, { recursive: true, force: true });
}
console.log("OK: browser smoke test passed.");
