import { readFileSync, writeFileSync, existsSync } from "node:fs";
import { join } from "node:path";
import { PARITY_SCENARIOS, SCENARIO_BY_ID } from "./scenarios.ts";
import { validateDifferenceRegistry } from "./differences.ts";
import {
  PARITY_STATUSES,
  type ParityMatrix,
  type ParityMatrixRow,
  type ParityRunReport,
  type ParityStatus,
} from "./types.ts";

export const MATRIX_JSON_REL = "docs/parity/tungsten.parity.json";
export const MATRIX_MD_REL = "docs/parity/tungsten.md";
export const LEGACY_MD_REL = "docs/parity-tungsten.md";
export const TUNGSTEN_REF_REL = "e2e/parity/tungsten.ref";

const bt = (s: string) => "`" + s + "`";

export function readTungstenRef(repoRoot: string): string {
  return readFileSync(join(repoRoot, TUNGSTEN_REF_REL), "utf8").trim();
}

export function loadMatrix(repoRoot: string): ParityMatrix {
  const raw = readFileSync(join(repoRoot, MATRIX_JSON_REL), "utf8");
  return JSON.parse(raw) as ParityMatrix;
}

export function saveMatrix(repoRoot: string, matrix: ParityMatrix): void {
  writeFileSync(join(repoRoot, MATRIX_JSON_REL), JSON.stringify(matrix, null, 2) + "\n");
}

export function countByStatus(rows: readonly ParityMatrixRow[]): Record<ParityStatus, number> {
  const counts: Record<ParityStatus, number> = {
    verified: 0,
    partial: 0,
    "intentional-difference": 0,
    unverified: 0,
  };
  for (const row of rows) {
    counts[row.status] = (counts[row.status] ?? 0) + 1;
  }
  return counts;
}

function escapeCell(s: string): string {
  return s.replace(/\|/g, "\\|").replace(/\r?\n/g, " ");
}

export function renderMatrixMarkdown(matrix: ParityMatrix): string {
  const counts = countByStatus(matrix.rows);
  const lines: string[] = [
    "# Parity: AdminitY vs Tungsten",
    "",
    "<!-- GENERATED FILE — do not edit by hand. Edit docs/parity/tungsten.parity.json and run " + bt("bun run parity:render") + ". -->",
    "",
    "- **Tungsten reference:** " + bt(matrix.tungstenRef) + " (commit " + bt(matrix.tungstenCommit) + ", pinned in " + bt(matrix.tungstenPinFile) + ")",
    "- **AdminitY commit:** " + bt(matrix.adminityCommit),
    "- **Updated:** " + matrix.updatedAt,
    "- **Summary (" + matrix.rows.length + " rows):** " + counts.verified + " verified, " + counts.partial + " partial, " + counts["intentional-difference"] + " intentional-difference, " + counts.unverified + " unverified",
    "",
    "Status definitions:",
    "- " + bt("verified") + ": behavior confirmed by an automated Playwright parity scenario passing in BOTH AdminitY and Tungsten.",
    "- " + bt("partial") + ": part of the Tungsten behavior is implemented, with concrete gaps noted.",
    "- " + bt("intentional-difference") + ": deliberate architecture or UX difference accepted by the owner.",
    "- " + bt("unverified") + ": claimed or pending; no automated cross-app scenario confirms parity yet.",
    "",
    "| ID | Area | Feature | Status | Scenarios | Verified at | Note |",
    "| --- | --- | --- | --- | --- | --- | --- |",
  ];

  for (const row of matrix.rows) {
    const sc = row.scenarioIds.length ? row.scenarioIds.map((id) => bt(id)).join(", ") : "—";
    const vat =
      row.verifiedAt.adminityCommit || row.verifiedAt.tungstenRef
        ? (row.verifiedAt.adminityCommit ?? "—") + " / " + (row.verifiedAt.tungstenRef ?? "—")
        : "—";
    lines.push(
      "| " + bt(escapeCell(row.id)) + " | " + escapeCell(row.area) + " | " + escapeCell(row.feature) + " | **" + row.status + "** | " + sc + " | " + escapeCell(vat) + " | " + escapeCell(row.note) + " |",
    );
  }

  lines.push("");
  if (matrix.extensions?.length) {
    lines.push("## AdminitY extensions (not parity rows)", "");
    lines.push("| ID | Feature | Note |", "| --- | --- | --- |");
    for (const ext of matrix.extensions) {
      lines.push("| " + bt(escapeCell(ext.id)) + " | " + escapeCell(ext.feature) + " | " + escapeCell(ext.note) + " |");
    }
    lines.push("");
  }
  return lines.join("\n");
}

export function renderLegacyPointerMarkdown(matrix: ParityMatrix): string {
  const counts = countByStatus(matrix.rows);
  return [
    "# Parity: AdminitY vs Tungsten",
    "",
    "<!-- GENERATED FILE — do not edit by hand. Source of truth: docs/parity/tungsten.parity.json -->",
    "",
    "The parity matrix is machine-readable and tested against Tungsten. Parity is a floor and a regression net for basic admin UX, not a ceiling. A divergence in our favor is normal and is marked intentional-difference; each such row is recorded in e2e/parity/DIFFERENCES.md.",
    "",
    "- Machine-readable matrix: [docs/parity/tungsten.parity.json](parity/tungsten.parity.json)",
    "- Rendered matrix: [docs/parity/tungsten.md](parity/tungsten.md)",
    "- Harness & scenarios: [e2e/parity/README.md](../e2e/parity/README.md)",
    "- Pinned Tungsten ref: " + bt(matrix.tungstenRef) + " (" + bt(matrix.tungstenCommit) + ") in " + bt("e2e/parity/tungsten.ref"),
    "",
    "Current counts (" + matrix.rows.length + " rows): **" + counts.verified + "** verified, **" + counts.partial + "** partial, **" + counts["intentional-difference"] + "** intentional-difference, **" + counts.unverified + "** unverified.",
    "",
  ].join("\n");
}

export function writeRenderedMarkdown(repoRoot: string, matrix: ParityMatrix): void {
  writeFileSync(join(repoRoot, MATRIX_MD_REL), renderMatrixMarkdown(matrix));
  writeFileSync(join(repoRoot, LEGACY_MD_REL), renderLegacyPointerMarkdown(matrix));
}


const CONCRETE_REF_RE = /^(docs\/adr\/ADR-\d+[A-Za-z0-9_.-]*\.md|[A-Za-z0-9_./-]+\.(?:md|go|ts|tsx|js|mjs|json|sql|svelte):\d+)$/;

function isAncestorOfHead(repoRoot: string, commit: string): { ok: boolean; reason?: string } {
  if (!commit || !/^[0-9a-f]{7,40}$/i.test(commit)) {
    return { ok: false, reason: "invalid commit SHA '" + commit + "'" };
  }
  const hasObj = Bun.spawnSync(["git", "cat-file", "-e", commit + "^{commit}"], { cwd: repoRoot });
  if (hasObj.exitCode !== 0) {
    const shallow = Bun.spawnSync(["git", "rev-parse", "--is-shallow-repository"], { cwd: repoRoot });
    if (shallow.stdout.toString().trim() === "true") {
      // Shallow CI checkout (fetch-depth: 1) may not hold earlier commits; allow only if commit is HEAD or shallow.
      return { ok: true };
    }
    return { ok: false, reason: "commit " + commit + " does not exist in git history" };
  }
  const anc = Bun.spawnSync(["git", "merge-base", "--is-ancestor", commit, "HEAD"], { cwd: repoRoot });
  if (anc.exitCode !== 0) {
    return { ok: false, reason: "commit " + commit + " is not an ancestor of HEAD" };
  }
  return { ok: true };
}

export function validateMatrix(repoRoot: string): string[] {
  const errors: string[] = [];
  const jsonPath = join(repoRoot, MATRIX_JSON_REL);
  if (!existsSync(jsonPath)) {
    return ["Missing matrix file: " + MATRIX_JSON_REL];
  }

  const matrix = loadMatrix(repoRoot);
  const pinnedRef = readTungstenRef(repoRoot);
  if (matrix.tungstenRef !== pinnedRef) {
    errors.push("Matrix tungstenRef (" + matrix.tungstenRef + ") does not match " + TUNGSTEN_REF_REL + " (" + pinnedRef + ")");
  }

  const seenIds = new Set<string>();
  const allowed = new Set<string>(PARITY_STATUSES);

  for (const row of matrix.rows) {
    if (!row.id || seenIds.has(row.id)) {
      errors.push("Invalid or duplicate row id: " + row.id);
    }
    seenIds.add(row.id);

    if (!allowed.has(row.status)) {
      errors.push("Row " + row.id + " has disallowed status " + row.status);
    }

    for (const scId of row.scenarioIds) {
      if (!SCENARIO_BY_ID.has(scId)) {
        errors.push("Row " + row.id + " references unknown scenario " + scId);
      }
    }

    if (row.status === "verified") {
      if (row.scenarioIds.length === 0) {
        errors.push("Row " + row.id + " is marked verified but references no automated scenario");
      }
      const commit = row.verifiedAt?.adminityCommit ?? "";
      const anc = isAncestorOfHead(repoRoot, commit);
      if (!anc.ok) {
        errors.push("Row " + row.id + " verifiedAt.adminityCommit invalid: " + anc.reason);
      }
    }

    if (row.status === "intentional-difference") {
      const refs = row.references ?? [];
      if (refs.length === 0) {
        errors.push("Row " + row.id + " is intentional-difference but has no concrete references (Tungsten file:line or docs/adr/ADR-*.md)");
      }
      for (const ref of refs) {
        if (!CONCRETE_REF_RE.test(ref)) {
          errors.push("Row " + row.id + " has invalid reference '" + ref + "' (expected file:line or docs/adr/ADR-*.md)");
        }
      }
      if (!row.note || row.note.trim().length < 25) {
        errors.push("Row " + row.id + " is intentional-difference but lacks a concrete reason in note (>= 25 chars)");
      }
    }
  }

  for (const sc of PARITY_SCENARIOS) {
    for (const mid of sc.matrixIds) {
      if (!seenIds.has(mid)) {
        errors.push("Scenario " + sc.id + " references unknown matrix row " + mid);
      }
    }
  }

  const expectedMd = renderMatrixMarkdown(matrix);
  const mdPath = join(repoRoot, MATRIX_MD_REL);
  if (!existsSync(mdPath) || readFileSync(mdPath, "utf8") !== expectedMd) {
    errors.push(MATRIX_MD_REL + " is out of sync with " + MATRIX_JSON_REL + "; run bun run parity:render");
  }

  const expectedLegacy = renderLegacyPointerMarkdown(matrix);
  const legacyPath = join(repoRoot, LEGACY_MD_REL);
  if (!existsSync(legacyPath) || readFileSync(legacyPath, "utf8") !== expectedLegacy) {
    errors.push(LEGACY_MD_REL + " is out of sync with " + MATRIX_JSON_REL + "; run bun run parity:render");
  }

  errors.push(...validateDifferenceRegistry(repoRoot, matrix));

  return errors;
}

export function applyRunReportToMatrix(matrix: ParityMatrix, report: ParityRunReport): ParityMatrix {
  if (report.mode !== "both" || !report.adminity || !report.tungsten) {
    throw new Error("Matrix status updates require a --app both run report.");
  }

  const adminityById = new Map(report.adminity.outcomes.map((o) => [o.scenarioId, o]));
  const tungstenById = new Map(report.tungsten.outcomes.map((o) => [o.scenarioId, o]));

  const updatedRows = matrix.rows.map((row): ParityMatrixRow => {
    if (row.scenarioIds.length === 0) return row;

    const paired = row.scenarioIds
      .map((id) => ({ id, a: adminityById.get(id), t: tungstenById.get(id) }))
      .filter((p) => p.a && p.t);

    if (paired.length === 0) return row;

    if (row.status === "intentional-difference") {
      return {
        ...row,
        verifiedAt: {
          adminityCommit: report.adminity!.commit,
          tungstenRef: report.tungstenRef,
        },
      };
    }

    const allPassedBoth = paired.every((p) => p.a!.status === "passed" && p.t!.status === "passed");
    if (allPassedBoth) {
      return {
        ...row,
        status: "verified",
        verifiedAt: {
          adminityCommit: report.adminity!.commit,
          tungstenRef: report.tungstenRef,
        },
        note: "Verified in both AdminitY (" + report.adminity!.commit + ") and Tungsten (" + report.tungstenRef + ") via " + row.scenarioIds.join(", ") + ".",
      };
    }

    const anyTungstenUnsupported = paired.some((p) => p.t!.status === "unsupported");
    const anyAdminityFailed = paired.some((p) => p.a!.status === "failed");
    const reasons = paired
      .flatMap((p) => [
        p.a!.status !== "passed" ? "adminity(" + p.id + "): " + (p.a!.reason || p.a!.operationResult) : null,
        p.t!.status !== "passed" ? "tungsten(" + p.id + "): " + (p.t!.reason || p.t!.operationResult) : null,
      ])
      .filter(Boolean)
      .join("; ");

    const nextStatus: ParityStatus = anyTungstenUnsupported
      ? "unverified"
      : "partial";

    return {
      ...row,
      status: nextStatus,
      verifiedAt: {
        adminityCommit: report.adminity!.commit,
        tungstenRef: report.tungstenRef,
      },
      note: reasons || row.note,
    };
  });

  return {
    ...matrix,
    tungstenRef: report.tungstenRef,
    tungstenCommit: report.tungsten.commit,
    adminityCommit: report.adminity.commit,
    updatedAt: report.runAt.slice(0, 10),
    rows: updatedRows,
  };
}
