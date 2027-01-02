// Playwright end-to-end test of social sign-in against a local fake OAuth2 provider.
import assert from "node:assert/strict";
import { createHash, createHmac, randomUUID } from "node:crypto";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createServer as createHTTPServer } from "node:http";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { Database } from "bun:sqlite";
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

let port: number = await new Promise((done) => {
  const s = createServer();
  s.listen(0, "127.0.0.1", () => {
    const a = s.address();
    const p = typeof a === "object" && a ? a.port : 18093;
    s.close(() => done(p));
  });
});
let base = "http://localhost:" + port;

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

const configPath = join(temp, "auth.config.json");
const disabledPath = join(temp, "disabled.auth.config.json");
writeFileSync(disabledPath, JSON.stringify({ version: 1, social: { providers: [] } }));
writeFileSync(configPath, JSON.stringify({
  version: 1,
  social: {
    providers: ["authfly", "second"].map((name) => ({
      name, kind: "oidc",
      clientIdEnv: "FASTYGO_AUTH_SOCIAL_E2E_OAUTH_CLIENT_ID", clientSecretEnv: "FASTYGO_AUTH_SOCIAL_E2E_OAUTH_CLIENT_SECRET",
      authorizeUrl: idpURL + "/authorize", tokenUrl: idpURL + "/token", userinfoUrl: idpURL + "/userinfo",
    })),
    linkByVerifiedEmail: false,
  },
}));

const baseEnv: Record<string, string | undefined> = {
  ...process.env,
  ADMINITY_DATA: dataDir, ADMINITY_ENV: "dev", ADMINITY_DEMO: "1", ADMINITY_PATH: "/admin",
  ADMINITY_DSN: "", ADMINITY_META_DSN: "", ADMINITY_AUTH_DSN: "",
  SERVER_PORT: String(port), APP_URL: base,
  FASTYGO_AUTH_SOCIAL_E2E_OAUTH_CLIENT_ID: "e2e-client", FASTYGO_AUTH_SOCIAL_E2E_OAUTH_CLIENT_SECRET: "e2e-secret",
};
let server: ReturnType<typeof Bun.spawn> | undefined;
let logs = "";
async function stop() {
  if (server) {
    server.kill();
    await server.exited;
    server = undefined;
  }
}
async function freePort(): Promise<number> {
  return await new Promise((done) => {
    const s = createServer();
    s.listen(0, "127.0.0.1", () => {
      const a = s.address();
      const p = typeof a === "object" && a ? a.port : 18093;
      s.close(() => done(p));
    });
  });
}
async function start(config: string) {
  await stop();
  for (let attempt = 0; attempt < 5; attempt++) {
    logs = "";
    server = Bun.spawn([bin, "serve"], { cwd: temp, env: { ...baseEnv, ADMINITY_AUTH_CONFIG: config, SERVER_PORT: String(port), APP_URL: base }, stdout: "pipe", stderr: "pipe" });
    const started = await waitForServer();
    if (started) return;
    await stop();
    if (!logs.includes("address already in use")) break;
    port = await freePort();
    base = "http://localhost:" + port;
    baseEnv.SERVER_PORT = String(port);
    baseEnv.APP_URL = base;
  }
  throw new Error("server did not start");
}
async function waitForServer(): Promise<boolean> {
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
    try { if ((await fetch(base + "/admin/")).ok) return true; } catch {}
    if (logs.includes("address already in use")) return false;
    await sleep(250);
  }
  return false;
}

function withDB<T>(fn: (db: Database) => T): T {
  const db = new Database(join(dataDir, "auth.db"));
  try { db.exec("PRAGMA busy_timeout = 5000"); return fn(db); } finally { db.close(); }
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

let browser: Awaited<ReturnType<typeof chromium.launch>> | undefined;
let failed = false;
const pageErrors: string[] = [];
try {
  const build = Bun.spawnSync(["go", "build", "-o", bin, "./cmd/adminity"], { cwd: root, stdout: "inherit", stderr: "inherit" });
  assert.equal(build.exitCode, 0, "build failed");
  const installed = Bun.spawnSync([bin, "adminity:install"], { cwd: temp, env: { ...baseEnv, ADMINITY_AUTH_CONFIG: disabledPath }, stdout: "inherit", stderr: "inherit" });
  assert.equal(installed.exitCode, 0, "install failed");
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
  async function loginPage(target: Page = page) {
    const options = target.waitForResponse((r) => r.url().endsWith("/admin/api/auth/options"));
    await target.goto(base + "/admin/login");
    await options;
    await target.locator("#username").waitFor();
  }
  async function passwordLogin() {
    await loginPage();
    await page.fill("#username", "admin");
    await page.fill("#password", "admin@123");
    await page.click('button[type="submit"]');
    await page.waitForSelector(".content");
  }
  async function logout() {
    if (!page.url().startsWith(base)) await page.goto(base + "/admin/");
    const out = await call("/auth/logout", "POST");
    assert(out.status >= 200 && out.status < 300, "logout status " + out.status);
    await context.clearCookies();
  }
  async function socialLogin() {
    await loginPage();
    await page.click('[data-social-provider="authfly"]');
  }
  async function confirmPassword() {
    const input = page.locator("#password-confirmation-input");
    await input.waitFor();
    await input.fill("admin@123");
    await page.locator('button[form="password-confirmation-form"]').click();
  }
  async function expectText(selector: string, text: string, target: Page = page) {
    await target.locator(selector).filter({ hasText: text }).first().waitFor();
  }
  async function expectLinked(provider: string) {
    await page.locator('[data-social-linked="' + provider + '"]').waitFor();
  }
  async function connect() {
    await page.goto(base + "/admin/profile");
    await page.click('[data-social-connect="authfly"]');
    const dialog = page.locator("#password-confirmation-input");
    await Promise.race([
      dialog.waitFor().then(() => confirmPassword()),
      page.waitForURL(/socialLinked=1/),
    ]);
    await page.waitForURL(/\/admin\/profile\?socialLinked=1/);
    await expectLinked("authfly");
  }

  await start(disabledPath);
  await loginPage();
  await page.waitForTimeout(250);
  assert.equal(await page.locator("[data-social-provider]").count(), 0);
  console.log("ok no providers: no social buttons");

  await start(configPath);
  await loginPage();
  await page.locator("[data-social-provider]").first().waitFor();
  assert.deepEqual(await page.locator("[data-social-provider]").allInnerTexts(), [
    en.socialSignInWith.replace("{provider}", "Authfly"),
    en.socialSignInWith.replace("{provider}", "Second"),
  ]);
  console.log("ok one login button per configured provider");

  await socialLogin();
  await expectText('[role="alert"]', en.socialErrRegistrationDisabled);
  assert.equal((await call("/auth/me")).status, 401);
  assert.equal(withDB((db) => (db.query("SELECT COUNT(*) AS n FROM users").get() as { n: number }).n), 1);
  await page.evaluate(() => localStorage.setItem("adminity.locale", "ru"));
  await page.reload();
  await expectText('[role="alert"]', ru.socialErrRegistrationDisabled);
  await page.evaluate(() => localStorage.setItem("adminity.locale", "en"));
  console.log("ok unknown user rejected, with English and Russian messages");

  deny = true;
  await socialLogin();
  await expectText('[role="alert"]', en.socialErrDenied);
  console.log("ok cancelled provider sign-in shows an error");

  await passwordLogin();
  await page.goto(base + "/admin/profile");
  await expectLinked("");
  await page.click('[data-social-connect="authfly"]');
  await page.locator("#password-confirmation-input").waitFor();
  assert.equal(withDB((db) => (db.query("SELECT provider FROM users").get() as { provider: string }).provider), "local");
  await confirmPassword();
  await page.waitForURL(/socialLinked=1/);
  await expectLinked("authfly");
  await expectText("[data-social-accounts]", en.socialConnected.replace("{provider}", "Authfly"));
  console.log("ok profile connects the provider after password confirmation");

  await logout();
  await socialLogin();
  await page.waitForSelector(".content");
  assert.equal((await call("/auth/me")).status, 200);
  console.log("ok linked user signs in with the provider");

  const hash = withDB((db) => (db.query("SELECT password_hash FROM users").get() as { password_hash: string }).password_hash);
  await logout();
  withDB((db) => db.exec("UPDATE users SET password_hash = NULL"));
  await socialLogin();
  await page.waitForSelector(".content");
  await page.goto(base + "/admin/profile");
  await page.click("[data-social-disconnect]");
  await expectText("[data-social-accounts] [role=\"alert\"]", en.socialErrUnlinkNoPassword);
  await expectLinked("authfly");
  await logout();
  withDB((db) => db.query("UPDATE users SET password_hash = ?").run(hash));
  console.log("ok disconnect is refused for a user without a local password");

  await socialLogin();
  await page.waitForSelector(".content");
  await page.goto(base + "/admin/profile");
  await page.click("[data-social-disconnect]");
  await confirmPassword();
  await expectLinked("");
  await logout();
  await socialLogin();
  await expectText('[role="alert"]', en.socialErrRegistrationDisabled);
  assert.equal((await call("/auth/me")).status, 401);
  console.log("ok disconnect prevents further social sign-in");

  await passwordLogin();
  await connect();
  await call("/auth/confirm", "POST", { password: "admin@123" });
  const enabled = await call("/profile/two-factor/enable", "POST");
  assert.equal(enabled.status, 200, JSON.stringify(enabled));
  const secret: string = enabled.data.secret;
  const confirmed = await call("/profile/two-factor/confirm", "POST", { code: totp(secret, -1) });
  assert.equal(confirmed.status, 200, JSON.stringify(confirmed));
  await logout();
  await socialLogin();
  await page.waitForURL(/\/admin\/two-factor-challenge/);
  await page.locator("#totp-code").waitFor();
  assert.equal((await call("/auth/me")).status, 401);
  await page.fill("#totp-code", "000000");
  const bad = page.waitForResponse((r) => r.url().endsWith("/admin/api/auth/two-factor-challenge"));
  await page.click('button[type="submit"]');
  if ((await bad).status() === 200) throw new Error("invalid two-factor code accepted");
  assert.equal((await call("/auth/me")).status, 401);
  await page.fill("#totp-code", totp(secret));
  await page.click('button[type="submit"]');
  await page.waitForSelector(".content");
  assert.equal((await call("/auth/me")).status, 200);
  console.log("ok social sign-in requires the two-factor challenge");

  assert(exchanges > 0);
  assert.deepEqual(providerErrors, []);
  assert.deepEqual(pageErrors, []);
  console.log("OK: social sign-in end-to-end tests passed.");
} catch (e) {
  failed = true;
  console.error("SOCIAL E2E FAIL:", e);
  console.error(logs);
} finally {
  await browser?.close();
  await stop();
  idp.close();
  rmSync(temp, { recursive: true, force: true });
}
if (failed) process.exit(1);
