// End-to-end browser smoke test for the Client Cabinet app (cmd/cabinet):
// installs with zero demo data, creates an admin user, signs in via browser,
// creates & edits records in clients and tickets, reloads to verify persistence, 0 page errors.
import { chromium } from "playwright";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { createServer } from "node:net";

const root = resolve(import.meta.dir, "..");
const tmp = mkdtempSync(join(tmpdir(), "cabinet-smoke-"));
const dataDir = join(tmp, "data");
const bin = join(tmp, "cabinet");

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
  runSync(["go", "build", "-o", bin, "./cmd/cabinet"], {});
  const env = {
    ADMINITY_DATA: dataDir,
    ADMINITY_ENV: "production",
    ADMINITY_DEMO: "0",
    ADMINITY_PATH: "/admin",
  };
  runSync([bin, "cabinet:install"], env);
  runSync([bin, "cabinet:make-user", "--email", "admin@cabinet.test", "--username", "admin", "--password", "CabinetPass!1", "--role", "admin"], env);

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

  // Sign in via browser login form.
  await page.goto(`${baseUrl}/admin/`, { waitUntil: "networkidle" });
  await page.fill('input[name="username"], input[type="text"]', "admin");
  await page.fill('input[type="password"]', "CabinetPass!1");
  await page.click('button[type="submit"]');
  await page.waitForURL((u) => !u.pathname.endsWith("/login"), { timeout: 10000 });
  console.log("ok cabinet sign-in");

  // Create a client via UI form, reload, and edit it.
  await page.goto(`${baseUrl}/admin/r/cabinet/clients/new`, { waitUntil: "networkidle" });
  await page.fill("#in-name", "Acme Support");
  await page.fill("#in-email", "acme@client.test");
  await page.fill("#in-company", "Acme Inc");
  await page.fill("#in-status", "active");
  await page.fill("#in-ownerUser", "alice");
  await page.click('button[type="submit"]');
  await page.waitForURL((u) => /\/admin\/r\/cabinet\/clients/.test(u.pathname) && !u.pathname.endsWith("/new"), { timeout: 10000 });
  await page.goto(`${baseUrl}/admin/r/cabinet/clients`, { waitUntil: "networkidle" });
  await page.reload({ waitUntil: "networkidle" });
  if (!(await page.textContent("body"))?.includes("Acme Support")) {
    throw new Error("created client not persisted after reload");
  }
  // Open client detail and edit.
  await page.click('a:has-text("Acme Support")');
  await page.waitForLoadState("networkidle");
  const clientEditUrl = page.url().replace(/\/?$/, "") + "/edit";
  await page.goto(clientEditUrl, { waitUntil: "networkidle" });
  await page.fill("#in-company", "Acme Global");
  await page.click('button[type="submit"]');
  await page.waitForLoadState("networkidle");
  await page.goto(`${baseUrl}/admin/r/cabinet/clients`, { waitUntil: "networkidle" });
  await page.reload({ waitUntil: "networkidle" });
  if (!(await page.textContent("body"))?.includes("Acme Global")) {
    throw new Error("edited client not persisted after reload");
  }
  console.log("ok cabinet clients create/edit/reload");

  // Create a ticket via UI form, reload, and edit it.
  await page.goto(`${baseUrl}/admin/r/cabinet/tickets/new`, { waitUntil: "networkidle" });
  await page.fill("#in-subject", "Billing PDF broken");
  await page.fill("#in-status", "open");
  await page.fill("#in-priority", "high");
  await page.fill("#in-ownerUser", "alice");
  await page.click('button[type="submit"]');
  await page.waitForURL((u) => /\/admin\/r\/cabinet\/tickets/.test(u.pathname) && !u.pathname.endsWith("/new"), { timeout: 10000 });
  await page.goto(`${baseUrl}/admin/r/cabinet/tickets`, { waitUntil: "networkidle" });
  await page.reload({ waitUntil: "networkidle" });
  if (!(await page.textContent("body"))?.includes("Billing PDF broken")) {
    throw new Error("created ticket not persisted after reload");
  }
  await page.click('a:has-text("Billing PDF broken")');
  await page.waitForLoadState("networkidle");
  const ticketEditUrl = page.url().replace(/\/?$/, "") + "/edit";
  await page.goto(ticketEditUrl, { waitUntil: "networkidle" });
  await page.fill("#in-status", "in_progress");
  await page.click('button[type="submit"]');
  await page.waitForLoadState("networkidle");
  await page.goto(`${baseUrl}/admin/r/cabinet/tickets`, { waitUntil: "networkidle" });
  await page.reload({ waitUntil: "networkidle" });
  if (!(await page.textContent("body"))?.includes("in_progress")) {
    throw new Error("edited ticket status not persisted after reload");
  }
  console.log("ok cabinet tickets create/edit/reload");

  // Visit cabinet dashboard.
  await page.goto(`${baseUrl}/admin/d/cabinet`, { waitUntil: "networkidle" });
  console.log("ok /admin/d/cabinet");

  if (pageErrors.length > 0) {
    throw new Error("page errors: " + pageErrors.join("; "));
  }
  await browser.close();
  console.log("OK: cabinet browser smoke test passed.");
} finally {
  if (srv) srv.kill();
  rmSync(tmp, { recursive: true, force: true });
}
