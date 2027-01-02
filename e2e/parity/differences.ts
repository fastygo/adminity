import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import type { ParityMatrix } from "./types.ts";

export const DIFFERENCES_REL = "e2e/parity/DIFFERENCES.md";

type RegistryEntry = {
  id: string;
  differs: string;
  better: string;
  decided: string;
  tests: string[];
};

function parseRegistry(text: string): RegistryEntry[] {
  const entries: RegistryEntry[] = [];
  const parts = text.split(/^## /m).slice(1);
  for (const part of parts) {
    const lines = part.split(/\n/);
    const id = lines[0].trim();
    const body = lines.slice(1).join("\n");
    const field = (label: string) => {
      const m = body.match(new RegExp("^- " + label + ":\\s*(.+)$", "m"));
      return m ? m[1].trim() : "";
    };
    const testLine = field("Test");
    const tests = [...testLine.matchAll(/`([^`]+)`/g)].map((m) => m[1]);
    entries.push({
      id,
      differs: field("What differs"),
      better: field("Why ours is better"),
      decided: field("Decided by"),
      tests,
    });
  }
  return entries;
}

function testExists(repoRoot: string, ref: string): boolean {
  const scenario = ref.match(/^e2e\/parity\/scenarios\.ts scenario ([A-Za-z0-9_-]+)$/);
  if (scenario) {
    const src = readFileSync(join(repoRoot, "e2e/parity/scenarios.ts"), "utf8");
    return src.includes('id: "' + scenario[1] + '"');
  }
  const path = ref.split(" ")[0];
  const candidates = [join(repoRoot, path), join(repoRoot, "node_modules/@fastygo/core-workspace", path.replace(/^core\//, ""))];
  if (path.startsWith("core/")) {
    candidates.push(join(repoRoot, "node_modules/@fastygo/core-workspace", path.slice("core/".length)));
  }
  return candidates.some((c) => existsSync(c));
}

export function validateDifferenceRegistry(repoRoot: string, matrix: ParityMatrix): string[] {
  const errors: string[] = [];
  const path = join(repoRoot, DIFFERENCES_REL);
  if (!existsSync(path)) {
    return ["Missing intentional-difference registry: " + DIFFERENCES_REL];
  }
  const entries = parseRegistry(readFileSync(path, "utf8"));
  const byId = new Map(entries.map((e) => [e.id, e]));
  const intentional = matrix.rows.filter((r) => r.status === "intentional-difference");
  for (const row of intentional) {
    const entry = byId.get(row.id);
    if (!entry) {
      errors.push("Divergence " + row.id + " is intentional-difference but has no entry in " + DIFFERENCES_REL);
      continue;
    }
    if (!entry.differs || !entry.better || !entry.decided) {
      errors.push("Registry entry " + row.id + " must record what differs, why ours is better, and who decided it");
    }
    if (entry.tests.length === 0) {
      errors.push("Registry entry " + row.id + " has no test in our suite");
      continue;
    }
    for (const test of entry.tests.filter((t) => t.includes("/") || t.includes("."))) {
      if (!testExists(repoRoot, test)) {
        errors.push("Registry entry " + row.id + " references missing test " + test);
      }
    }
  }
  const intentionalIds = new Set(intentional.map((r) => r.id));
  for (const entry of entries) {
    if (!intentionalIds.has(entry.id)) {
      errors.push("Registry entry " + entry.id + " does not match an intentional-difference matrix row");
    }
  }
  return errors;
}
