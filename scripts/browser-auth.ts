// Browser end-to-end test for login, profile and account security against the
// real fastygo/auth implementation embedded in a production Adminity server.
import assert from "node:assert/strict";
import { createHmac } from "node:crypto";
import { mkdtempSync, readFileSync, rmSync, existsSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { createServer } from "node:net";
import { Database } from "bun:sqlite";
import { chromium, type Browser, type Page } from "playwright";

const root = resolve(import.meta.dir, "..");
const tmp = mkdtempSync(join(tmpdir(), "adminity-auth-"));
const dataDir = join(tmp, "data");
const bin = join(tmp, "adminity");
const en: Record<string, string> = JSON.parse(readFileSync(join(root, "node_modules/@fastygo/core-workspace/packages/specs/i18n/en.json"), "utf8"));
const port: number = await new Promise((done, reject) => {
  const s = createServer();
  s.on("error", reject);
  s.listen(0, "127.0.0.1", () => {
    const a = s.address();
    assert(a && typeof a !== "string");
    s.close(() => done(a.port));
  });
});
const base = "http://localhost:" + port;
const env: Record<string, string | undefined> = { ...process.env };
for (const k of Object.keys(env)) if (k.startsWith("ADMINITY_")) delete env[k];
Object.assign(env, {
  ADMINITY_DATA: dataDir, ADMINITY_ENV: "production", ADMINITY_DEMO: "0",
  ADMINITY_PATH: "/admin", SERVER_PORT: String(port), APP_URL: base,
});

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


function run(cmd: string[]) {
  const p = Bun.spawnSync(cmd, { cwd: root, env, stdout: "inherit", stderr: "inherit" });
  if (p.exitCode !== 0) throw new Error("command failed: " + cmd[0] + " " + (cmd[1] ?? ""));
}

let server: ReturnType<typeof Bun.spawn> | undefined;
let browser: Browser | undefined;
const errors: string[] = [];
const initialPassword = "AuthInitial!2027";
const changedPassword = "AuthChanged!2027";
let password = initialPassword;
let failed = false;

async function newPage(): Promise<Page> {
  const ctx = await browser!.newContext({ viewport: { width: 1280, height: 900 } });
  await ctx.addInitScript(() => localStorage.setItem("adminity.locale", "en"));
  const p = await ctx.newPage();
  p.setDefaultTimeout(15000);
  p.on("pageerror", (e) => errors.push(e.message));
  return p;
}

async function submitLogin(p: Page, pass: string) {
  await p.goto(base + "/admin/login");
  await p.fill('input[name="username"], input[type="text"]', "authuser");
  await p.fill('input[type="password"]', pass);
  const response = p.waitForResponse((r) => new URL(r.url()).pathname === "/admin/api/auth/login" && r.request().method() === "POST");
  await p.click('button[type="submit"]');
  return response;
}

async function get(p: Page, path: string): Promise<{ status: number; body: any }> {
  return p.evaluate(async (path) => {
    const r = await fetch("/admin/api" + path, { headers: { Accept: "application/json" } });
    return { status: r.status, body: await r.json().catch(() => null) };
  }, path);
}

async function action(p: Page, path: string, trigger: () => Promise<unknown>, success = true) {
  const matches = (r: ResponseLike) => new URL(r.url()).pathname === "/admin/api" + path && r.request().method() === "POST";
  let response = p.waitForResponse(matches);
  void response.catch(() => {});
  await trigger();
  let result = await response;
  if (success && !result.ok()) {
    const body = await result.json().catch(() => null);
    if (body?.error?.code === "password_confirmation_required") {
      response = p.waitForResponse(matches);
      void response.catch(() => {});
      await p.fill("#password-confirmation-input", password);
      await p.locator('button[form="password-confirmation-form"][type="submit"]').click();
      result = await response;
    }
  }
  if (success) assert(result.ok(), path + " returned " + result.status() + ": " + await result.text());
  else assert(!result.ok(), path + " unexpectedly succeeded");
  return result;
}

type ResponseLike = { url(): string; request(): { method(): string } };

try {
  run(["go", "build", "-o", bin, "./cmd/adminity"]);
  run([bin, "adminity:install"]);
  run([bin, "adminity:make-user", "--email", "authuser@example.com", "--username", "authuser", "--password", initialPassword, "--role", "admin"]);
  assert(existsSync(join(dataDir, "auth.db")), "fastygo/auth database was not created");
  {
    const db = new Database(join(dataDir, "auth.db"), { readonly: true });
    const user = db.query("SELECT email FROM users WHERE email = ?").get("authuser@example.com") as { email: string } | null;
    db.close();
    assert.equal(user?.email, "authuser@example.com");
  }
  server = Bun.spawn([bin, "serve"], { cwd: root, env, stdout: "inherit", stderr: "inherit" });
  let ready = false;
  for (let i = 0; i < 80; i++) {
    try { if ((await fetch(base + "/admin/")).ok) { ready = true; break; } } catch {}
    await Bun.sleep(250);
  }
  assert(ready, "server did not start");

  browser = await chromium.launch({ headless: true }).catch(() =>
    chromium.launch({ headless: true, executablePath: "/usr/bin/google-chrome" }));
  let page = await newPage();

  const badLogin = await submitLogin(page, "WrongPassword!2027");
  assert.equal(badLogin.ok(), false);
  assert.equal((await get(page, "/auth/me")).status, 401);
  const login = await submitLogin(page, password);
  assert(login.ok());
  await page.waitForSelector(".content");
  assert.equal((await get(page, "/auth/me")).body?.user?.username, "authuser");
  console.log("ok login rejects a wrong password and accepts a valid user");

  await page.goto(base + "/admin/profile");
  await page.locator("#prof-cur-pw").waitFor();
  await page.fill("#prof-name", "Auth Widget User");
  await page.locator("form").filter({ has: page.locator("#prof-name") }).locator('button[type="submit"]').click();
  await page.getByText(en.saved, { exact: true }).first().waitFor();
  assert.equal((await get(page, "/profile")).body.profile.displayName, "Auth Widget User");

  await page.fill("#prof-new-email", "updated@example.com");
  await page.fill("#prof-email-pw", "WrongPassword!2027");
  await action(page, "/profile/email", () => page.locator('[data-profile-email] button[type="submit"]').click(), false);
  await page.locator('[data-profile-email] [role="alert"]').waitFor();
  assert.equal((await get(page, "/profile")).body.profile.email, "authuser@example.com");

  await page.fill("#prof-new-email", "updated@example.com");
  await page.fill("#prof-email-pw", password);
  await action(page, "/profile/email", () => page.locator('[data-profile-email] button[type="submit"]').click());
  await page.getByText(en.emailUpdated, { exact: true }).first().waitFor();
  assert.equal((await get(page, "/profile")).body.profile.email, "updated@example.com");

  async function changePassword(current: string, next: string, success: boolean) {
    await page.fill("#prof-cur-pw", current);
    await page.fill("#prof-new-pw", next);
    await page.fill("#prof-conf-pw", next);
    await action(page, "/profile/password", () => page.locator('[data-profile-password] button[type="submit"]').click(), success);
  }
  await changePassword("WrongPassword!2027", changedPassword, false);
  await page.locator('[data-profile-password] [role="alert"]').waitFor();
  await changePassword(password, changedPassword, true);
  password = changedPassword;
  await page.getByText(en.passwordUpdated, { exact: true }).first().waitFor();
  console.log("ok profile, email and password changes persist through the new widgets");

  await page.context().close();
  page = await newPage();
  const oldLogin = await submitLogin(page, initialPassword);
  assert.equal(oldLogin.ok(), false);
  assert((await submitLogin(page, password)).ok());
  await page.waitForSelector(".content");

  await page.goto(base + "/admin/profile");
  const tf = page.locator("[data-profile-2fa]");
  await tf.waitFor();
  await action(page, "/profile/two-factor/enable", () => tf.getByRole("button", { name: en.enableTwoFactor, exact: true }).click());
  await page.locator("[data-two-factor-secret]").waitFor();
  const secret = (await page.locator("[data-two-factor-secret]").innerText()).trim();
  assert(secret.length > 0);
  const validCodes = new Set([-1, 0, 1].map((o) => totp(secret, o)));
  let invalid = "000000";
  while (validCodes.has(invalid)) invalid = String(Number(invalid) + 1).padStart(6, "0");

  await page.fill("#prof-tf-code", invalid);
  await action(page, "/profile/two-factor/confirm", () => tf.getByRole("button", { name: en.confirmTwoFactor, exact: true }).click(), false);
  assert.equal((await get(page, "/profile")).body.twoFactorEnabled, false);
  await page.fill("#prof-tf-code", totp(secret, -1));
  const confirmation = await action(page, "/profile/two-factor/confirm", () => tf.getByRole("button", { name: en.confirmTwoFactor, exact: true }).click());
  const recovery: string[] = (await confirmation.json()).recoveryCodes;
  assert(recovery.length > 0);
  await page.locator("[data-recovery-codes]").waitFor();
  assert((await page.locator("[data-recovery-codes]").innerText()).includes(recovery[0]));
  assert.equal((await get(page, "/profile")).body.twoFactorEnabled, true);
  console.log("ok two-factor setup rejects an invalid code and enables with a valid code");

  await page.context().close();
  page = await newPage();
  await submitLogin(page, password);
  await page.locator("#totp-code").waitFor();
  await page.locator("#totp-code").waitFor();
  assert.equal((await get(page, "/auth/me")).status, 401);
  await page.fill("#totp-code", invalid);
  await action(page, "/auth/two-factor-challenge", () => page.click('button[type="submit"]'), false);
  assert.equal((await get(page, "/auth/me")).status, 401);
  await page.fill("#totp-code", totp(secret));
  await action(page, "/auth/two-factor-challenge", () => page.click('button[type="submit"]'));
  await page.waitForSelector(".content");
  console.log("ok two-factor login requires a valid authenticator code");

  await page.context().close();
  page = await newPage();
  await submitLogin(page, password);
  await page.locator("#totp-code").waitFor();
  await page.getByRole("button", { name: en.useRecoveryCode, exact: true }).click();
  await page.fill("#totp-code", recovery[0]);
  await action(page, "/auth/two-factor-challenge", () => page.click('button[type="submit"]'));
  await page.waitForSelector(".content");
  console.log("ok recovery code completes two-factor login");

  await page.goto(base + "/admin/profile");
  const tf2 = page.locator("[data-profile-2fa]");
  await tf2.getByRole("button", { name: en.regenerateRecoveryCodes, exact: true }).waitFor();
  const regenerated = await action(page, "/profile/two-factor/recovery-codes", () => tf2.getByRole("button", { name: en.regenerateRecoveryCodes, exact: true }).click());
  const nextCodes: string[] = (await regenerated.json()).recoveryCodes;
  assert(nextCodes.length > 0 && !nextCodes.includes(recovery[0]));
  await page.locator("[data-recovery-codes]").filter({ hasText: nextCodes[0] }).waitFor();
  await action(page, "/profile/two-factor/disable", () => tf2.getByRole("button", { name: en.disableTwoFactor, exact: true }).click());
  await tf2.getByRole("button", { name: en.enableTwoFactor, exact: true }).waitFor();
  assert.equal((await get(page, "/profile")).body.twoFactorEnabled, false);
  assert.equal((await get(page, "/auth/me")).body?.user?.username, "authuser");
  console.log("ok recovery codes regenerate and two-factor authentication disables");

  assert.deepEqual(errors, []);
  console.log("OK: authentication and profile security end-to-end tests passed.");
} catch (e) {
  failed = true;
  console.error("AUTH E2E FAIL:", e);
  for (const c of browser?.contexts() ?? []) for (const p of c.pages()) {
    console.error("page:", p.url(), await p.locator("body").innerText().catch(() => ""));
  }
} finally {
  await browser?.close();
  if (server) {
    server.kill();
    await server.exited;
  }
  rmSync(tmp, { recursive: true, force: true });
}
if (failed) process.exit(1);
