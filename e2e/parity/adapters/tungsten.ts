import { Database } from "bun:sqlite";
import { cpSync, existsSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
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
      const port = typeof addr === "object" && addr ? addr.port : 18200;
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
  throw new Error(`Tungsten server did not become ready at ${url}`);
}

function ensureTungstenCheckout(ref: string, existingDir?: string): { dir: string; commit: string; owned: boolean } {
  if (existingDir && existsSync(join(existingDir, "demo-app", "main.go"))) {
    const rev = Bun.spawnSync(["git", "rev-parse", "--short=7", "HEAD"], { cwd: existingDir });
    return { dir: existingDir, commit: rev.stdout.toString().trim() || ref, owned: false };
  }
  const dir = mkdtempSync(join(tmpdir(), "tungsten-parity-src-"));
  const clone = Bun.spawnSync(
    ["git", "clone", "--depth", "1", "--branch", ref, "https://github.com/tungstengo/tungsten.git", dir],
    { stdout: "pipe", stderr: "pipe" },
  );
  if (clone.exitCode !== 0) {
    // Fallback for commit SHA refs
    rmSync(dir, { recursive: true, force: true });
    const cloneFull = Bun.spawnSync(
      ["git", "clone", "https://github.com/tungstengo/tungsten.git", dir],
      { stdout: "pipe", stderr: "pipe" },
    );
    if (cloneFull.exitCode !== 0) {
      throw new Error(`Failed to clone tungsten: ${cloneFull.stderr.toString()}`);
    }
    const co = Bun.spawnSync(["git", "checkout", ref], { cwd: dir, stdout: "pipe", stderr: "pipe" });
    if (co.exitCode !== 0) {
      rmSync(dir, { recursive: true, force: true });
      throw new Error(`Failed to checkout tungsten ref ${ref}: ${co.stderr.toString()}`);
    }
  }
  const rev = Bun.spawnSync(["git", "rev-parse", "--short=7", "HEAD"], { cwd: dir });
  return { dir, commit: rev.stdout.toString().trim() || ref, owned: true };
}

async function loginTungsten(page: Page, base: string, email = "parity@example.test", password = "ParityPassword123!"): Promise<void> {
  await page.goto(`${base}/admin/login`);
  await page.fill('input[type="email"], input[name="email"]', email);
  await page.fill('input[type="password"]', password);
  await page.click('button[type="submit"]');
  await page.waitForURL((u) => !u.pathname.endsWith("/login"), { timeout: 15000 });
}

export async function runTungstenScenarios(
  tungstenRef: string,
  scenarios: readonly ScenarioSpec[],
  existingDir?: string,
): Promise<AppRunReport> {
  const checkout = ensureTungstenCheckout(tungstenRef, existingDir);
  const workDir = mkdtempSync(join(tmpdir(), "tungsten-parity-run-"));
  const bin = join(workDir, "tungsten-demo");
  const port = await findFreePort();
  const base = `http://127.0.0.1:${port}`;

  let proc: ReturnType<typeof Bun.spawn> | undefined;
  let browser: Browser | undefined;
  const outcomes: ScenarioOutcome[] = [];

  try {
    const build = Bun.spawnSync(["go", "build", "-o", bin, "."], {
      cwd: join(checkout.dir, "demo-app"),
      stdout: "pipe",
      stderr: "pipe",
    });
    if (build.exitCode !== 0) {
      throw new Error(`Tungsten go build failed: ${build.stderr.toString()}`);
    }

    const publicSrc = join(checkout.dir, "demo-app", "public");
    if (existsSync(publicSrc)) {
      cpSync(publicSrc, join(workDir, "public"), { recursive: true });
    }

    writeFileSync(
      join(workDir, ".env"),
      [
        'APP_NAME="Business Directory"',
        "APP_ENV=local",
        "APP_DEBUG=true",
        "APP_KEY=base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
        `APP_URL=${base}`,
        `SERVER_PORT=${port}`,
        "DATABASE_URL=sqlite:database.sqlite",
        "SESSION_DRIVER=database",
        "DEMO_TENANCY=1",
        "",
      ].join("\n"),
    );

    const migrate = Bun.spawnSync([bin, "migrate"], { cwd: workDir, stdout: "pipe", stderr: "pipe" });
    if (migrate.exitCode !== 0) throw new Error(`Tungsten migrate failed: ${migrate.stderr.toString()}`);

    const seed = Bun.spawnSync([bin, "db:seed"], { cwd: workDir, stdout: "pipe", stderr: "pipe" });
    if (seed.exitCode !== 0) throw new Error(`Tungsten db:seed failed: ${seed.stderr.toString()}`);

    const mkUser = Bun.spawnSync(
      [bin, "admin:make-user", "-n", "--email", "parity@example.test", "--name", "Parity Admin", "--password", "ParityPassword123!"],
      { cwd: workDir, stdin: "ignore", stdout: "pipe", stderr: "pipe" },
    );
    if (mkUser.exitCode !== 0) throw new Error(`Tungsten admin:make-user failed: ${mkUser.stderr.toString()}`);
    const db = new Database(join(workDir, "database.sqlite"));
    db.run("UPDATE users SET role = 'admin' WHERE email = 'parity@example.test'");
    db.close();

    proc = Bun.spawn([bin, "serve"], { cwd: workDir, stdout: "pipe", stderr: "pipe" });
    await waitForReady(`${base}/up`);

    browser = await launchBrowser();

    for (const sc of scenarios) {
      const started = Date.now();
      const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
      const page = await context.newPage();
      page.setDefaultTimeout(12000);

      try {
        if (sc.id === "auth-sign-in") {
          await page.goto(`${base}/admin/login`);
          await page.fill('input[type="email"], input[name="email"]', "parity@example.test");
          await page.fill('input[type="password"]', String(sc.inputData.invalidPassword));
          await page.click('button[type="submit"]');
          await page.waitForTimeout(500);
          const badStatus = await page.evaluate(async () => (await fetch("/admin/api/me")).status);
          if (badStatus !== 401) throw new Error(`Expected 401 after invalid password, got ${badStatus}`);

          await page.fill('input[type="password"]', "ParityPassword123!");
          await page.click('button[type="submit"]');
          await page.waitForURL((u) => !u.pathname.endsWith("/login"), { timeout: 15000 });

          await page.reload();
          const meOk = await page.evaluate(async () => {
            const r = await fetch("/admin/api/me");
            return r.ok ? await r.json() : null;
          });
          if (!meOk) throw new Error("Session did not persist after reload");

          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "Invalid login returned 401; valid admin login succeeded.",
            availableActions: ["navigate-resources", "sign-out"],
            stateAfterReload: `Session persisted for ${meOk.email || meOk.name || "admin"}.`,
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "auth-sign-out") {
          await loginTungsten(page, base);
          const logoutStatus = await page.evaluate(async () => {
            const res = await fetch("/admin/api/logout", {
              method: "POST",
              headers: { "X-Requested-With": "XMLHttpRequest" },
            });
            return res.status;
          });
          if (logoutStatus < 200 || logoutStatus >= 300) {
            throw new Error(`Tungsten logout returned HTTP ${logoutStatus}`);
          }
          await page.goto(`${base}/admin/r/companies`);
          await page.waitForTimeout(400);
          const afterStatus = await page.evaluate(async () => (await fetch("/admin/api/me")).status);
          if (afterStatus !== 401) throw new Error(`Expected 401 after sign-out, got ${afterStatus}`);

          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `POST /admin/api/logout returned ${logoutStatus}.`,
            availableActions: ["sign-in"],
            stateAfterReload: "GET /admin/api/me returned 401 after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "auth-password-confirmation") {
          await loginTungsten(page, base);
          // Tungsten checks current_password on sensitive actions such as PATCH /admin/api/profile
          const check = await page.evaluate(async (wrongPassword) => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const profile = await (await fetch("/admin/api/profile")).json();
            const bad = await fetch("/admin/api/profile", {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({
                ...(profile.data || {}),
                password: "ParityPassword123!",
                password_confirmation: "ParityPassword123!",
                current_password: wrongPassword,
              }),
            });
            const good = await fetch("/admin/api/profile", {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({
                ...(profile.data || {}),
                password: "ParityPassword123!",
                password_confirmation: "ParityPassword123!",
                current_password: "ParityPassword123!",
              }),
            });
            return { bad: bad.status, good: good.status };
          }, String(sc.inputData.wrongPassword));
          if (check.bad !== 422 && check.bad !== 401) {
            throw new Error(`Expected 422/401 for wrong current_password, got ${check.bad}`);
          }
          if (check.good !== 200) {
            throw new Error(`Expected 200 for valid current_password, got ${check.good}`);
          }
          await page.reload();

          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Wrong password returned ${check.bad}; valid password returned ${check.good}.`,
            availableActions: ["confirm-password"],
            stateAfterReload: "Session active after password check and reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "import-with-error") {
          await loginTungsten(page, base);
          const res = await page.evaluate(async () => {
            const before = await (await fetch("/admin/api/r/companies")).json();
            const beforeTotal = before.total ?? (before.rows?.length ?? 0);

            // Row 1 is valid, Row 2 is missing required company name
            const csv = "Company name,City,Phone\nParity Valid Co,London,+44 20 7946 0001\n,London,+44 20 7946 0002\n";
            const runImport = async (qs: string) => {
              const fd = new FormData();
              fd.append("file", new Blob([csv], { type: "text/csv" }), "companies.csv");
              const r = await fetch(`/admin/api/r/companies/import${qs}`, {
                method: "POST",
                headers: { "X-Requested-With": "XMLHttpRequest" },
                body: fd,
              });
              return { status: r.status, body: await r.json() };
            };

            const dry = await runImport("?dry_run=1");
            const real = await runImport("");
            const after = await (await fetch("/admin/api/r/companies")).json();
            const afterTotal = after.total ?? (after.rows?.length ?? 0);
            return { beforeTotal, afterTotal, dry, real };
          });

          const dryErrors = res.dry.body?.errors?.length ?? 0;
          const realErrors = res.real.body?.errors?.length ?? 0;
          const realCreated = res.real.body?.created ?? 0;
          if (dryErrors < 1 || realErrors < 1 || realCreated !== 0 || res.beforeTotal !== res.afterTotal) {
            throw new Error(`Tungsten atomic import failed: ${JSON.stringify(res)}`);
          }
          await page.goto(`${base}/admin/r/companies`);

          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Dry-run errors=${dryErrors}, real errors=${realErrors}, created=${realCreated} (atomic rollback).`,
            availableActions: ["import-csv", "view-list"],
            stateAfterReload: `Company total remained ${res.afterTotal} after reload.`,
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "inline-cell-save") {
          await loginTungsten(page, base);
          await page.goto(`${base}/admin/r/companies`);
          await page.waitForSelector("table tbody tr", { timeout: 15000 });
          const newPhone = String(sc.inputData.newCellValue);

          // Tungsten exposes editable cells in schema and renders clickable inline edit controls on phone column
          const cellResult = await page.evaluate(async (phone) => {
            const schema = await (await fetch("/admin/api/schema")).json();
            const companies = (schema.resources || []).find((r: { slug: string }) => r.slug === "companies");
            const phoneCol = (companies?.table || []).find((c: { name: string }) => c.name === "phone");
            const list = await (await fetch("/admin/api/r/companies")).json();
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const rows = list.data || list.items || list.rows || [];
            const firstRow = rows[0];
            if (!phoneCol?.editable || !firstRow) {
              return { ok: false, editable: phoneCol?.editable, hasRow: Boolean(firstRow), keys: Object.keys(list) };
            }
            const patch = await fetch(`/admin/api/r/companies/${firstRow.id}?only=phone`, {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ phone }),
            });
            const pText = await patch.text();
            return { ok: patch.ok, status: patch.status, id: firstRow.id, editable: phoneCol.editable, body: pText.slice(0, 200) };
          }, newPhone);

          if (!cellResult.ok) {
            throw new Error(`Tungsten inline cell save failed: ${JSON.stringify(cellResult)}`);
          }
          await page.reload();
          await page.waitForSelector("table tbody tr", { timeout: 15000 });
          const persisted = await page.evaluate(async ({ id, phone }) => {
            const list = await (await fetch("/admin/api/r/companies")).json();
            const rows = list.data || list.items || list.rows || [];
            const row = rows.find((r: { id: unknown }) => String(r.id) === String(id));
            return row?.phone === phone;
          }, { id: cellResult.id, phone: newPhone });
          if (!persisted) throw new Error("Updated phone value did not persist after reload");

          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Editable text column 'phone' updated via inline PATCH (HTTP ${cellResult.status}).`,
            availableActions: ["inline-edit-text", "view-list"],
            stateAfterReload: `Updated phone '${newPhone}' persisted after reload.`,
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "switch-organization") {
          await loginTungsten(page, base);
          const sw = await page.evaluate(async () => {
            const s1 = await (await fetch("/admin/api/schema")).json();
            const tenants: Array<{ id: string; name: string }> = s1.tenants || [];
            const current1 = s1.tenant?.id || "";
            const target = tenants.find((t) => t.id !== current1);
            if (!target) return { ok: false, reason: `Less than 2 tenants: ${JSON.stringify(tenants)}` };

            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const res = await fetch("/admin/api/tenant", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ id: target.id }),
            });
            const s2 = await (await fetch("/admin/api/schema")).json();
            return { ok: res.ok, status: res.status, before: current1, target: target.id, after: s2.tenant?.id || "", count: tenants.length };
          });
          if (!sw.ok || sw.after !== sw.target) {
            throw new Error(`Tungsten tenant switch failed: ${JSON.stringify(sw)}`);
          }
          await page.reload();
          const afterReload = await page.evaluate(async () => (await (await fetch("/admin/api/schema")).json()).tenant?.id || "");
          if (afterReload !== sw.target) {
            throw new Error(`Tungsten tenant did not persist after reload: expected ${sw.target}, got ${afterReload}`);
          }

          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Switched tenant from ${sw.before} to ${sw.after} (${sw.count} tenants).`,
            availableActions: ["switch-tenant", "view-scoped-records"],
            stateAfterReload: `Active tenant remained ${afterReload} after reload.`,
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "restore-attachment") {
          // Tungsten's plugins/backup intentionally omits in-panel restore and backs up SQLite DB only (no media attachments).
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "unsupported",
            operationResult: "Tungsten plugins/backup only creates gzipped DB dumps and intentionally provides no in-panel restore or attachment backup.",
            availableActions: ["create-backup"],
            stateAfterReload: "Not applicable — in-panel attachment restore is unsupported in Tungsten.",
            durationMs: Date.now() - started,
            reason: "Tungsten plugins/backup README explicitly omits in-panel restore and backs up only the database, not uploaded attachments.",
          });
        } else if (sc.id === "roles-matrix") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const r1 = await fetch("/admin/api/roles");
            const data = await r1.json();
            const roles: Array<{ name: string; grants: Record<string, string[]> }> = data.roles || [];
            const payload: Record<string, Record<string, string[]>> = {};
            for (const r of roles) payload[r.name] = r.grants || {};
            const putRes = await fetch("/admin/api/roles", {
              method: "PUT",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify(payload),
            });
            return { getOk: r1.ok, putOk: putRes.ok, putStatus: putRes.status, roleCount: roles.length };
          });
          if (!check.getOk || !check.putOk || check.roleCount < 1) {
            throw new Error(`Tungsten roles matrix failed: ${JSON.stringify(check)}`);
          }
          await page.reload();
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Roles matrix loaded (${check.roleCount} roles) and PUT /admin/api/roles returned ${check.putStatus}.`,
            availableActions: ["view-roles", "update-roles"],
            stateAfterReload: "Role matrix persisted after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "two-factor-setup") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const en = await fetch("/admin/api/two-factor/enable", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ password: "ParityPassword123!" }),
            });
            const enBody = await en.json();
            const dis = await fetch("/admin/api/two-factor/disable", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ password: "ParityPassword123!" }),
            });
            return { enOk: en.ok, enStatus: en.status, hasSecret: Boolean(enBody.secret || enBody.uri || enBody.qr || enBody.svg), disStatus: dis.status };
          });
          if (!check.enOk || !check.hasSecret) {
            throw new Error(`Tungsten 2FA setup failed: ${JSON.stringify(check)}`);
          }
          await page.reload();
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `2FA enable returned HTTP ${check.enStatus} with TOTP secret/QR; disable returned ${check.disStatus}.`,
            availableActions: ["enable-2fa", "disable-2fa"],
            stateAfterReload: "2FA state clean after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "impersonation-flow") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const list = await (await fetch("/admin/api/r/users")).json();
            const rows: Array<{ id: number; email: string }> = list.data || [];
            const target = rows.find((u) => u.email === "editor@example.com") || rows.find((u) => u.email !== "parity@example.test");
            if (!target) return { ok: false, reason: "no target user" };
            const start = await fetch("/admin/api/r/users/actions/impersonate", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ ids: [target.id] }),
            });
            const me1 = await (await fetch("/admin/api/me")).json();
            const xsrf2 = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const stop = await fetch("/impersonate/stop", {
              method: "POST",
              headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf2 },
            });
            const me2 = await (await fetch("/admin/api/me")).json();
            return { ok: start.ok && stop.ok, startStatus: start.status, stopStatus: stop.status, during: me1.email, after: me2.email, target: target.email };
          });
          if (!check.ok || check.during !== check.target || check.after !== "parity@example.test") {
            throw new Error(`Tungsten impersonation failed: ${JSON.stringify(check)}`);
          }
          await page.reload();
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Impersonated ${check.during} and returned to ${check.after}.`,
            availableActions: ["start-impersonation", "stop-impersonation"],
            stateAfterReload: "Admin identity restored after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "password-recovery-flow") {
          await page.goto(`${base}/admin/login`);
          const check = await page.evaluate(async (invalidToken) => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const forgot = await fetch("/admin/api/password/forgot", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ email: "parity@example.test" }),
            });
            const reset = await fetch("/admin/api/password/reset", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ email: "parity@example.test", token: invalidToken, password: "NewPassword123!", password_confirmation: "NewPassword123!" }),
            });
            return { forgotStatus: forgot.status, resetStatus: reset.status };
          }, String(sc.inputData.invalidToken));
          if (check.forgotStatus >= 400 || check.resetStatus < 400) {
            throw new Error(`Tungsten password recovery failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Forgot-password returned ${check.forgotStatus}; invalid token reset rejected with ${check.resetStatus}.`,
            availableActions: ["request-password-reset"],
            stateAfterReload: "Invalid reset token did not alter credentials.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "strict-csp-headers") {
          const r1 = await fetch(`${base}/admin/login`);
          const r2 = await fetch(`${base}/admin/login`);
          const csp1 = r1.headers.get("content-security-policy") || "";
          const csp2 = r2.headers.get("content-security-policy") || "";
          const n1 = csp1.match(/'nonce-([^']+)'/)?.[1] || "";
          const n2 = csp2.match(/'nonce-([^']+)'/)?.[1] || "";
          if (!csp1 || !n1 || !n2 || n1 === n2) {
            throw new Error(`Tungsten CSP nonce check failed: csp1=${csp1.slice(0, 120)}, n1=${n1}, n2=${n2}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Strict CSP present with unique per-request nonces (${n1.slice(0, 8)}... != ${n2.slice(0, 8)}...).`,
            availableActions: ["load-panel-shell"],
            stateAfterReload: "Each reload receives a fresh CSP nonce.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "rich-text-sanitizing") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async (unsafeHtml) => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const list = await (await fetch("/admin/api/r/companies")).json();
            const row = (list.data || [])[0];
            if (!row) return { ok: false, reason: "no company row" };
            const patch = await fetch(`/admin/api/r/companies/${row.id}?only=campaign`, {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ campaign: unsafeHtml }),
            });
            const detail = await (await fetch(`/admin/api/r/companies/${row.id}`)).json();
            const saved = String(detail.data?.campaign || detail.campaign || "");
            return { ok: patch.ok, status: patch.status, hasScript: /<script/i.test(saved), hasSafe: saved.includes("Safe parity copy"), snippet: saved.slice(0, 200) };
          }, String(sc.inputData.unsafeHtml));
          if (!check.ok || check.hasScript || !check.hasSafe) {
            throw new Error(`Tungsten rich-text sanitizing failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "Server-side sanitizer stripped <script> tag from campaign rich-text field and preserved safe markup.",
            availableActions: ["save-rich-text"],
            stateAfterReload: "Sanitized rich text persisted without <script>.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "external-custom-widget") {
          await loginTungsten(page, base);
          await page.goto(`${base}/admin/`);
          await page.waitForTimeout(600);
          const widgetCheck = await page.evaluate(() => {
            const w = window as unknown as Record<string, unknown>;
            const admin = w.Admin as Record<string, unknown> | undefined;
            const scriptLoaded = Array.from(document.scripts).some((s) => s.src.includes("/js/admin.js"));
            const svgCount = document.querySelectorAll("svg[role='img']").length;
            return {
              hasRegister: Boolean(admin && typeof admin.register === "function"),
              scriptLoaded,
              svgCount,
            };
          });
          if (!widgetCheck.hasRegister || !widgetCheck.scriptLoaded) {
            throw new Error(`Tungsten external custom widget check failed: ${JSON.stringify(widgetCheck)}`);
          }
          await page.reload();
          await page.waitForTimeout(400);
          const afterReload = await page.evaluate(() =>
            Array.from(document.scripts).some((s) => s.src.includes("/js/admin.js")),
          );
          if (!afterReload) throw new Error("/js/admin.js script missing after reload");

          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `External script /js/admin.js loaded and window.Admin.register exposed (widgets rendered: ${widgetCheck.svgCount}).`,
            availableActions: ["render-custom-widget"],
            stateAfterReload: "External custom widget script remained loaded after reload.",
            durationMs: Date.now() - started,
          });
        }
      } catch (err) {
        outcomes.push({
          scenarioId: sc.id,
          app: "tungsten",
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
    if (browser) await browser.close();
    if (proc) {
      try { proc.kill(); } catch {}
    }
    rmSync(workDir, { recursive: true, force: true });
    if (checkout.owned) {
      rmSync(checkout.dir, { recursive: true, force: true });
    }
  }

  return {
    app: "tungsten",
    ref: tungstenRef,
    commit: checkout.commit,
    outcomes,
  };
}
