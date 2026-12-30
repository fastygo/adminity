<script lang="ts">
  import Icon from "../lib/Icon.svelte";
  import { api, type Resource } from "../lib/api";
  import { app, t } from "../lib/state.svelte";
  import { href } from "../lib/router.svelte";

  let stats = $state<{ resource: Resource; count: number; sum?: number; sumField?: string }[]>([]);
  let labels = $state<string[]>([]);
  let series = $state<Record<string, number[]>>({});
  let breakdown = $state<{ resource: Resource; field: string; items: { value: string; count: number }[] }[]>([]);
  let activity = $state<{ at: string; actor: string; collection: string; recordId: string; action: string }[]>([]);
  let error = $state("");

  $effect(() => {
    api("/dashboard").then((d) => {
      stats = d.stats ?? [];
      labels = d.labels ?? [];
      series = d.series ?? {};
      breakdown = d.breakdown ?? [];
      activity = d.activity ?? [];
    }).catch((e) => (error = e.message));
  });

  // Line chart of all resources together, drawn as inline SVG (no chart library).
  const line = $derived.by(() => {
    const n = labels.length;
    const totals = labels.map((_, i) => Object.values(series).reduce((s, arr) => s + (arr[i] ?? 0), 0));
    const max = Math.max(1, ...totals);
    const w = 640, h = 200, pad = 24;
    const pts = totals.map((v, i) => [pad + (i * (w - pad * 2)) / Math.max(1, n - 1), h - pad - (v * (h - pad * 2)) / max]);
    return { pts, max, w, h, path: pts.map((p, i) => (i ? "L" : "M") + p[0].toFixed(1) + " " + p[1].toFixed(1)).join(" ") };
  });
  const bars = $derived(breakdown[0]);
  const barMax = $derived(Math.max(1, ...(bars?.items ?? []).map((b) => b.count)));
</script>

<div class="page-head"><h1>{t("dashboard")}</h1></div>
{#if error}<div class="card empty" role="alert">{error}</div>{/if}
<div class="stats">
  {#each stats as s}
    <a class="card stat" href={href("/r/" + s.resource.dataset + "/" + s.resource.collection)}>
      <span class="muted row"><Icon name="database" small />{s.resource.label}</span>
      <span class="value">{s.count.toLocaleString(app.locale)}</span>
      {#if s.sum !== undefined}<span class="muted">Σ {s.sumField}: {s.sum.toLocaleString(app.locale)}</span>{/if}
    </a>
  {/each}
</div>
<div class="charts">
  <section class="card chart">
    <div class="card-head"><h2>{t("byDay")}</h2></div>
    <div class="card-body">
      <svg viewBox={"0 0 " + line.w + " " + line.h} role="img" aria-label={t("byDay")}>
        <line x1="24" x2={line.w - 24} y1={line.h - 24} y2={line.h - 24} stroke="var(--border)" />
        <path d={line.path} fill="none" stroke="var(--chart-1)" stroke-width="2" />
        {#each line.pts as p}<circle cx={p[0]} cy={p[1]} r="3" fill="var(--chart-2)" />{/each}
        <text x="24" y="16" fill="var(--muted-foreground)" font-size="12">{line.max}</text>
        <text x="24" y={line.h - 6} fill="var(--muted-foreground)" font-size="12">{labels[0] ?? ""}</text>
        <text x={line.w - 24} y={line.h - 6} text-anchor="end" fill="var(--muted-foreground)" font-size="12">{labels[labels.length - 1] ?? ""}</text>
      </svg>
    </div>
  </section>
  <section class="card">
    <div class="card-head"><h2>{bars ? bars.resource.label + " · " + bars.field : t("resources")}</h2></div>
    <div class="card-body stack" style="gap: 8px">
      {#each bars?.items ?? [] as b}
        <div>
          <div class="row"><span>{b.value || t("none")}</span><span class="muted" style="margin-left: auto">{b.count}</span></div>
          <div style="height: 8px; background: var(--muted); border-radius: 4px"><div style={"height: 8px; border-radius: 4px; background: var(--chart-2); width: " + (b.count * 100) / barMax + "%"}></div></div>
        </div>
      {/each}
    </div>
  </section>
</div>
<section class="card">
  <div class="card-head"><h2>{t("recentActivity")}</h2></div>
  <div class="table-wrap">
    <table class="data">
      <tbody>
        {#each activity as a}
          <tr><td class="muted">{new Date(a.at).toLocaleString(app.locale)}</td><td>{a.actor}</td><td><span class="badge">{a.action}</span></td><td>{a.collection}</td><td>{a.recordId}</td></tr>
        {:else}
          <tr><td class="empty">{t("none")}</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
</section>
