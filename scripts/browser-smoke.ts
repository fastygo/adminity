// Playwright smoke & parity test on the rebuilt schema-first generated screens.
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

  const browser = await chromium.launch({ headless: true }).catch(() =>
    chromium.launch({ headless: true, executablePath: "/usr/bin/google-chrome" }),
  );
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  const pageErrors: string[] = [];
  page.on("pageerror", (err) => pageErrors.push(err.message));

  // 1. Generated Login screen
  await page.goto(base + "/admin/");
  await page.fill('input[name="username"], input[type="text"]', "admin");
  await page.fill('input[type="password"]', "admin@123");
  await page.click('button[type="submit"]');
  await page.waitForSelector(".content", { timeout: 15000 });

  // 2. Generated CRM & core screens
  const routes: ReadonlyArray<readonly [string, string]> = [
    ["/admin/d/crm", "View all"],
    ["/admin/r/sales/deals", "Deals"],
    ["/admin/r/sales/contacts", "Contacts"],
    ["/admin/r/sales/deals-board", "Pipeline board"],
    ["/admin/media", "Media"],
    ["/admin/roles", "Roles"],
    ["/admin/profile", "Profile"],
    ["/admin/settings", "Settings"],
  ];
  for (const [path, marker] of routes) {
    await page.goto(base + path);
    await page.waitForSelector(".content", { timeout: 15000 });
    await page.locator(".content").getByText(marker, { exact: false }).first().waitFor({ timeout: 15000 });
    const text = await page.locator(".content").innerText();
    if (!text.includes(marker) || /Not found/i.test(text)) fail(`${path} did not render ${marker}`);
    console.log("ok", path);
  }

  // 3. Generated Deal detail screen via list navigation
  await page.goto(base + "/admin/r/sales/deals");
  await page.waitForSelector(".content a[href*='/admin/r/sales/deals/']");
  await page.locator(".content a[href*='/admin/r/sales/deals/']").first().click();
  await page.waitForURL(/\/admin\/r\/sales\/deals\/.+/, { timeout: 15000 });
  await page.waitForFunction(
    () => {
      const txt = document.querySelector(".content")?.textContent?.trim() ?? "";
      return txt.length >= 20 && !/Not found/i.test(txt);
    },
    null,
    { timeout: 15000 },
  );
  const detailText = await page.locator(".content").innerText();
  if (/Not found/i.test(detailText) || detailText.trim().length < 20) fail("deal detail screen failed to render");
  console.log("ok /admin/r/sales/deals/:id");

  // Lazy generic form screen
  await page.goto(base + "/admin/r/sales/deals/new");
  await page.waitForSelector(".content form input, .content form textarea, .content form select", { timeout: 15000 });
  const formText = await page.locator(".content").innerText();
  if (/Not found/i.test(formText) || formText.trim().length < 20) fail("deal form screen failed to render");
  console.log("ok /admin/r/sales/deals/new");

  // 4. Machine-readable panel contract & password confirmation API (via authenticated browser context)
  const apiCheck = await page.evaluate(async () => {
    const cRes = await fetch("/admin/api/contract");
    const contract = await cRes.json();
    const meRes = await fetch("/admin/api/auth/me");
    const me = await meRes.json();
    const badRes = await fetch("/admin/api/auth/confirm", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
      body: JSON.stringify({ password: "wrong" }),
    });
    const okRes = await fetch("/admin/api/auth/confirm", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
      body: JSON.stringify({ password: "admin@123" }),
    });
    return {
      contractOk: cRes.ok && contract.version === 1 && Array.isArray(contract.resources) && contract.resources.length > 0,
      badStatus: badRes.status,
      okStatus: okRes.status,
    };
  });
  if (!apiCheck.contractOk) fail("GET /admin/api/contract invalid");
  if (apiCheck.badStatus !== 401 || apiCheck.okStatus !== 200) fail(`password confirm unexpected statuses: ${JSON.stringify(apiCheck)}`);
  console.log("ok /admin/api/contract & /admin/api/auth/confirm");

  // 5. Mobile responsive layout parity
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(base + "/admin/r/sales/deals");
  await page.waitForSelector(".content");
  await page.waitForTimeout(300);
  if (pageErrors.length) fail("uncaught page errors: " + pageErrors.join("; "));
  console.log("ok mobile viewport (0 page errors)");

  await browser.close();
} finally {
  server.kill();
  rmSync(dataDir, { recursive: true, force: true });
}
console.log("OK: browser smoke and parity tests passed.");
