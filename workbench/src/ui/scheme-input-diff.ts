/**
 * `#compare` 双方案输入参数差异。
 * 只读取已经加载的方案 A / 方案 B 夹具字段，不编造缺省值，不求解。
 * 差值是中立的 B − A，不是排名。缺失统一写成「缺失」。
 */

import { isRecord } from "../json.ts";
import {
  STATIC_FIELDS,
  arrayFields,
  readPath,
  type FieldSpec,
} from "./scheme-input-diff-fields.ts";

export const SCHEME_INPUT_DIFF_MISSING = "缺失";
export const SCHEME_INPUT_DIFF_VIEW_DIFF = "diff";
export const SCHEME_INPUT_DIFF_VIEW_ALL = "all";
export const SCHEME_INPUT_DIFF_IDENTICAL_NOTE =
  "两方案在已提取的输入参数上完全一致。";
export const SCHEME_INPUT_DIFF_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

export type SchemeInputDiffViewId =
  | typeof SCHEME_INPUT_DIFF_VIEW_DIFF
  | typeof SCHEME_INPUT_DIFF_VIEW_ALL;

export interface SchemeInputDiffViewOption {
  id: SchemeInputDiffViewId;
  label: string;
}

export const SCHEME_INPUT_DIFF_VIEW_OPTIONS: readonly SchemeInputDiffViewOption[] = [
  { id: SCHEME_INPUT_DIFF_VIEW_DIFF, label: "仅差异" },
  { id: SCHEME_INPUT_DIFF_VIEW_ALL, label: "全部参数" },
];

export interface SchemeInputDiffIdentity {
  schemeLabel: "方案 A" | "方案 B";
  schemeId: string;
  sourceSha256: string;
  frozenIdentity: string;
}

export interface SchemeInputDiffRow {
  key: string;
  name: string;
  unit: string;
  schemeA: string;
  schemeB: string;
  delta: string;
  same: boolean;
}

export interface SchemeInputDiffReport {
  identityA: SchemeInputDiffIdentity;
  identityB: SchemeInputDiffIdentity;
  rows: readonly SchemeInputDiffRow[];
  identical: boolean;
}

export interface SchemeInputDiffInput {
  schemeA: unknown;
  schemeB: unknown;
  schemeAId?: string;
  schemeBId?: string;
  schemeASourceSha256?: string;
  schemeBSourceSha256?: string;
  schemeAFrozenIdentity?: string;
  schemeBFrozenIdentity?: string;
}

export function isSchemeInputDiffViewId(value: string): value is SchemeInputDiffViewId {
  return value === SCHEME_INPUT_DIFF_VIEW_DIFF || value === SCHEME_INPUT_DIFF_VIEW_ALL;
}

export function buildSchemeInputDiff(input: SchemeInputDiffInput): SchemeInputDiffReport {
  const specs = [...STATIC_FIELDS, ...arrayFields(input.schemeA, input.schemeB)];
  const rows: SchemeInputDiffRow[] = [];
  for (const spec of specs) {
    const left = readField(input.schemeA, spec);
    const right = readField(input.schemeB, spec);
    if (!left.present && !right.present) continue;
    rows.push(diffRow(spec, left, right));
  }
  return {
    identityA: identityOf("方案 A", input.schemeA, input.schemeAId, input.schemeASourceSha256, input.schemeAFrozenIdentity),
    identityB: identityOf("方案 B", input.schemeB, input.schemeBId, input.schemeBSourceSha256, input.schemeBFrozenIdentity),
    rows,
    identical: rows.every((row) => row.same),
  };
}

export function filterSchemeInputDiffRows(
  rows: readonly SchemeInputDiffRow[],
  view: SchemeInputDiffViewId,
): SchemeInputDiffRow[] {
  if (view === SCHEME_INPUT_DIFF_VIEW_ALL) return [...rows];
  return rows.filter((row) => !row.same);
}

export function formatSchemeInputDiffMarkdown(
  report: SchemeInputDiffReport,
  view: SchemeInputDiffViewId = SCHEME_INPUT_DIFF_VIEW_ALL,
): string {
  const rows = filterSchemeInputDiffRows(report.rows, view);
  const lines: string[] = [
    "# 方案 A / B 输入参数差异",
    "",
    `- 方案 A: \`${publishedText(report.identityA.schemeId)}\``,
    `- 方案 A 源 SHA-256: \`${publishedText(report.identityA.sourceSha256)}\``,
    `- 方案 A 冻结身份: \`${publishedText(report.identityA.frozenIdentity)}\``,
    `- 方案 B: \`${publishedText(report.identityB.schemeId)}\``,
    `- 方案 B 源 SHA-256: \`${publishedText(report.identityB.sourceSha256)}\``,
    `- 方案 B 冻结身份: \`${publishedText(report.identityB.frozenIdentity)}\``,
    `- 筛选: ${view === SCHEME_INPUT_DIFF_VIEW_ALL ? "全部参数" : "仅差异"}`,
    `- 已提取字段完全一致: ${report.identical ? "是" : "否"}`,
    "- 输出标记: `simulated`",
    "- 科学状态: `unverified`",
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    "",
    "本表只抄工作台已经加载的方案 A 与方案 B 夹具输入字段。缺值保持缺失。差值是中立的 B − A，不排名，不求解。这些输入不是测量，也不是独立验证参考。",
    "",
  ];
  if (report.identical) {
    lines.push(SCHEME_INPUT_DIFF_IDENTICAL_NOTE, "");
  }
  if (rows.length === 0) {
    lines.push(report.identical ? "当前筛选没有差异行。" : "没有可列出的已加载输入字段。", "");
  } else {
    lines.push("| 参数 | 单位 | 方案 A | 方案 B | 差值 B − A | 相同 |");
    lines.push("|---|---|---|---|---|---|");
    for (const row of rows) {
      lines.push(
        `| ${markdownCell(row.name)} | ${markdownCell(row.unit)} | ${markdownCell(row.schemeA)} | ${markdownCell(row.schemeB)} | ${markdownCell(row.delta)} | ${row.same ? "是" : "否"} |`,
      );
    }
    lines.push("");
  }
  lines.push(SCHEME_INPUT_DIFF_HONESTY, "");
  lines.push("SAT-REQ-007: not_satisfied。Stage F: not_met。");
  return `${lines.join("\n")}\n`;
}

function diffRow(
  spec: FieldSpec,
  left: FieldRead,
  right: FieldRead,
): SchemeInputDiffRow {
  const unit = left.unit ?? right.unit ?? SCHEME_INPUT_DIFF_MISSING;
  const schemeA = left.present ? left.text : SCHEME_INPUT_DIFF_MISSING;
  const schemeB = right.present ? right.text : SCHEME_INPUT_DIFF_MISSING;
  const same = left.present && right.present && left.text === right.text && (left.unit ?? "") === (right.unit ?? "");
  return {
    key: spec.key,
    name: spec.name,
    unit: left.present || right.present ? unit : SCHEME_INPUT_DIFF_MISSING,
    schemeA,
    schemeB,
    delta: deltaText(left, right, same),
    same,
  };
}

function deltaText(left: FieldRead, right: FieldRead, same: boolean): string {
  if (!left.present || !right.present) return SCHEME_INPUT_DIFF_MISSING;
  if (left.numeric !== undefined && right.numeric !== undefined) {
    if ((left.unit ?? "") !== (right.unit ?? "")) return "文本变化";
    const delta = right.numeric - left.numeric;
    return Number.isFinite(delta) ? String(delta) : SCHEME_INPUT_DIFF_MISSING;
  }
  return same ? "相同" : "文本变化";
}

interface FieldRead {
  present: boolean;
  text: string;
  unit: string | undefined;
  numeric: number | undefined;
}

function readField(scheme: unknown, spec: FieldSpec): FieldRead {
  const value = readPath(scheme, spec.path);
  if (value === undefined) {
    return { present: false, text: SCHEME_INPUT_DIFF_MISSING, unit: undefined, numeric: undefined };
  }
  const unitValue = spec.unitPath === undefined ? undefined : readPath(scheme, spec.unitPath);
  const unit = typeof unitValue === "string" && unitValue.trim().length > 0 ? unitValue : undefined;
  if (typeof value === "number") {
    if (!Number.isFinite(value)) {
      return { present: false, text: SCHEME_INPUT_DIFF_MISSING, unit, numeric: undefined };
    }
    return { present: true, text: String(value), unit, numeric: value };
  }
  if (typeof value === "string") {
    const trimmed = value.trim();
    if (trimmed.length === 0) {
      return { present: false, text: SCHEME_INPUT_DIFF_MISSING, unit, numeric: undefined };
    }
    return { present: true, text: trimmed, unit, numeric: undefined };
  }
  if (typeof value === "boolean") {
    return { present: true, text: value ? "true" : "false", unit, numeric: undefined };
  }
  return { present: false, text: SCHEME_INPUT_DIFF_MISSING, unit, numeric: undefined };
}

function identityOf(
  schemeLabel: "方案 A" | "方案 B",
  scheme: unknown,
  schemeId: string | undefined,
  sourceSha256: string | undefined,
  frozenIdentity: string | undefined,
): SchemeInputDiffIdentity {
  const jsonId = isRecord(scheme) && typeof scheme.id === "string" ? scheme.id : "";
  return {
    schemeLabel,
    schemeId: publishedText(schemeId && schemeId.trim().length > 0 ? schemeId : jsonId),
    sourceSha256: publishedText(sourceSha256 ?? ""),
    frozenIdentity: publishedText(frozenIdentity ?? ""),
  };
}

function publishedText(value: string): string {
  const trimmed = value.trim();
  return trimmed.length === 0 ? SCHEME_INPUT_DIFF_MISSING : trimmed;
}

function markdownCell(value: string): string {
  return value.replaceAll("|", "\\|").replaceAll("\n", " ");
}
