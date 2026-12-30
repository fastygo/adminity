import { defineConfig } from "vitest/config";
import { svelte } from "@sveltejs/vite-plugin-svelte";

// The build goes straight into the Go binary's embed directory.
export default defineConfig({
  plugins: [svelte()],
  base: "./",
  build: { outDir: "../cmd/adminity/dist", emptyOutDir: true },
  server: { proxy: { "/admin/api": "http://127.0.0.1:8080" } },
  resolve: { conditions: ["browser"] },
  test: { environment: "jsdom", env: { TZ: "Europe/Moscow" } },
});
