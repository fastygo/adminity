import assert from "node:assert/strict";
import type { Page } from "playwright";

export async function api(page: Page, app: "adminity" | "tungsten", method: string, path: string, body?: unknown): Promise<any> {
  const r = await page.evaluate(async ({ app, method, path, body }) => {
    const headers: Record<string, string> = { Accept: "application/json" };
    if (body !== undefined) headers["Content-Type"] = "application/json";
    if (app === "tungsten") {
      headers["X-Requested-With"] = "XMLHttpRequest";
      const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
      if (m) headers["X-XSRF-TOKEN"] = decodeURIComponent(m[1]);
    } else if (method !== "GET") {
      const me = await (await fetch("/admin/api/auth/me")).json();
      headers["X-CSRF-Token"] = me.csrf;
    }
    const url = path.startsWith("/admin/") ? path : "/admin/api" + path;
    const res = await fetch(url, { method, headers, cache: "no-store", body: body === undefined ? undefined : JSON.stringify(body) });
    const text = await res.text();
    let data: any = null;
    try { data = text ? JSON.parse(text) : null; } catch { data = text; }
    return { status: res.status, ok: res.ok, data };
  }, { app, method, path, body });
  if (!r.ok) throw new Error(method + " " + path + " returned HTTP " + r.status + ": " + JSON.stringify(r.data));
  return r.data;
}

export async function eventually(label: string, check: () => Promise<void>, timeoutMs = 12000): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  let last: unknown;
  do {
    try {
      await check();
      return;
    } catch (e) {
      last = e;
    }
    await new Promise((r) => setTimeout(r, 200));
  } while (Date.now() < deadline);
  throw new Error(label + ": " + (last instanceof Error ? last.message : String(last)));
}

export function sorted(values: unknown[]): string[] {
  return values.map(String).sort();
}

export function sameSet(actual: unknown[], expected: unknown[], label: string): void {
  assert.deepEqual(sorted(actual), sorted(expected), label);
}

export function decoded(value: unknown): any {
  return typeof value === "string" ? JSON.parse(value) : value;
}

export async function tableRows(page: Page): Promise<string[][]> {
  return await page.evaluate(() =>
    [...document.querySelectorAll("table tbody tr")]
      .filter((r) => r.checkVisibility())
      .map((r) => [...r.querySelectorAll("td")].map((c) => (c as HTMLElement).innerText.trim())),
  );
}

export async function visibleIds(page: Page, selector: string): Promise<string[]> {
  return await page.evaluate((s) =>
    [...document.querySelectorAll(s)].filter((e) => e.checkVisibility()).map((e) => e.id), String(selector));
}

export async function uploadPngTungsten(page: Page, resource: string, field: string): Promise<any> {
  const result = await page.evaluate(async ({ resource, field }) => {
    const png = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=";
    const fd = new FormData();
    fd.append("file", new Blob([Uint8Array.from(atob(png), (c) => c.charCodeAt(0))], { type: "image/png" }), "parity-" + field + ".png");
    const m = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);
    const res = await fetch("/admin/api/upload?resource=" + resource + "&field=" + field, {
      method: "POST",
      headers: { "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": m ? decodeURIComponent(m[1]) : "" },
      body: fd,
    });
    return { status: res.status, ok: res.ok, body: await res.json() };
  }, { resource, field });
  assert.ok(result.ok, "Upload " + resource + "." + field + " failed: " + JSON.stringify(result));
  return result.body;
}
