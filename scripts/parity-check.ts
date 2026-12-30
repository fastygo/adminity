process.env.NO_PROXY = "127.0.0.1,localhost";
process.env.no_proxy = "127.0.0.1,localhost";
// Playwright parity check: boots adminity with demo seed data, captures every CRM screen
// twice — handwritten (default) and generated (?gen=1) — and compares DOM structure,
// key sizes (comfortable, compact, mobile), and ARIA. Exits non-zero on any divergence.
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createServer } from "node:net";
import { chromium } from "playwright";

const root = join(import.meta.dir, "..");
async function freePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const s = createServer();
    s.listen(0, "127.0.0.1", () => {
      const addr = s.address();
      const p = typeof addr === "object" && addr ? addr.port : 18091;
      s.close(() => resolve(p));
    });
    s.on("error", reject);
  });
}
const port = Number(process.env.PARITY_PORT || (await freePort()));
const baseUrl = `http://localhost:${port}`;
const dataDir = mkdtempSync(join(tmpdir(), "adminity-parity-"));
const bin = process.env.ADMINITY_BIN || join(dataDir, "adminity");

function fail(msg: string): never {
  console.error("PARITY FAIL:", msg);
  process.exit(1);
}

if (!process.env.ADMINITY_BIN) {
  const build = Bun.spawnSync(["go", "build", "-o", bin, "./cmd/adminity"], { cwd: root, stdout: "inherit", stderr: "inherit" });
  if (build.exitCode !== 0) fail("go build ./cmd/adminity failed");
}

const env = {
  ...process.env,
  ADMINITY_DATA: dataDir,
  ADMINITY_ENV: "dev",
  ADMINITY_DEMO: "1",
  SERVER_PORT: String(port),
};
const inst = Bun.spawnSync([bin, "adminity:install"], { cwd: root, env, stdout: "inherit", stderr: "inherit" });
if (inst.exitCode !== 0) fail("adminity:install failed");

const server = Bun.spawn([bin, "serve"], {
  cwd: root,
  env,
  stdout: "inherit",
  stderr: "inherit",
});

async function waitReady() {
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(`${baseUrl}/admin/`);
      if (r.ok) return;
      if (i === 5) console.error("waitReady status:", r.status);
    } catch (e) {
      if (i === 5) console.error("waitReady err:", e);
    }
    await new Promise((r) => setTimeout(r, 250));
  }
  fail("adminity server did not become ready on port " + port);
}

type ScreenCapture = {
  route: string;
  mode: "handwritten" | "generated";
  alerts: string[];
  rawI18nKeys: string[];
  headings: string[];
  regions: number;
  tables: number;
  tableRows: number;
  charts: number;
  chartPlotHeights: number[];
  swatchSizes: string[];
  kanbanColumns: number;
  emptyStageOnNonEmpty: number;
  dashPlaceholdersInContactCol: number;
  strict: any;
  httpErrors: string[];
  locale?: string;
  compactControlHeights: number[];
  compactRowHeights: number[];
  mobileCardPaddings: number[];
};

const issues: string[] = [];

try {
  await waitReady();
  console.log("Server ready on", baseUrl);

  // Sign in via dev credentials and discover first deal ID for /r/sales/deals/:id
  const loginRes = await fetch(`${baseUrl}/admin/api/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username: "admin", password: "admin@123" }),
  });
  if (!loginRes.ok) fail(`login failed: ${loginRes.status}`);
  const setCookie = loginRes.headers.get("set-cookie") ?? "";
  const cookieHeader = setCookie.split(";")[0];

  const dealsRes = await fetch(`${baseUrl}/admin/api/resources/sales/deals/records`, {
    headers: { Cookie: cookieHeader },
  });
  const dealsJson = (await dealsRes.json()) as any;
  const firstDealId = dealsJson?.records?.[0]?.id;
  if (!firstDealId) fail("no seeded deals found");

  const routes = [
    { name: "deals-list", path: "/admin/r/sales/deals" },
    { name: "contacts-list", path: "/admin/r/sales/contacts" },
    { name: "deal-detail", path: `/admin/r/sales/deals/${firstDealId}` },
    { name: "pipeline-board", path: "/admin/r/sales/deals-board" },
    { name: "crm-dashboard", path: "/admin/d/crm" },
    { name: "deal-form-new", path: "/admin/r/sales/deals/new" },
    { name: "media", path: "/admin/media" },
    { name: "roles", path: "/admin/roles" },
    { name: "profile", path: "/admin/profile" },
  ];

  console.log("Launching browser for deal", firstDealId);
  const browser = await chromium.launch({
    headless: true,
    ...(process.env.PLAYWRIGHT_CHROME ? { executablePath: process.env.PLAYWRIGHT_CHROME } : {}),
  }).catch(() => chromium.launch({ headless: true, executablePath: "/usr/bin/google-chrome" }));
  try {
    const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
    const [cookieName, cookieValue] = cookieHeader.split("=");
    await context.addCookies([{ name: cookieName, value: cookieValue, domain: "localhost", path: "/" }]);

    async function capture(path: string, mode: "handwritten" | "generated", locale = "en"): Promise<ScreenCapture> {
      const page = await context.newPage();
      const url = mode === "generated" ? `${baseUrl}${path}` : `${baseUrl}${path}${path.includes("?") ? "&" : "?"}gen=0`;
      await page.setViewportSize({ width: 1280, height: 900 });
      await page.addInitScript(() => {
        localStorage.setItem("adminity.density", "comfortable");
        localStorage.setItem("adminity.locale", locale);
      });
      await page.goto(url, { waitUntil: "domcontentloaded", timeout: 15000 });
      await page.waitForSelector(".content", { timeout: 15000 });
      await page.waitForTimeout(800);

      const httpErrors: string[] = [];
      page.on("response", (resp) => { if (resp.status() >= 400 && !resp.url().includes("favicon")) httpErrors.push(resp.status() + " " + new URL(resp.url()).pathname); });
      const desktop = await page.evaluate(() => {
        const mainEl = document.querySelector(".content") ?? document.body;
        const strict = {
          h1: Array.from(mainEl.querySelectorAll("h1")).map((e) => (e.textContent ?? "").trim()),
          h2: Array.from(mainEl.querySelectorAll("h2")).map((e) => (e.textContent ?? "").trim()),
          tablesByRegion: Array.from(mainEl.querySelectorAll("table")).map((t) => {
            const region = t.closest('[role="region"], section');
            const heading = region?.querySelector("h2, h3")?.textContent?.trim() ?? "";
            return { heading, headers: Array.from(t.querySelectorAll("thead th")).map((th) => (th.textContent ?? "").trim()), rows: t.querySelectorAll("tbody tr").length };
          }),
          done: Array.from(mainEl.querySelectorAll('[role="switch"], input[type="checkbox"]')).map((e) => {
            const el = e as HTMLInputElement;
            const checked = el.getAttribute("aria-checked") ?? (el.checked ? "true" : "false");
            return `${el.tagName}:${el.getAttribute("role") ?? el.type}:${checked}:disabled=${el.disabled || el.getAttribute("aria-disabled") === "true"}`;
          }),
          breadcrumb: mainEl.querySelectorAll(".crumbs").length,
          inlineEdit: Array.from(mainEl.querySelectorAll("button")).filter((b) => /^(Edit|Изменить|Редактировать)\s/.test(b.getAttribute("aria-label") ?? "")).length,
          retry: Array.from(mainEl.querySelectorAll("button")).filter((b) => /^(Retry|Повторить)$/.test((b.textContent ?? "").trim())).length,
          notFound: /Not found|Не найдено/i.test(mainEl.textContent ?? ""),
          errors: Array.from(mainEl.querySelectorAll('[role="alert"]')).map((e) => (e.textContent ?? "").replace(/\s+/g, " ").trim()),
        };
        const main = document.querySelector(".content") ?? document.body;
        const alerts = Array.from(main.querySelectorAll('[role="alert"]'))
          .map((e) => (e.textContent ?? "").trim())
          .filter(Boolean);
        const rawKeyRe = /\b(history\.title|crm\.[a-zA-Z0-9_.]+)\b/;
        const rawI18nKeys: string[] = [];
        for (const el of Array.from(main.querySelectorAll("*"))) {
          const al = el.getAttribute("aria-label") ?? "";
          if (rawKeyRe.test(al)) rawI18nKeys.push(`aria-label="${al}"`);
        }
        const txt = main.textContent ?? "";
        const m = txt.match(rawKeyRe);
        if (m) rawI18nKeys.push(`text="${m[0]}"`);

        const headings = Array.from(main.querySelectorAll("h1, h2"))
          .map((e) => (e.textContent ?? "").trim())
          .filter(Boolean);
        const regions = main.querySelectorAll('[role="region"], section[aria-labelledby], section[aria-label]').length;
        const tables = main.querySelectorAll("table.data").length;
        const tableRows = main.querySelectorAll("table.data tbody tr").length;
        const charts = main.querySelectorAll(".chart-plot svg").length;
        const chartPlotHeights = Array.from(main.querySelectorAll(".chart-plot")).map((e) => Math.round(e.getBoundingClientRect().height));
        const swatchSizes = Array.from(main.querySelectorAll(".chart-legend .swatch")).map((e) => {
          const r = e.getBoundingClientRect();
          return `${Math.round(r.width)}x${Math.round(r.height)}`;
        });
        const kanbanCols = Array.from(main.querySelectorAll(".spec-kanban-column, .kanban-col"));
        let emptyStageOnNonEmpty = 0;
        for (const col of kanbanCols) {
          const cards = col.querySelectorAll(".spec-kanban-card, .kanban-card").length;
          if (cards > 0 && (col.textContent ?? "").includes("No deals in this stage")) {
            emptyStageOnNonEmpty++;
          }
        }
        // Check for unresolved contact placeholders in table rows
        let dashPlaceholdersInContactCol = 0;
        const ths = Array.from(main.querySelectorAll("table.data thead th"));
        const contactIdx = ths.findIndex((th) => /contact/i.test(th.textContent ?? ""));
        if (contactIdx >= 0) {
          for (const tr of Array.from(main.querySelectorAll("table.data tbody tr"))) {
            const cell = tr.querySelectorAll("td")[contactIdx];
            if (cell && (cell.textContent ?? "").trim() === "—") dashPlaceholdersInContactCol++;
          }
        }
        return {
          strict,
          alerts,
          rawI18nKeys,
          headings,
          regions,
          tables,
          tableRows,
          charts,
          chartPlotHeights,
          swatchSizes,
          kanbanColumns: kanbanCols.length,
          emptyStageOnNonEmpty,
          dashPlaceholdersInContactCol,
        };
      });

      // Compact density size check (controls 32px, table rows 40px)
      await page.evaluate(() => {
        document.documentElement.dataset.density = "compact";
      });
      await page.waitForTimeout(100);
      const compact = await page.evaluate(() => {
        const main = document.querySelector(".content") ?? document.body;
        const btns = Array.from(main.querySelectorAll<HTMLElement>('button:not([role="switch"]):not(.sm):not(.icon):not(.tenant-trigger):not(.tenant-item)'))
          .filter((b) => b.offsetParent !== null && b.getBoundingClientRect().height > 0);
        const compactControlHeights = btns.slice(0, 5).map((b) => Math.round(b.getBoundingClientRect().height));
        const rows = Array.from(main.querySelectorAll<HTMLElement>("table.data:not(.history) tbody tr"))
          .filter((r) => r.offsetParent !== null && r.getBoundingClientRect().height > 0);
        const compactRowHeights = rows.slice(0, 5).map((r) => Math.round(r.getBoundingClientRect().height));
        return { compactControlHeights, compactRowHeights };
      });

      // Mobile card padding check (16px)
      await page.evaluate(() => {
        document.documentElement.dataset.density = "comfortable";
      });
      await page.setViewportSize({ width: 390, height: 844 });
      await page.waitForTimeout(150);
      const mobile = await page.evaluate(() => {
        const main = document.querySelector(".content") ?? document.body;
        const cards = Array.from(main.querySelectorAll<HTMLElement>(".card-body, .card.stat, .spec-kpi-tile"))
          .filter((c) => c.offsetParent !== null);
        const mobileCardPaddings = cards.slice(0, 5).map((c) => parseFloat(getComputedStyle(c).paddingTop));
        return { mobileCardPaddings };
      });

      await page.close();
      return { route: path, mode, httpErrors, ...desktop, ...compact, ...mobile };
    }

    for (const locale of ["en", "ru"]) for (const r of routes) {
      const hw = await capture(r.path, "handwritten", locale);
      const gen = await capture(r.path, "generated", locale);
      const tag = `${r.name} [${locale}]`;
      for (const [mode, cap] of [["handwritten", hw], ["generated", gen]] as const) {
        if (cap.strict.notFound) issues.push(`${tag} (${mode}) shows Not found`);
        if (cap.httpErrors.length) issues.push(`${tag} (${mode}) had HTTP errors: ${cap.httpErrors.join(", ")}`);
      }
      const same = (label: string, a: unknown, b: unknown) => {
        if (JSON.stringify(a) !== JSON.stringify(b)) issues.push(`${tag}: ${label} diverged (hw=${JSON.stringify(a)} gen=${JSON.stringify(b)})`);
      };
      same("h1", hw.strict.h1, gen.strict.h1);
      same("tables per region", hw.strict.tablesByRegion.map((t: any) => t.heading), gen.strict.tablesByRegion.map((t: any) => t.heading));
      same("column headers", hw.strict.tablesByRegion.map((t: any) => t.headers), gen.strict.tablesByRegion.map((t: any) => t.headers));
      same("row counts", hw.strict.tablesByRegion.map((t: any) => t.rows), gen.strict.tablesByRegion.map((t: any) => t.rows));
      same("Done switch", hw.strict.done, gen.strict.done);
      same("breadcrumb presence", hw.strict.breadcrumb > 0, gen.strict.breadcrumb > 0);
      same("inline-edit count", hw.strict.inlineEdit, gen.strict.inlineEdit);
      same("error text", hw.strict.errors, gen.strict.errors);
      same("Retry count", hw.strict.retry, gen.strict.retry);
      if (r.name === "crm-dashboard") {
        same("dashboard headings", hw.strict.h2, gen.strict.h2);
        same("dashboard region count", hw.regions, gen.regions);
      }
      if (r.name === "pipeline-board") same("board headings", hw.strict.h2, gen.strict.h2);
      console.log(`[${r.name}] hw: alerts=${hw.alerts.length} tables=${hw.tables} rows=${hw.tableRows} charts=${hw.charts} regions=${hw.regions}`);
      console.log(`[${r.name}] gen: alerts=${gen.alerts.length} tables=${gen.tables} rows=${gen.tableRows} charts=${gen.charts} regions=${gen.regions} kanban=${gen.kanbanColumns}`);

      if (gen.alerts.length > 0) issues.push(`${r.name} (generated) showed error alerts on HTTP 200: ${gen.alerts.join("; ")}`);
      if (gen.rawI18nKeys.length > 0) issues.push(`${r.name} (generated) leaked raw i18n keys: ${gen.rawI18nKeys.join(", ")}`);
      if (gen.emptyStageOnNonEmpty > 0) issues.push(`${r.name} (generated) showed "No deals in this stage" on ${gen.emptyStageOnNonEmpty} non-empty column(s)`);
      if (r.name === "deals-list" && gen.dashPlaceholdersInContactCol > hw.dashPlaceholdersInContactCol) {
        issues.push(`${r.name}: generated has ${gen.dashPlaceholdersInContactCol} unresolved contact "—" cells vs handwritten ${hw.dashPlaceholdersInContactCol}`);
      }
      if ((r.name === "deals-list" || r.name === "contacts-list") && gen.tableRows !== hw.tableRows) {
        issues.push(`${r.name}: table row count diverged (gen=${gen.tableRows} vs hw=${hw.tableRows})`);
      }
      if (r.name === "crm-dashboard") {
        if (gen.charts < 3) issues.push(`crm-dashboard (generated): expected >=3 SVG charts, got ${gen.charts}`);
        for (const h of gen.chartPlotHeights) {
          if (h !== 240) issues.push(`crm-dashboard (generated): chart plot height ${h}px != 240px`);
        }
        for (const sz of gen.swatchSizes) {
          if (sz !== "16x8") issues.push(`crm-dashboard (generated): legend swatch ${sz} != 16x8`);
        }
      }
      if (r.name === "deal-detail" && gen.regions < 1) {
        issues.push(`deal-detail (generated): expected region landmarks (History), got ${gen.regions}`);
      }
      for (const h of gen.compactControlHeights) {
        if (h !== 32) issues.push(`${r.name} (generated): compact control height ${h}px != 32px`);
      }
      for (const h of gen.compactRowHeights) {
        if (h !== 40) issues.push(`${r.name} (generated): compact table row height ${h}px != 40px`);
      }
      for (const p of gen.mobileCardPaddings) {
        if (p !== 16) issues.push(`${r.name} (generated): mobile card padding ${p}px != 16px`);
      }
    }
  } finally {
    await browser.close();
  }
} finally {
  server.kill();
  rmSync(dataDir, { recursive: true, force: true });
}

if (issues.length > 0) {
  console.error("PARITY DIVERGENCES FOUND:");
  for (const i of issues) console.error("  -", i);
  process.exit(1);
}
console.log("OK: all 9 screens (5 CRM + Form, Media, Roles, Profile) passed strict en/ru Playwright parity check (default generated vs ?gen=0).");
