<script lang="ts">
  import Icon from "../lib/Icon.svelte";
  import { app, t, loadMe } from "../lib/state.svelte";
  import { api } from "../lib/api";
  import { navigate } from "../lib/router.svelte";
  import { applyTheme, getTheme, type Theme } from "../lib/prefs";

  let { onmenu, onsearch }: { onmenu: () => void; onsearch: () => void } = $props();
  let open = $state(false);
  let theme = $state<Theme>(getTheme());

  function cycle() {
    theme = theme === "system" ? "light" : theme === "light" ? "dark" : "system";
    applyTheme(theme);
  }
  async function logout() {
    await api("/auth/logout", { method: "POST" }).catch(() => {});
    await loadMe();
    app.me = null;
    navigate("/login");
  }
  const themeIcon = $derived(theme === "dark" ? "flash" : theme === "light" ? "droplet" : "compass");
</script>

<svelte:window onclick={(e) => { if (open && !(e.target as HTMLElement).closest(".menu")) open = false; }} />

<header class="topbar">
  <button class="icon ghost only-mobile" aria-label={t("menu")} onclick={onmenu}><Icon name="dots-grid-3x3" /></button>
  <button class="ghost" onclick={onsearch} aria-label={t("search")}>
    <Icon name="bubble-search" /><span class="only-desktop muted">{t("searchAll")}</span>
  </button>
  <div class="spacer"></div>
  <button class="icon ghost" aria-label={t("theme") + ": " + t(theme)} title={t("theme") + ": " + t(theme)} onclick={cycle}><Icon name={themeIcon} /></button>
  <div class="menu">
    <button class="ghost" aria-haspopup="menu" aria-expanded={open} onclick={() => (open = !open)}>
      <Icon name="bookmark-circle" /><span class="only-desktop">{app.me?.user.name}</span><Icon name="nav-arrow-down" small />
    </button>
    {#if open}
      <div class="menu-list" role="menu">
        <div class="label">{app.me?.user.username} · {app.me?.user.role}</div>
        <button role="menuitem" onclick={() => { open = false; navigate("/appearance"); }}><Icon name="droplet" />{t("appearance")}</button>
        <div class="sep"></div>
        <button role="menuitem" onclick={logout}><Icon name="transition-right" />{t("signOut")}</button>
      </div>
    {/if}
  </div>
</header>
