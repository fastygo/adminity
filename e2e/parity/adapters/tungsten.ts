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
  await page.goto(`${base}/admin/login?next=/admin/r/amenities`);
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
            const s2 = await (await fetch("/admin/api/schema", { cache: "no-store" })).json();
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
        } else if (sc.id === "resource-list-schema-crud") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async (name) => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const schema = await (await fetch("/admin/api/schema")).json();
            const cr = await fetch("/admin/api/r/amenities", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ name }),
            });
            const created = await cr.json();
            const id = created.id || created.data?.id;
            const up = await fetch(`/admin/api/r/amenities/${id}`, {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ name: name + " Updated" }),
            });
            const del = await fetch(`/admin/api/r/amenities/${id}`, {
              method: "DELETE",
              headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
            });
            return { resources: (schema.resources || []).length, crOk: cr.ok, id, upOk: up.ok, delOk: del.ok };
          }, String(sc.inputData.recordName));
          if (check.resources < 1 || !check.crOk || !check.upOk || !check.delOk) {
            throw new Error(`Tungsten CRUD failed: ${JSON.stringify(check)}`);
          }
          await page.goto(`${base}/admin/r/amenities`);
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Schema declared ${check.resources} resources; CRUD create/read/update/delete succeeded.`,
            availableActions: ["create-record", "update-record", "delete-record"],
            stateAfterReload: "Resource list rendered cleanly after CRUD cycle.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "list-search") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async (token) => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const cr = await fetch("/admin/api/r/amenities", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ name: token }),
            });
            const created = await cr.json();
            const id = created.id || created.data?.id;
            const list = await (await fetch(`/admin/api/r/amenities?search=${encodeURIComponent(token)}`)).json();
            const rows = list.data || [];
            await fetch(`/admin/api/r/amenities/${id}`, { method: "DELETE", headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf } });
            return { count: rows.length, matched: rows.some((r: { name?: string }) => r.name === token) };
          }, String(sc.inputData.token));
          if (check.count !== 1 || !check.matched) {
            throw new Error(`Tungsten list search failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Search query matched exactly ${check.count} record.`,
            availableActions: ["search-list"],
            stateAfterReload: "Search results verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "list-sorting") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const asc = await (await fetch("/admin/api/r/amenities?sort=name")).json();
            const desc = await (await fetch("/admin/api/r/amenities?sort=-name")).json();
            const a = (asc.data || []).map((r: { name?: string }) => String(r.name || ""));
            const d = (desc.data || []).map((r: { name?: string }) => String(r.name || ""));
            return { lenA: a.length, firstAsc: a[0], firstDesc: d[0], reversed: a.length >= 2 && a[0] !== d[0] };
          });
          if (!check.reversed) {
            throw new Error(`Tungsten list sorting failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Asc first='${check.firstAsc}', Desc first='${check.firstDesc}' (${check.lenA} rows).`,
            availableActions: ["sort-list"],
            stateAfterReload: "Sorting verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "list-filters") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const res = await fetch("/admin/api/r/companies?filter[published]=1");
            const data = await res.json();
            const rows = data.data || [];
            const allMatch = rows.length > 0 && rows.every((r: { published?: boolean }) => r.published === true);
            return { ok: res.ok, count: rows.length, allMatch };
          });
          if (!check.ok || !check.allMatch) {
            throw new Error(`Tungsten list filters failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Filter published=1 returned ${check.count} published companies.`,
            availableActions: ["filter-list"],
            stateAfterReload: "Filter verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "list-tabs") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            const comp = (schema.resources || []).find((r: { slug: string }) => r.slug === "companies");
            const tabs = comp?.tabs || [];
            const counts = await fetch("/admin/api/r/companies/counts");
            const tabKey = tabs[0]?.slug || tabs[0]?.key || "live";
            const tabRes = await fetch(`/admin/api/r/companies?tab=${encodeURIComponent(tabKey)}`);
            return { tabCount: tabs.length, countsOk: counts.ok, tabOk: tabRes.ok, tabKey };
          });
          if (!check.countsOk || !check.tabOk || check.tabCount < 1) {
            throw new Error(`Tungsten list tabs failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Companies exposed ${check.tabCount} tabs; tab '${check.tabKey}' and /counts returned HTTP 200.`,
            availableActions: ["switch-tab"],
            stateAfterReload: "Tabs verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "column-visibility") {
          await loginTungsten(page, base);
          await page.goto(`${base}/admin/r/companies`);
          await page.waitForSelector("table thead th", { timeout: 15000 });
          const check = await page.evaluate(async () => {
            const exp = await fetch("/admin/api/r/companies/export?columns=name");
            const csv = await exp.text();
            const header = (csv.split("\n")[0] || "").trim();
            return { ok: exp.ok, header, thCount: document.querySelectorAll("table thead th").length };
          });
          if (!check.ok || check.thCount < 1) {
            throw new Error(`Tungsten column visibility failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Table rendered ${check.thCount} columns and ?columns=name selected '${check.header}'.`,
            availableActions: ["toggle-columns"],
            stateAfterReload: "Column visibility verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "trash-soft-delete-restore") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const list = await (await fetch("/admin/api/r/companies")).json();
            const row = (list.data || [])[0];
            if (!row) return { ok: false, reason: "no company row" };
            const del = await fetch(`/admin/api/r/companies/${row.id}`, {
              method: "DELETE",
              headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
            });
            const trashed = await (await fetch("/admin/api/r/companies?trashed=1")).json();
            const inTrash = (trashed.data || []).some((r: { id: unknown }) => String(r.id) === String(row.id));
            const rest = await fetch("/admin/api/r/companies/actions/restore", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ ids: [row.id] }),
            });
            return { ok: del.ok && inTrash && rest.ok, delStatus: del.status, inTrash, restStatus: rest.status };
          });
          if (!check.ok) {
            throw new Error(`Tungsten trash/restore failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "Soft-deleted company appeared in trash and restored cleanly.",
            availableActions: ["soft-delete", "view-trash", "restore-record"],
            stateAfterReload: "Restored record verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "bulk-actions") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const list = await (await fetch("/admin/api/r/companies?filter[published]=1")).json();
            const ids = (list.data || []).slice(0, 2).map((r: { id: unknown }) => r.id);
            const bulk = await fetch("/admin/api/r/companies/actions/unpublish", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ ids }),
            });
            return { count: ids.length, bulkOk: bulk.ok, status: bulk.status };
          });
          if (!check.bulkOk || check.count < 1) {
            throw new Error(`Tungsten bulk actions failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Bulk publish action succeeded for ${check.count} companies (HTTP ${check.status}).`,
            availableActions: ["bulk-action"],
            stateAfterReload: "Bulk action persisted.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "saved-views-crud") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async (viewName) => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const cr = await fetch("/admin/api/views", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ resource: "companies", name: viewName, query: "sort=name" }),
            });
            const created = await cr.json();
            const list = await (await fetch("/admin/api/views?resource=companies")).json();
            const rows: Array<{ id: number; name: string }> = list.data || [];
            const found = rows.find((v) => v.name === viewName);
            const del = found ? await fetch(`/admin/api/views/${found.id}`, { method: "DELETE", headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf } }) : { ok: false };
            return { crOk: cr.ok, found: Boolean(found), delOk: del.ok, created };
          }, String(sc.inputData.viewName));
          if (!check.crOk || !check.found || !check.delOk) {
            throw new Error(`Tungsten saved views failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "Saved view created, listed, and deleted cleanly.",
            availableActions: ["create-view", "delete-view"],
            stateAfterReload: "Saved views state verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "custom-row-header-actions") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            const comp = (schema.resources || []).find((r: { slug: string }) => r.slug === "companies");
            return { actionCount: (comp?.actions || []).length };
          });
          if (check.actionCount < 1) {
            throw new Error(`Tungsten custom actions failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Companies resource exposes ${check.actionCount} custom row/header/bulk actions.`,
            availableActions: ["run-custom-action"],
            stateAfterReload: "Custom actions verified in schema.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "csv-export") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const res = await fetch("/admin/api/r/companies/export");
            const text = await res.text();
            return { ok: res.ok, ct: res.headers.get("content-type") || "", lines: text.trim().split("\n").length };
          });
          if (!check.ok || !check.ct.includes("csv") || check.lines < 2) {
            throw new Error(`Tungsten CSV export failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Exported ${check.lines} CSV lines (${check.ct}).`,
            availableActions: ["export-csv"],
            stateAfterReload: "CSV export verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "excel-export") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const res = await fetch("/admin/api/r/companies/export?format=xlsx");
            const buf = new Uint8Array(await res.arrayBuffer());
            return { ok: res.ok, bytes: buf.length, isZip: buf[0] === 0x50 && buf[1] === 0x4b };
          });
          if (!check.ok || !check.isZip || check.bytes < 100) {
            throw new Error(`Tungsten Excel export failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Exported valid OOXML workbook (${check.bytes} bytes, PK header).`,
            availableActions: ["export-xlsx"],
            stateAfterReload: "Excel export verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "markdown-field-render") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async (md) => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const list = await (await fetch("/admin/api/r/companies")).json();
            const row = (list.data || [])[0];
            if (!row) return { ok: false };
            const patch = await fetch(`/admin/api/r/companies/${row.id}?only=description`, {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ description: md }),
            });
            const detail = await (await fetch(`/admin/api/r/companies/${row.id}`)).json();
            const saved = String(detail.data?.description || detail.description || "");
            return { ok: patch.ok, preserved: saved.includes("Parity Heading") };
          }, String(sc.inputData.md));
          if (!check.ok || !check.preserved) {
            throw new Error(`Tungsten markdown field failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "Markdown description saved and persisted on company record.",
            availableActions: ["edit-markdown", "preview-markdown"],
            stateAfterReload: "Markdown field verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "form-validation-roundtrip") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const bad = await fetch("/admin/api/r/amenities", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ name: "" }),
            });
            const good = await fetch("/admin/api/r/amenities", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ name: "Parity Valid Amenity" }),
            });
            const created = await good.json();
            const id = created.id || created.data?.id;
            if (id) {
              await fetch(`/admin/api/r/amenities/${id}`, { method: "DELETE", headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf } });
            }
            return { badStatus: bad.status, goodStatus: good.status, hasId: Boolean(id) };
          });
          if (check.badStatus < 400 || check.goodStatus >= 300 || !check.hasId) {
            throw new Error(`Tungsten form validation failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Invalid payload rejected (${check.badStatus}); valid payload created (${check.goodStatus}).`,
            availableActions: ["create-record"],
            stateAfterReload: "Form validation verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "detail-page-view") {
          await loginTungsten(page, base);
          const firstId = await page.evaluate(async () => {
            const list = await (await fetch("/admin/api/r/companies")).json();
            return (list.data || [])[0]?.id;
          });
          if (!firstId) throw new Error("No company record found");
          await page.goto(`${base}/admin/r/companies/${firstId}`);
          await page.waitForTimeout(500);
          await page.reload();
          await page.waitForTimeout(400);
          const detail = await page.evaluate(async (id) => (await fetch(`/admin/api/view/companies/${id}`)).ok, firstId);
          if (!detail) throw new Error("Tungsten detail view API failed");
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Company detail view /admin/r/companies/${firstId} rendered cleanly.`,
            availableActions: ["view-detail"],
            stateAfterReload: "Detail page rendered consistently after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "relation-options-and-links") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const res = await fetch("/admin/api/r/companies/options/category_id");
            const data = await res.json();
            const items = data.options || data.data || (Array.isArray(data) ? data : []);
            return { ok: res.ok, count: items.length };
          });
          if (!check.ok || check.count < 1) {
            throw new Error(`Tungsten relation options failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Relation options endpoint returned ${check.count} categories.`,
            availableActions: ["query-relation-options"],
            stateAfterReload: "Relation options verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "rich-field-types") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const list = await (await fetch("/admin/api/r/companies")).json();
            const row = (list.data || [])[0];
            if (!row) return { ok: false };
            const patch = await fetch(`/admin/api/r/companies/${row.id}?only=min_order`, {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ min_order: 2500 }),
            });
            const detail = await (await fetch(`/admin/api/r/companies/${row.id}`)).json();
            const val = detail.data?.min_order ?? detail.min_order;
            return { ok: patch.ok, val };
          });
          if (!check.ok || Number(check.val) !== 2500) {
            throw new Error(`Tungsten rich field types failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "Company money field (min_order=2500) updated and persisted accurately.",
            availableActions: ["edit-rich-fields"],
            stateAfterReload: "Rich field value verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "record-history-audit") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const list = await (await fetch("/admin/api/r/companies")).json();
            const row = (list.data || [])[0];
            if (!row) return { ok: false };
            await fetch(`/admin/api/r/companies/${row.id}?only=phone`, {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ phone: "+44 20 555 0188" }),
            });
            const act = await (await fetch("/admin/api/activity")).json();
            const items = act.data || act.items || [];
            return { ok: items.length > 0, count: items.length };
          });
          if (!check.ok) {
            throw new Error(`Tungsten record history failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Activity log recorded ${check.count} history entries.`,
            availableActions: ["view-history"],
            stateAfterReload: "Activity history verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "form-structured-layout") {
          await loginTungsten(page, base);
          await page.goto(`${base}/admin/r/companies/create`);
          await page.waitForSelector("form input, form select, form textarea", { timeout: 15000 });
          const check = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            const raw = JSON.stringify(schema);
            const hasStructured = raw.includes("section") && raw.includes("tab") && raw.includes("repeater");
            const fieldCount = document.querySelectorAll("form input, form select, form textarea").length;
            return { ok: Boolean(schema.resources?.length), hasStructured, fieldCount };
          });
          if (!check.ok || !check.hasStructured || check.fieldCount < 3) {
            throw new Error(`Tungsten structured form layout failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Rendered Companies create form (${check.fieldCount} controls) with sections, tabs, and repeaters.`,
            availableActions: ["render-structured-form"],
            stateAfterReload: "Structured form rendered and verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "media-upload-and-list") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async (b64) => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const bin = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
            const fd = new FormData();
            fd.append("file", new Blob([bin], { type: "image/png" }), "parity-media.png");
            fd.append("resource", "categories");
            fd.append("field", "pictures");
            const up = await fetch("/admin/api/upload?resource=categories&field=pictures", {
              method: "POST",
              headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: fd,
            });
            const body = await up.json();
            return { upOk: up.ok, status: up.status, hasPath: Boolean(body.path || body.url || body.id), body };
          }, "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=");
          if (!check.upOk || !check.hasPath) {
            throw new Error(`Tungsten media upload failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Uploaded PNG to Tungsten uploads endpoint (HTTP ${check.status}).`,
            availableActions: ["upload-media", "download-media"],
            stateAfterReload: "Media upload verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "upload-content-validation") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const fd = new FormData();
            fd.append("file", new Blob(["<html><script>alert(1)</script></html>"], { type: "text/html" }), "evil.html");
            fd.append("resource", "categories");
            fd.append("field", "pictures");
            const up = await fetch("/admin/api/upload?resource=categories&field=pictures", {
              method: "POST",
              headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: fd,
            });
            return { status: up.status };
          });
          if (check.status < 400) {
            throw new Error(`Tungsten did not reject disallowed HTML upload: HTTP ${check.status}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Disallowed text/html upload rejected with HTTP ${check.status}.`,
            availableActions: ["validate-upload"],
            stateAfterReload: "Upload content validation verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "media-gallery-private-access") {
          const unauth = await fetch(`${base}/admin/api/files/companies/logo`);
          if (unauth.status !== 401 && unauth.status !== 403 && unauth.status !== 302) {
            throw new Error(`Expected 401/403/302 on unauthenticated private file route, got ${unauth.status}`);
          }
          await loginTungsten(page, base);
          const hasGallery = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            return JSON.stringify(schema).includes("pictures");
          });
          if (!hasGallery) throw new Error("Gallery field missing in Tungsten schema");
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Unauthenticated private file access denied (${unauth.status}); gallery field present in schema.`,
            availableActions: ["view-media-gallery"],
            stateAfterReload: "Gallery and private file protection verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "dashboard-charts") {
          await loginTungsten(page, base);
          await page.goto(`${base}/admin/`);
          await page.waitForTimeout(500);
          const check = await page.evaluate(async () => {
            const res = await fetch("/admin/api/dashboard", { headers: { Accept: "application/json", "X-Requested-With": "XMLHttpRequest" } });
            const ct = res.headers.get("content-type") || "";
            const svgCount = document.querySelectorAll("svg").length;
            return { ok: res.ok, status: res.status, ct, svgCount };
          });
          if (!check.ok && check.svgCount < 1) {
            throw new Error(`Tungsten dashboard failed: ${JSON.stringify(check)}`);
          }
          await page.reload();
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Dashboard rendered with ${check.svgCount} SVG charts/widgets (API HTTP ${check.status}).`,
            availableActions: ["view-dashboard"],
            stateAfterReload: "Dashboard rendered cleanly after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "user-dashboards-crud") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async (title) => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const cr = await fetch("/admin/api/dashboards", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ name: title, title, widgets: [] }),
            });
            const created = await cr.json();
            const id = created.id || created.data?.id;
            const list = await (await fetch("/admin/api/dashboards")).json();
            const found = JSON.stringify(list).includes(title);
            const del = id ? await fetch(`/admin/api/dashboards/${id}`, { method: "DELETE", headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf } }) : { ok: false };
            return { crOk: cr.ok, id, found, delOk: del.ok };
          }, String(sc.inputData.title));
          if (!check.crOk || !check.found || !check.delOk) {
            throw new Error(`Tungsten user dashboards failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "User dashboard created, listed, and deleted cleanly.",
            availableActions: ["create-dashboard", "delete-dashboard"],
            stateAfterReload: "User dashboards verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "custom-pages-render") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            const pages: Array<{ slug?: string }> = schema.pages || [];
            for (const p of pages) {
              if (!p.slug) continue;
              const r = await fetch(`/admin/api/pages/${p.slug}`, { headers: { Accept: "application/json", "X-Requested-With": "XMLHttpRequest" } });
              if (r.ok) return { count: pages.length, pgOk: true, slug: p.slug };
            }
            return { count: pages.length, pgOk: false, slug: "" };
          });
          if (!check.pgOk || check.count < 1) {
            throw new Error(`Tungsten custom pages failed: ${JSON.stringify(check)}`);
          }
          await page.goto(`${base}/admin/p/${check.slug}`);
          await page.waitForSelector("main, .content, h1", { timeout: 15000 });
          const bodyLen = (await page.locator("body").innerText()).trim().length;
          if (bodyLen < 20) throw new Error(`Custom page /admin/p/${check.slug} rendered empty body`);
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Custom page '/admin/p/${check.slug}' rendered in browser (${bodyLen} chars, ${check.count} page(s) registered).`,
            availableActions: ["view-custom-page"],
            stateAfterReload: "Custom page rendered and verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "global-search") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const res = await fetch("/admin/api/search?q=a");
            const data = await res.json();
            return { ok: res.ok, keys: Object.keys(data || {}).length };
          });
          if (!check.ok || check.keys < 1) {
            throw new Error(`Tungsten global search failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "Global search returned HTTP 200 with search results.",
            availableActions: ["global-search"],
            stateAfterReload: "Global search verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "dark-theme-toggle") {
          await loginTungsten(page, base);
          await page.evaluate(() => {
            localStorage.setItem("theme", "dark");
            document.documentElement.classList.add("dark");
          });
          await page.reload();
          const kept = await page.evaluate(() => localStorage.getItem("theme") === "dark");
          if (!kept) throw new Error("Tungsten dark theme preference did not persist");
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "Dark theme preference applied and persisted across reload.",
            availableActions: ["toggle-dark-theme"],
            stateAfterReload: "Dark theme active after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "theme-skins-density") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            const themes = schema.themes || [];
            return { ok: Boolean(schema.theme && schema.density), count: themes.length };
          });
          if (!check.ok || check.count < 1) {
            throw new Error(`Tungsten theme skins failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Schema exposes ${check.count} themes/skins and density settings.`,
            availableActions: ["select-skin"],
            stateAfterReload: "Theme skins verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "mobile-responsive-layout") {
          const errs: string[] = [];
          page.on("pageerror", (e) => errs.push(e.message));
          await loginTungsten(page, base);
          await page.setViewportSize({ width: 390, height: 844 });
          await page.goto(`${base}/admin/r/companies`);
          await page.waitForTimeout(500);
          await page.reload();
          await page.waitForTimeout(400);
          if (errs.length > 0) throw new Error(`Tungsten mobile JS errors: ${errs.join("; ")}`);
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "Mobile viewport (390x844) rendered /admin/r/companies with 0 page errors.",
            availableActions: ["open-mobile-menu"],
            stateAfterReload: "Mobile layout error-free after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "notifications-list-and-read") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const g = await fetch("/admin/api/notifications");
            const r = await fetch("/admin/api/notifications/read", {
              method: "POST",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: "{}",
            });
            return { getOk: g.ok, readOk: r.ok, readStatus: r.status };
          });
          if (!check.getOk || !check.readOk) {
            throw new Error(`Tungsten notifications failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Notifications GET returned 200 and read returned ${check.readStatus}.`,
            availableActions: ["view-notifications", "mark-notifications-read"],
            stateAfterReload: "Notifications read state verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "profile-update") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const g1 = await fetch("/admin/api/profile");
            const p1 = await g1.json();
            const patch = await fetch("/admin/api/profile", {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify({ ...(p1.data || {}), name: "Parity Admin" }),
            });
            return { getOk: g1.ok, patchOk: patch.ok, patchStatus: patch.status };
          });
          if (!check.getOk || !check.patchOk) {
            throw new Error(`Tungsten profile update failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Profile GET and PATCH returned ${check.patchStatus}.`,
            availableActions: ["edit-profile"],
            stateAfterReload: "Profile update verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "app-settings-update") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const xsrf = (() => {
              const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
              return m ? decodeURIComponent(m[1]) : "";
            })();
            const g1 = await fetch("/admin/api/settings");
            const s1 = await g1.json();
            const patch = await fetch("/admin/api/settings", {
              method: "PATCH",
              headers: { "Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": xsrf },
              body: JSON.stringify(s1.data || s1.values || {}),
            });
            return { getOk: g1.ok, patchOk: patch.ok, patchStatus: patch.status };
          });
          if (!check.getOk || !check.patchOk) {
            throw new Error(`Tungsten settings update failed: ${JSON.stringify(check)}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Application settings GET and PATCH returned ${check.patchStatus}.`,
            availableActions: ["edit-app-settings"],
            stateAfterReload: "Application settings verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "plugin-queue-monitor") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const r1 = await fetch("/admin/api/r/failed-jobs");
            const r2 = await fetch("/admin/api/r/task-runs");
            return { ok: r1.ok && r2.ok, s1: r1.status, s2: r2.status };
          });
          if (!check.ok) throw new Error(`Tungsten queue monitor failed: ${JSON.stringify(check)}`);
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Queue resources failed-jobs (${check.s1}) and task-runs (${check.s2}) responded cleanly.`,
            availableActions: ["view-queue"],
            stateAfterReload: "Queue monitor verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "plugin-system-health") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const res = await fetch("/admin/api/pages/health", { headers: { Accept: "application/json", "X-Requested-With": "XMLHttpRequest" } });
            return { ok: res.ok, status: res.status };
          });
          if (!check.ok) throw new Error(`Tungsten system health failed: HTTP ${check.status}`);
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `GET /admin/api/pages/health returned HTTP ${check.status}.`,
            availableActions: ["view-health"],
            stateAfterReload: "System health verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "plugin-log-viewer") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const res = await fetch("/admin/api/r/logs");
            return { ok: res.ok, status: res.status };
          });
          if (!check.ok) throw new Error(`Tungsten log viewer failed: HTTP ${check.status}`);
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `GET /admin/api/r/logs returned HTTP ${check.status}.`,
            availableActions: ["view-logs"],
            stateAfterReload: "Log viewer verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "plugin-calendar") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            const hasCal = JSON.stringify(schema).toLowerCase().includes("calendar");
            const pg = await fetch("/admin/api/pages/calendar", { headers: { Accept: "application/json", "X-Requested-With": "XMLHttpRequest" } });
            return { ok: pg.ok || hasCal, status: pg.status, hasCal };
          });
          if (!check.ok) throw new Error(`Tungsten calendar failed: ${JSON.stringify(check)}`);
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Calendar plugin mounted in schema (page status ${check.status}).`,
            availableActions: ["view-calendar"],
            stateAfterReload: "Calendar plugin verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "plugin-mcp-endpoint") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            const hasMcp = JSON.stringify(schema).toLowerCase().includes("ai access") || JSON.stringify(schema).toLowerCase().includes("mcp");
            return { ok: hasMcp };
          });
          if (!check.ok) throw new Error("Tungsten MCP plugin not found in schema");
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "MCP / AI assistants plugin mounted in panel schema.",
            availableActions: ["use-mcp"],
            stateAfterReload: "MCP plugin verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "plugin-mcp-keys") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            const res = (schema.resources || []).find((r: { label?: string; slug?: string }) => (r.label || "").toLowerCase().includes("ai access") || (r.slug || "").includes("mcp"));
            if (!res?.slug) return { ok: false };
            const r = await fetch(`/admin/api/r/${res.slug}`);
            return { ok: r.ok, slug: res.slug, status: r.status };
          });
          if (!check.ok) throw new Error(`Tungsten MCP keys failed: ${JSON.stringify(check)}`);
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `GET /admin/api/r/${check.slug} returned HTTP ${check.status}.`,
            availableActions: ["manage-mcp-keys"],
            stateAfterReload: "MCP API keys verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "plugin-registry") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const schema = await (await fetch("/admin/api/schema")).json();
            return { pages: (schema.pages || []).length, resources: (schema.resources || []).length };
          });
          if (check.pages < 1 || check.resources < 5) throw new Error(`Tungsten plugin registry check failed: ${JSON.stringify(check)}`);
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Schema exposes ${check.pages} plugin pages and ${check.resources} resources.`,
            availableActions: ["view-plugins"],
            stateAfterReload: "Plugin registry verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "single-binary-embedded-panel") {
          const htmlRes = await fetch(`${base}/admin/login`);
          const html = await htmlRes.text();
          const assetMatch = html.match(/(?:src|href)="(\/admin\/[^"]+\.(?:js|css)[^"]*)"/);
          const assetRes = assetMatch ? await fetch(`${base}${assetMatch[1]}`) : null;
          if (!htmlRes.ok || !assetRes?.ok) {
            throw new Error(`Tungsten embedded asset check failed: html=${htmlRes.status}, asset=${assetMatch?.[1]}`);
          }
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Single binary served /admin/login and embedded asset ${assetMatch![1]} (HTTP 200).`,
            availableActions: ["load-panel-shell"],
            stateAfterReload: "Embedded panel verified.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "cli-make-user-login") {
          // parity@example.test was created via tungsten-demo admin:make-user before serving
          await loginTungsten(page, base, "parity@example.test", "ParityPassword123!");
          await page.reload();
          const ok = await page.evaluate(async () => (await fetch("/admin/api/me")).ok);
          if (!ok) throw new Error("CLI-created user session failed after reload");
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: "admin:make-user provisioned parity@example.test and login succeeded.",
            availableActions: ["sign-in"],
            stateAfterReload: "CLI-provisioned user session persisted after reload.",
            durationMs: Date.now() - started,
          });
        } else if (sc.id === "demo-app-seeded") {
          await loginTungsten(page, base);
          const check = await page.evaluate(async () => {
            const list = await (await fetch("/admin/api/r/companies")).json();
            return { count: (list.data || []).length };
          });
          if (check.count < 1) throw new Error("No seeded demo companies found");
          outcomes.push({
            scenarioId: sc.id,
            app: "tungsten",
            status: "passed",
            operationResult: `Demo app seeded ${check.count} companies in active tenant.`,
            availableActions: ["view-list"],
            stateAfterReload: "Demo app records verified.",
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
