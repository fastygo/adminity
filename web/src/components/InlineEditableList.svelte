<script lang="ts">
  // Wraps the core List component and adds inline cell editing for text, number,
  // money, and select columns with PATCH / workflow save and reload persistence.
  import List from "@adminity/core-web/components/List.svelte";
  import { api, type Field, type Resource } from "@adminity/core-web/lib/api";
  import { app, can, t, toast } from "@adminity/core-web/lib/state.svelte";
  import { localizeLabel } from "@adminity/core-web/lib/i18n";

  let { dataset = "sales", collection = "deals" }: { dataset?: string; collection?: string } = $props();

  let host: HTMLDivElement | undefined = $state();
  let resource = $state<Resource | null>(null);
  const rk = $derived(`${dataset}/${collection}`);

  const CURRENCY_CHOICES = ["USD", "EUR", "GBP", "RUB"];
  const DEAL_STAGE_CHOICES = ["new", "qualified", "proposal", "won", "lost"];

  type InlineKind = "text" | "number" | "money" | "select";

  function classifyField(f: Field): { kind: InlineKind; options?: string[]; workflowStage?: boolean } | null {
    if (dataset === "sales" && collection === "deals" && f.name === "stage") {
      return { kind: "select", options: f.filterChoices?.length ? f.filterChoices : DEAL_STAGE_CHOICES, workflowStage: true };
    }
    if (f.readonly) return null;
    if (f.name === "currency") {
      return { kind: "select", options: CURRENCY_CHOICES };
    }
    if (f.options?.length || f.filterChoices?.length) {
      return { kind: "select", options: (f.options?.length ? f.options : f.filterChoices) as string[] };
    }
    if (f.type === "money" || f.format === "money" || f.column === "money") {
      return { kind: "money" };
    }
    if (f.type === "number" || f.type === "integer" || f.column === "number") {
      return { kind: "number" };
    }
    if (
      (f.type === "string" || f.type === "text" || !f.type) &&
      !["toggle", "belongsTo", "manyToMany", "markdown", "gallery", "repeater", "date", "datetime"].includes(f.control ?? "") &&
      !["lastActivityAt", "createdAt", "updatedAt", "contactId", "sourceDatasetId"].includes(f.name)
    ) {
      return { kind: "text" };
    }
    return null;
  }

  function matchHeaderToField(headerText: string, fields: Field[]): Field | undefined {
    const norm = headerText.replace(/[↑↓▲▼]/g, "").trim().toLowerCase();
    if (!norm) return undefined;
    return fields.find((f) => {
      const candidates = [
        f.name,
        f.label,
        localizeLabel(app.locale, f.label),
      ]
        .filter(Boolean)
        .map((s) => String(s).trim().toLowerCase());
      return candidates.includes(norm);
    });
  }

  async function openInlineEditor(
    td: HTMLTableCellElement,
    rowId: string,
    field: Field,
    spec: { kind: InlineKind; options?: string[]; workflowStage?: boolean },
  ) {
    if (td.dataset.inlineEditing === "1") return;
    td.dataset.inlineEditing = "1";

    const originalHtml = td.innerHTML;
    let record: { id: string; version: number; data: Record<string, any> };
    try {
      const out = await api(`/resources/${rk}/records/${encodeURIComponent(rowId)}`);
      record = out.record ?? out;
    } catch (err) {
      delete td.dataset.inlineEditing;
      toast(err instanceof Error ? err.message : String(err), true);
      return;
    }

    const rawVal = record.data?.[field.name];
    const initialVal =
      spec.kind === "money" && typeof rawVal === "number"
        ? String(rawVal)
        : rawVal === null || rawVal === undefined
          ? ""
          : String(rawVal);

    const wrap = document.createElement("span");
    wrap.className = "inline-cell-editor";
    wrap.dataset.inlineEditorField = field.name;
    wrap.dataset.inlineEditorKind = spec.kind;
    wrap.style.display = "inline-flex";
    wrap.style.alignItems = "center";
    wrap.style.gap = "4px";

    let control: HTMLInputElement | HTMLSelectElement;
    if (spec.kind === "select") {
      const sel = document.createElement("select");
      sel.setAttribute("aria-label", `Inline edit ${field.name}`);
      sel.dataset.inlineInput = field.name;
      const opts = [...new Set([...(spec.options ?? []), ...(initialVal ? [initialVal] : [])])];
      for (const o of opts) {
        const opt = document.createElement("option");
        opt.value = o;
        opt.textContent = o;
        if (o === initialVal) opt.selected = true;
        sel.appendChild(opt);
      }
      control = sel;
    } else {
      const inp = document.createElement("input");
      inp.type = spec.kind === "number" || spec.kind === "money" ? "number" : "text";
      if (spec.kind === "number" || spec.kind === "money") inp.step = "any";
      inp.value = initialVal;
      inp.setAttribute("aria-label", `Inline edit ${field.name}`);
      inp.dataset.inlineInput = field.name;
      inp.style.minWidth = "80px";
      inp.style.maxWidth = "180px";
      control = inp;
    }

    const cancel = () => {
      td.innerHTML = originalHtml;
      delete td.dataset.inlineEditing;
      enhanceTable();
    };

    const save = async () => {
      const nextStr = control.value;
      try {
        if (spec.workflowStage) {
          await api(`/modules/crm/${encodeURIComponent(dataset)}/stage-transition`, {
            method: "POST",
            json: { recordId: rowId, toStage: nextStr },
          });
        } else {
          let nextVal: any = nextStr;
          if (spec.kind === "number" || spec.kind === "money") {
            const parsed = Number(String(nextStr).replace(",", "."));
            if (Number.isNaN(parsed)) throw new Error("Invalid number");
            nextVal = parsed;
          }
          await api(`/resources/${rk}/records/${encodeURIComponent(rowId)}`, {
            method: "PATCH",
            json: { version: record.version, data: { [field.name]: nextVal } },
          });
        }
        td.innerHTML = originalHtml;
        const linkStrong = td.querySelector("a strong");
        if (linkStrong) {
          linkStrong.textContent = nextStr;
        } else {
          const badge = td.querySelector(".badge");
          if (badge) {
            badge.textContent = nextStr;
          } else {
            const btn = td.querySelector(".inline-cell-btn");
            td.textContent = nextStr;
            if (btn) td.appendChild(btn);
          }
        }
        delete td.dataset.inlineEditing;
        toast(t("saved"));
        enhanceTable();
      } catch (err) {
        toast(err instanceof Error ? err.message : String(err), true);
      }
    };

    const saveBtn = document.createElement("button");
    saveBtn.type = "button";
    saveBtn.className = "sm primary inline-cell-save";
    saveBtn.textContent = "✓";
    saveBtn.setAttribute("aria-label", `Save ${field.name}`);
    saveBtn.addEventListener("click", (e) => {
      e.preventDefault();
      e.stopPropagation();
      void save();
    });

    const cancelBtn = document.createElement("button");
    cancelBtn.type = "button";
    cancelBtn.className = "sm inline-cell-cancel";
    cancelBtn.textContent = "✕";
    cancelBtn.setAttribute("aria-label", `Cancel ${field.name}`);
    cancelBtn.addEventListener("click", (e) => {
      e.preventDefault();
      e.stopPropagation();
      cancel();
    });

    if (control instanceof HTMLInputElement) {
      control.addEventListener("keydown", (e) => {
        if (e.key === "Enter") {
          e.preventDefault();
          void save();
        } else if (e.key === "Escape") {
          e.preventDefault();
          cancel();
        }
      });
    } else {
      control.addEventListener("change", () => {
        void save();
      });
      control.addEventListener("keydown", (e) => {
        if (e.key === "Escape") {
          e.preventDefault();
          cancel();
        }
      });
    }

    wrap.append(control, saveBtn, cancelBtn);
    td.innerHTML = "";
    td.appendChild(wrap);
    control.focus();
  }

  function enhanceTable() {
    if (!host || !resource || !Array.isArray(resource.fields)) return;
    if (!can(rk, "update")) return;
    if (typeof window !== "undefined" && new URLSearchParams(window.location.search).get("trash") === "1") return;

    const table = host.querySelector("table.data");
    if (!table) return;

    const ths = Array.from(table.querySelectorAll("thead tr th"));
    const colFields: Array<Field | undefined> = ths.map((th, idx) => {
      if (idx === 0 || idx === ths.length - 1) return undefined;
      return matchHeaderToField(th.textContent ?? "", resource!.fields);
    });

    const rows = Array.from(table.querySelectorAll("tbody tr"));
    for (const tr of rows) {
      const checkInput = tr.querySelector<HTMLInputElement>("td.check input[type='checkbox']");
      const rowId = checkInput?.getAttribute("aria-label");
      if (!rowId) continue;

      const tds = Array.from(tr.querySelectorAll<HTMLTableCellElement>("td"));
      tds.forEach((td, idx) => {
        const field = colFields[idx];
        if (!field) return;
        const spec = classifyField(field);
        if (!spec) return;
        if (td.dataset.inlineEditing === "1") return;
        if (td.querySelector(".inline-cell-btn")) return;

        td.dataset.inlineField = field.name;
        td.dataset.inlineKind = spec.kind;

        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "icon ghost sm inline-cell-btn";
        btn.textContent = "✎";
        btn.style.marginLeft = "6px";
        btn.style.opacity = "0.65";
        btn.dataset.inlineEditField = field.name;
        btn.dataset.inlineEditId = rowId;
        btn.dataset.inlineEditKind = spec.kind;
        btn.setAttribute("aria-label", `Inline edit ${field.name}`);
        btn.addEventListener("click", (e) => {
          e.preventDefault();
          e.stopPropagation();
          void openInlineEditor(td, rowId, field, spec);
        });
        td.appendChild(btn);
      });
    }
  }

  $effect(() => {
    const key = rk;
    void (async () => {
      try {
        const out = await api(`/resources/${key}/records?limit=1`);
        resource = out?.resource ?? null;
        enhanceTable();
      } catch {
        resource = null;
      }
    })();
  });

  $effect(() => {
    if (!host) return;
    enhanceTable();
    const obs = new MutationObserver(() => enhanceTable());
    obs.observe(host, { childList: true, subtree: true });
    return () => obs.disconnect();
  });
</script>

<div class="inline-editable-list" bind:this={host}>
  <List {dataset} {collection} />
</div>
