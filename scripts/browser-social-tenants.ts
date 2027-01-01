// Playwright end-to-end test of per-tenant social sign-in against a local fake OAuth2 provider.
import assert from "node:assert/strict";
import { createHash, randomUUID } from "node:crypto";
import { mkdtempSync, readFileSync, rmSync, } from "node:fs";
import { createServer as createHTTPServer } from "node:http";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

import { chromium, type Page } from "playwright";

const root = resolve(import.meta.dir, "..");
const temp = mkdtempSync(join(tmpdir(), "adminity-social-"));
const bin = join(temp, "adminity");
const dataDir = join(temp, "data");
const dict = (lang: string): Record<string, string> =>
  JSON.parse(readFileSync(join(root, "node_modules/@fastygo/core-workspace/packages/specs/i18n", lang + ".json"), "utf8"));
const en = dict("en");
const ru = dict("ru");
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

const port: number = await new Promise((done) => {
  const s = createServer();
  s.listen(0, "127.0.0.1", () => {
    const a = s.address();
    const p = typeof a === "object" && a ? a.port : 18093;
    s.close(() => done(p));
  });
});
const base = "http://localhost:" + port;

type Grant = { challenge: string; redirect: string };
const grants = new Map<string, Grant>();
let exchanges = 0;
let deny = false;
const providerErrors: string[] = [];
const idp = createHTTPServer((req, res) => {
  const u = new URL(req.url ?? "/", "http://localhost");
  if (u.pathname === "/authorize") {
    const redirect = new URL(u.searchParams.get("redirect_uri") ?? "");
    if (u.searchParams.get("client_id") !== "e2e-client" || u.searchParams.get("code_challenge_method") !== "S256") {
      providerErrors.push("invalid authorization request");
      res.writeHead(400).end();
      return;
    }
    redirect.searchParams.set("state", u.searchParams.get("state") ?? "");
    if (deny) {
      deny = false;
      redirect.searchParams.set("error", "access_denied");
    } else {
      const code = randomUUID();
      grants.set(code, { challenge: u.searchParams.get("code_challenge") ?? "", redirect: (u.searchParams.get("redirect_uri") ?? "") });
      redirect.searchParams.set("code", code);
    }
    res.writeHead(302, { Location: redirect.toString() }).end();
    return;
  }
  if (u.pathname === "/token" && req.method === "POST") {
    let body = "";
    req.on("data", (chunk) => { body += chunk; });
    req.on("end", () => {
      const f = new URLSearchParams(body);
      const code = f.get("code") ?? "";
      const grant = grants.get(code);
      grants.delete(code);
      const challenge = createHash("sha256").update(f.get("code_verifier") ?? "").digest("base64url");
      res.setHeader("Content-Type", "application/json");
      if (!grant || f.get("client_id") !== "e2e-client" || f.get("client_secret") !== "e2e-secret" ||
          challenge !== grant.challenge || f.get("redirect_uri") !== grant.redirect) {
        providerErrors.push("invalid token request");
        res.writeHead(400).end(JSON.stringify({ error: "invalid_grant" }));
        return;
      }
      exchanges++;
      res.end(JSON.stringify({ access_token: "e2e-access", token_type: "Bearer", expires_in: 3600 }));
    });
    return;
  }
  if (u.pathname === "/userinfo") {
    if (req.headers.authorization !== "Bearer e2e-access") { res.writeHead(401).end(); return; }
    res.setHeader("Content-Type", "application/json");
    res.end(JSON.stringify({ sub: "e2e-user-1", name: "Fake User", email: "fake@example.com", email_verified: true }));
    return;
  }
  res.writeHead(404).end();
});
await new Promise<void>((done) => idp.listen(0, "127.0.0.1", done));
const idpAddress = idp.address();
assert(idpAddress && typeof idpAddress === "object");
const idpURL = "http://127.0.0.1:" + idpAddress.port;

let browser: Awaited<ReturnType<typeof chromium.launch>> | undefined;
let failed = false;
const pageErrors: string[] = [];
let server: ReturnType<typeof Bun.spawn> | undefined;
let logs = "";
async function stop() {
  if (server) {
    server.kill();
    await server.exited;
    server = undefined;
  }
}

try {
  const build = Bun.spawnSync(["go", "build", "-o", bin, "./cmd/adminity"], { cwd: root, stdout: "inherit", stderr: "inherit" });
  assert.equal(build.exitCode, 0, "build failed");
  const baseEnv: Record<string, string | undefined> = {
    ...process.env,
    ADMINITY_DATA: dataDir, ADMINITY_ENV: "dev", ADMINITY_DEMO: "1", ADMINITY_PATH: "/admin",
    ADMINITY_DSN: "", ADMINITY_META_DSN: "", ADMINITY_AUTH_DSN: "", ADMINITY_AUTH_CONFIG: "",
    SERVER_PORT: String(port), APP_URL: base,
    FASTYGO_AUTH_SOCIAL_E2E_ID: "e2e-client", FASTYGO_AUTH_SOCIAL_E2E_SECRET: "e2e-secret",
  };
  const installed = Bun.spawnSync([bin, "adminity:install"], { cwd: temp, env: baseEnv, stdout: "inherit", stderr: "inherit" });
  assert.equal(installed.exitCode, 0, "install failed");
  async function start() {
    await stop();
    server = Bun.spawn([bin, "serve"], { cwd: temp, env: baseEnv, stdout: "pipe", stderr: "pipe" });
    for (const stream of [server.stdout, server.stderr]) {
      if (stream && typeof stream !== "number") {
        void (async () => {
          const reader = (stream as ReadableStream<Uint8Array>).getReader();
          const decoder = new TextDecoder();
          for (;;) {
            const { value, done } = await reader.read();
            if (done) break;
            logs = (logs + decoder.decode(value)).slice(-20000);
          }
        })();
      }
    }
    for (let i = 0; i < 80; i++) {
      try { if ((await fetch(base + "/admin/")).ok) return; } catch {}
      await sleep(250);
    }
    throw new Error("server did not start");
  }
  await start();
  browser = await chromium.launch({ headless: true }).catch(() => chromium.launch({ headless: true, executablePath: "/usr/bin/google-chrome" }));
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 }, locale: "en-US" });
  const page = await context.newPage();
  page.setDefaultTimeout(15000);
  page.on("pageerror", (e) => pageErrors.push(e.message));

  async function call(path: string, method = "GET", body?: unknown, target: Page = page): Promise<{ status: number; data: any }> {
    return target.evaluate(async ({ path, method, body }) => {
      const headers: Record<string, string> = {};
      if (method !== "GET") {
        const me = await fetch("/admin/api/auth/me");
        if (me.ok) headers["X-CSRF-Token"] = (await me.json()).csrf;
      }
      if (body !== undefined) headers["Content-Type"] = "application/json";
      const res = await fetch("/admin/api" + path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
      let data: any = null;
      try { data = await res.json(); } catch {}
      return { status: res.status, data };
    }, { path, method, body });
  }
  async function ok(path: string, method = "GET", body?: unknown) {
    const out = await call(path, method, body);
    assert.equal(out.status, 200, method + " " + path + ": " + JSON.stringify(out.data));
    return out.data;
  }
  async function switchTenant(id: string) {
    // Leave the SPA first so its in-flight requests cannot overwrite the
    // session state while the tenant is changing.
    await page.goto(base + "/admin/api/auth/options");
    await ok("/tenant", "POST", { id });
  }
  const provider = (name: string, panelCallback = false) => ({
    name, kind: "oidc", scopes: ["openid", "email", "profile"],
    clientIdEnv: "FASTYGO_AUTH_SOCIAL_E2E_ID", clientSecretEnv: "FASTYGO_AUTH_SOCIAL_E2E_SECRET",
    authorizeUrl: idpURL + "/authorize", tokenUrl: idpURL + "/token", userinfoUrl: idpURL + "/userinfo",
    ...(panelCallback ? { redirectUrl: base + "/admin/api/auth/social/" + name + "/callback" } : {}),
  });

  await page.goto(base + "/admin/login");
  await page.fill("#username", "admin");
  await page.fill("#password", "admin@123");
  await page.click('button[type="submit"]');
  await page.waitForSelector(".content");
  await ok("/auth/confirm", "POST", { password: "admin@123" });

  const tenants = [
    { id: "default", providers: [provider("authfly"), provider("shared", true)] },
    { id: "acme-eu", providers: [provider("europe", true), provider("shared", true)] },
  ];
  for (const tenant of tenants) {
    await switchTenant(tenant.id);
    const current = await ok("/auth-constructor");
    assert.equal(current.config.social.linkByVerifiedEmail, false);
    current.config.social.providers = tenant.providers;
    const saved = await ok("/auth-constructor", "PUT", current.config);
    assert.deepEqual(saved.restartRequired, tenant.providers.map((p) => p.name));
    const options = await ok("/auth/options");
    assert.deepEqual(options.social, []);
    await page.goto(base + "/admin/auth-constructor");
    await page.locator("[data-auth-restart]").filter({ hasText: en["authConstructor.restartRequired"] }).waitFor();
  }
  console.log("ok new custom OIDC providers show the restart warning");

  await start();
  await page.goto(base + "/admin/");
  await page.waitForSelector(".content");

  async function expectProfile(want: string[]) {
    await page.goto(base + "/admin/profile");
    await page.locator('[data-social-connect="' + want[0] + '"]').waitFor();
    const names = await page.locator("[data-social-connect]").evaluateAll((els) => els.map((e) => e.getAttribute("data-social-connect")));
    assert.deepEqual(names, want);
  }
  await switchTenant("default");
  await expectProfile(["authfly", "shared"]);
  await switchTenant("acme-eu");
  await expectProfile(["europe", "shared"]);

  const guest = await browser.newContext({ locale: "en-US" });
  const guestPage = await guest.newPage();
  await guestPage.goto(base + "/admin/login");
  await guestPage.locator('[data-social-provider="authfly"]').waitFor();
  const loginButtons = await guestPage.locator("[data-social-provider]").evaluateAll((els) => els.map((e) => e.getAttribute("data-social-provider")));
  assert.deepEqual(loginButtons, ["authfly", "shared"]);
  console.log("ok each tenant shows only its own social providers after restart");

  // Capture the provider callback so the browser can switch tenants before delivering it.
  for (const name of ["shared", "authfly"]) {
    await switchTenant("default");
    await page.goto(base + "/admin/profile");
    await ok("/auth/confirm", "POST", { password: "admin@123" });
    const connected = await ok("/profile/social/" + name + "/connect", "POST");
    const authorization = await context.request.get(connected.url, { maxRedirects: 0 });
    assert.equal(authorization.status(), 302);
    const callback = authorization.headers()["location"];
    assert(callback.startsWith(base + "/"), callback);
    await switchTenant("acme-eu");
    const before = exchanges;
    await page.goto(callback);
    await page.waitForURL(/socialError=social_invalid_state/);
    assert.equal(exchanges, before);
    const status = await ok("/profile/social");
    assert.equal(status.linked, "");
  }
  console.log("ok cross-tenant callbacks are rejected before the code exchange");

  for (const tenant of [{ id: "default", name: "authfly" }, { id: "acme-eu", name: "europe" }]) {
    await switchTenant(tenant.id);
    await page.goto(base + "/admin/profile");
    await ok("/auth/confirm", "POST", { password: "admin@123" });
    await page.click('[data-social-connect="' + tenant.name + '"]');
    await page.locator('[data-social-linked="' + tenant.name + '"]').waitFor();

    await ok("/auth/logout", "POST");
    await context.clearCookies();
    await guestPage.goto(base + "/admin/login");
    if (tenant.id === "default") {
      await guestPage.click('[data-social-provider="authfly"]');
      await guestPage.waitForURL(base + "/admin/");
      assert.equal((await call("/auth/me", "GET", undefined, guestPage)).status, 200);
    }

    await page.goto(base + "/admin/login");
    await page.fill("#username", "admin");
    await page.fill("#password", "admin@123");
    await page.click('button[type="submit"]');
    await page.waitForSelector(".content");
    await switchTenant(tenant.id);
    await ok("/auth/confirm", "POST", { password: "admin@123" });
    const disconnected = await call("/profile/social/disconnect", "POST");
    assert(disconnected.status >= 200 && disconnected.status < 300, JSON.stringify(disconnected));
  }
  assert.equal(exchanges, 3);
  console.log("ok tenant providers connect through both callback routes and sign in");

  assert.deepEqual(providerErrors, []);
  assert.deepEqual(pageErrors, []);
  console.log("OK: per-tenant social sign-in end-to-end tests passed.");
} catch (e) {
  failed = true;
  console.error("TENANT SOCIAL E2E FAIL:", e);
  for (const context of await browser?.contexts() ?? []) {
    for (const current of context.pages()) {
      try {
        console.error("page:", current.url());
        console.error((await current.locator("body").innerText({ timeout: 2000 })).slice(0, 4000));
      } catch {}
    }
  }
  console.error(logs);
} finally {
  await browser?.close();
  await stop();
  idp.close();
  rmSync(temp, { recursive: true, force: true });
}
if (failed) process.exit(1);
