<script lang="ts">
  import Icon from "../lib/Icon.svelte";
  import { api, ApiError, type Field, type Resource, type Row } from "../lib/api";
  import { t, toast } from "../lib/state.svelte";
  import { navigate, href } from "../lib/router.svelte";

  let { dataset, collection, id = "" }: { dataset: string; collection: string; id?: string } = $props();
  const rk = $derived(dataset + "/" + collection);
  const editing = $derived(id !== "");

  let resource = $state<Resource | null>(null);
  let record = $state<Row | null>(null);
  let values = $state<Record<string, any>>({});
  let errors = $state<Record<string, string>>({});
  let message = $state("");
  let busy = $state(false);
  let dirty = $state(false);
  let options = $state<Record<string, { id: string; label: string }[]>>({});

  function initial(f: Field, v: any) {
    if (f.control === "toggle") return v === true;
    if (f.control === "manyToMany") return Array.isArray(v) ? v : [];
    if (f.control === "json") return v === undefined || v === null ? "" : JSON.stringify(v, null, 2);
    if (f.control === "datetime" && typeof v === "string") return v.slice(0, 16);
    if (v === null || v === undefined) return "";
    return v;
  }

  $effect(() => {
    const d = dataset, c = collection, rid = id;
    (async () => {
      message = "";
      if (rid) {
        const out = await api("/resources/" + d + "/" + c + "/records/" + rid);
        resource = out.resource;
        record = out.record;
      } else {
        const out = await api("/resources/" + d + "/" + c + "/records?perPage=1");
        resource = out.resource;
        record = null;
      }
      const vals: Record<string, any> = {};
      for (const f of resource!.fields) vals[f.name] = initial(f, record?.data[f.name]);
      values = vals;
      dirty = false;
      for (const f of resource!.fields) {
        if (f.target && !options[f.target]) {
          try { options[f.target] = (await api("/resources/" + d + "/" + f.target + "/options")).options ?? []; } catch { options[f.target] = []; }
        }
      }
    })().catch((e) => (message = e.message));
  });

  function changed() { dirty = true; }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    errors = {};
    message = "";
    const data: Record<string, any> = {};
    for (const f of resource!.fields) {
      if (f.readonly) continue;
      let v = values[f.name];
      if (f.control === "number" || f.control === "money" || f.control === "decimal") v = v === "" ? null : Number(String(v).replace(",", "."));
      data[f.name] = v;
    }
    try {
      if (editing) {
        await api("/resources/" + rk + "/records/" + id, { method: "PATCH", json: { version: record!.version, data } });
        dirty = false;
        toast(t("saved"));
        navigate("/r/" + rk + "/" + id);
      } else {
        const out = await api("/resources/" + rk + "/records", { method: "POST", json: { data } });
        dirty = false;
        toast(t("saved"));
        navigate("/r/" + rk + "/" + out.id);
      }
    } catch (err) {
      if (err instanceof ApiError) {
        errors = err.fields;
        message = err.status === 409 ? t("conflict") : err.message;
      } else message = String(err);
    } finally {
      busy = false;
    }
  }

  function beforeUnload(e: BeforeUnloadEvent) {
    if (dirty) e.preventDefault();
  }
  const full = (f: Field) => ["textarea", "json", "manyToMany"].includes(f.control);
  const errText = (code: string) => (code === "required" ? t("required") : code);
</script>

<svelte:window onbeforeunload={beforeUnload} />

{#if resource}
  <div class="crumbs"><a href={href("/r/" + rk)}>{resource.label}</a><span>/</span><span>{editing ? t("edit") : t("new")}</span></div>
  <div class="page-head"><h1>{editing ? t("edit") : t("new")} · {resource.singular}</h1></div>
  <form class="card" onsubmit={submit} novalidate>
    <div class="card-body form-grid">
      {#each resource.fields as f (f.name)}
        <fieldset class={["field", { full: full(f) }]} disabled={f.readonly} style="border:0;margin:0;padding:0;min-width:0">
          {#if f.control !== "toggle"}<label for={"in-" + f.name}>{f.label}{#if f.required} *{/if}</label>{/if}
          {#if f.control === "textarea"}
            <textarea id={"in-" + f.name} bind:value={values[f.name]} oninput={changed} aria-invalid={errors[f.name] ? "true" : undefined}></textarea>
          {:else if f.control === "json"}
            <textarea id={"in-" + f.name} bind:value={values[f.name]} oninput={changed} style="font-family: var(--font-mono)" aria-invalid={errors[f.name] ? "true" : undefined}></textarea>
          {:else if f.control === "toggle"}
            <label class="row" for={"in-" + f.name}><input id={"in-" + f.name} type="checkbox" role="switch" checked={values[f.name] === true} onchange={(e) => { values[f.name] = e.currentTarget.checked; changed(); }} />{f.label}</label>
          {:else if f.control === "select" || (f.control === "text" && f.options?.length)}
            <select id={"in-" + f.name} bind:value={values[f.name]} onchange={changed} aria-invalid={errors[f.name] ? "true" : undefined}>
              <option value="">{t("none")}</option>
              {#each f.options ?? [] as o}<option value={o}>{o}</option>{/each}
            </select>
          {:else if f.control === "belongsTo" && f.target}
            <input id={"in-" + f.name} list={"dl-" + f.name} bind:value={values[f.name]} oninput={changed} aria-invalid={errors[f.name] ? "true" : undefined} />
            <datalist id={"dl-" + f.name}>
              {#each options[f.target] ?? [] as o}<option value={o.id}>{o.label}</option>{/each}
            </datalist>
            {#if record?.data[f.name + "__label"]}<span class="hint">{record.data[f.name + "__label"]}</span>{/if}
          {:else if f.control === "manyToMany" && f.target}
            <select id={"in-" + f.name} multiple bind:value={values[f.name]} onchange={changed}>
              {#each options[f.target] ?? [] as o}<option value={o.id}>{o.label}</option>{/each}
            </select>
          {:else if f.control === "number" || f.control === "money" || f.control === "decimal"}
            <input id={"in-" + f.name} type="number" step={f.control === "number" && f.type === "integer" ? "1" : "any"} bind:value={values[f.name]} oninput={changed} aria-invalid={errors[f.name] ? "true" : undefined} />
          {:else if f.control === "date"}
            <input id={"in-" + f.name} type="date" bind:value={values[f.name]} oninput={changed} />
          {:else if f.control === "datetime"}
            <input id={"in-" + f.name} type="datetime-local" bind:value={values[f.name]} oninput={changed} />
          {:else}
            <input id={"in-" + f.name} type={f.control === "email" ? "email" : f.control === "url" ? "url" : "text"} bind:value={values[f.name]} oninput={changed} aria-invalid={errors[f.name] ? "true" : undefined} />
          {/if}
          {#if errors[f.name]}<span class="error">{errText(errors[f.name])}</span>{/if}
        </fieldset>
      {/each}
    </div>
    {#if message}<div class="card-body" role="alert" style="color: var(--destructive); padding-top: 0">{message}</div>{/if}
    <div class="card-body row" style="border-top: 1px solid var(--border); justify-content: flex-end">
      <button type="button" onclick={() => { if (!dirty || confirm(t("unsaved"))) { dirty = false; navigate(editing ? "/r/" + rk + "/" + id : "/r/" + rk); } }}>{t("cancel")}</button>
      <button class="primary" type="submit" disabled={busy}><Icon name="check-circle" />{editing ? t("save") : t("create")}</button>
    </div>
  </form>
{/if}
