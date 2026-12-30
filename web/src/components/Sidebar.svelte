<script lang="ts">
  import Icon from "../lib/Icon.svelte";
  import { app, t, switchTenant, toast } from "../lib/state.svelte";
  import { router, href, navigate } from "../lib/router.svelte";

  let { onnavigate }: { onnavigate?: () => void } = $props();
  let switching = $state(false);
  const datasets = $derived([...new Set(app.resources.map((r) => r.dataset))]);
  const active = (p: string) => router.path === p || router.path.startsWith(p + "/");
  const isAdmin = $derived(app.me?.can?.admin?.includes("roles") ?? false);
  const tenantLabel = $derived(app.tenancy?.label || t("workspace"));

  async function onTenantChange(e: Event) {
    const id = (e.currentTarget as HTMLSelectElement).value;
    if (!id || id === app.tenancy?.current.id) return;
    switching = true;
    try {
      await switchTenant(id);
      navigate("/");
      onnavigate?.();
    } catch (err) {
      toast(err instanceof Error ? err.message : "Could not switch workspace.", true);
    } finally {
      switching = false;
    }
  }
</script>

<div class="brand"><span class="logo"><Icon name="layers" /></span><span>{app.brand}</span></div>
{#if app.tenancy && app.tenancy.tenants.length > 0}
  <div class="tenant-switch">
    <span class="tenant-label">{tenantLabel}</span>
    {#if app.tenancy.tenants.length > 1}
      <select aria-label={tenantLabel} value={app.tenancy.current.id} disabled={switching} onchange={onTenantChange}>
        {#each app.tenancy.tenants as item (item.id)}
          <option value={item.id}>{item.name}</option>
        {/each}
      </select>
    {:else}
      <div class="tenant-single">{app.tenancy.current.name}</div>
    {/if}
  </div>
{/if}
<nav class="nav" aria-label={t("menu")}>
  <a href={href("/")} class={{ active: router.path === "/" }} aria-current={router.path === "/" ? "page" : undefined} onclick={onnavigate}><Icon name="dashboard" />{t("dashboard")}</a>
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
  <a href={href("/media")} class={{ active: active("/media") }} onclick={onnavigate}><Icon name="image" />{t("media")}</a>
  <div class="group">{t("appearance")}</div>
  <a href={href("/profile")} class={{ active: active("/profile") }} onclick={onnavigate}><Icon name="user" />{t("profile")}</a>
  {#if isAdmin}
    <a href={href("/roles")} class={{ active: active("/roles") }} onclick={onnavigate}><Icon name="shield" />{t("roles")}</a>
  {/if}
  <a href={href("/appearance")} class={{ active: active("/appearance") }} onclick={onnavigate}><Icon name="palette" />{t("appearance")}</a>
</nav>
