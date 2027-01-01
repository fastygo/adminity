import assert from "node:assert/strict";
import type { Page } from "playwright";
import { api as request, eventually, sameSet, sorted } from "./strict-common.ts";

const api = (page: Page, method: string, path: string, body?: unknown) => request(page, "adminity", method, path, body);
const record = (v: any) => v?.record || v;
const groups: Record<string, string[]> = {
  General: ["title", "day", "moment", "choice", "contactId"],
  Details: ["active", "notes", "price", "currency", "count", "contactEmail", "website"],
  Items: ["items", "metadata"],
};

async function gridFields(page: Page): Promise<{ fields: string[]; columns: number; boxes: { x: number; y: number; width: number; field: string }[] }[]> {
  return await page.locator("form .form-grid").evaluateAll((grids) => grids.map((g) => ({
    fields: [...g.children].map((c) => {
      const control = c.querySelector('[id^="in-"], [data-repeater]');
      if (c.querySelector('button') && !c.querySelector('[id^="in-"]') && c.querySelector("label")?.getAttribute("for") === "in-items") return "items";
      return control?.id.startsWith("in-") ? control.id.slice(3) : control?.getAttribute("data-repeater") || "";
    }),
    columns: getComputedStyle(g).gridTemplateColumns.split(" ").filter(Boolean).length,
    boxes: [...g.children].map((c) => {
      const r = c.getBoundingClientRect();
      return { x: r.x, y: r.y, width: r.width, field: c.querySelector("label")?.getAttribute("for") || "" };
    }),
  })));
}

export async function adminityStructuredLayout(page: Page, base: string): Promise<string> {
  const contact = await api(page, "POST", "/resources/parity/contacts/records", { data: { name: "Layout contact" } });
  try {
    for (const [collection, mode] of [["parity_records", "sections"], ["parity_tabbed", "tabs"], ["parity_wizard", "wizard"]]) {
      await page.goto(base + "/admin/r/parity/" + collection + "/new");
      const form = page.locator("form.card");
      await form.locator("#in-title").waitFor();
      if (mode === "sections") {
        assert.deepEqual((await form.locator(":scope > .card-head h2").allInnerTexts()).map((s) => s.trim()), Object.keys(groups));
        const grids = await gridFields(page);
        assert.deepEqual(grids.map((g) => g.fields), [
          groups.General,
          groups.Details.filter((f) => f !== "notes"),
          groups.Items,
        ]);
        for (const g of grids) assert.equal(g.columns, 2);
        for (const [a, b] of [["in-title", "in-day"], ["in-moment", "in-choice"], ["in-currency", "in-count"], ["in-contactEmail", "in-website"]]) {
          const boxes = grids.flatMap((g) => g.boxes);
          const left = boxes.find((x) => x.field === a);
          const right = boxes.find((x) => x.field === b);
          assert.ok(left && right, "Missing column fields " + a + ", " + b);
          assert.ok(Math.abs(left.y - right.y) < 3, a + " and " + b + " must share a row");
          assert.ok(left.x + left.width <= right.x + 1, a + " and " + b + " overlap");
          assert.ok(Math.abs(left.width - right.width) < 3);
        }
        await form.locator("#in-choice").selectOption("beta");
        await form.locator("#in-notes").waitFor({ state: "visible" });
        assert.deepEqual((await gridFields(page))[1].fields, groups.Details);
        await form.locator("#in-choice").selectOption("alpha");
        await form.locator("#in-notes").waitFor({ state: "hidden" });
        await form.getByRole("button", { name: "Add item" }).click();
        await form.locator('[data-repeater="items"]').waitFor();
        assert.deepEqual((await gridFields(page))[2].fields, groups.Items);
        assert.equal(await form.locator('[data-repeater="items"]').count(), 1);
      } else {
        const nav = form.locator(":scope > .form-sections > button");
        const labels = (await nav.allInnerTexts()).map((s) => s.trim());
        assert.deepEqual(labels, Object.keys(groups).map((n, i) => mode === "wizard" ? (i + 1) + ". Step " + (i + 1) : n));
        await form.locator("#in-title").fill("Preserved between " + mode);
        let i = 0;
        for (const fields of Object.values(groups)) {
          if (mode === "wizard" && i > 0) await form.getByRole("button", { name: "Next", exact: true }).click();
          else await nav.nth(i).click();
          await eventually(mode + " group " + i, async () => {
            const grids = await gridFields(page);
            assert.deepEqual(grids.map((g) => g.fields), [fields.filter((f) => f !== "notes")]);
            assert.equal(grids[0].columns, 2);
            assert.ok((await nav.nth(i).getAttribute("class"))?.split(/\s+/).includes("primary"));
          });
          i++;
        }
        assert.equal(await form.getByRole("button", { name: "Cancel", exact: true }).isVisible(), true);
        if (mode === "wizard") {
          await form.getByRole("button", { name: "Back", exact: true }).click();
          assert.deepEqual((await gridFields(page)).map((g) => g.fields), [groups.Details.filter((f) => f !== "notes")]);
        }
        await nav.nth(0).click();
        assert.equal(await form.locator("#in-title").inputValue(), "Preserved between " + mode);
      }
    }
    return "Rendered form sections, tabs, and wizard steps with the expected fields in two-column grids; conditional Markdown and the repeater appeared in their own section.";
  } finally {
    await api(page, "DELETE", "/resources/parity/contacts/records/" + contact.id);
  }
}

export async function adminityRichFields(page: Page, base: string): Promise<string> {
  const created: string[] = [];
  const make = async (resource: string, data: Record<string, unknown>) => {
    const r = record(await api(page, "POST", "/resources/" + resource + "/records", { data }));
    assert.ok(r.id);
    created.push("/resources/" + resource + "/records/" + r.id);
    return created[created.length - 1];
  };
  try {
    const c1 = await make("parity/contacts", { name: "Rich contact one" });
    const c2 = await make("parity/contacts", { name: "Rich contact two" });
    const path = await make("parity/parity_records", { title: "Initial", choice: "alpha", active: false, contactId: c1.split("/").pop() });
    const initial = record(await api(page, "GET", path));
    const values: Record<string, any> = {
      title: "Updated rich record",
      day: "2027-02-28",
      moment: "2027-03-01T07:30",
      choice: "beta",
      active: true,
      notes: "## Parity heading\n\n**Bold** notes",
      price: 125.75,
      currency: "USD",
      count: 7,
      contactEmail: "parity@example.test",
      website: "https://example.test/parity",
      contactId: c2.split("/").pop(),
      items: [{ name: "First", quantity: 2 }, { name: "Second", quantity: 3 }],
      metadata: { source: "parity", enabled: true },
    };
    await api(page, "PATCH", path, { version: initial.version, data: values });
    const id = path.split("/").pop();
    await page.goto(base + "/admin/r/parity/parity_records/" + id + "/edit");
    await page.reload();
    await eventually("Reloaded rich fields", async () => {
      assert.equal(await page.locator("#in-title").inputValue(), values.title);
    });
    const saved = record(await api(page, "GET", path));
    for (const [k, v] of Object.entries(values)) assert.deepEqual(saved.data[k], v, "Saved field " + k);
    assert.equal(saved.data.contactId__label, "Rich contact two");
    assert.equal(saved.data.notes__html, "<h2>Parity heading</h2><p><strong>Bold</strong> notes</p>");

    for (const k of ["title", "day", "moment", "choice", "price", "currency", "count", "contactEmail", "website", "notes"]) {
      const input = page.locator("#in-" + k);
      assert.equal(await input.inputValue(), String(values[k]), "Reloaded input " + k);
    }
    assert.equal(await page.locator("#in-day").getAttribute("type"), "date");
    assert.equal(await page.locator("#in-moment").getAttribute("type"), "datetime-local");
    assert.equal(await page.locator("#in-contactId").inputValue(), "Rich contact two");
    assert.equal(await page.locator("#in-active").isChecked(), true);
    assert.deepEqual(JSON.parse(await page.locator("#in-metadata").inputValue()), values.metadata);
    const items = page.locator('[data-repeater="items"]');
    assert.equal(await items.count(), 2);
    for (let i = 0; i < 2; i++) {
      assert.deepEqual(await items.nth(i).locator("input").evaluateAll((es) => es.map((e) => (e as HTMLInputElement).value)), [values.items[i].name, String(values.items[i].quantity)]);
    }
    await page.getByRole("button", { name: "Preview", exact: true }).click();
    await eventually("Markdown preview", async () => {
      assert.equal(await page.locator("form .markdown h2").innerText(), "Parity heading");
      assert.equal(await page.locator("form .markdown strong").innerText(), "Bold");
    });

    // Save the opposite toggle value through the form itself.
    await page.locator("#in-active").uncheck();
    await page.locator('form button[type="submit"]').click();
    await eventually("Saved false toggle", async () => {
      assert.equal(record(await api(page, "GET", path)).data.active, false);
    });
    await page.waitForLoadState("networkidle");
    await page.goto(base + "/admin/r/parity/parity_records/" + id + "/edit");
    await page.locator("#in-active").waitFor();
    assert.equal(await page.locator("#in-active").isChecked(), false);
    const after = record(await api(page, "GET", path));
    for (const [k, v] of Object.entries(values)) assert.deepEqual(after.data[k], k === "active" ? false : v, "Form save preserved " + k);

    // CRM deal stages are changed through the workflow, and activities keep both relations.
    const deals = (await api(page, "GET", "/resources/sales/deals/records?limit=100")).records;
    const contacts = (await api(page, "GET", "/resources/sales/contacts/records?limit=100")).records;
    const dealPath = await make("sales/deals", {
      title: "Parity rich deal",
      amount: 100, currency: "EUR", contactId: contacts[0].id, lastActivityAt: "2027-01-10T08:00:00Z",
    });
    const before = record(await api(page, "GET", dealPath));
    await api(page, "PATCH", dealPath, { version: before.version, data: { amount: 12500, currency: "USD", contactId: contacts[1].id, lastActivityAt: "2027-01-15T10:30:00Z" } });
    const dealId = dealPath.split("/").pop();
    await api(page, "POST", "/modules/crm/sales/stage-transition", { recordId: dealId, toStage: "qualified" });
    const transitioned = record(await api(page, "GET", dealPath));
    await api(page, "PATCH", dealPath, { version: transitioned.version, data: { lastActivityAt: "2027-01-15T10:30:00Z" } });
    const activity = await make("sales/activities", { dealId, contactId: contacts[1].id, kind: "note", body: "**Rich activity** <script>alert(1)<\/script>", occurredAt: "2027-01-15T10:30:00Z" });
    await page.goto(base + "/admin/r/sales/deals/" + dealId + "/edit");
    await page.reload();
    await eventually("Reloaded CRM deal", async () => {
      assert.equal(await page.locator("#in-currency").inputValue(), "USD");
    });
    const deal = record(await api(page, "GET", dealPath)).data;
    assert.equal(deal.amount, 12500);
    assert.equal(deal.currency, "USD");
    assert.equal(deal.contactId, contacts[1].id);
    assert.equal(deal.stage, "qualified");
    assert.equal(deal.lastActivityAt, "2027-01-15T10:30:00Z");
    assert.ok(deals.length > 0);
    const act = record(await api(page, "GET", activity)).data;
    assert.equal(act.dealId, dealId);
    assert.equal(act.contactId, contacts[1].id);
    assert.equal(act.kind, "note");
    assert.equal(act.occurredAt, "2027-01-15T10:30:00Z");
    assert.equal(act.body, "**Rich activity** <script>alert(1)<\/script>");
    await page.goto(base + "/admin/r/sales/activities/" + activity.split("/").pop() + "/edit");
    await page.reload();
    await eventually("Reloaded CRM activity", async () => {
      assert.equal(await page.locator("#in-dealId").inputValue(), "Parity rich deal");
      assert.equal(await page.locator("#in-kind").inputValue(), "note");
      assert.equal(await page.locator("#in-body").inputValue(), act.body);
    });
    assert.equal(await page.locator("form script").count(), 0);
    return "Saved and reloaded date, datetime, select, workflow state, relations, toggle, money, number, email, URL, Markdown with safe preview, repeater, and JSON values.";
  } finally {
    // Remove the dependent activity first; remaining records are created after their references.
    const order = [...created].reverse();
    for (const p of order) await api(page, "DELETE", p);
  }
}

async function allRecords(page: Page, resource: string, tab = ""): Promise<{ records: any[]; first: any }> {
  const records: any[] = [];
  let cursor = "";
  let first: any;
  do {
    const q = new URLSearchParams({ limit: "100" });
    if (tab) q.set("tab", tab);
    if (cursor) q.set("cursor", cursor);
    const d = await api(page, "GET", "/resources/" + resource + "/records?" + q.toString());
    assert.ok(Array.isArray(d.records));
    first ??= d;
    records.push(...d.records);
    cursor = d.hasMore ? String(d.nextCursor || "") : "";
    if (d.hasMore) assert.ok(cursor, "Missing pagination cursor");
  } while (cursor);
  assert.equal(records.length, first.total, "List total mismatch for " + resource);
  return { records, first };
}

export async function adminityListTabs(page: Page, base: string): Promise<string> {
  const resource = "sales/activities";
  const created: string[] = [];
  const deals = (await allRecords(page, "sales/deals")).records;
  const deal = record(await api(page, "POST", "/resources/sales/deals/records", {
    data: { title: "Parity tab deal", lastActivityAt: "2027-01-15T10:30:00Z" },
  }));
  try {
    const baseline = (await allRecords(page, resource)).records;
    for (const kind of ["call", "email", "parity-custom"]) {
      const r = record(await api(page, "POST", "/resources/" + resource + "/records", {
        data: { dealId: deals[0].id, kind, body: "Parity tab " + kind, occurredAt: "2027-01-15T10:30:00Z" },
      }));
      created.push("/resources/" + resource + "/records/" + r.id);
    }

    const verify = async (res: string, expectedAll: { id: string; value: string }[], field: string) => {
      const all = await allRecords(page, res);
      assert.equal(all.first.resource.tabField, field);
      sameSet(all.records.map((r) => r.id), expectedAll.map((r) => r.id), "All " + res);
      const keys = Array.from(new Set(expectedAll.map((r) => r.value)));
      sameSet(all.first.tabs.map((t: any) => t.value), ["", ...keys], "Tabs of " + res);
      assert.equal(all.first.tabs.find((t: any) => t.value === "").count, expectedAll.length);
      for (const key of keys) {
        const expected = expectedAll.filter((r) => r.value === key).map((r) => r.id);
        const got = await allRecords(page, res, key);
        sameSet(got.records.map((r) => r.id), expected, "Rows for " + res + " tab " + key);
        assert.equal(all.first.tabs.find((t: any) => t.value === key).count, expected.length);
        for (const r of got.records) assert.equal(r.data[field], key);
      }
      const missing = await allRecords(page, res, "parity-no-such-tab");
      assert.deepEqual(missing.records, []);
    };
    const expectedActivities = [
      ...baseline.map((r) => ({ id: r.id, value: String(r.data.kind) })),
      ...["call", "email", "parity-custom"].map((value, i) => ({ id: created[i].split("/").pop()!, value })),
    ];
    await verify(resource, expectedActivities, "kind");

    const transition = await api(page, "POST", "/modules/crm/sales/stage-transition", { recordId: deal.id, toStage: "lost" });
    void transition;
    const expectedDeals = [
      ...deals.map((r) => ({ id: r.id, value: String(r.data.status) })),
      { id: deal.id, value: "lost" },
    ];
    await verify("sales/deals", expectedDeals, "status");

    const verifyUI = async () => {
      await page.goto(base + "/admin/r/sales/activities");
      await page.getByRole("tab").first().waitFor();
      await page.locator(".content select").filter({ has: page.locator('option[value="96"]') }).selectOption("96");
      const keys = ["", ...Array.from(new Set(expectedActivities.map((r) => r.value)))];
      for (const key of keys) {
        const label = (key || "All").replace(/[^a-zA-Z0-9_-]/g, ".");
        const tab = page.getByRole("tab").filter({ hasText: new RegExp("^" + label + "\\s*\\d+$") });
        await tab.click();
        const expected = expectedActivities.filter((r) => !key || r.value === key).map((r) => r.id);
        await eventually("Rendered activities tab " + (key || "All"), async () => {
          assert.equal(await tab.getAttribute("aria-selected"), "true");
          assert.equal((await tab.locator(".badge").innerText()).trim(), String(expected.length));
          const ids = await page.locator("table tbody tr").evaluateAll((rows) => rows.filter((r) => r.checkVisibility()).map((r) => {
            const a = r.querySelector('a[href*="/admin/r/sales/activities/"]');
            return a ? a.getAttribute("href")!.split("/admin/r/sales/activities/")[1] : "";
          }));
          assert.deepEqual(sorted(ids), sorted(expected));
        });
      }
    };
    await verifyUI();
    const changed = record(await api(page, "GET", created[2]));
    await api(page, "PATCH", created[2], { version: changed.version, data: { kind: "meeting" } });
    expectedActivities[expectedActivities.length - 1].value = "meeting";
    await verify(resource, expectedActivities, "kind");
    await verifyUI();
    return "All activity and deal tabs returned exactly the rows matching their filters, with correct counts in the API and rendered list; changing a fixture moved it to the corresponding tab.";
  } finally {
    for (const p of created.reverse()) await api(page, "DELETE", p);
    await api(page, "DELETE", "/resources/sales/deals/records/" + deal.id);
  }
}

export async function adminityHealth(page: Page, base: string, development = true): Promise<string> {
  const body = await api(page, "GET", "/plugins/health");
  assert.ok(Array.isArray(body.checks));
  const expected: Record<string, { status: string; detail: RegExp }> = {
    Database: { status: "ok", detail: /^Datasets readable$/ },
    "Panel store": { status: "ok", detail: /^Sessions, trash and roles$/ },
    Disk: { status: "ok", detail: /^Data directory writable$/ },
    "Production settings": development
      ? { status: "warn", detail: /^development mode: test login enabled$/ }
      : { status: "ok", detail: /^production mode: test login disabled$/ },
    Cache: { status: "ok", detail: /^In-memory cache healthy$/ },
    Queue: { status: "ok", detail: /^\d+ pending, \d+ running, \d+ delayed$/ },
    Scheduler: { status: "ok", detail: /^(No scheduled tasks recorded yet|Last run .+)$/ },
  };
  assert.deepEqual(body.checks.map((c: any) => [c.name, c.status]).sort(), Object.entries(expected).map(([n, e]) => [n, e.status]).sort());
  for (const c of body.checks) assert.match(c.detail, expected[c.name].detail, "Health detail for " + c.name);
  assert.match(String(body.go), /^go\d/);
  await page.goto(base + "/admin/p/health");
  await page.locator(".check-row").first().waitFor();
  await eventually("Rendered AdminitY health", async () => {
    const rows = await page.locator(".checks .check-row").evaluateAll((rs) => rs.filter((r) => r.checkVisibility()).map((r) => ({
      name: r.querySelector("strong")?.textContent?.trim() || "",
      status: [...(r.querySelector(".dot")?.classList || [])].filter((c) => c !== "dot").join(" "),
      detail: r.querySelector(".muted")?.textContent?.trim() || "",
    })));
    sameSet(rows.map((r) => r.name), Object.keys(expected), "Rendered health checks");
    for (const r of rows) {
      assert.equal(r.status, expected[r.name].status, "Rendered status for " + r.name);
      assert.match(r.detail, expected[r.name].detail, "Rendered detail for " + r.name);
    }
  });
  return "Health API and page listed seven checks with matching statuses and details.";
}
