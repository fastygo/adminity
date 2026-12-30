<script lang="ts" module>
  // Iconoir solid icons, bundled into the app (MIT, see tools/iconoir-LICENSE).
  const files = import.meta.glob("../../../packages/icons/solid/*.svg", { query: "?raw", import: "default", eager: true }) as Record<string, string>;
  const icons: Record<string, string> = {};
  for (const [path, svg] of Object.entries(files)) {
    icons[path.split("/").pop()!.replace(".svg", "")] = svg.replace("<svg ", '<svg class="icon-svg" aria-hidden="true" focusable="false" ');
  }
  export const iconNames = Object.keys(icons).sort();
</script>

<script lang="ts">
  let { name, small = false }: { name: string; small?: boolean } = $props();
  const svg = $derived((icons[name] ?? icons["database"] ?? "").replace('class="icon-svg"', small ? 'class="icon-svg sm"' : 'class="icon-svg"'));
</script>

{@html svg}
