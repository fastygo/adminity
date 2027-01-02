import assert from "node:assert/strict";
import { Database } from "bun:sqlite";
import { join } from "node:path";
import { readFileSync, writeFileSync } from "node:fs";
import type { Page } from "playwright";
import { api as request, decoded, eventually, sameSet, sorted, tableRows, uploadPngTungsten } from "./strict-common.ts";

const api = (page: Page, method: string, path: string, body?: unknown) => request(page, "tungsten", method, path, body);
const el = (id: string) => '[id="' + id + '"]';

async function sessionReady(page: Page): Promise<void> {
  await page.waitForLoadState("networkidle");
}

export async function tungstenStructuredLayout(page: Page, base: string): Promise<string> {
  await page.goto(base + "/admin/r/companies/create");
  await page.getByRole("tab", { name: "General", exact: true }).waitFor();
  const expected = [
    { tab: "General", sections: [{ title: "", cols: 2, fields: ["name", "slug", "category_id", "published"] }] },
    { tab: "Contact and media", sections: [
      { title: "Public details", cols: 2, fields: ["phone", "price_level", "logo", "photos"] },
      { title: "Branches", cols: 2, fields: ["branches"] },
    ] },
    { tab: "Service", sections: [
      { title: "Delivery and staff", cols: 3, fields: ["delivery", "employees"] },
      { title: "Orders", cols: 3, fields: ["min_order", "opens_at", "payments"] },
      { title: "Opening hours", cols: 2, fields: ["hours"] },
    ] },
    { tab: "Marketing", sections: [{ title: "", cols: 2, fields: ["amenities", "tags", "description", "campaign"] }] },
  ];
  const form = page.locator("form").filter({ has: page.locator('[role="tablist"]') });
  assert.equal(await form.count(), 1);
  assert.deepEqual((await form.locator('[role="tab"][aria-controls^="form-group-"]').allInnerTexts()).map((s) => s.trim()), expected.map((e) => e.tab));

  const read = async (active: number) => {
    const dom = await form.evaluate((f, active) => {
      const tabs = [...f.querySelectorAll('[role="tablist"] > [role="tab"]')].filter((t) => (t.getAttribute("aria-controls") || "").startsWith("form-group-"));
      return tabs.map((t, i) => {
        const panel = document.getElementById(t.getAttribute("aria-controls") || "");
        if (!panel) throw new Error("Tab has no panel: " + t.textContent);
        return {
          selected: t.getAttribute("aria-selected"),
          role: panel.getAttribute("role"),
          labelledBy: panel.getAttribute("aria-labelledby") === t.id,
          visible: panel.checkVisibility(),
          sections: i === active ? [...panel.querySelectorAll(":scope > section")].map((s) => {
            const grids = [...s.children].filter((c) => getComputedStyle(c).display === "grid") as HTMLElement[];
            const grid = grids[0];
            const cols = grid ? getComputedStyle(grid).gridTemplateColumns.split(" ").filter(Boolean).map(parseFloat) : [];
            return {
              title: s.querySelector(":scope > header > h2")?.textContent?.trim() || "",
              columns: cols.length,
              cells: grid ? [...grid.children].map((c) => {
                const r = c.getBoundingClientRect();
                return {
                  fields: [...c.querySelectorAll("[id]")].map((e) => e.id)
                    .filter((id) => id.startsWith("field-") && !id.endsWith("-help") && !id.includes("."))
                    .map((id) => id.slice(6)),
                  x: r.x, y: r.y, width: r.width, visible: c.checkVisibility(),
                };
              }) : [],
              gridX: grid ? grid.getBoundingClientRect().x + parseFloat(getComputedStyle(grid).paddingLeft) + parseFloat(getComputedStyle(grid).borderLeftWidth) : 0,
              gridWidth: grid?.getBoundingClientRect().width ?? 0,
              colWidths: cols,
              gap: grid ? parseFloat(getComputedStyle(grid).columnGap) || 0 : 0,
            };
          }) : [],
        };
      });
    }, active);
    assert.equal(dom.length, expected.length);
    for (let i = 0; i < dom.length; i++) {
      assert.equal(dom[i].selected, String(i === active));
      assert.equal(dom[i].role, "tabpanel");
      assert.ok(dom[i].labelledBy, "Panel is not labelled by its tab");
      assert.equal(dom[i].visible, i === active, "Unexpected visibility of tab " + expected[i].tab);
    }
    return dom[active].sections;
  };

  for (let i = 0; i < expected.length; i++) {
    await form.getByRole("tab", { name: expected[i].tab, exact: true }).click();
    const sections = await read(i);
    const want = expected[i].sections;
    assert.deepEqual(sections.map((s) => ({
      title: s.title,
      cols: s.columns,
      fields: s.cells.flatMap((c) => c.fields),
    })), want.map((s) => ({ title: s.title, cols: s.cols, fields: s.fields })), "Rendered layout of " + expected[i].tab);
    for (const s of sections) {
      for (const c of s.cells) assert.ok(c.visible, "Hidden field in active section");
      for (const c of s.cells) {
        const column = s.colWidths.findIndex((_, idx) => {
          const x = s.gridX + s.colWidths.slice(0, idx).reduce((a, b) => a + b + s.gap, 0);
          return Math.abs(c.x - x) < 3;
        });
        assert.ok(column >= 0, "Field is not aligned with a grid column: " + JSON.stringify(c));
      }
    }
  }

  // Half-width fields share a row; the three-column section places three fields side by side.
  await form.getByRole("tab", { name: "Contact and media", exact: true }).click();
  const box = async (id: string) => {
    const b = await form.locator("section > div > div").filter({ has: page.locator(el("field-" + id)) }).first().boundingBox();
    assert.ok(b, "Missing layout cell for " + id);
    return b;
  };
  const phone = await box("phone"), price = await box("price_level"), name = await box("name").catch(() => null);
  assert.equal(name, null, "Inactive General tab should hide company name");
  assert.ok(Math.abs(phone.y - price.y) < 3, "Phone and price level must share a row");
  assert.ok(phone.x + phone.width <= price.x + 1, "Phone and price level columns overlap");
  assert.ok(Math.abs(phone.width - price.width) < 3);

  await form.getByRole("button", { name: "Add branch" }).click();
  const branchSection = form.locator("section").filter({ has: page.getByRole("heading", { name: "Branches", exact: true }) });
  await branchSection.locator(el("field-branches.0.name")).fill("Layout branch");
  assert.equal(await branchSection.locator(el("field-branches.0.name")).inputValue(), "Layout branch");
  assert.equal(await branchSection.locator(el("field-branches.0.city")).count(), 1);

  await form.getByRole("tab", { name: "Service", exact: true }).click();
  const orders = await Promise.all(["min_order", "opens_at", "payments"].map(box));
  for (let i = 1; i < orders.length; i++) {
    assert.ok(Math.abs(orders[0].y - orders[i].y) < 3, "Orders fields must share one row");
    assert.ok(orders[i - 1].x + orders[i - 1].width <= orders[i].x + 1, "Orders columns overlap");
  }
  assert.equal(await form.locator(el("field-delivery_km")).isVisible(), false);
  await form.locator(el("field-delivery")).click();
  await form.locator(el("field-delivery_km")).waitFor({ state: "visible" });
  assert.equal(await form.locator("section").filter({ has: page.getByRole("heading", { name: "Delivery and staff", exact: true }) }).locator(el("field-delivery_km")).count(), 1);
  assert.equal(await form.locator(el("field-delivery_km")).isVisible(), true);
  await form.locator(el("field-delivery")).click();
  await form.locator(el("field-delivery_km")).waitFor({ state: "hidden" });

  await form.getByRole("tab", { name: "Contact and media", exact: true }).click();
  assert.equal(await form.locator(el("field-branches.0.name")).inputValue(), "Layout branch");

  // The Users resource renders a wizard rather than tabs.
  await page.goto(base + "/admin/r/users/create");
  const userForm = page.locator("form").filter({ has: page.locator(el("field-name")) });
  await userForm.locator(el("field-name")).waitFor();
  assert.equal(await userForm.locator(el("field-email")).isVisible(), true);
  assert.equal(await userForm.locator('[id="field-role"]').isVisible().catch(() => false), false);
  const steps = userForm.locator("ol > li");
  assert.deepEqual((await steps.allInnerTexts()).map((s) => s.replace(/\s+/g, "").replace(/^\d/, "")), ["Account", "Permissions"]);
  assert.equal(await steps.nth(0).getAttribute("aria-current"), "step");

  return "Rendered four company form tabs with their own sections, two- and three-column grids, a repeater, conditional delivery field, and the Users wizard.";
}

async function assertValue(page: Page, id: string, value: string): Promise<void> {
  await eventually("Reloaded " + id, async () => {
    assert.equal(await page.locator(el("field-" + id)).inputValue(), value);
  });
}

export async function tungstenRichFields(page: Page, base: string, workDir: string): Promise<string> {
  await sessionReady(page);
  const db = new Database(join(workDir, "database.sqlite"));
  db.exec("PRAGMA busy_timeout = 10000");
  db.run("CREATE TABLE IF NOT EXISTS parity_dates (id integer primary key autoincrement not null, name varchar not null, day date null, moment datetime null)");
  const suffix = String(Date.now());
  let companyId: any;
  let categoryId: any;
  let dateId: any;
  let amenityIds: any[] = [];
  try {
    const c1 = await api(page, "POST", "/r/categories", { name: "Parity category A " + suffix, color: "#112233" });
    categoryId = (c1.data || c1).id;
    const c2 = await api(page, "POST", "/r/categories", { name: "Parity category B " + suffix, color: "#445566" });
    const secondCategory = (c2.data || c2).id;
    try {
      for (const n of [1, 2, 3]) {
        const a = await api(page, "POST", "/r/amenities", { name: "Parity amenity " + n + " " + suffix });
        amenityIds.push(Number((a.data || a).id));
      }
      const tenant = (await api(page, "GET", "/schema")).tenant?.id || "Amsterdam";
      const initial = {
        name: "Parity rich " + suffix,
        slug: "parity-rich-" + suffix,
        category_id: categoryId,
        city: tenant,
        phone: "+44 20 555 0181",
        published: false,
        delivery: false,
      };
      const created = await api(page, "POST", "/r/companies", initial);
      companyId = (created.data || created).id;
      assert.ok(companyId);

      const logo = await uploadPngTungsten(page, "companies", "logo");
      const photo = await uploadPngTungsten(page, "companies", "photos");
      const secondPhoto = await uploadPngTungsten(page, "companies", "photos");
      const values: Record<string, any> = {
        slug: "parity-rich-updated-" + suffix,
        category_id: secondCategory,
        price_level: "$$",
        published: true,
        delivery: true,
        delivery_km: 12,
        employees: 23,
        min_order: 2575,
        opens_at: "10:15",
        payments: ["cash", "invoice"],
        hours: [{ key: "Monday", value: "09:00-17:00" }, { key: "Tuesday", value: "Closed" }],
        branches: [
          { name: "Central", city: "Paris", phone: "+33 1 555 0142", sunday: true },
          { name: "North", city: "Berlin", phone: "+49 30 555 0143", sunday: false },
        ],
        amenities: amenityIds.slice(1),
        tags: "parity, terrace",
        description: "## Parity heading\n\n**Bold** description",
        campaign: "<p>Special <strong>offer</strong> <em>today</em></p>",
        logo: logo.path,
        photos: [photo.path, secondPhoto.path],
      };
      const jsonFields = new Set(["payments", "hours", "branches", "photos"]);
      const patch = async (resource: string, id: any, data: Record<string, any>) => {
        for (const [k, v] of Object.entries(data)) {
          await api(page, "PATCH", "/r/" + resource + "/" + id + "?only=" + encodeURIComponent(k), { [k]: v });
        }
      };
      // Delivery must be enabled before its dependent field is written.
      await patch("companies", companyId, values);
      await patch("categories", secondCategory, { color: "#123456" });

      const d = await api(page, "POST", "/r/parity-dates", { name: "Parity dates " + suffix, day: "2027-01-10", moment: "2027-01-10T08:00:00Z" });
      dateId = (d.data || d).id;
      const dateBefore = (await api(page, "GET", "/r/parity-dates/" + dateId)).data;
      assert.equal(dateBefore.day, "2027-01-10");
      assert.equal(new Date(dateBefore.moment).toISOString(), "2027-01-10T08:00:00.000Z");
      await patch("parity-dates", dateId, { day: "2027-02-28", moment: "2027-03-01T10:30:00+03:00" });

      const verifyCompany = async () => {
        const data = (await api(page, "GET", "/r/companies/" + companyId)).data;
        for (const [k, want] of Object.entries(values)) {
          const got = jsonFields.has(k) ? decoded(data[k]) : data[k];
          if (k === "amenities") sameSet(got, want, "Saved amenities");
          else assert.deepEqual(got, want, "Saved company field " + k);
        }
        assert.equal(data.name, initial.name);
        assert.equal((db.query("SELECT city FROM companies WHERE id = ?").get(companyId) as any).city, tenant);
        assert.equal(data.phone, initial.phone);
      };
      await page.goto(base + "/admin/r/companies/" + companyId + "/edit");
      await page.reload();
      await page.locator(el("field-name")).waitFor();
      await verifyCompany();

      await assertValue(page, "slug", values.slug);
      await eventually("Reloaded category", async () => {
        assert.equal((await page.locator(el("field-category_id")).innerText()).trim(), "Parity category B " + suffix);
      });
      assert.equal(await page.locator(el("field-published")).getAttribute("aria-checked"), "true");

      await page.getByRole("tab", { name: "Contact and media", exact: true }).click();
      const radios = page.locator(el("field-price_level")).locator('input[type="radio"]');
      assert.deepEqual(await radios.evaluateAll((rs) => rs.filter((r) => (r as HTMLInputElement).checked).map((r) => (r as HTMLInputElement).value)), ["$$"]);
      for (let i = 0; i < values.branches.length; i++) {
        await assertValue(page, "branches." + i + ".name", values.branches[i].name);
        await assertValue(page, "branches." + i + ".city", values.branches[i].city);
        assert.equal(await page.locator(el("field-branches." + i + ".sunday")).getAttribute("aria-checked"), String(values.branches[i].sunday));
      }

      await page.getByRole("tab", { name: "Service", exact: true }).click();
      assert.equal(await page.locator(el("field-delivery")).getAttribute("aria-checked"), "true");
      await assertValue(page, "delivery_km", "12");
      await assertValue(page, "employees", "23");
      await assertValue(page, "min_order", "25.75");
      await assertValue(page, "opens_at", "10:15");
      assert.deepEqual(
        (await page.locator(el("field-payments")).locator('input[type="checkbox"]').evaluateAll((rs) => rs.filter((r) => (r as HTMLInputElement).checked).map((r) => (r as HTMLInputElement).value))).sort(),
        ["cash", "invoice"],
      );

      await page.getByRole("tab", { name: "Marketing", exact: true }).click();
      await assertValue(page, "description", values.description);
      assert.match(await page.locator(el("field-campaign")).innerHTML(), /<strong>offer<\/strong>/);
      const marketing = await page.getByRole("tabpanel").filter({ has: page.locator(el("field-description")) }).innerText();
      assert.ok(marketing.includes("Parity amenity 2 " + suffix), "Reloaded amenities do not show the second amenity");
      assert.ok(marketing.includes("Parity amenity 3 " + suffix), "Reloaded amenities do not show the third amenity");
      assert.ok(!marketing.includes("Parity amenity 1 " + suffix), "Reloaded amenities show an unselected amenity");
      assert.ok(marketing.includes("terrace"), "Reloaded tags are missing");

      const category = (await api(page, "GET", "/r/categories/" + secondCategory)).data;
      assert.equal(category.color, "#123456");
      await page.goto(base + "/admin/r/categories/" + secondCategory + "/edit");
      await page.reload();
      await eventually("Reloaded color", async () => {
        const colors = await page.locator("form").evaluate((f) => [...f.querySelectorAll("input")].map((i) => i.value.toLowerCase()));
        assert.ok(colors.includes("#123456"), "Color input missing: " + colors.join(","));
      });

      await page.goto(base + "/admin/r/parity-dates/" + dateId + "/edit");
      await page.reload();
      await assertValue(page, "day", "2027-02-28");
      const savedDate = (await api(page, "GET", "/r/parity-dates/" + dateId)).data;
      assert.equal(savedDate.day, "2027-02-28");
      assert.equal(new Date(savedDate.moment).toISOString(), "2027-03-01T07:30:00.000Z");
      const moment = await page.locator(el("field-moment")).inputValue();
      assert.match(moment, /^2027-03-01T\d\d:30/);
      const stored = db.query("SELECT day, moment FROM parity_dates WHERE id = ?").get(dateId) as any;
      assert.ok(String(stored.day).startsWith("2027-02-28"));

      // Toggle both boolean fields back and verify false is persisted too.
      await page.goto(base + "/admin/r/companies/" + companyId + "/edit");
      await page.locator(el("field-published")).click();
      await page.getByRole("tab", { name: "Service", exact: true }).click();
      await page.locator(el("field-delivery")).click();
      await page.locator('form button[type="submit"]').click();
      await eventually("Saved toggles", async () => {
        const data = (await api(page, "GET", "/r/companies/" + companyId)).data;
        assert.equal(data.published, false);
        assert.equal(data.delivery, false);
      });
      await page.waitForLoadState("networkidle");
      await page.goto(base + "/admin/r/companies/" + companyId + "/edit");
      await page.reload();
      await eventually("Reloaded toggles", async () => {
        assert.equal(await page.locator(el("field-published")).getAttribute("aria-checked"), "false");
        assert.equal(await page.locator(el("field-delivery")).getAttribute("aria-checked"), "false");
      });
      return "Saved and reloaded date, datetime, time, select, radio, checkbox list, single and multiple relations, toggles, numbers, money, markdown, rich text, slug, tags, key-value, repeater, files, and color.";
    } finally {
      if (companyId !== undefined) {
        db.run("DELETE FROM amenity_company WHERE company_id = ?", [companyId]);
        db.run("DELETE FROM companies WHERE id = ?", [companyId]);
        companyId = undefined;
      }
      db.run("DELETE FROM categories WHERE id = ? AND id NOT IN (SELECT category_id FROM companies)", [secondCategory]);
    }
  } finally {
    try {
      if (categoryId !== undefined) db.run("DELETE FROM categories WHERE id = ? AND id NOT IN (SELECT category_id FROM companies)", [categoryId]);
      for (const id of amenityIds) {
        db.run("DELETE FROM amenity_company WHERE amenity_id = ?", [id]);
        db.run("DELETE FROM amenities WHERE id = ?", [id]);
      }
      if (dateId !== undefined) db.run("DELETE FROM parity_dates WHERE id = ?", [dateId]);
    } finally {
      db.close();
    }
  }
}

async function allCompanies(page: Page, query = ""): Promise<any[]> {
  const out: any[] = [];
  let pageNo = 1;
  let last = 1;
  let total = 0;
  do {
    const d = await api(page, "GET", "/r/companies?per_page=100&page=" + pageNo + (query ? "&" + query : ""));
    assert.ok(Array.isArray(d.data));
    out.push(...d.data);
    last = Number(d.last_page);
    total = Number(d.total);
    pageNo++;
  } while (pageNo <= last);
  assert.equal(out.length, total, "Company list total does not match returned rows");
  return out;
}

export async function tungstenListTabs(page: Page, base: string, workDir: string): Promise<string> {
  await sessionReady(page);
  const db = new Database(join(workDir, "database.sqlite"));
  const ids: number[] = [];
  const schema = await api(page, "GET", "/schema");
  const tenant = schema.tenant?.id;
  assert.ok(tenant, "No active Tungsten tenant");
  const tabs = [
    { key: "", label: "All", match: (_: any) => true },
    { key: "live", label: "Published", match: (r: any) => Boolean(r.published) },
    { key: "drafts", label: "Drafts", match: (r: any) => !r.published },
    { key: "delivery", label: "Delivery", match: (r: any) => Boolean(r.delivery) },
    { key: "no_logo", label: "No logo", match: (r: any) => r.logo === null },
  ];
  const prefix = "+999 77 888 ";
  try {
    const resource = schema.resources.find((r: any) => r.slug === "companies");
    assert.deepEqual(resource.tabs.map((t: any) => t.name), tabs.slice(1).map((t) => t.key));
    const category = (db.query("SELECT id FROM categories ORDER BY id LIMIT 1").get() as any).id;
    const fixtures = [
      { published: true, delivery: true, logo: true, city: tenant, deleted: false },
      { published: true, delivery: false, logo: false, city: tenant, deleted: false },
      { published: false, delivery: true, logo: false, city: tenant, deleted: false },
      { published: false, delivery: false, logo: true, city: tenant, deleted: false },
      { published: true, delivery: false, logo: false, city: tenant, deleted: true },
      { published: true, delivery: true, logo: false, city: tenant === "Vienna" ? "Paris" : "Vienna", deleted: false },
    ];
    for (const [i, f] of fixtures.entries()) {
      const body: Record<string, unknown> = {
        category_id: category,
        name: "Parity tab fixture " + (i + 1),
        city: tenant,
        phone: prefix + String(1001 + i),
        published: f.published,
        delivery: f.delivery,
      };
      if (f.delivery) body.delivery_km = 5;
      if (f.logo) body.logo = (await uploadPngTungsten(page, "companies", "logo")).path;
      const created = await api(page, "POST", "/r/companies", body);
      const id = Number((created.data || created).id);
      assert.ok(id);
      ids.push(id);
      if (f.deleted) await api(page, "DELETE", "/r/companies/" + id);
      if (f.city !== tenant) {
        db.run("UPDATE companies SET city = ? WHERE id = ?", [f.city, id]);
        // A write through the panel invalidates cached tab counts.
        await api(page, "PATCH", "/r/companies/" + ids[3] + "?only=tags", { tags: "parity tabs" });
      }
    }

    const verifyApi = async () => {
      const expectedAll = db.query("SELECT id,name,published,delivery,logo FROM companies WHERE city = ? AND deleted_at IS NULL").all(tenant) as any[];
      const counts = await api(page, "GET", "/r/companies/counts");
      sameSet((await allCompanies(page)).map((r) => r.id), expectedAll.map((r) => r.id), "All companies");
      assert.equal(counts.all, expectedAll.length);
      for (const t of tabs.slice(1)) {
        const expected = expectedAll.filter(t.match);
        assert.ok(expected.length > 0 && expected.length < expectedAll.length, "Fixture must split tab " + t.key);
        const got = await allCompanies(page, "tab=" + encodeURIComponent(t.key));
        sameSet(got.map((r) => r.id), expected.map((r) => r.id), "Rows in tab " + t.key);
        assert.equal(counts.tabs[t.key], expected.length, "Count of tab " + t.key);
        const filtered = await allCompanies(page, "tab=" + encodeURIComponent(t.key) + "&search=" + encodeURIComponent(prefix.trim()));
        sameSet(filtered.map((r) => r.id), expected.filter((r) => ids.includes(Number(r.id))).map((r) => r.id), "Seeded rows in tab " + t.key);
      }
    };
    await verifyApi();

    const verifyUI = async () => {
      for (const t of tabs) {
        const button = page.locator("main button").filter({ hasText: new RegExp("^" + t.label + "\\s*\\d+$") });
        await button.click();
        const expected = (db.query("SELECT id,name,published,delivery,logo FROM companies WHERE city = ? AND deleted_at IS NULL").all(tenant) as any[])
          .filter((r) => ids.includes(Number(r.id)) && t.match(r)).map((r) => r.name);
        await eventually("Rendered tab " + t.label, async () => {
          assert.equal(await button.getAttribute("aria-current"), "page");
          const rows = await tableRows(page);
          const names = rows.filter((r) => r.some((c) => /Parity tab fixture \d/.test(c))).map((r) => r.join(" ").match(/Parity tab fixture \d/)![0]);
          assert.deepEqual(sorted(names), sorted(expected));
          assert.equal(rows.filter((r) => r.length > 2).length, expected.length, "Unexpected rendered rows in tab " + t.label);
        });
      }
    };
    await page.goto(base + "/admin/r/companies?search=" + encodeURIComponent(prefix.trim()));
    await verifyUI();

    await api(page, "PATCH", "/r/companies/" + ids[0] + "?only=published", { published: false });
    await api(page, "PATCH", "/r/companies/" + ids[0] + "?only=delivery", { delivery: false });
    await api(page, "PATCH", "/r/companies/" + ids[0] + "?only=logo", { logo: null });
    await page.reload();
    await verifyApi();
    await verifyUI();
    return "Every company tab returned exactly the matching seeded and existing rows, with matching counts; deleted companies and other tenants were excluded, and changing a fixture changed the filtered rows after reload.";
  } finally {
    for (const id of ids) db.run("DELETE FROM companies WHERE id = ?", [id]);
    db.close();
  }
}

export async function tungstenHealth(page: Page, base: string, workDir: string): Promise<string> {
  await sessionReady(page);
  const db = new Database(join(workDir, "database.sqlite"));
  // The running Tungsten process writes the same SQLite file. Without a busy
  // timeout this connection fails immediately with "database is locked".
  db.run("PRAGMA busy_timeout = 10000");
  const previous = db.query("SELECT * FROM health_state WHERE key = 'scheduler'").all() as any[];
  const check = async (scheduler: "ok" | "fail", schedulerDetail: RegExp) => {
    const body = await api(page, "GET", "/pages/health");
    assert.equal(body.page.slug, "health");
    const table = body.blocks.find((b: any) => b.type === "table" && b.label === "Checks");
    assert.ok(table, "Health checks table missing");
    const expected: Record<string, { status: string; detail: RegExp }> = {
      Database: { status: "ok", detail: /^\d+ migrations? ran; a query took .+/ },
      Cache: { status: "ok", detail: /a value put and read back/ },
      Storage: { status: "ok", detail: /a file.*gives it back.*deletes it|default disk takes a file/ },
      Queue: { status: "ok", detail: /database: \d+ pending, \d+ delayed, \d+ running/ },
      Scheduler: { status: scheduler, detail: schedulerDetail },
      "Production settings": { status: "ok", detail: /APP_ENV is local/ },
    };
    assert.deepEqual(table.rows.map((r: any) => [r.check, r.status]).sort(), Object.entries(expected).map(([k, v]) => [k, v.status]).sort());
    for (const r of table.rows) {
      assert.match(r.detail, expected[r.check].detail, "Health detail for " + r.check);
      assert.equal(typeof r.ms, "number");
      assert.ok(r.ms >= 0);
    }
    const passing = Object.values(expected).filter((e) => e.status === "ok").length;
    const stats = body.blocks.flatMap((b: any) => b.widgets || []);
    assert.equal(stats.find((w: any) => w.label === "Checks passing")?.data.value, passing);

    await page.goto(base + "/admin/p/health");
    const rendered = page.locator("table").filter({ has: page.getByRole("columnheader", { name: /^Check$/ }) });
    await rendered.waitFor();
    await eventually("Rendered health checks", async () => {
      const rows = await rendered.locator("tbody tr").evaluateAll((rs) => rs.map((r) => [...r.querySelectorAll("td")].map((c) => (c as HTMLElement).innerText.trim()).filter(Boolean)));
      assert.equal(rows.length, Object.keys(expected).length);
      for (const [name, e] of Object.entries(expected)) {
        const row = rows.find((r) => r[0] === name);
        assert.ok(row, "Missing rendered health check " + name);
        assert.equal(row[1], e.status === "ok" ? "OK" : "Failing", "Rendered status of " + name);
        assert.match(row[2], e.detail);
      }
    });
  };
  try {
    db.run("DELETE FROM health_state WHERE key = 'scheduler'");
    await check("fail", /has never run/);
    db.run("INSERT INTO health_state (key, at) VALUES ('scheduler', ?)", [new Date().toISOString()]);
    await check("ok", /ran .* ago/);
    db.run("UPDATE health_state SET at = ? WHERE key = 'scheduler'", [new Date(Date.now() - 10 * 60_000).toISOString()]);
    await check("fail", /last ran .* ago/);
    return "Health API and page listed all six checks with correct statuses and details; the scheduler changed between missing, healthy, and stale.";
  } finally {
    db.run("DELETE FROM health_state WHERE key = 'scheduler'");
    for (const row of previous) {
      const keys = Object.keys(row);
      db.run("INSERT INTO health_state (" + keys.map((k) => '"' + k + '"').join(",") + ") VALUES (" + keys.map(() => "?").join(",") + ")", keys.map((k) => row[k]));
    }
    db.close();
  }
}

export async function tungstenCustomWidget(page: Page, base: string, workDir: string): Promise<string> {
  await sessionReady(page);
  // Replace the registered component only in this browser context before the
  // external script runs, by intercepting that same-origin script.
   const addition = [
    ";(function () {",
    "const { h, register, React } = window.Admin;",
    "function ParityWidget({ data }) {",
    "const [count, setCount] = React.useState(0);",
    "return h('div', { 'data-parity-widget': 'runtime' },",
    "h('span', { 'data-parity-data': '1' }, 'Runtime widget data: ' + data.live + '/' + data.total),",
    "h('button', { type: 'button', onClick: () => setCount(count + 1) }, 'Parity clicks: ' + count));",
    "}",
    "register('widget', 'publish-ring', ParityWidget);",
    "})();",
  ].join(" ");

  const verifyOriginal = async () => {
    const ring = page.locator('svg[aria-label^="Published:"]').filter({ visible: true }).first();
    await ring.waitFor({ state: "visible", timeout: 15000 });
    assert.equal(await ring.count(), 1);
    assert.ok(await ring.isVisible());
    const widget = ring.locator("..");
    const values = await widget.locator("dl dd").allInnerTexts();
    assert.equal(values.length, 3);
    const [live, drafts, total] = values.map((v) => Number(v.trim()));
    assert.ok(total > 0);
    assert.equal(live + drafts, total);
    const percent = Math.round((live / total) * 100) + "%";
    assert.equal(await ring.getAttribute("aria-label"), "Published: " + percent);
    assert.equal((await ring.locator("text").textContent())?.trim(), percent);
    await ring.hover();
    await eventually("Widget hover", async () => assert.equal((await ring.locator("text").textContent())?.trim(), live + "/" + total));
    await page.mouse.move(0, 0);
    await eventually("Widget mouse leave", async () => assert.equal((await ring.locator("text").textContent())?.trim(), percent));
    return { live, total };
  };

  await page.goto(base + "/admin");
  await verifyOriginal();

  const cdp = await page.context().newCDPSession(page);
  await cdp.send("Network.enable");
  await cdp.send("Network.setCacheDisabled", { cacheDisabled: true });
  const scriptPath = join(workDir, "public", "js", "admin.js");
  const originalScript = readFileSync(scriptPath, "utf8");
  writeFileSync(scriptPath, originalScript + "\n" + addition);
  try {
    for (let i = 0; i < 2; i++) {
      if (i === 0) await page.reload();
      else {
        await page.goto(base + "/admin/r/amenities");
        await page.goto(base + "/admin");
      }
      const widget = page.locator('[data-parity-widget="runtime"]:visible').first();
      await widget.waitFor({ state: "visible" });
      assert.equal(await widget.count(), 1);
      assert.match(await widget.locator('[data-parity-data="1"]').innerText(), /^Runtime widget data: \d+\/\d+$/);
      const button = widget.getByRole("button");
      assert.equal(await button.innerText(), "Parity clicks: 0");
      await button.click();
      await eventually("Custom widget first click", async () => assert.equal(await button.innerText(), "Parity clicks: 1"));
      await button.click();
      await eventually("Custom widget second click", async () => assert.equal(await button.innerText(), "Parity clicks: 2"));
      assert.equal(await page.locator('svg[role="img"][aria-label^="Published:"]:visible').count(), 0);
    }
  } finally {
    writeFileSync(scriptPath, originalScript);
    await cdp.send("Network.clearBrowserCache");
    await cdp.detach();
  }
  await page.goto(base + "/admin");
  await page.reload();
  await verifyOriginal();

  await page.goto(base + "/admin/r/companies/create");
  await page.getByRole("tab", { name: "Service", exact: true }).click();
  const increase = page.getByRole("button", { name: "Increase", exact: true });
  await increase.waitFor({ state: "visible" });
  await assertValue(page, "employees", "");
  await increase.click();
  await assertValue(page, "employees", "1");
  await page.getByRole("button", { name: "Decrease", exact: true }).click();
  // The minimum is 1, so decreasing returns to the same minimum.
  await assertValue(page, "employees", "1");
   return "Rendered the external publish-ring widget and a newly registered replacement widget with server data; hover and click interactions worked before and after reloading, and the custom Stepper field responded to clicks.";
}
