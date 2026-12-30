<script lang="ts" module>
  // Iconoir solid icons, with Iconoir regular only when no proper solid icon exists (MIT, see tools/iconoir-LICENSE).
  const solidFiles = import.meta.glob("../../../packages/icons/solid/*.svg", { query: "?raw", import: "default", eager: true }) as Record<string, string>;
  const regularFiles = import.meta.glob("../../../packages/icons/regular/*.svg", { query: "?raw", import: "default", eager: true }) as Record<string, string>;
  function load(files: Record<string, string>) {
    const icons: Record<string, string> = {};
    for (const [path, svg] of Object.entries(files)) {
      icons[path.split("/").pop()!.replace(".svg", "")] = svg.replace("<svg ", '<svg class="icon-svg" aria-hidden="true" focusable="false" ');
    }
    return icons;
  }
  const solid = load(solidFiles);
  const regular = load(regularFiles);
  export const iconNames = [...new Set([...Object.keys(solid), ...Object.keys(regular)])].sort();
  function pick(name: string) {
    return solid[name] ?? regular[name] ?? solid["database"] ?? "";
  }
</script>

<script lang="ts">
  let { name, small = false }: { name: string; small?: boolean } = $props();
  const svg = $derived(pick(name).replace('class="icon-svg"', small ? 'class="icon-svg sm"' : 'class="icon-svg"'));
</script>

{@html svg}
