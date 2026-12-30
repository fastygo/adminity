<script lang="ts">
  import Icon from "../lib/Icon.svelte";
  import { app, t } from "../lib/state.svelte";
  import { router, href } from "../lib/router.svelte";

  let { onnavigate }: { onnavigate?: () => void } = $props();
  const datasets = $derived([...new Set(app.resources.map((r) => r.dataset))]);
  const active = (p: string) => router.path === p || router.path.startsWith(p + "/");
  const isAdmin = $derived(app.me?.can?.admin?.includes("roles") ?? false);
</script>

<div class="brand"><span class="logo"><Icon name="component" /></span><span>{app.brand}</span></div>
<nav class="nav" aria-label={t("menu")}>
  <a href={href("/")} class={{ active: router.path === "/" }} onclick={onnavigate}><Icon name="stats-up-square" />{t("dashboard")}</a>
  {#each datasets as ds}
    <div class="group">{datasets.length > 1 ? ds : t("resources")}</div>
    {#each app.resources.filter((r) => r.dataset === ds) as r}
      <a href={href("/r/" + r.dataset + "/" + r.collection)} class={{ active: active("/r/" + r.dataset + "/" + r.collection) }} onclick={onnavigate}>
        <Icon name="database" />{r.label}
      </a>
    {/each}
  {/each}
  {#if app.plugins.length}
    <div class="group">{t("plugins")}</div>
    {#each app.plugins as p}
      <a href={href("/p/" + p.name)} class={{ active: active("/p/" + p.name) }} onclick={onnavigate}><Icon name={p.icon} />{p.label}</a>
    {/each}
  {/if}
  <div class="group">{t("appearance")}</div>
  {#if isAdmin}
    <a href={href("/roles")} class={{ active: active("/roles") }} onclick={onnavigate}><Icon name="check-square" />{t("roles")}</a>
  {/if}
  <a href={href("/appearance")} class={{ active: active("/appearance") }} onclick={onnavigate}><Icon name="droplet" />{t("appearance")}</a>
</nav>
