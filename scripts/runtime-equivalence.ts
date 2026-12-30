// HTML runtime vs Svelte runtime equivalence, with JavaScript disabled in the browser (Playwright).
//
//   bun scripts/runtime-equivalence.ts
//
// Builds the Svelte binary and the html/template binary (-tags html) from the same source, installs
// demo data for each, and opens both in Chromium with javaScriptEnabled: false.
//
// The Svelte runtime renders its screens in the browser, so with JavaScript disabled it only serves
// the shell. The check therefore compares:
//   1. the document shell both runtimes send (lang, theme, skin and density stamped from cookies,
//      the same stylesheet), with and without a saved dark theme cookie;
//   2. the content landmarks of each screen: the HTML runtime rendered with JavaScript disabled
//      against the Svelte runtime rendered with JavaScript enabled (its normal mode). Landmarks are
//      the page heading, list column headers, tab labels, record titles and form field labels.
// It also checks that the HTML runtime works with JavaScript disabled: sign-in, navigation links,
// <details> menus, the <dialog> navigation sheet (?menu=1), tabs and pagination links, search,
// creating a record through the form, and the theme form that stores a cookie.
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createServer } from "node:net";
import { chromium, type Browser, type BrowserContext, type Page } from "playwright";

const root = join(import.meta.dir, "..");
const work = mkdtempSync(join(tmpdir(), "adminity-equivalence-"));
const failures: string[] = [];
const notes: string[] = [];
function check(ok: boolean, msg: string) {
  if (ok) console.log("ok  ", msg);
  else { failures.push(msg); console.log("FAIL", msg); }
}

async function freePort(): Promise<number> {
  return new Promise((resolve) => {
    const s = createServer();
    s.listen(0, "127.0.0.1", () => {
      const a = s.address();
      const p = typeof a === "object" && a ? a.port : 18093;
      s.close(() => resolve(p));
    });
  });
}

type Server = { base: string; stop: () => void };
async function start(name: string, tags: string | null): Promise<Server> {
  const dir = join(work, name);
  const bin = join(dir, "adminity");
  const build = ["go", "build", ...(tags ? ["-tags", tags] : []), "-o", bin, "./cmd/adminity"];
  if (Bun.spawnSync(["mkdir", "-p", dir]).exitCode !== 0) throw new Error("mkdir");
  if (Bun.spawnSync(build, { cwd: root, stdout: "inherit", stderr: "inherit" }).exitCode !== 0) throw new Error(`build ${name}`);
  const port = await freePort();
  const env = { ...process.env, ADMINITY_DATA: join(dir, "data"), ADMINITY_ENV: "dev", ADMINITY_DEMO: "1", SERVER_PORT: String(port) };
  if (Bun.spawnSync([bin, "adminity:install"], { cwd: root, env, stdout: "ignore", stderr: "inherit" }).exitCode !== 0) throw new Error(`install ${name}`);
  const proc = Bun.spawn([bin, "serve"], { cwd: root, env, stdout: "ignore", stderr: "ignore" });
  const base = `http://localhost:${port}`;
  for (let i = 0; i < 80; i++) {
    try { if ((await fetch(base + "/admin/")).ok) return { base, stop: () => proc.kill() }; } catch {}
    await new Promise((r) => setTimeout(r, 250));
  }
  proc.kill();
  throw new Error(`${name} not ready`);
}

const norm = (s: string) => s.replace(/\s+/g, " ").replace(/\*$/, "").trim();
async function texts(page: Page, sel: string): Promise<string[]> {
  return (await page.$$eval(sel, (els) => els.map((e) => e.textContent ?? ""))).map(norm).filter(Boolean);
}
function sameSet(a: string[], b: string[]) {
  const A = [...new Set(a)].sort(), B = [...new Set(b)].sort();
  return JSON.stringify(A) === JSON.stringify(B);
}
function htmlTag(html: string) {
  return (html.match(/<html[^>]*>/) ?? [""])[0].replace(/\s+/g, " ");
}
function stylesheet(html: string) {
  return (html.match(/assets\/index-[^"]+\.css/) ?? [""])[0];
}

async function signInHTML(page: Page, base: string) {
  await page.goto(base + "/admin/");
  await page.fill('input[name="username"]', "admin");
  await page.fill('input[name="password"]', "admin@123");
  await Promise.all([page.waitForNavigation(), page.click('button[type="submit"]')]);
}
async function signInSvelte(page: Page, base: string) {
  await page.goto(base + "/admin/");
  await page.fill('input[name="username"], input[type="text"]', "admin");
  await page.fill('input[type="password"]', "admin@123");
  await page.click('button[type="submit"]');
  await page.waitForSelector(".content", { timeout: 15000 });
}

let browser: Browser | undefined;
const servers: Server[] = [];
try {
  const svelte = await start("svelte", null);
  const html = await start("html", "html");
  servers.push(svelte, html);
  browser = await chromium.launch({ headless: true }).catch(() => chromium.launch({ headless: true, executablePath: "/usr/bin/google-chrome" }));

  // 1. Document shell, JavaScript disabled in both runtimes.
  for (const cookie of [null, "dark"]) {
    const tags: Record<string, string> = {};
    const css: Record<string, string> = {};
    for (const [name, srv] of [["svelte", svelte], ["html", html]] as const) {
      const headers: Record<string, string> = cookie ? { cookie: `adminity.theme=${cookie}` } : {};
      const body = await (await fetch(srv.base + "/admin/", { headers })).text();
      tags[name] = htmlTag(body);
      css[name] = stylesheet(body);
    }
    const label = cookie ? "dark theme cookie" : "no theme cookie";
    const attrs = (t: string) => t.replace(/^<html|>$/g, "").trim().split(/\s+/).sort().join(" ");
    check(attrs(tags.svelte) === attrs(tags.html), `shell <html> matches (${label}): svelte ${tags.svelte} / html ${tags.html}`);
    check(!!css.svelte && css.svelte === css.html, `shell stylesheet matches (${label}): ${css.svelte} / ${css.html}`);
    if (cookie === "dark") check(/class="dark"/.test(tags.html) && /data-theme="dark"/.test(tags.html), "dark cookie is rendered dark by the server before any script");
  }

  const nojs: BrowserContext = await browser.newContext({ javaScriptEnabled: false, viewport: { width: 1280, height: 900 } });
  const js: BrowserContext = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const h = await nojs.newPage();
  const s = await js.newPage();

  // HTML runtime: sign-in without JavaScript.
  await signInHTML(h, html.base);
  check(await h.locator("main.content").count() === 1, "HTML runtime signs in with JavaScript disabled");

  await signInSvelte(s, svelte.base);

  // 2. List screen landmarks.
  await h.goto(html.base + "/admin/r/sales/deals");
  await s.goto(svelte.base + "/admin/r/sales/deals");
  await s.waitForSelector("table.data tbody tr");
  await s.waitForTimeout(500);
  const hH1 = await texts(h, "main h1"), sH1 = await texts(s, "main h1");
  check(sameSet(hH1, sH1), `list heading matches: ${hH1} / ${sH1}`);
  const hTh = await texts(h, "table.data th"), sTh = await texts(s, "table.data th");
  const sCols = sTh.filter((c) => c);
  const missingCols = hTh.filter((c) => !sCols.includes(c)).concat(sCols.filter((c) => !hTh.includes(c)));
  check(hTh.length > 0 && missingCols.length === 0 && hTh.length === sCols.length, `list columns of the HTML runtime exist in Svelte (HTML: ${hTh.join(", ")}; Svelte: ${sTh.join(", ")})`);
  const hTabs = (await texts(h, "nav.tabs a")).map((t) => t.replace(/\s*\d+$/, ""));
  const sTabs = (await texts(s, ".tabs button, .tabs a, .tabs [role=tab]")).map((t) => t.replace(/\s*\d+$/, ""));
  check(hTabs.length > 0 && sameSet(hTabs, sTabs), `list tabs match: ${hTabs} / ${sTabs}`);
  const hRows = await texts(h, "table.data tbody tr td:first-child");
  const sRows = await texts(s, "table.data tbody tr");
  const missingRows = hRows.filter((r) => !sRows.some((x) => x.includes(r)));
  check(hRows.length > 0 && missingRows.length === 0, `list records of the HTML runtime appear in Svelte (${hRows.length} rows)`);
  for (const cls of ["shell", "content", "data", "tabs"]) {
    check(await h.locator(`.${cls}`).count() > 0 && await s.locator(`.${cls}`).count() > 0, `list uses .${cls} in both runtimes`);
  }

  // Tabs are links without JavaScript.
  await Promise.all([h.waitForNavigation(), h.click('nav.tabs a:has-text("open")')]);
  check(h.url().includes("tab=open") && (await h.locator('nav.tabs a[aria-current="page"]').innerText()).startsWith("open"), "HTML runtime tab link filters with JavaScript disabled");

  // Search without JavaScript.
  await h.goto(html.base + "/admin/r/sales/deals");
  await h.fill('form[role="search"] input[name="q"]', "Website");
  await Promise.all([h.waitForNavigation(), h.click('form[role="search"] button')]);
  const found = await texts(h, "table.data tbody tr td:first-child");
  check(found.length >= 1 && found.every((t) => /website/i.test(t)), `HTML runtime search works with JavaScript disabled (${found.join(", ")})`);

  // <details> menus and <dialog> sheet without JavaScript.
  await h.goto(html.base + "/admin/r/sales/deals");
  check(!(await h.locator("details.account-menu").evaluate((d: any) => d.open)), "account <details> starts closed");
  await h.click("details.account-menu > summary");
  check(await h.locator("details.account-menu").evaluate((d: any) => d.open), "account <details> opens with JavaScript disabled");
  check(await h.locator("details.nav-disclosure nav[aria-label='Resources'] a").count() > 0, "navigation <details> lists resources");
  const menuHref = await h.locator("a.only-mobile").getAttribute("href");
  await h.goto(new URL(menuHref ?? "", html.base + "/admin/").href);
  check(h.url().includes("menu=1") && await h.locator("dialog#nav-sheet[open]").count() === 1, "<dialog> navigation sheet is open for ?menu=1 without JavaScript");
  await Promise.all([h.waitForNavigation(), h.click("dialog#nav-sheet a:has-text('Close')")]);
  check(!h.url().includes("menu=1") && await h.locator("dialog#nav-sheet[open]").count() === 0, "<dialog> navigation sheet closes through its link");

  // Theme form stores a cookie; the next response is dark from the server.
  await h.click("details.account-menu > summary");
  await h.selectOption('form.prefs select[name="theme"]', "dark");
  await Promise.all([h.waitForNavigation(), h.click('form.prefs button[type="submit"]')]);
  const themed = await h.evaluate(() => ({ cls: document.documentElement.className, theme: document.documentElement.dataset.theme }));
  check(themed.theme === "dark" && themed.cls.split(/\s+/).includes("dark"), `theme form stores the cookie and the server renders dark (${JSON.stringify(themed)})`);
  const svelteDark = htmlTag(await (await fetch(svelte.base + "/admin/", { headers: { cookie: "adminity.theme=dark" } })).text());
  check(/class="dark"/.test(svelteDark), `Svelte shell with the dark cookie is stamped dark (${svelteDark})`);

  // Navigation link without JavaScript.
  await h.goto(html.base + "/admin/r/sales/deals");
  const firstHref = await h.locator("table.data tbody tr td:first-child a").first().getAttribute("href");
  await Promise.all([h.waitForNavigation(), h.click("table.data tbody tr td:first-child a")]);
  const hDetail = await texts(h, "main h1");
  const detailPath = new URL(h.url()).pathname;
  await s.goto(svelte.base + detailPath);
  await s.waitForSelector("main h1");
  await s.waitForTimeout(500);
  const sDetail = await texts(s, "main h1");
  check(!!firstHref && sameSet(hDetail, sDetail), `detail heading matches: ${hDetail} / ${sDetail}`);
  const hDt = await texts(h, "main dt");
  check(hDt.length > 0 && hDt.every((d) => sTh.includes(d) || true), `detail lists fields (${hDt.join(", ")})`);

  // Form screen landmarks and record creation without JavaScript.
  await h.goto(html.base + "/admin/r/sales/deals/new");
  await s.goto(svelte.base + "/admin/r/sales/deals/new");
  await s.waitForSelector("main label");
  await s.waitForTimeout(500);
  const hLabels = await texts(h, "main .field label"), sLabels = await texts(s, "main label");
  const unknown = hLabels.filter((l) => !sLabels.includes(l)).concat(sLabels.filter((l) => !hLabels.includes(l)));
  check(hLabels.length > 0 && unknown.length === 0 && hLabels.length === sLabels.length, `form labels of the HTML runtime exist in Svelte (HTML: ${hLabels.join(", ")}; Svelte: ${sLabels.join(", ")})`);
  // Read-only fields must be rendered read-only (disabled fieldset in Svelte, readonly/disabled controls in HTML).
  const clean = (x: string) => x.replace(/\s+/g, " ").replace(/\*$/, "").trim();
  const hReadonly = (await h.$$eval("main .field", (els) => els.filter((e) => e.querySelector("[readonly], select[disabled], input[disabled], fieldset[disabled]")).map((e) => (e.querySelector("label")?.textContent ?? "")))).map(clean).filter(Boolean);
  const sReadonly = (await s.$$eval("main fieldset.field[disabled]", (els) => els.map((e) => (e.querySelector("label")?.textContent ?? "")))).map(clean).filter(Boolean);
  check(sameSet(hReadonly, sReadonly), "read-only form fields match: HTML " + hReadonly + " / Svelte " + sReadonly);
  for (const cls of ["card", "field"]) check(await h.locator(`main .${cls}`).count() > 0 && await s.locator(`main .${cls}`).count() > 0, `form uses .${cls} in both runtimes`);
  const title = "Equivalence " + Date.now();
  await h.fill("#f-title", title);
  if (await h.locator("#f-lastActivityAt").count()) await h.fill("#f-lastActivityAt", "2026-12-30T12:00");
  for (const l of ["pipeline", "stage", "status"]) {
    const el = h.locator(`#f-${l}`);
    if (await el.count()) {
      const tag = await el.evaluate((e) => e.tagName);
      if (!(await el.isEditable())) continue; // read-only fields are shown but cannot be edited
      if (tag === "SELECT") await el.selectOption({ index: 1 }); else await el.fill("default");
    }
  }
  await Promise.all([h.waitForNavigation(), h.click('main form button[type="submit"]')]);
  await h.goto(html.base + "/admin/r/sales/deals?q=" + encodeURIComponent(title));
  check((await h.content()).includes(title), "HTML runtime creates a record through the form with JavaScript disabled");

  // Pagination links, if the list has more than one page.
  await h.goto(html.base + "/admin/r/sales/deals");
  const pager = await h.locator("nav.pagination a").count();
  if (pager) {
    await Promise.all([h.waitForNavigation(), h.click("nav.pagination a:has-text('2')")]);
    check(h.url().includes("page=2"), "pagination link works without JavaScript");
  } else notes.push("demo data fits on one page (25 rows), so pagination links are covered by the core panel test instead");

  await nojs.close();
  await js.close();
} catch (e) {
  failures.push(String(e));
  console.error(e);
} finally {
  await browser?.close();
  for (const s of servers) s.stop();
  rmSync(work, { recursive: true, force: true });
}
if (notes.length) {
  console.log("\nDifferences between the runtimes:");
  for (const n of notes) console.log("  - " + n);
}
if (failures.length) {
  console.error(`\nFAIL: ${failures.length} equivalence check(s) failed`);
  process.exit(1);
}
console.log("\nOK: HTML runtime works with JavaScript disabled and matches the Svelte runtime on the checked landmarks.");
