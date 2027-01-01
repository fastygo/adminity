<script lang="ts">
  // Runtime host for external Web Component widgets registered via /api/modules/crm/extensions/widgets.
  // Loads same-origin ES modules at runtime without rebuilding the Go binary or Svelte bundle,
  // preserving strict CSP (script-src 'self').
  import { api } from "@adminity/core-web/lib/api";

  interface ExternalWidget {
    name: string;
    tag: string;
    title: string;
    scriptUrl: string;
  }

  let widgets = $state<ExternalWidget[]>([]);
  let ready = $state<Record<string, boolean>>({});
  let loading = $state(true);
  let error = $state("");

  async function ensureScript(w: ExternalWidget) {
    if (typeof document === "undefined") return;
    if (!customElements.get(w.tag)) {
      const existing = document.querySelector(`script[data-adminity-ext="${w.name}"]`);
      if (!existing) {
        await new Promise<void>((resolve, reject) => {
          const s = document.createElement("script");
          s.type = "module";
          s.src = w.scriptUrl;
          s.dataset.adminityExt = w.name;
          s.onload = () => resolve();
          s.onerror = () => reject(new Error(`Failed to load widget script ${w.scriptUrl}`));
          document.head.appendChild(s);
        });
      }
      await customElements.whenDefined(w.tag);
    }
    ready = { ...ready, [w.name]: true };
  }

  async function loadWidgets() {
    loading = true;
    error = "";
    try {
      const out = await api("/modules/crm/extensions/widgets");
      const list: ExternalWidget[] = Array.isArray(out?.widgets) ? out.widgets : [];
      widgets = list;
      await Promise.allSettled(list.map((w) => ensureScript(w)));
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    void loadWidgets();
  });
</script>

<div class="page-head">
  <h1>Runtime Extensions</h1>
</div>

{#if loading}
  <div class="skeleton"></div>
{:else if error}
  <div class="card empty" role="alert">{error}</div>
{:else if widgets.length === 0}
  <div class="card empty">
    No runtime custom elements registered yet. Register a custom element via
    <code>POST /admin/api/modules/crm/extensions/widgets</code> or place a script in
    <code>$ADMINITY_DATA/extensions/</code>.
  </div>
{:else}
  <div class="stack" style="gap: 16px" data-extensions-host="1">
    {#each widgets as w (w.name)}
      <section class="card" data-extension-widget={w.name}>
        <div class="card-body">
          <h2>{w.title || w.name}</h2>
          {#if ready[w.name]}
            <svelte:element this={w.tag} data-widget-name={w.name}></svelte:element>
          {:else}
            <p class="muted">Loading custom element &lt;{w.tag}&gt;…</p>
          {/if}
        </div>
      </section>
    {/each}
  </div>
{/if}
