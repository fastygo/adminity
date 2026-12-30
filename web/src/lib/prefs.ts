// Theme (system / light / dark), skin (sky / minimal / grafite) and locale preferences.
export type Theme = "system" | "light" | "dark";
export type Skin = "sky" | "minimal" | "grafite";
export const skins: Skin[] = ["sky", "minimal", "grafite"];

const read = (k: string) => { try { return localStorage.getItem(k); } catch { return null; } };
const write = (k: string, v: string) => { try { localStorage.setItem(k, v); } catch {} };

export function getTheme(): Theme {
  const t = read("adminity.theme");
  return t === "light" || t === "dark" ? t : "system";
}
export function applyTheme(t: Theme) {
  write("adminity.theme", t);
  const dark = t === "dark" || (t === "system" && matchMedia("(prefers-color-scheme: dark)").matches);
  document.documentElement.classList.toggle("dark", dark);
}
export function getSkin(): Skin {
  const s = read("adminity.skin");
  return s === "minimal" || s === "grafite" ? s : "sky";
}
export function applySkin(s: Skin) {
  write("adminity.skin", s);
  document.documentElement.dataset.skin = s;
}
export function watchSystemTheme(cb: () => void) {
  const mq = matchMedia("(prefers-color-scheme: dark)");
  mq.addEventListener("change", cb);
  return () => mq.removeEventListener("change", cb);
}
