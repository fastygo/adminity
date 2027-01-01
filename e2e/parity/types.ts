export const PARITY_STATUSES = [
  "verified",
  "partial",
  "intentional-difference",
  "unverified",
] as const;

export type ParityStatus = (typeof PARITY_STATUSES)[number];

export interface VerifiedAt {
  adminityCommit: string | null;
  tungstenRef: string | null;
}

export interface ParityMatrixRow {
  id: string;
  area: string;
  feature: string;
  tungstenRef: string;
  tungstenBehavior: string;
  adminityBehavior: string;
  status: ParityStatus;
  scenarioIds: string[];
  verifiedAt: VerifiedAt;
  references?: string[];
  note: string;
}

export interface ParityMatrix {
  schemaVersion: 1;
  tungstenPinFile: string;
  tungstenRef: string;
  tungstenCommit: string;
  adminityCommit: string;
  updatedAt: string;
  rows: ParityMatrixRow[];
  /** AdminitY features that have no Tungsten counterpart and are not parity rows. */
  extensions?: ParityExtension[];
}

export interface ParityExtension {
  id: string;
  feature: string;
  behavior: string;
  note: string;
  references?: string[];
}

export interface ScenarioSpec {
  id: string;
  name: string;
  category: "auth" | "audit";
  matrixIds: string[];
  role: string;
  inputData: Record<string, unknown>;
  steps: string[];
  expectedOperationResult: string;
  expectedAvailableActions: string[];
  expectedStateAfterReload: string;
}

export type OutcomeStatus = "passed" | "failed" | "unsupported";

export interface ScenarioOutcome {
  scenarioId: string;
  app: "adminity" | "tungsten";
  status: OutcomeStatus;
  operationResult: string;
  availableActions: string[];
  stateAfterReload: string;
  durationMs: number;
  reason?: string;
}

export interface AppRunReport {
  app: "adminity" | "tungsten";
  ref: string;
  commit: string;
  outcomes: ScenarioOutcome[];
}

export interface ParityRunReport {
  runAt: string;
  mode: "adminity" | "tungsten" | "both";
  tungstenRef: string;
  adminity?: AppRunReport;
  tungsten?: AppRunReport;
}
