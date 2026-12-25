/**
 * `#compare` 四方案预计算汇总的任意两套预设只读差值。
 * 只读取已经加载的 batch-compare 行，不编造缺省值，不求解。
 * 差值是中立的 对比 − 基准，不是排名。缺失统一写成「缺失」，不参与减法。
 */

import { parsePublishedFinite } from "../published.ts";
import type { BatchCompareReport, BatchCompareRow } from "../types.ts";

export const BATCH_PAIR_DIFF_MISSING = "缺失";
export const BATCH_PAIR_DIFF_DEFAULT_BASE = "scheme-a";
export const BATCH_PAIR_DIFF_DEFAULT_COMPARE = "scheme-6u-dd";
export const BATCH_PAIR_DIFF_SAME_NOTE =
  "基准方案与对比方案相同，不计算差值。";
export const BATCH_PAIR_DIFF_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

export const BATCH_PAIR_DIFF_METRICS = [
  { key: "altitude_m", name: "轨道高度", unit: "m" },
  { key: "ltan_hours", name: "升交点地方时 LTAN", unit: "h" },
  { key: "illumination_sunlit_fraction", name: "日照分数", unit: "1" },
  { key: "eclipse_duration_s", name: "地影时长", unit: "s" },
  { key: "array_generation_w", name: "帆板发电", unit: "W" },
  { key: "bus_load_w", name: "母线负载", unit: "W" },
  { key: "power_margin_w", name: "功率裕度", unit: "W" },
  { key: "body_temperature_envelope_low_k", name: "本体温度包络低值", unit: "K" },
  { key: "body_temperature_envelope_high_k", name: "本体温度包络高值", unit: "K" },
  { key: "array_temperature_envelope_low_k", name: "帆板温度包络低值", unit: "K" },
  { key: "array_temperature_envelope_high_k", name: "帆板温度包络高值", unit: "K" },
] as const;

export type BatchPairDiffMetricKey = (typeof BATCH_PAIR_DIFF_METRICS)[number]["key"];

export interface BatchPairDiffIdentity {
  schemeId: string;
  schemeName: string;
  sourceSha256: string;
  frozenIdentity: string;
}

export interface BatchPairDiffRow {
  key: BatchPairDiffMetricKey;
  name: string;
  unit: string;
  base: string;
  compare: string;
  delta: string;
}

export interface BatchPairDiffReport {
  base: BatchPairDiffIdentity;
  compare: BatchPairDiffIdentity;
  rows: readonly BatchPairDiffRow[];
  sameScheme: boolean;
}

export interface BatchPairDiffSelection {
  baseId: string;
  compareId: string;
}

export function swapBatchPairDiffSelection(selection: BatchPairDiffSelection): BatchPairDiffSelection {
  return { baseId: selection.compareId, compareId: selection.baseId };
}

export function batchPairDiffSchemeOptions(report: BatchCompareReport): readonly BatchPairDiffIdentity[] {
  return report.rows.map((row) => identityOf(row, row.scheme_id));
}

export function buildBatchPairDiff(
  report: BatchCompareReport,
  baseId: string,
  compareId: string,
): BatchPairDiffReport {
  const baseRow = findRow(report, baseId);
  const compareRow = findRow(report, compareId);
  const sameScheme = baseId.trim().length > 0 && baseId === compareId && baseRow !== undefined;
  const rows = BATCH_PAIR_DIFF_METRICS.map((metric) => diffRow(metric, baseRow, compareRow, sameScheme));
  return {
    base: identityOf(baseRow, baseId),
    compare: identityOf(compareRow, compareId),
    rows,
    sameScheme,
  };
}

export function formatBatchPairDiffMarkdown(report: BatchPairDiffReport): string {
  const lines: string[] = [
    "# 预设方案只读差值对照",
    "",
    `- 基准方案: \`${publishedText(report.base.schemeId)}\``,
    `- 基准方案名称: ${publishedText(report.base.schemeName)}`,
    `- 基准源 SHA-256: \`${publishedText(report.base.sourceSha256)}\``,
    `- 基准冻结身份: \`${publishedText(report.base.frozenIdentity)}\``,
    `- 对比方案: \`${publishedText(report.compare.schemeId)}\``,
    `- 对比方案名称: ${publishedText(report.compare.schemeName)}`,
    `- 对比源 SHA-256: \`${publishedText(report.compare.sourceSha256)}\``,
    `- 对比冻结身份: \`${publishedText(report.compare.frozenIdentity)}\``,
    "- 差值: 对比 − 基准",
    "- 输出标记: `simulated`",
    "- 科学状态: `unverified`",
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    "",
    "本表只对工作台已经加载的四方案预计算汇总做展示层减法。只使用夹具里真实存在的数值字段。缺值保持缺失，不参与减法。不排名，不求解。这些数字不是测量，也不是独立验证参考。",
    "",
  ];
  if (report.sameScheme) {
    lines.push(BATCH_PAIR_DIFF_SAME_NOTE, "");
  }
  lines.push("| 指标 | 单位 | 基准 | 对比 | 差值 对比 − 基准 |");
  lines.push("|---|---|---|---|---|");
  for (const row of report.rows) {
    lines.push(
      `| ${markdownCell(row.name)} | ${markdownCell(row.unit)} | ${markdownCell(row.base)} | ${markdownCell(row.compare)} | ${markdownCell(row.delta)} |`,
    );
  }
  lines.push("");
  lines.push(BATCH_PAIR_DIFF_HONESTY, "");
  lines.push("SAT-REQ-007: not_satisfied。Stage F: not_met。");
  return `${lines.join("\n")}\n`;
}

function diffRow(
  metric: (typeof BATCH_PAIR_DIFF_METRICS)[number],
  baseRow: BatchCompareRow | undefined,
  compareRow: BatchCompareRow | undefined,
  sameScheme: boolean,
): BatchPairDiffRow {
  const baseRaw = baseRow === undefined ? "" : baseRow[metric.key];
  const compareRaw = compareRow === undefined ? "" : compareRow[metric.key];
  return {
    key: metric.key,
    name: metric.name,
    unit: metric.unit,
    base: shownPublished(baseRaw),
    compare: shownPublished(compareRaw),
    delta: sameScheme ? BATCH_PAIR_DIFF_MISSING : deltaText(baseRaw, compareRaw),
  };
}

function deltaText(baseRaw: string, compareRaw: string): string {
  const base = parsePublishedFinite(baseRaw);
  const compare = parsePublishedFinite(compareRaw);
  if (base === null || compare === null) return BATCH_PAIR_DIFF_MISSING;
  const delta = compare - base;
  if (!Number.isFinite(delta)) return BATCH_PAIR_DIFF_MISSING;
  const places = Math.max(decimalPlaces(baseRaw), decimalPlaces(compareRaw));
  const text = delta.toFixed(places);
  if (places === 0) return text === "-0" ? "0" : text;
  return text === `-0.${"0".repeat(places)}` ? `0.${"0".repeat(places)}` : text;
}

function decimalPlaces(raw: string): number {
  const dot = raw.indexOf(".");
  return dot === -1 ? 0 : raw.length - dot - 1;
}

function shownPublished(raw: string): string {
  if (raw.length === 0 || raw === "missing") return BATCH_PAIR_DIFF_MISSING;
  return raw;
}

function findRow(report: BatchCompareReport, schemeId: string): BatchCompareRow | undefined {
  return report.rows.find((row) => row.scheme_id === schemeId);
}

function identityOf(row: BatchCompareRow | undefined, fallbackId: string): BatchPairDiffIdentity {
  if (row === undefined) {
    return {
      schemeId: publishedText(fallbackId),
      schemeName: BATCH_PAIR_DIFF_MISSING,
      sourceSha256: BATCH_PAIR_DIFF_MISSING,
      frozenIdentity: BATCH_PAIR_DIFF_MISSING,
    };
  }
  return {
    schemeId: publishedText(row.scheme_id),
    schemeName: publishedText(row.scheme_name),
    sourceSha256: publishedText(row.source_sha256),
    frozenIdentity: publishedText(row.frozen_identity),
  };
}

function publishedText(value: string): string {
  const trimmed = value.trim();
  return trimmed.length === 0 ? BATCH_PAIR_DIFF_MISSING : trimmed;
}

function markdownCell(value: string): string {
  return value.replaceAll("|", "\\|").replaceAll("\n", " ");
}
