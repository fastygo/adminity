// Upgrade test: installs previous released AdminitY version (9b54056), creates a user,
// contact, deal, and attachment, stops it, upgrades the binary to current main on the same
// data directory, and verifies data, login, and write operations remain intact.
import assert from "node:assert/strict";
import { mkdtempSync, rmSync } from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dir, "..");
const prevRef = process.env.ADMINITY_UPGRADE_FROM || "9b54056";
const tmp = mkdtempSync(join(tmpdir(), "adminity-upgrade-"));
const prevSrc = join(tmp, "prev-src");
const dataDir = join(tmp, "data");
const prevBin = join(tmp, "adminity-prev");
const currBin = join(tmp, "adminity-curr");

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

function runSync(cmd: string[], cwd: string, env: Record<string, string>) {
  const r = Bun.spawnSync(cmd, { cwd, env, stdout: "inherit", stderr: "inherit" });
  if (r.exitCode !== 0) throw new Error(`command failed (${r.exitCode}): ${cmd.join(" ")}`);
}

async function waitReady(base: string) {
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(base + "/admin/api/auth/me");
      if (r.status === 200 || r.status === 401) return;
    } catch {}
    await Bun.sleep(150);
  }
  throw new Error("server did not become ready at " + base);
}

async function apiLogin(base: string, username: string, password: string): Promise<{ cookie: string; csrf: string }> {
  const loginRes = await fetch(base + "/admin/api/auth/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username, password }),
  });
  assert.equal(loginRes.status, 200, "login failed: " + (await loginRes.text()));
  const rawSetCookie = loginRes.headers.get("set-cookie") || "";
  const cookie = rawSetCookie.split(";")[0];
  assert(cookie.includes("="), "missing session cookie");
  const meRes = await fetch(base + "/admin/api/auth/me", { headers: { Cookie: cookie } });
  assert.equal(meRes.status, 200, "auth/me failed");
  const me = (await meRes.json()) as { csrf: string };
  return { cookie, csrf: me.csrf };
}

const baseEnv: Record<string, string> = {
  ...(process.env as Record<string, string>),
  ADMINITY_DATA: dataDir,
  ADMINITY_ENV: "production",
  ADMINITY_DEMO: "0",
  ADMINITY_PATH: "/admin",
};

const userPass = "UpgradePass!2027";
const uploadText = "Legacy attachment bytes from " + prevRef;

try {
  // 1. Extract previous release source via git archive and build it.
  runSync(["mkdir", "-p", prevSrc], root, baseEnv);
  const arch = Bun.spawnSync(["sh", "-c", `git archive ${prevRef} | tar -x -C "${prevSrc}"`], {
    cwd: root,
    stdout: "inherit",
    stderr: "inherit",
  });
  if (arch.exitCode !== 0) throw new Error(`git archive ${prevRef} failed`);

  runSync(["go", "build", "-buildvcs=false", "-o", prevBin, "./cmd/adminity"], prevSrc, baseEnv);
  runSync(["go", "build", "-buildvcs=false", "-o", currBin, "./cmd/adminity"], root, baseEnv);

  // 2. Install & seed data using the PREVIOUS binary.
  const port1 = await freePort();
  const base1 = `http://127.0.0.1:${port1}`;
  const env1 = { ...baseEnv, SERVER_HOST: "127.0.0.1", SERVER_PORT: String(port1), APP_URL: base1 };
  runSync([prevBin, "adminity:install"], prevSrc, env1);
  runSync(
    [prevBin, "adminity:make-user", "--email", "upgrade@example.test", "--username", "upgrade", "--password", userPass, "--role", "admin"],
    prevSrc,
    env1,
  );

  const srv1 = Bun.spawn([prevBin, "serve"], { cwd: prevSrc, env: env1, stdout: "ignore", stderr: "inherit" });
  let contactId = "";
  let dealId = "";
  let uploadUrl = "";
  try {
    await waitReady(base1);
    const { cookie, csrf } = await apiLogin(base1, "upgrade", userPass);

    const cRes = await fetch(base1 + "/admin/api/resources/sales/contacts/records", {
      method: "POST",
      headers: { "Content-Type": "application/json", Cookie: cookie, "X-CSRF-Token": csrf },
      body: JSON.stringify({ data: { name: "Legacy Contact", email: "legacy@example.test" } }),
    });
    const cRaw = await cRes.text();
    assert(cRes.ok, "create legacy contact failed: " + cRaw);
    contactId = (JSON.parse(cRaw) as { id: string }).id;

    const dRes = await fetch(base1 + "/admin/api/resources/sales/deals/records", {
      method: "POST",
      headers: { "Content-Type": "application/json", Cookie: cookie, "X-CSRF-Token": csrf },
      body: JSON.stringify({
        data: {
          title: "Legacy Deal",
          contactId,
          amount: 19500,
          currency: "USD",
          lastActivityAt: "2027-01-01T10:00:00Z",
        },
      }),
    });
    const dRaw = await dRes.text();
    assert(dRes.ok, "create legacy deal failed: " + dRaw);
    dealId = (JSON.parse(dRaw) as { id: string }).id;

    const f = new FormData();
    f.append("file", new Blob([uploadText], { type: "text/plain" }), "legacy-upload.txt");
    const uRes = await fetch(base1 + "/admin/api/uploads", {
      method: "POST",
      headers: { Cookie: cookie, "X-CSRF-Token": csrf },
      body: f,
    });
    const uRaw = await uRes.text();
    assert(uRes.ok, "legacy upload failed: " + uRaw);
    uploadUrl = (JSON.parse(uRaw) as { url: string }).url;
    console.log(`ok seeded previous version (${prevRef}): contact=${contactId}, deal=${dealId}`);
  } finally {
    srv1.kill();
    await srv1.exited;
  }

  // 3. Start CURRENT main binary on the EXACT SAME data directory.
  const port2 = await freePort();
  const base2 = `http://127.0.0.1:${port2}`;
  const env2 = { ...baseEnv, SERVER_HOST: "127.0.0.1", SERVER_PORT: String(port2), APP_URL: base2 };
  const srv2 = Bun.spawn([currBin, "serve"], { cwd: root, env: env2, stdout: "ignore", stderr: "inherit" });
  try {
    await waitReady(base2);
    const { cookie, csrf } = await apiLogin(base2, "upgrade", userPass);

    const cGet = await fetch(base2 + "/admin/api/resources/sales/contacts/records/" + contactId, {
      headers: { Cookie: cookie },
    });
    assert.equal(cGet.status, 200, "legacy contact missing after upgrade");
    const cBody = await cGet.text();
    assert(cBody.includes("Legacy Contact"), "legacy contact payload mismatch: " + cBody);

    const dGet = await fetch(base2 + "/admin/api/resources/sales/deals/records/" + dealId, {
      headers: { Cookie: cookie },
    });
    assert.equal(dGet.status, 200, "legacy deal missing after upgrade");
    const dBody = await dGet.text();
    assert(dBody.includes("Legacy Deal") && dBody.includes(contactId), "legacy deal relation mismatch: " + dBody);

    const uGet = await fetch(base2 + uploadUrl, { headers: { Cookie: cookie } });
    assert.equal(uGet.status, 200, "legacy upload missing after upgrade");
    assert.equal(await uGet.text(), uploadText, "legacy upload bytes mismatch after upgrade");

    // Verify writes work on the upgraded installation.
    const cNew = await fetch(base2 + "/admin/api/resources/sales/contacts/records", {
      method: "POST",
      headers: { "Content-Type": "application/json", Cookie: cookie, "X-CSRF-Token": csrf },
      body: JSON.stringify({ data: { name: "Post-Upgrade Contact", email: "post@example.test" } }),
    });
    const cNewRaw = await cNew.text();
    assert(cNew.ok, "post-upgrade create contact failed: " + cNewRaw);
    console.log("OK: upgrade from " + prevRef + " to main preserved user, contact, deal, attachment, and writes.");
  } finally {
    srv2.kill();
    await srv2.exited;
  }
} finally {
  rmSync(tmp, { recursive: true, force: true });
}
