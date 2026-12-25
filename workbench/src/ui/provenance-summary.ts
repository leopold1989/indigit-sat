import { FACTOR_EXPORT_FILES } from "../export-view.ts";

/**
 * 顶栏只读「冻结基线与已加载夹具」摘要。
 * 只整理已经读入的方案身份、授权因素计数和夹具读取状态，不求解，不改夹具。
 */

export const PROVENANCE_SUMMARY_TITLE = "冻结基线与已加载夹具";
export const AUTHORIZED_FACTOR_COUNT = Object.keys(FACTOR_EXPORT_FILES).length;
export const IDENTITY_PREFIX_HEX_LENGTH = 8;

export type ProvenanceLoadStatus = "loaded" | "pending" | "failed";

export interface ProvenanceIdentityView {
  schemeLabel: "方案 A" | "方案 B";
  schemeId: string;
  frozenIdentity: string;
  prefix: string;
}

export interface ProvenanceFixtureView {
  key: "compare" | "batch-compare" | "sweep-altitude" | "sweep-ltan" | "sweep-grid";
  filename: string;
  label: string;
  status: ProvenanceLoadStatus;
  statusLabel: "已加载" | "待读取" | "读取失败";
  reason: string | undefined;
}

export interface ProvenanceHonesty {
  outputMarking: "simulated";
  scientificStatus: "unverified";
  satReq007: "SAT-REQ-007: not_satisfied";
  stageF: "Stage F: not_met";
}

export interface ProvenanceSummary {
  title: typeof PROVENANCE_SUMMARY_TITLE;
  schemeA: ProvenanceIdentityView;
  schemeB: ProvenanceIdentityView;
  authorizedFactorCount: number;
  fixtures: readonly ProvenanceFixtureView[];
  honesty: ProvenanceHonesty;
}

export interface ProvenanceFixtureLoad {
  status: ProvenanceLoadStatus;
  reason?: string;
}

export interface ProvenanceSummaryInput {
  schemeAId: string;
  schemeAFrozenIdentity: string;
  schemeBId: string;
  schemeBFrozenIdentity: string;
  authorizedFactorCount?: number;
  compare: ProvenanceFixtureLoad;
  batchCompare: ProvenanceFixtureLoad;
  sweepAltitude: ProvenanceFixtureLoad;
  sweepLtan: ProvenanceFixtureLoad;
  sweepGrid: ProvenanceFixtureLoad;
}

const HONESTY: ProvenanceHonesty = {
  outputMarking: "simulated",
  scientificStatus: "unverified",
  satReq007: "SAT-REQ-007: not_satisfied",
  stageF: "Stage F: not_met",
};

const FIXTURES = [
  { key: "compare", filename: "compare.txt", label: "主对照" },
  { key: "batch-compare", filename: "batch-compare.json", label: "多方案权衡" },
  { key: "sweep-altitude", filename: "sweep-altitude.json", label: "轨道高度扫频" },
  { key: "sweep-ltan", filename: "sweep-ltan.json", label: "升交点地方时扫频" },
  { key: "sweep-grid", filename: "sweep-grid-altitude-ltan.json", label: "二维权衡网格" },
] as const;

/** 冻结身份前缀。完整 `sha256:...` 仍由调用方另行展示。 */
export function identityPrefix(frozenIdentity: string, hexLength = IDENTITY_PREFIX_HEX_LENGTH): string {
  const trimmed = frozenIdentity.trim();
  if (trimmed.length === 0) return "未冻结";
  const marker = "sha256:";
  if (trimmed.startsWith(marker) && trimmed.length > marker.length + hexLength) {
    return `${marker}${trimmed.slice(marker.length, marker.length + hexLength)}…`;
  }
  if (trimmed.length > hexLength + 1) return `${trimmed.slice(0, hexLength)}…`;
  return trimmed;
}

export function loadStatusLabel(status: ProvenanceLoadStatus): ProvenanceFixtureView["statusLabel"] {
  if (status === "loaded") return "已加载";
  if (status === "failed") return "读取失败";
  return "待读取";
}

export function fixtureStatusText(fixture: ProvenanceFixtureView): string {
  if (fixture.status === "failed") {
    const reason = fixture.reason?.trim() ?? "";
    return reason.length === 0 ? "读取失败" : `读取失败：${reason}`;
  }
  return fixture.statusLabel;
}

function identityView(schemeLabel: "方案 A" | "方案 B", schemeId: string, frozenIdentity: string): ProvenanceIdentityView {
  return {
    schemeLabel,
    schemeId,
    frozenIdentity,
    prefix: identityPrefix(frozenIdentity),
  };
}

function fixtureView(
  spec: (typeof FIXTURES)[number],
  load: ProvenanceFixtureLoad,
): ProvenanceFixtureView {
  const reason = load.status === "failed" ? load.reason : undefined;
  return {
    key: spec.key,
    filename: spec.filename,
    label: spec.label,
    status: load.status,
    statusLabel: loadStatusLabel(load.status),
    reason,
  };
}

/** 把方案冻结身份、三十项授权因素和五份夹具读取状态收成可单测的摘要。 */
export function buildProvenanceSummary(input: ProvenanceSummaryInput): ProvenanceSummary {
  const loads: Record<(typeof FIXTURES)[number]["key"], ProvenanceFixtureLoad> = {
    compare: input.compare,
    "batch-compare": input.batchCompare,
    "sweep-altitude": input.sweepAltitude,
    "sweep-ltan": input.sweepLtan,
    "sweep-grid": input.sweepGrid,
  };
  return {
    title: PROVENANCE_SUMMARY_TITLE,
    schemeA: identityView("方案 A", input.schemeAId, input.schemeAFrozenIdentity),
    schemeB: identityView("方案 B", input.schemeBId, input.schemeBFrozenIdentity),
    authorizedFactorCount: input.authorizedFactorCount ?? AUTHORIZED_FACTOR_COUNT,
    fixtures: FIXTURES.map((spec) => fixtureView(spec, loads[spec.key])),
    honesty: HONESTY,
  };
}
