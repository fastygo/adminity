<script lang="ts">
  import type { Field, Row } from "../lib/api";
  import { app, t } from "../lib/state.svelte";
  import { href } from "../lib/router.svelte";

  let { row, field, dataset, ontoggle, editable = false }: { row: Row; field: Field; dataset: string; ontoggle?: (v: boolean) => void; editable?: boolean } = $props();
  const v = $derived(row.data[field.name]);
  const label = $derived(row.data[field.name + "__label"]);

  function fmt(x: unknown): string {
    if (x === null || x === undefined || x === "") return t("none");
    if (Array.isArray(x)) return x.join(", ");
    if (typeof x === "object") return JSON.stringify(x);
    return String(x);
  }
  const tone = (x: unknown) => {
    const s = String(x).toLowerCase();
    if (["won", "done", "paid", "active", "published", "closed", "resolved"].includes(s)) return "positive";
    if (["lost", "failed", "cancelled", "rejected"].includes(s)) return "danger";
    return "";
  };
</script>

{#if field.column === "toggle"}
  <button type="button" role="switch" aria-checked={v === true ? "true" : "false"} aria-label={field.label} disabled={!editable || !ontoggle} onclick={() => ontoggle?.(!(v === true))}></button>
{:else if field.column === "badge"}
  {#if v === null || v === undefined || v === ""}<span class="muted">{t("none")}</span>{:else}<span class="badge {tone(v)}">{fmt(v)}</span>{/if}
{:else if field.column === "belongsTo"}
  {#if v}<a href={href("/r/" + dataset + "/" + field.target + "/" + v)}>{label ?? fmt(v)}</a>{:else}<span class="muted">{t("none")}</span>{/if}
{:else if field.column === "manyToMany"}
  {fmt(label ?? v)}
{:else if field.column === "money"}
  {typeof v === "number" ? (field.type === "money" ? v / 100 : v).toLocaleString(app.locale, { minimumFractionDigits: 2 }) : fmt(v)}
{:else if field.column === "number"}
  {typeof v === "number" ? v.toLocaleString(app.locale) : fmt(v)}
{:else if field.column === "date"}
  {v ? new Date(String(v)).toLocaleDateString(app.locale) : t("none")}
{:else if typeof v === "boolean"}
  {v ? t("yes") : t("no")}
{:else}
  {fmt(v)}
{/if}
