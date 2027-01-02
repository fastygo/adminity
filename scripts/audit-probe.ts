// Production audit probe: two fresh SQLite installs, upload + v2 backup + fresh-install restore,
// transactional & duplicate-ID CSV imports, and browser rendering of all 9 core screens.
import { randomUUID } from "node:crypto";
import { copyFileSync, mkdirSync, mkdtempSync, readdirSync, rmSync } from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { chromium } from "playwright";

const root = join(import.meta.dir, "..");
const binDir = mkdtempSync(join(tmpdir(), "adminity-audit-bin-"));
const bin = join(binDir, "adminity");

function fail(msg: string): never {
  console.error("AUDIT PROBE FAIL:", msg);
  process.exit(1);
}

function assert(cond: unknown, msg: string): void {
  if (!cond) fail(msg);
}

async function freePort(): Promise<number> {
  return new Promise((resolve) => {
    const s = createServer();
    s.listen(0, "127.0.0.1", () => {
      const a = s.address();
      const p = typeof a === "object" && a ? a.port : 18100;
      s.close(() => resolve(p));
    });
  });
}

if (
  Bun.spawnSync(["go", "build", "-o", bin, "./cmd/adminity"], {
    cwd: root,
    stdout: "inherit",
    stderr: "inherit",
  }).exitCode !== 0
) {
  fail("go build ./cmd/adminity failed");
}

interface FirstRunResult {
  backupDir: string;
  backupName: string;
  uploadUrl: string;
  uploadBytes: string;
  tempDir: string;
}

async function runInstall(source?: FirstRunResult): Promise<FirstRunResult | void> {
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  const dir = mkdtempSync(join(tmpdir(), "adminity-audit-"));
  const env: Record<string, string> = {
    PATH: process.env.PATH || "",
    HOME: dir,
    APP_ENV: "production",
    ADMINITY_DATA: dir,
    ADMINITY_ENV: "production",
    ADMINITY_DEMO: "0",
    SERVER_HOST: "127.0.0.1",
    SERVER_PORT: String(port),
    APP_URL: base,
  };

  const runCmd = (...args: string[]) => {
    const r = Bun.spawnSync([bin, ...args], { cwd: dir, env, stdout: "pipe", stderr: "pipe" });
    if (r.exitCode !== 0) {
      fail(`command ${args.join(" ")} failed: ${r.stderr.toString()}`);
    }
  };

  const pwd = randomUUID() + "x3A";
  runCmd("adminity:install");
  runCmd(
    "adminity:make-user",
    "--email",
    "review@example.test",
    "--username",
    "review",
    "--password",
    pwd,
    "--role",
    "admin",
  );

  const server = Bun.spawn([bin, "serve"], { cwd: dir, env, stdout: "ignore", stderr: "inherit" });
  let browser: Awaited<ReturnType<typeof chromium.launch>> | undefined;

  try {
    let ready = false;
    for (let i = 0; i < 80 && !ready; i++) {
      try {
        ready = (await fetch(base + "/admin/")).ok;
      } catch {}
      if (!ready) await new Promise((r) => setTimeout(r, 150));
    }
    assert(ready, "server did not become ready");

    browser = await chromium
      .launch({ executablePath: process.env.CHROMIUM || undefined, headless: true })
      .catch(() => chromium.launch({ headless: true, executablePath: "/usr/bin/google-chrome" }));

    const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
    page.setDefaultTimeout(15000);
    const pageErrors: string[] = [];
    page.on("pageerror", (err) => pageErrors.push(err.message));

    await page.goto(base + "/admin/");
    await page.fill('input[name="username"], input[type="text"]', "review");
    await page.fill('input[type="password"]', pwd);
    await page.click('button[type="submit"]');
    await page.waitForSelector(".content");

    if (!source) {
      const bytes = "Probe file " + randomUUID() + " end";
      const status = await page.evaluate(
        async ({ bytes, pwd }) => {
          const prefix = "/admin/api";
          const me = await (await fetch(prefix + "/auth/me")).json();
          const call = async (path: string, data?: unknown) => {
            const res = await fetch(
              prefix + path,
              data !== undefined
                ? {
                    method: "POST",
                    headers: {
                      "X-CSRF-Token": me.csrf,
                      ...(data instanceof FormData ? {} : { "Content-Type": "application/json" }),
                    },
                    body: data instanceof FormData ? data : JSON.stringify(data),
                  }
                : {},
            );
            const raw = await res.text();
            if (!res.ok) return { http: res.status, error: raw.slice(0, 200) };
            return JSON.parse(raw);
          };

          const doCSV = async (atomic: boolean) => {
            const f = new FormData();
            f.append(
              "file",
              new Blob([`id,name\nfirst${atomic},Test User\nsecond${atomic},\n`], {
                type: "text/csv",
              }),
              "contacts.csv",
            );
            if (atomic) f.append("atomic", "1");
            return call("/resources/sales/contacts/import.csv", f);
          };

          const contract = await call("/contract");
          const defaultImport = await doCSV(false);
          const atomicImport = await doCSV(true);

          const f = new FormData();
          f.append("file", new Blob([bytes], { type: "text/plain" }), "audit-note.txt");
          const upload = await call("/uploads", f);
          const uploadText = upload.url ? await (await fetch(upload.url)).text() : "";

          const bk = await call("/plugins/backups", {});
          const b = bk.name ? await call("/plugins/backups/" + bk.name) : null;
          const raw = JSON.stringify(b);

          await call("/auth/confirm", { password: pwd });
          const restore = bk.name ? await call("/plugins/backups/" + bk.name + "/restore", {}) : null;

          return {
            resources: (contract.resources || []).map((r: any) => r.key || r.name || r.collection),
            defaultImport,
            atomicImport,
            uploadUrl: upload.url,
            uploadOK: uploadText === bytes,
            backupName: bk.name,
            backup: {
              datasets: Object.keys(b?.datasets || {}),
              uploads: b?.panel?.uploads?.length ?? 0,
              filename: raw.includes("audit-note.txt"),
              content: raw.includes(bytes) || raw.includes(btoa(bytes)),
            },
            restore,
          };
        },
        { bytes, pwd },
      );

      assert(status.defaultImport.imported === 1 && status.defaultImport.failed === 1, `default CSV mismatch: ${JSON.stringify(status.defaultImport)}`);
      assert(status.atomicImport.atomic === true && status.atomicImport.imported === 0 && status.atomicImport.failed === 1, `atomic CSV mismatch: ${JSON.stringify(status.atomicImport)}`);
      assert(status.uploadOK === true, "uploaded file content mismatch");
      assert(status.backup.datasets.includes("sales"), `backup missing sales dataset: ${JSON.stringify(status.backup)}`);
      assert(status.backup.uploads === 1 && status.backup.filename && status.backup.content, `backup missing media upload: ${JSON.stringify(status.backup)}`);
      assert(status.restore?.ok === true, `same-install restore failed: ${JSON.stringify(status.restore)}`);

      for (const path of [
        "d/crm",
        "r/sales/deals",
        "r/sales/contacts",
        "r/sales/deals-board",
        "auth-constructor",
        "media",
        "roles",
        "profile",
        "settings",
      ]) {
        await page.goto(base + "/admin/" + path);
        await page.waitForSelector(".content");
        // The shell's .content exists before a lazy screen chunk renders.
        // Wait for the screen text instead of a fixed delay.
        await page.waitForFunction(() => {
          const el = document.querySelector(".content");
          return !!el && (el.textContent || "").trim().length > 0;
        });
        if (path === "d/crm") {
          // Dashboard widgets load after the shell text appears. Wait until the
          // deals count is rendered before asserting that production has no demo deals.
          await page.waitForFunction(() => {
            const el = document.querySelector(".content");
            const text = el?.textContent || "";
            return text.includes("Deals") && /\b0\b/.test(text);
          }, undefined, { timeout: 15000 }).catch(() => {});
        }
        const text = await page.locator(".content").innerText();
        assert(text.trim().length > 0 && !/Not found/i.test(text), `page /admin/${path} failed to render`);
        if (path === "d/crm") {
          assert(text.includes("Deals") && /\b0\b/.test(text), `expected 0 demo deals in production d/crm, got: ${text.slice(0, 120)}`);
        }
      }
      assert(pageErrors.length === 0, `uncaught JS errors on install 1: ${pageErrors.join("; ")}`);
      console.log("ok install 1 (production login, CSV, upload, v2 backup, 9 screens)");

      return {
        backupDir: join(dir, "backups"),
        backupName: status.backupName,
        uploadUrl: status.uploadUrl,
        uploadBytes: bytes,
        tempDir: dir,
      };
    }

    // Second fresh install: copy backup file into empty backups dir and restore.
    const backupFile = readdirSync(source.backupDir).find((f) => f === source.backupName) || readdirSync(source.backupDir)[0];
    assert(backupFile, "no backup file produced by install 1");
    mkdirSync(join(dir, "backups"), { recursive: true });
    copyFileSync(join(source.backupDir, backupFile), join(dir, "backups", backupFile));

    const result = await page.evaluate(
      async ({ name, pwd, uploadUrl, uploadBytes }) => {
        const prefix = "/admin/api";
        const me = await (await fetch(prefix + "/auth/me")).json();
        const call = async (path: string, data?: unknown) => {
          const res = await fetch(
            prefix + path,
            data !== undefined
              ? {
                  method: "POST",
                  headers: {
                    "X-CSRF-Token": me.csrf,
                    "Content-Type": "application/json",
                  },
                  body: JSON.stringify(data),
                }
              : {},
          );
          const raw = await res.text();
          if (!res.ok) return { http: res.status, error: raw.slice(0, 200) };
          return JSON.parse(raw);
        };

        await call("/auth/confirm", { password: pwd });
        const listing = await call("/plugins/backups");
        const restore = await call("/plugins/backups/" + name + "/restore", {});

        // Verify restored contact and uploaded media bytes on the second install.
        const contacts = await call("/resources/sales/contacts/records");
        const restoredUploadText = uploadUrl ? await (await fetch(uploadUrl)).text() : "";

        // Duplicate ID CSV: dryRun=1 and dryRun=0 with atomic=1 must agree.
        const f = new FormData();
        f.append(
          "file",
          new Blob(["id,name\nprobe,John\nprobe,Jane\n"], { type: "text/csv" }),
          "contacts.csv",
        );
        f.append("atomic", "1");
        const dup: Record<string, any> = {};
        for (const dry of ["1", "0"]) {
          f.set("dryRun", dry);
          const resp = await fetch(prefix + "/resources/sales/contacts/import.csv", {
            method: "POST",
            headers: { "X-CSRF-Token": me.csrf },
            body: f,
          });
          dup["dry" + dry] = await resp.json();
        }

        return {
          listingCount: listing.backups?.length ?? 0,
          restore,
          restoredContacts: contacts.records?.length ?? contacts.items?.length ?? contacts.rows?.length ?? 0,
          restoredUploadOK: restoredUploadText === uploadBytes,
          dup,
        };
      },
      { name: backupFile, pwd, uploadUrl: source.uploadUrl, uploadBytes: source.uploadBytes },
    );

    assert(result.listingCount >= 1, `fresh install did not discover copied backup: ${JSON.stringify(result)}`);
    assert(result.restore?.ok === true, `fresh install restore failed: ${JSON.stringify(result.restore)}`);
    assert(result.restoredContacts >= 1, `restored contacts missing on install 2: ${JSON.stringify(result)}`);
    assert(result.restoredUploadOK === true, "restored upload bytes mismatch on install 2");
    assert(
      result.dup.dry1.dryRun === true && result.dup.dry1.valid === 1 && result.dup.dry1.failed === 1 && result.dup.dry1.imported === 0,
      `duplicate ID dryRun=1 mismatch: ${JSON.stringify(result.dup.dry1)}`,
    );
    assert(
      result.dup.dry0.atomic === true && result.dup.dry0.failed === 1 && result.dup.dry0.imported === 0,
      `duplicate ID dryRun=0 mismatch: ${JSON.stringify(result.dup.dry0)}`,
    );
    assert(pageErrors.length === 0, `uncaught JS errors on install 2: ${pageErrors.join("; ")}`);
    console.log("ok install 2 (fresh-install backup discovery & restore, media bytes, duplicate-ID CSV parity)");
  } finally {
    if (browser) await browser.close();
    server.kill();
    await server.exited;
    if (source) {
      rmSync(source.tempDir, { recursive: true, force: true });
      rmSync(dir, { recursive: true, force: true });
    }
  }
}

try {
  const first = (await runInstall()) as FirstRunResult;
  await runInstall(first);
  console.log("AUDIT PROBE PASS");
} finally {
  rmSync(binDir, { recursive: true, force: true });
}
