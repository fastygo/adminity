// Playwright test: @fastygo/auth-widgets/svelte Login widget embedded on an empty HTML page
// WITHOUT the admin shell. Tests: error display, language switching (en/ru), theme switching (light/dark),
// 2FA challenge, redirect back after login, and logout.
import assert from "node:assert/strict";
import { createHmac } from "node:crypto";
import { mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { build as viteBuild } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import { chromium, type Browser } from "playwright";

const root = resolve(import.meta.dir, "..");
const tmp = mkdtempSync(join(tmpdir(), "adminity-auth-embed-"));
const dataDir = join(tmp, "data");
const embedDir = join(tmp, "embed-src");
const embedDist = join(tmp, "embed-dist");
const bin = join(tmp, "adminity");

const en: Record<string, string> = JSON.parse(
  readFileSync(join(root, "node_modules/@fastygo/core-workspace/packages/specs/i18n/en.json"), "utf8"),
);
const ru: Record<string, string> = JSON.parse(
  readFileSync(join(root, "node_modules/@fastygo/core-workspace/packages/specs/i18n/ru.json"), "utf8"),
);

function freePort(): Promise<number> {
  return new Promise((done, reject) => {
    const s = createServer();
    s.on("error", reject);
    s.listen(0, "127.0.0.1", () => {
      const a = s.address();
      assert(a && typeof a !== "string");
      s.close(() => done(a.port));
    });
  });
}

function totp(secret: string, offset = 0): string {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  let bits = "";
  for (const c of secret.replace(/=+$/, "").toUpperCase()) bits += alphabet.indexOf(c).toString(2).padStart(5, "0");
  const bytes: number[] = [];
  for (let i = 0; i + 8 <= bits.length; i += 8) bytes.push(parseInt(bits.slice(i, i + 8), 2));
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000) + offset));
  const mac = createHmac("sha1", Buffer.from(bytes)).update(counter).digest();
  const o = mac[mac.length - 1] & 15;
  return String((mac.readUInt32BE(o) & 0x7fffffff) % 1000000).padStart(6, "0");
}

// 1. Create an empty standalone HTML host page + tiny Svelte mount importing ONLY @fastygo/auth-widgets.
Bun.spawnSync(["mkdir", "-p", embedDir]);
symlinkSync(join(root, "node_modules"), join(embedDir, "node_modules"));
writeFileSync(
  join(embedDir, "index.html"),
  `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>External Site Auth Embed</title></head>
<body><div id="embed-root"></div><script type="module" src="/main.ts"></script></body>
</html>`,
);

writeFileSync(
  join(embedDir, "Host.svelte"),
  `<script lang="ts">
  import { Login } from "@fastygo/auth-widgets/svelte";
  import { createAuthClient } from "@fastygo/auth-widgets/client";
  import "@fastygo/auth-widgets/svelte/auth-widgets.css";

  const DICTS: Record<string, Record<string, string>> = {
    en: ${JSON.stringify(en)},
    ru: ${JSON.stringify(ru)},
  };

  let locale = $state<"en" | "ru">("en");
  let theme = $state<"light" | "dark">("light");
  let signedInUser = $state<string>("");

  let csrf = "";
  const client = createAuthClient({
    base: "/admin",
    getCsrf: () => csrf,
    setCsrf: (tok) => { csrf = tok; },
  });
  const t = (key: string) => DICTS[locale]?.[key] ?? key;

  $effect(() => {
    document.documentElement.dataset.theme = theme;
    document.documentElement.lang = locale;
  });

  async function refreshUser() {
    const res = await fetch("/admin/api/auth/me");
    if (res.ok) {
      const me = await res.json();
      if (me.csrf) csrf = me.csrf;
      signedInUser = me.user?.username || me.username || "ok";
    } else {
      signedInUser = "";
    }
  }

  async function handleSuccess() {
    const params = new URLSearchParams(window.location.search);
    const returnTo = params.get("returnTo");
    if (returnTo && returnTo.startsWith("/")) {
      window.location.assign(returnTo);
      return;
    }
    await refreshUser();
  }

  async function handleLogout() {
    await client.logout();
    signedInUser = "";
  }

  refreshUser();
</script>

<main data-embed-host="standalone" data-theme={theme} data-locale={locale}>
  <div id="controls">
    <button id="toggle-lang" type="button" onclick={() => (locale = locale === "en" ? "ru" : "en")}>
      Lang: {locale}
    </button>
    <button id="toggle-theme" type="button" onclick={() => (theme = theme === "light" ? "dark" : "light")}>
      Theme: {theme}
    </button>
  </div>
  {#if signedInUser}
    <div id="signed-in">
      <span id="signed-in-user">{signedInUser}</span>
      <button id="embed-logout" type="button" onclick={handleLogout}>Logout</button>
    </div>
  {:else}
    <Login {client} {t} brand="External Portal" onsuccess={handleSuccess} />
  {/if}
</main>
`,
);

writeFileSync(
  join(embedDir, "main.ts"),
  `import { mount } from "svelte";
import Host from "./Host.svelte";
mount(Host, { target: document.getElementById("embed-root")! });
`,
);

// Build the standalone embed bundle with Vite.
await viteBuild({
  root: embedDir,
  logLevel: "error",
  plugins: [svelte()],
  resolve: {
    alias: {
      "@fastygo/auth-widgets/svelte/auth-widgets.css": join(
        root,
        "node_modules/@fastygo/core-workspace/packages/auth-widgets/src/svelte/auth-widgets.css",
      ),
      "@fastygo/auth-widgets/svelte": join(
        root,
        "node_modules/@fastygo/core-workspace/packages/auth-widgets/src/svelte/index.ts",
      ),
      "@fastygo/auth-widgets/client": join(
        root,
        "node_modules/@fastygo/core-workspace/packages/auth-widgets/src/client.ts",
      ),
    },
  },
  build: {
    outDir: embedDist,
    emptyOutDir: true,
  },
});

const apiPort = await freePort();
const hostPort = await freePort();
const apiBase = `http://127.0.0.1:${apiPort}`;
const hostBase = `http://127.0.0.1:${hostPort}`;

const env: Record<string, string> = {
  ...(process.env as Record<string, string>),
  ADMINITY_DATA: dataDir,
  ADMINITY_ENV: "production",
  ADMINITY_DEMO: "0",
  ADMINITY_PATH: "/admin",
  SERVER_HOST: "127.0.0.1",
  SERVER_PORT: String(apiPort),
  APP_URL: hostBase,
};

function runSync(cmd: string[]) {
  const r = Bun.spawnSync(cmd, { cwd: root, env, stdout: "inherit", stderr: "inherit" });
  if (r.exitCode !== 0) throw new Error(`command failed: ${cmd.join(" ")}`);
}

const password = "EmbedPass!2027";
runSync(["go", "build", "-o", bin, "./cmd/adminity"]);
runSync([bin, "adminity:install"]);
runSync([
  bin,
  "adminity:make-user",
  "--email",
  "embed@example.test",
  "--username",
  "embeduser",
  "--password",
  password,
  "--role",
  "admin",
]);

const backend = Bun.spawn([bin, "serve"], { cwd: root, env, stdout: "ignore", stderr: "inherit" });
const proxy = Bun.serve({
  port: hostPort,
  hostname: "127.0.0.1",
  async fetch(req) {
    const u = new URL(req.url);
    if (u.pathname.startsWith("/admin/api/")) {
      const target = apiBase + u.pathname + u.search;
      const upstream = await fetch(target, {
        method: req.method,
        headers: req.headers,
        body: req.method === "GET" || req.method === "HEAD" ? undefined : await req.arrayBuffer(),
        redirect: "manual",
      });
      const hdrs = new Headers();
      for (const [k, v] of upstream.headers.entries()) {
        const lk = k.toLowerCase();
        if (lk === "transfer-encoding" || lk === "content-encoding" || lk === "content-length" || lk === "connection") continue;
        hdrs.append(k, v);
      }
      return new Response(await upstream.arrayBuffer(), { status: upstream.status, headers: hdrs });
    }
    if (u.pathname === "/after-login") {
      return new Response(
        `<!doctype html><html><body><h1 id="return-landing">Welcome back</h1><a id="go-embed" href="/">Back to widget</a></body></html>`,
        { headers: { "Content-Type": "text/html; charset=utf-8" } },
      );
    }
    const filePath = u.pathname === "/" ? join(embedDist, "index.html") : join(embedDist, u.pathname.replace(/^\//, ""));
    const f = Bun.file(filePath);
    if (await f.exists()) return new Response(f);
    return new Response("Not found", { status: 404 });
  },
});

let browser: Browser | undefined;
const pageErrors: string[] = [];

try {
  for (let i = 0; i < 60; i++) {
    try {
      if ((await fetch(apiBase + "/admin/")).ok) break;
    } catch {}
    await Bun.sleep(150);
  }

  browser = await chromium
    .launch({ headless: true })
    .catch(() => chromium.launch({ headless: true, executablePath: "/usr/bin/google-chrome" }));
  const page = await browser.newPage({ viewport: { width: 1024, height: 768 } });
  page.setDefaultTimeout(15000);
  page.on("pageerror", (e) => { console.error("PAGEERROR:", e.message); pageErrors.push(e.message); });
  page.on("console", (m) => { if (m.type() === "error") console.error("CONSOLE:", m.text()); });

  // 1. Open standalone empty HTML page (NO admin shell).
  await page.goto(hostBase + "/?returnTo=/after-login", { waitUntil: "domcontentloaded" });
  assert.equal(await page.locator(".sidebar, .topbar").count(), 0, "admin shell must not be present on standalone page");
  await page.waitForSelector('[data-embed-host="standalone"] form', { timeout: 10000 });
  assert.equal(await page.locator('[data-embed-host="standalone"]').count(), 1);
  console.log("ok standalone empty HTML page (no admin shell)");

  // 2. Theme switching (light -> dark -> light).
  assert.equal(await page.evaluate(() => document.documentElement.dataset.theme), "light");
  await page.click("#toggle-theme");
  assert.equal(await page.evaluate(() => document.documentElement.dataset.theme), "dark");
  await page.click("#toggle-theme");
  assert.equal(await page.evaluate(() => document.documentElement.dataset.theme), "light");
  console.log("ok theme switching (light/dark)");

  // 3. Language switching (en -> ru -> en).
  const enBtnText = (await page.locator('button[type="submit"]').innerText()).trim();
  await page.click("#toggle-lang");
  const ruBtnText = (await page.locator('button[type="submit"]').innerText()).trim();
  assert.notEqual(enBtnText, ruBtnText, "submit button text did not change on locale switch");
  assert.equal(await page.evaluate(() => document.documentElement.lang), "ru");
  await page.click("#toggle-lang");
  assert.equal(await page.evaluate(() => document.documentElement.lang), "en");
  console.log("ok language switching (en/ru)");

  // 4. Error display on wrong password.
  await page.fill('input[name="username"], input[type="text"]', "embeduser");
  await page.fill('input[type="password"]', "WrongPassword!99");
  await page.click('button[type="submit"]');
  await page.waitForSelector("#login-error, [role='alert']", { timeout: 10000 });
  const errMsg = (await page.locator("#login-error, [role='alert']").first().innerText()).trim();
  assert(errMsg.length > 0, "expected visible error message on invalid password");
  console.log("ok error display on invalid password");

  // 5. Login succeeds and redirects to returnTo=/after-login; then enable 2FA via API, logout, and test 2FA login + redirect + logout!
  await page.fill('input[type="password"]', password);
  await Promise.all([
    page.waitForURL((u) => u.pathname === "/after-login", { timeout: 10000 }),
    page.click('button[type="submit"]'),
  ]);
  assert.equal(await page.locator("#return-landing").innerText(), "Welcome back");
  console.log("ok redirect back after login (/after-login)");

  // Enable TOTP 2FA for embeduser and logout.
  const totpSecret = await page.evaluate(async (pwd) => {
    const me = await (await fetch("/admin/api/auth/me")).json();
    await fetch("/admin/api/auth/confirm", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
      body: JSON.stringify({ password: pwd }),
    });
    const setupRes = await fetch("/admin/api/profile/two-factor/enable", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
      body: "{}",
    });
    const setup = await setupRes.json();
    return setup.secret as string;
  }, password);
  assert(totpSecret && totpSecret.length >= 16, "2FA setup did not return TOTP secret");

  await page.evaluate(
    async ({ code }) => {
      const me = await (await fetch("/admin/api/auth/me")).json();
      const conf = await fetch("/admin/api/profile/two-factor/confirm", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
        body: JSON.stringify({ code }),
      });
      if (!conf.ok) throw new Error("2FA confirm failed: " + (await conf.text()));
      await fetch("/admin/api/auth/logout", { method: "POST", headers: { "X-CSRF-Token": me.csrf } });
    },
    { code: totp(totpSecret, -1) },
  );

  // 6. Log in again via standalone widget -> 2FA challenge -> redirect to /after-login!
  await page.goto(hostBase + "/?returnTo=/after-login", { waitUntil: "domcontentloaded" });
  await page.fill('input[name="username"], input[type="text"]', "embeduser");
  await page.fill('input[type="password"]', password);
  await page.click('button[type="submit"]');
  await page.waitForSelector('input[autocomplete="one-time-code"], input[inputmode="numeric"], input[name="code"]', {
    timeout: 10000,
  });
  await page.fill(
    'input[autocomplete="one-time-code"], input[inputmode="numeric"], input[name="code"]',
    totp(totpSecret),
  );
  await Promise.all([
    page.waitForURL((u) => u.pathname === "/after-login", { timeout: 10000 }),
    page.click('button[type="submit"]'),
  ]);
  console.log("ok 2FA challenge + redirect back after login");

  // 7. Return to widget and test logout!
  await page.goto(hostBase + "/", { waitUntil: "domcontentloaded" });
  await page.waitForSelector("#embed-logout");
  await page.click("#embed-logout");
  await page.waitForSelector('input[type="password"]', { timeout: 10000 });
  const meStatus = await page.evaluate(async () => (await fetch("/admin/api/auth/me")).status);
  assert.equal(meStatus, 401, "expected 401 after logout");
  console.log("ok standalone logout");

  assert.equal(pageErrors.length, 0, "uncaught page errors: " + pageErrors.join("; "));
  console.log("OK: standalone embedded auth widget Playwright test passed.");
} finally {
  if (browser) await browser.close();
  proxy.stop(true);
  backend.kill();
  await backend.exited;
  rmSync(tmp, { recursive: true, force: true });
}
