import { api, setCsrf, type Resource } from "./api";
import { detectLocale, translate, type Locale } from "./i18n";

export type Plugin = { name: string; label: string; icon: string; superOnly: boolean };
export type Tenant = { id: string; name: string };
export type TenancyInfo = { label?: string; current: Tenant; tenants: Tenant[] };
export type Me = { user: { id: string; username: string; name: string; role: string }; csrf: string; impersonator: string; can: Record<string, string[]> };

export const app = $state({
  ready: false,
  me: null as Me | null,
  brand: "Adminity",
  dev: false,
  resources: [] as Resource[],
  plugins: [] as Plugin[],
  trash: {} as Record<string, number>,
  tenancy: null as TenancyInfo | null,
  tenantSeq: 0,
  locale: detectLocale() as Locale,
  toasts: [] as { id: number; text: string; error: boolean }[],
});

export function t(k: string): string {
  return translate(app.locale, k);
}

export function setLocale(l: Locale) {
  app.locale = l;
  try { localStorage.setItem("adminity.locale", l); } catch {}
  document.documentElement.lang = l;
}

let seq = 0;
export function toast(text: string, error = false) {
  const id = ++seq;
  app.toasts.push({ id, text, error });
  setTimeout(() => (app.toasts = app.toasts.filter((x) => x.id !== id)), 4000);
}

export function can(resourceKey: string, op: string): boolean {
  return !!app.me?.can[resourceKey]?.includes(op);
}

export async function loadMe(): Promise<boolean> {
  try {
    const me = await api<Me>("/auth/me");
    setCsrf(me.csrf);
    app.me = me;
    return true;
  } catch {
    app.me = null;
    return false;
  }
}

export async function loadMeta() {
  const m = await api<{ brand: string; dev: boolean; resources: Resource[]; plugins: Plugin[]; trash: Record<string, number>; tenancy?: TenancyInfo | null; me: Me }>("/meta");
  app.brand = m.brand;
  app.dev = m.dev;
  app.resources = m.resources ?? [];
  app.plugins = m.plugins ?? [];
  app.trash = m.trash ?? {};
  app.tenancy = m.tenancy ?? null;
  app.me = m.me;
  setCsrf(m.me.csrf);
}

export async function switchTenant(id: string) {
  await api("/tenant", { method: "POST", body: JSON.stringify({ id }) });
  await loadMeta();
  app.tenantSeq += 1;
}

export function findResource(dataset: string, collection: string): Resource | undefined {
  return app.resources.find((r) => r.dataset === dataset && r.collection === collection);
}
