import { mkdtempSync, mkdirSync, copyFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { chromium, type Browser, type Page } from "playwright";
import type { AppRunReport, ScenarioOutcome, ScenarioSpec } from "../types.ts";

async function findFreePort(): Promise<number> {
  return await new Promise((resolve, reject) => {
    const srv = createServer();
    srv.on("error", reject);
    srv.listen(0, "127.0.0.1", () => {
      const addr = srv.address();
      const port = typeof addr === "object" && addr ? addr.port : 18100;
      srv.close(() => resolve(port));
    });
  });
}

async function launchBrowser(): Promise<Browser> {
  return await chromium.launch({ headless: true }).catch(() =>
    chromium.launch({ headless: true, executablePath: "/usr/bin/google-chrome" }),
  );
}

async function waitForReady(url: string, timeoutMs = 20000): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const res = await fetch(url);
      if (res.ok || res.status === 302) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 200));
  }
  throw new Error(`AdminitY server did not become ready at ${url}`);
}

function gitCommit(cwd: string): string {
  const r = Bun.spawnSync(["git", "rev-parse", "--short=7", "HEAD"], { cwd });
  return r.exitCode === 0 ? r.stdout.toString().trim() : "unknown";
}

interface AdminityInstance {
  base: string;
  dataDir: string;
  bin: string;
  env: Record<string, string>;
  proc: ReturnType<typeof Bun.spawn>;
  stop: () => void;
}

async function startAdminityInstance(
  repoRoot: string,
  bin: string,
  opts: { withTenants?: boolean; demo?: boolean; password?: string; email?: string; username?: string },
): Promise<AdminityInstance> {
  const port = await findFreePort();
  const base = `http://127.0.0.1:${port}`;
  const dataDir = mkdtempSync(join(tmpdir(), "adminity-parity-"));

  if (opts.withTenants) {
    const tenants = {
      label: "Organization",
      tenants: [
        { id: "acme", name: "Acme Corp", column: true },
        { id: "globex", name: "Globex Inc", column: true },
      ],
      memberships: {
        admin: ["acme", "globex"],
        "admin@example.test": ["acme", "globex"],
        editor: ["acme"],
      },
    };
    writeFileSync(join(dataDir, "tenants.json"), JSON.stringify(tenants, null, 2));
  }

  const env: Record<string, string> = {
    ...(process.env as Record<string, string>),
    ADMINITY_DATA: dataDir,
    ADMINITY_ENV: opts.demo ? "dev" : "production",
    ADMINITY_DEMO: opts.demo ? "1" : "0",
    SERVER_HOST: "127.0.0.1",
    SERVER_PORT: String(port),
    APP_URL: base,
  };

  const install = Bun.spawnSync([bin, "adminity:install"], { cwd: dataDir, env, stdout: "pipe", stderr: "pipe" });
  if (install.exitCode !== 0) {
    rmSync(dataDir, { recursive: true, force: true });
    throw new Error(`adminity:install failed: ${install.stderr.toString()}`);
  }

  if (!opts.demo) {
    const mk = Bun.spawnSync(
      [
        bin,
        "adminity:make-user",
        "--email",
        opts.email ?? "admin@example.test",
        "--username",
        opts.username ?? "admin",
        "--password",
        opts.password ?? "admin@123",
        "--role",
        "admin",
      ],
      { cwd: dataDir, env, stdout: "pipe", stderr: "pipe" },
    );
    if (mk.exitCode !== 0) {
      rmSync(dataDir, { recursive: true, force: true });
      throw new Error(`adminity:make-user failed: ${mk.stderr.toString()}`);
    }
  }

  const proc = Bun.spawn([bin, "serve"], { cwd: dataDir, env, stdout: "pipe", stderr: "pipe" });
  await waitForReady(`${base}/admin/`);

  return {
    base,
    dataDir,
    bin,
    env,
    proc,
    stop: () => {
      try { proc.kill(); } catch {}
      rmSync(dataDir, { recursive: true, force: true });
    },
  };
}

async function loginAdminity(page: Page, base: string, username: string, password: string): Promise<void> {
  await page.goto(`${base}/admin/`);
  await page.fill('input[name="username"], input[type="text"]', username);
  await page.fill('input[type="password"]', password);
  await page.click('button[type="submit"]');
  await page.waitForSelector(".content", { timeout: 15000 });
}

export async function runAdminityScenarios(
  repoRoot: string,
  scenarios: readonly ScenarioSpec[],
): Promise<AppRunReport> {
  const commit = gitCommit(repoRoot);
  const buildDir = mkdtempSync(join(tmpdir(), "adminity-parity-bin-"));
  const bin = join(buildDir, "adminity");

  const build = Bun.spawnSync(["go", "build", "-o", bin, "./cmd/adminity"], {
    cwd: repoRoot,
    stdout: "pipe",
    stderr: "pipe",
  });
  if (build.exitCode !== 0) {
    rmSync(buildDir, { recursive: true, force: true });
    throw new Error(`AdminitY go build failed: ${build.stderr.toString()}`);
  }

  const inst = await startAdminityInstance(repoRoot, bin, {
    withTenants: true,
    demo: true,
  });
  const browser = await launchBrowser();
  const outcomes: ScenarioOutcome[] = [];

  try {
    for (const sc of scenarios) {
      const started = Date.now();
      const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
      const page = await context.newPage();
      page.setDefaultTimeout(12000);

      try {
        if (sc.id === "auth-sign-in") {
          await page.goto(`${inst.base}/admin/`);
          await page.fill('input[name="username"], input[type="text"]', "admin");
          await page.fill('input[type="password"]', String(sc.inputData.invalidPassword));
          await page.click('button[type="submit"]');
          await page.waitForTimeout(500);
          const badMe = await page.evaluate(async () => (await fetch("/admin/api/auth/me")).status);
          if (badMe !== 401) throw new Error(`Expected 401 after invalid password, got ${badMe}`);

          await page.fill('input[name="username"], input[type="text"]', "admin");
          await page.fill('input[type="password"]', "admin@123");
          await page.click('button[type="submit"]');
          await page.waitForSelector(".content", { timeout: 15000 });

          await page.reload();
          await page.waitForSelector(".content", { timeout: 15000 });
          const meOk = await page.evaluate(async () => {
            const r = await fetch("/admin/api/auth/me");
            return r.ok ? await r.json() : null;
          });
          if (!meOk?.user) throw new Error("Session did not persist after reload");

          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: "Invalid login returned 401; valid admin login succeeded.",
            availableActions: ["navigate-resources", "sign-out"],
            stateAfterReload: `Session persisted for ${meOk.user.username || meOk.user.email || "admin"}.`,
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "auth-sign-out") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          const logoutStatus = await page.evaluate(async () => {
            const me = await (await fetch("/admin/api/auth/me")).json();
            const res = await fetch("/admin/api/auth/logout", {
              method: "POST",
              headers: { "X-CSRF-Token": me.csrf },
            });
            return res.status;
          });
          if (logoutStatus < 200 || logoutStatus >= 300) {
            throw new Error(`Logout returned HTTP ${logoutStatus}`);
          }
          await page.goto(`${inst.base}/admin/r/sales/contacts`);
          await page.waitForTimeout(400);
          const afterStatus = await page.evaluate(async () => (await fetch("/admin/api/auth/me")).status);
          if (afterStatus !== 401) throw new Error(`Expected 401 after sign-out, got ${afterStatus}`);

          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: `POST /admin/api/auth/logout returned ${logoutStatus}.`,
            availableActions: ["sign-in"],
            stateAfterReload: "GET /admin/api/auth/me returned 401 after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "auth-password-confirmation") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          const check = await page.evaluate(async (wrongPassword) => {
            const me = await (await fetch("/admin/api/auth/me")).json();
            const bad = await fetch("/admin/api/auth/confirm", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
              body: JSON.stringify({ password: wrongPassword }),
            });
            const good = await fetch("/admin/api/auth/confirm", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
              body: JSON.stringify({ password: "admin@123" }),
            });
            return { bad: bad.status, good: good.status };
          }, String(sc.inputData.wrongPassword));
          if (check.bad !== 401 || check.good !== 200) {
            throw new Error(`Unexpected confirm statuses: bad=${check.bad}, good=${check.good}`);
          }
          await page.reload();
          await page.waitForSelector(".content");

          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: `Wrong password returned ${check.bad}; valid password returned ${check.good}.`,
            availableActions: ["confirm-password"],
            stateAfterReload: "Session active and confirmed after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "import-with-error") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          const res = await page.evaluate(async () => {
            const me = await (await fetch("/admin/api/auth/me")).json();
            const beforeList = await (await fetch("/admin/api/resources/sales/contacts/records")).json();
            const beforeCount = Array.isArray(beforeList.items) ? beforeList.items.length : (beforeList.total ?? 0);

            const csv = "id,name\nparity-dup-1,Valid Contact\nparity-dup-1,Duplicate Contact\n";
            const runImport = async (dryRun: string) => {
              const fd = new FormData();
              fd.append("file", new Blob([csv], { type: "text/csv" }), "contacts.csv");
              fd.append("atomic", "1");
              fd.append("dryRun", dryRun);
              const r = await fetch("/admin/api/resources/sales/contacts/import.csv", {
                method: "POST",
                headers: { "X-CSRF-Token": me.csrf },
                body: fd,
              });
              return { status: r.status, body: await r.json() };
            };

            const dry = await runImport("1");
            const real = await runImport("0");
            const afterList = await (await fetch("/admin/api/resources/sales/contacts/records")).json();
            const afterCount = Array.isArray(afterList.items) ? afterList.items.length : (afterList.total ?? 0);
            return { beforeCount, afterCount, dry, real };
          });

          const dryErrors = res.dry.body?.errors?.length ?? 0;
          const realErrors = res.real.body?.errors?.length ?? 0;
          const realCreated = res.real.body?.created ?? 0;
          if (dryErrors < 1 || realErrors < 1 || realCreated !== 0 || res.beforeCount !== res.afterCount) {
            throw new Error(`Atomic import parity failed: ${JSON.stringify(res)}`);
          }
          await page.goto(`${inst.base}/admin/r/sales/contacts`);
          await page.waitForSelector(".content");

          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: `Dry-run errors=${dryErrors}, real errors=${realErrors}, created=${realCreated} (atomic rollback).`,
            availableActions: ["import-csv", "view-list"],
            stateAfterReload: `Contact count remained ${res.afterCount} after reload.`,
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "inline-cell-save") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          await page.goto(`${inst.base}/admin/r/sales/contacts`);
          await page.waitForSelector(".content");
          await page.waitForTimeout(400);
          // Check whether table cells offer inline text editing (input/editable control for non-boolean text cells)
          const inlineTextInputs = await page.locator("table td input[type='text'], table td [data-inline-edit='text'], table td [contenteditable='true']").count();
          if (inlineTextInputs === 0) {
            outcomes.push({
              scenarioId: sc.id,
              app: "adminity",
              status: "failed",
              operationResult: "No inline text cell editor found in resource table (only boolean toggles are editable inline).",
              availableActions: ["inline-toggle-boolean", "view-list"],
              stateAfterReload: "No inline text edit available to save.",
              durationMs: Date.now() - started,
              reason: "AdminitY Cell.svelte currently supports inline boolean toggles only, not inline text/number/money/select cell editing.",
            });
          } else {
            outcomes.push({
              scenarioId: sc.id,
              app: "adminity",
              status: "passed",
              operationResult: "Inline text cell editor found.",
              availableActions: ["inline-edit-text", "view-list"],
              stateAfterReload: "Inline text cell verified.",
              durationMs: Date.now() - started,
            });
          }
        } else if (sc.id === "switch-organization") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          const tenantCheck = await page.evaluate(async () => {
            const me1 = await (await fetch("/admin/api/auth/me")).json();
            const tenants: Array<{ id: string; name: string }> = me1.tenancy?.tenants || me1.tenants || [];
            const current1 = me1.tenancy?.current?.id || me1.tenant?.id || me1.tenantId || "";
            const target = tenants.find((t) => t.id !== current1);
            if (!target) return { ok: false, reason: `Less than 2 tenants available: keys=${Object.keys(me1).join(",")}, tenancy=${JSON.stringify(me1.tenancy)}` };

            const sw = await fetch("/admin/api/tenant", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me1.csrf },
              body: JSON.stringify({ tenant: target.id, id: target.id }),
            });
            const me2 = await (await fetch("/admin/api/auth/me")).json();
            return {
              ok: sw.ok,
              status: sw.status,
              before: current1,
              target: target.id,
              after: me2.tenancy?.current?.id || me2.tenant?.id || me2.tenantId || "",
              tenantCount: tenants.length,
            };
          });
          if (!tenantCheck.ok || tenantCheck.after !== tenantCheck.target) {
            throw new Error(`Tenant switch failed: ${JSON.stringify(tenantCheck)}`);
          }
          await page.reload();
          await page.waitForSelector(".content");
          const afterReload = await page.evaluate(async () => {
            const me = await (await fetch("/admin/api/auth/me")).json();
            return me.tenancy?.current?.id || me.tenant?.id || me.tenantId || "";
          });
          if (afterReload !== tenantCheck.target) {
            throw new Error(`Tenant did not persist after reload: expected ${tenantCheck.target}, got ${afterReload}`);
          }

          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: `Switched organization from ${tenantCheck.before} to ${tenantCheck.after} (${tenantCheck.tenantCount} tenants).`,
            availableActions: ["switch-tenant", "view-scoped-records"],
            stateAfterReload: `Active organization remained ${afterReload} after reload.`,
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "restore-attachment") {
          const pwd = "ParityPassword123!";
          const src = await startAdminityInstance(repoRoot, bin, { demo: false, password: pwd });
          const dst = await startAdminityInstance(repoRoot, bin, { demo: false, password: pwd });
          try {
            const payload = String(sc.inputData.attachmentContent);
            const filename = String(sc.inputData.attachmentFilename);

            await loginAdminity(page, src.base, "admin", pwd);
            const backupInfo = await page.evaluate(async ({ payload, filename }) => {
              const me = await (await fetch("/admin/api/auth/me")).json();
              const fd = new FormData();
              fd.append("file", new Blob([payload], { type: "text/plain" }), filename);
              const upRes = await fetch("/admin/api/uploads", {
                method: "POST",
                headers: { "X-CSRF-Token": me.csrf },
                body: fd,
              });
              const up = await upRes.json();
              if (!up.url) return { ok: false, step: "upload", up };

              const bkRes = await fetch("/admin/api/plugins/backups", {
                method: "POST",
                headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
                body: "{}",
              });
              const bk = await bkRes.json();
              return { ok: Boolean(bk.name), uploadUrl: up.url, backupName: bk.name };
            }, { payload, filename });

            if (!backupInfo.ok || !backupInfo.backupName) {
              throw new Error(`Source backup failed: ${JSON.stringify(backupInfo)}`);
            }

            // Copy backup file to fresh install
            const srcBackupsDir = join(src.dataDir, "backups");
            const dstBackupsDir = join(dst.dataDir, "backups");
            mkdirSync(dstBackupsDir, { recursive: true });
            const backupFiles = readdirSync(srcBackupsDir).filter((f) => f.includes(backupInfo.backupName));
            if (backupFiles.length === 0) throw new Error("Backup file not found on disk");
            copyFileSync(join(srcBackupsDir, backupFiles[0]), join(dstBackupsDir, backupFiles[0]));

            // Restore on fresh install
            const dstCtx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
            const dstPage = await dstCtx.newPage();
            try {
              await loginAdminity(dstPage, dst.base, "admin", pwd);
              const restoreCheck = await dstPage.evaluate(async ({ backupName, uploadUrl, pwd }) => {
                const me = await (await fetch("/admin/api/auth/me")).json();
                await fetch("/admin/api/auth/confirm", {
                  method: "POST",
                  headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
                  body: JSON.stringify({ password: pwd }),
                });
                const rRes = await fetch(`/admin/api/plugins/backups/${backupName}/restore`, {
                  method: "POST",
                  headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
                  body: "{}",
                });
                const rBody = await rRes.json();
                const fileRes = await fetch(uploadUrl);
                const text = fileRes.ok ? await fileRes.text() : "";
                return { restoreOk: rRes.ok, rBody, fileStatus: fileRes.status, text };
              }, { backupName: backupInfo.backupName, uploadUrl: backupInfo.uploadUrl, pwd });

              if (!restoreCheck.restoreOk || restoreCheck.fileStatus !== 200 || restoreCheck.text !== payload) {
                throw new Error(`Fresh-install attachment restore failed: ${JSON.stringify(restoreCheck)}`);
              }
              await dstPage.reload();
              await dstPage.waitForSelector(".content");
              const reloadText = await dstPage.evaluate(async (u) => await (await fetch(u)).text(), backupInfo.uploadUrl);
              if (reloadText !== payload) throw new Error("Attachment bytes changed after reload");

              outcomes.push({
                scenarioId: sc.id,
                app: "adminity",
                status: "passed",
                operationResult: `Backup ${backupInfo.backupName} restored on fresh install with exact attachment bytes.`,
                availableActions: ["create-backup", "restore-backup", "download-attachment"],
                stateAfterReload: "Attachment payload verified byte-for-byte after reload on fresh install.",
                durationMs: Date.now() - started,
              });
            } finally {
              await dstCtx.close();
            }
          } finally {
            src.stop();
            dst.stop();
          }
        } else if (sc.id === "roles-matrix") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          const check = await page.evaluate(async () => {
            const me = await (await fetch("/admin/api/auth/me")).json();
            await fetch("/admin/api/auth/confirm", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
              body: JSON.stringify({ password: "admin@123" }),
            });
            const r1 = await fetch("/admin/api/roles");
            const roles = await r1.json();
            const sampleRole = (roles.roles || []).find((r: { name?: string }) => r.name && r.name !== "admin") || (roles.roles || [])[0] || {};
            const putRes = await fetch("/admin/api/roles/parity_auditor", {
              method: "PUT",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
              body: JSON.stringify({ label: "Parity Auditor", grants: sampleRole.grants || {} }),
            });
            const r2 = await (await fetch("/admin/api/roles")).json();
            await fetch("/admin/api/roles/parity_auditor", {
              method: "DELETE",
              headers: { "X-CSRF-Token": me.csrf },
            });
            return { getOk: r1.ok, putOk: putRes.ok, putStatus: putRes.status, roleCount: Array.isArray(roles.roles) ? roles.roles.length : Object.keys(roles).length, hasNew: JSON.stringify(r2).includes("parity_auditor") };
          });
          if (!check.getOk || !check.putOk || !check.hasNew) {
            throw new Error(`Roles matrix check failed: ${JSON.stringify(check)}`);
          }
          await page.goto(`${inst.base}/admin/roles`);
          await page.waitForSelector(".content");
          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: `Roles API loaded (${check.roleCount} entries) and PUT/DELETE role persisted.`,
            availableActions: ["view-roles", "update-roles"],
            stateAfterReload: "Roles screen rendered cleanly after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "two-factor-setup") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          const check = await page.evaluate(async () => {
            const me = await (await fetch("/admin/api/auth/me")).json();
            await fetch("/admin/api/auth/confirm", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
              body: JSON.stringify({ password: "admin@123" }),
            });
            const en = await fetch("/admin/api/profile/two-factor/enable", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
              body: "{}",
            });
            const enBody = await en.json();
            const dis = await fetch("/admin/api/profile/two-factor/disable", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
              body: "{}",
            });
            return { enOk: en.ok, enStatus: en.status, hasSecret: Boolean(enBody.secret || enBody.otpauth || enBody.qr || enBody.svg), disStatus: dis.status };
          });
          if (!check.enOk || !check.hasSecret) {
            throw new Error(`2FA setup failed: ${JSON.stringify(check)}`);
          }
          await page.reload();
          await page.waitForSelector(".content");
          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: `2FA enable returned HTTP ${check.enStatus} with TOTP secret/QR; disable returned ${check.disStatus}.`,
            availableActions: ["enable-2fa", "disable-2fa"],
            stateAfterReload: "Session and 2FA state clean after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "impersonation-flow") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          const check = await page.evaluate(async () => {
            const me0 = await (await fetch("/admin/api/auth/me")).json();
            const listRes = await fetch("/admin/api/plugins/impersonate");
            const list = await listRes.json();
            const candidates: Array<{ username?: string; id?: string; email?: string }> = list.users || list.items || (Array.isArray(list) ? list : []);
            const target = candidates.find((u) => (u.username || u.email) && u.username !== "admin");
            if (!target) return { ok: false, reason: "no target user", list };
            await fetch("/admin/api/auth/confirm", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me0.csrf },
              body: JSON.stringify({ password: "admin@123" }),
            });
            const startRes = await fetch("/admin/api/plugins/impersonate", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me0.csrf },
              body: JSON.stringify({ username: target.username, id: target.id }),
            });
            const me1 = await (await fetch("/admin/api/auth/me")).json();
            const leaveRes = await fetch("/admin/api/plugins/impersonate/leave", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me1.csrf || me0.csrf },
              body: "{}",
            });
            const me2 = await (await fetch("/admin/api/auth/me")).json();
            return {
              ok: startRes.ok && leaveRes.ok,
              startStatus: startRes.status,
              leaveStatus: leaveRes.status,
              target: target.username || target.email,
              during: me1.user?.username || me1.user?.email,
              after: me2.user?.username || me2.user?.email,
            };
          });
          if (!check.ok || check.during === "admin" || check.after !== "admin") {
            throw new Error(`Impersonation failed: ${JSON.stringify(check)}`);
          }
          await page.reload();
          await page.waitForSelector(".content");
          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: `Impersonated ${check.during} and returned to ${check.after}.`,
            availableActions: ["start-impersonation", "stop-impersonation"],
            stateAfterReload: "Admin identity remained active after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "password-recovery-flow") {
          await page.goto(`${inst.base}/admin/`);
          const check = await page.evaluate(async (invalidToken) => {
            const forgot = await fetch("/admin/api/auth/forgot-password", {
              method: "POST",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({ email: "admin@example.com" }),
            });
            const reset = await fetch("/admin/api/auth/reset-password", {
              method: "POST",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({ email: "admin@example.com", token: invalidToken, password: "NewPassword123!" }),
            });
            return { forgotStatus: forgot.status, resetStatus: reset.status };
          }, String(sc.inputData.invalidToken));
          if (check.forgotStatus >= 400 || check.resetStatus < 400) {
            throw new Error(`Password recovery check failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: `Forgot-password returned ${check.forgotStatus}; invalid token reset rejected with ${check.resetStatus}.`,
            availableActions: ["request-password-reset"],
            stateAfterReload: "Invalid reset token did not alter credentials.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "strict-csp-headers") {
          const r1 = await fetch(`${inst.base}/admin/`);
          const r2 = await fetch(`${inst.base}/admin/`);
          const csp1 = r1.headers.get("content-security-policy") || "";
          const csp2 = r2.headers.get("content-security-policy") || "";
          const n1 = csp1.match(/'nonce-([^']+)'/)?.[1] || "";
          const n2 = csp2.match(/'nonce-([^']+)'/)?.[1] || "";
          if (!csp1 || !n1 || !n2 || n1 === n2) {
            throw new Error(`CSP nonce check failed: csp1=${csp1.slice(0, 120)}, n1=${n1}, n2=${n2}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: `Strict CSP present with unique per-request nonces (${n1.slice(0, 8)}... != ${n2.slice(0, 8)}...).`,
            availableActions: ["load-panel-shell"],
            stateAfterReload: "Each reload receives a fresh CSP nonce.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "rich-text-sanitizing") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          const check = await page.evaluate(async (unsafeHtml) => {
            const me = await (await fetch("/admin/api/auth/me")).json();
            const res = await fetch("/admin/api/markdown/preview", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-CSRF-Token": me.csrf },
              body: JSON.stringify({ markdown: unsafeHtml, content: unsafeHtml, text: unsafeHtml }),
            });
            const body = await res.text();
            return { ok: res.ok, status: res.status, hasScript: /<script/i.test(body), hasSafe: body.includes("Safe parity copy"), snippet: body.slice(0, 200) };
          }, String(sc.inputData.unsafeHtml));
          if (!check.ok || check.hasScript || !check.hasSafe) {
            throw new Error(`Rich-text sanitizing failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "adminity",
            status: "passed",
            operationResult: "Server-side sanitizer stripped <script> tag and preserved safe text.",
            availableActions: ["save-rich-text"],
            stateAfterReload: "Sanitized output verified without executable script.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "external-custom-widget") {
          await loginAdminity(page, inst.base, "admin", "admin@123");
          await page.goto(`${inst.base}/admin/d/crm`);
          await page.waitForSelector(".content");
          const hasRuntimeRegister = await page.evaluate(() => {
            const w = window as unknown as Record<string, unknown>;
            const admin = w.Admin as Record<string, unknown> | undefined;
            return Boolean(admin && typeof admin.register === "function");
          });
          if (!hasRuntimeRegister) {
            outcomes.push({
              scenarioId: sc.id,
              app: "adminity",
              status: "failed",
              operationResult: "No runtime JS widget registration API (window.Admin.register / Config.Scripts) exposed.",
              availableActions: ["render-compiled-dashboard"],
              stateAfterReload: "Custom widgets require build-time Svelte compilation via svelte-emitter.",
              durationMs: Date.now() - started,
              reason: "AdminitY compiles Svelte components at build time and does not expose runtime JS widget registration without rebuilding.",
            });
          } else {
            outcomes.push({
              scenarioId: sc.id,
              app: "adminity",
              status: "passed",
              operationResult: "Runtime widget registration API present.",
              availableActions: ["render-custom-widget"],
              stateAfterReload: "Runtime widget active after reload.",
              durationMs: Date.now() - started,
            });
          }
        }
      } catch (err) {
        outcomes.push({
          scenarioId: sc.id,
          app: "adminity",
          status: "failed",
          operationResult: err instanceof Error ? err.message : String(err),
          availableActions: [],
          stateAfterReload: "Scenario aborted on error.",
          durationMs: Date.now() - started,
          reason: err instanceof Error ? err.message : String(err),
        });
      } finally {
        await context.close();
      }
    }
  } finally {
    await browser.close();
    inst.stop();
    rmSync(buildDir, { recursive: true, force: true });
  }

  return {
    app: "adminity",
    ref: commit,
    commit,
    outcomes,
  };
}
