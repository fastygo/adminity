<script lang="ts">
  import { t, app, setLocale } from "../lib/state.svelte";
  import { applySkin, applyTheme, getSkin, getTheme, skins, type Skin, type Theme } from "../lib/prefs";
  let theme = $state<Theme>(getTheme());
  let skin = $state<Skin>(getSkin());
</script>

<div class="page-head"><h1>{t("appearance")}</h1></div>
<div class="card"><div class="card-body stack">
  <div class="field">
    <span id="theme-label">{t("theme")}</span>
    <div class="row" role="radiogroup" aria-labelledby="theme-label">
      {#each ["system", "light", "dark"] as th}
        <button role="radio" aria-checked={theme === th} class={{ primary: theme === th }} onclick={() => { theme = th as Theme; applyTheme(theme); }}>{t(th)}</button>
      {/each}
    </div>
  </div>
  <div class="field">
    <span id="skin-label">{t("skin")}</span>
    <div class="row" role="radiogroup" aria-labelledby="skin-label">
      {#each skins as s}
        <button role="radio" aria-checked={skin === s} class={{ primary: skin === s }} onclick={() => { skin = s; applySkin(s); }}>{s[0].toUpperCase() + s.slice(1)}</button>
      {/each}
    </div>
  </div>
  <div class="field">
    <span id="lang-label">{t("language")}</span>
    <div class="row" role="radiogroup" aria-labelledby="lang-label">
      <button role="radio" aria-checked={app.locale === "en"} class={{ primary: app.locale === "en" }} onclick={() => setLocale("en")}>English</button>
      <button role="radio" aria-checked={app.locale === "ru"} class={{ primary: app.locale === "ru" }} onclick={() => setLocale("ru")}>Русский</button>
    </div>
  </div>
</div></div>
