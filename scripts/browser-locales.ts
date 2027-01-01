// End-to-end check of extensible locales: a host registers a test locale (he, RTL) with a dictionary,
// the UI offers every locale the server lists, switching to it applies the dictionary and dir=rtl,
// and the choice survives a reload.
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
    const p = typeof a === "object" && a ? a.port : 18093;
    s.close(() => resolve(p));
  });
});
const base = `http://localhost:${port}`;
const dataDir = mkdtempSync(join(tmpdir(), "adminity-locales-"));
const bin = join(dataDir, "adminity");
const heSave = "HE-SAVE-TEST";
const heAppearance = "HE-APPEARANCE-TEST";
const locales = JSON.stringify([
  { code: "he", label: "Hebrew (test)", messages: { save: heSave, appearance: heAppearance } },
]);
const env = { ...process.env, ADMINITY_DATA: dataDir, ADMINITY_ENV: "dev", ADMINITY_DEMO: "1", SERVER_PORT: String(port), ADMINITY_LOCALES: locales };

function fail(msg: string): never {
  console.error("LOCALES FAIL:", msg);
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

  await page.goto(base + "/admin/");
  await page.fill('input[name="username"], input[type="text"]', "admin");
  await page.fill('input[type="password"]', "admin@123");
  await page.click('button[type="submit"]');
  await page.waitForSelector(".content", { timeout: 15000 });

  const listed = await page.evaluate(async () => ((await (await fetch("/admin/api/meta")).json()).locales ?? []).map((l: any) => `${l.code}:${l.dir}`));
  if (JSON.stringify(listed) !== JSON.stringify(["en:ltr", "ru:ltr", "he:rtl"])) fail(`meta locales ${JSON.stringify(listed)}`);

  // Appearance offers every locale the server lists.
  await page.goto(base + "/admin/appearance");
  const langGroup = page.locator('[role="radiogroup"]').last();
  await langGroup.waitFor();
  const offered = await page.locator('[role="radiogroup"] button[role="radio"]').allTextContents();
  if (!offered.includes("Hebrew (test)")) fail(`appearance does not offer the registered locale: ${JSON.stringify(offered)}`);
  await page.getByRole("radio", { name: "Hebrew (test)" }).click();
  await page.waitForFunction(() => document.documentElement.lang === "he" && document.documentElement.dir === "rtl");
  const heading = (await page.locator(".page-head h1").textContent())?.trim();
  if (heading !== heAppearance) fail(`dictionary not applied after switching: heading ${heading}`);

  // The profile select lists the same locales and shows the saved one.
  await page.goto(base + "/admin/profile");
  await page.waitForSelector("#prof-locale");
  const options = await page.locator("#prof-locale option").evaluateAll((els) => els.map((e) => (e as HTMLOptionElement).value));
  if (JSON.stringify(options) !== JSON.stringify(["en", "ru", "he"])) fail(`profile options ${JSON.stringify(options)}`);

  // Reload keeps he, rtl and the dictionary, both from the script and from the server-stamped HTML.
  await page.reload();
  await page.waitForSelector(".content", { timeout: 15000 });
  const after = await page.evaluate(() => ({ lang: document.documentElement.lang, dir: document.documentElement.dir, stored: localStorage.getItem("adminity.locale") }));
  if (after.lang !== "he" || after.dir !== "rtl" || after.stored !== "he") fail(`after reload ${JSON.stringify(after)}`);
  const html = await page.evaluate(async () => (await fetch("/admin/appearance")).text());
  if (!/<html[^>]*lang="he"[^>]*dir="rtl"/.test(html)) fail(`server HTML did not stamp he/rtl: ${html.slice(0, 200)}`);
  await page.goto(base + "/admin/appearance");
  await page.waitForSelector(".page-head h1");
  const headingAfter = (await page.locator(".page-head h1").textContent())?.trim();
  if (headingAfter !== heAppearance) fail(`dictionary lost after reload: heading ${headingAfter}`);

  // Switching back to English restores ltr.
  await page.getByRole("radio", { name: "English" }).click();
  await page.waitForFunction(() => document.documentElement.lang === "en" && document.documentElement.dir === "ltr");

  if (pageErrors.length) fail(`page errors: ${pageErrors.join("; ")}`);
  await browser.close();
  console.log("LOCALES OK: registered he offered, dictionary applied, dir=rtl kept across reload");
} finally {
  server.kill();
  rmSync(dataDir, { recursive: true, force: true });
}
