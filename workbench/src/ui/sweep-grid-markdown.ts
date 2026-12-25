/**
 * `#compare` 二维权衡矩阵的只读 Markdown 与选中格摘要。
 * 只读取已经加载的 sweep-grid JSON，不编造数值或默认值，不求解。
 * 差值是中立的 格子 − 基线。缺失保持「缺失」，不参与减法。不排名，不打分。
 */

import { parsePublishedFinite } from "../published.ts";
import {
  SWEEP_GRID_METRICS,
  buildSweepGridMatrix,
  publishedSweepGridCell,
  sweepGridExtremaLabel,
  sweepGridMetricLabel,
  sweepGridMetricUnit,
  sweepGridMetricValue,
  sweepGridPointAt,
  type SweepGridMetricId,
} from "../sweep-grid-export.ts";
import type { SweepGridPoint, SweepGridReport } from "../types.ts";

export const SWEEP_GRID_MARKDOWN_MISSING = "缺失";
export const SWEEP_GRID_MARKDOWN_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

export interface SweepGridBaselineRef {
  present: boolean;
  point: SweepGridPoint | undefined;
}

export interface SweepGridSelectedCellSummary {
  xValue: string;
  yValue: string;
  metricLabel: string;
  metricUnit: string;
  cellValue: string;
  extrema: string;
  baselineValue: string;
  delta: string;
  baselinePresent: boolean;
  found: boolean;
}

/**
 * 方案 A 基线参照：夹具写下 baseline_* 身份后，取冻结身份与基线相同的已发表格子。
 * 找不到该格时不编造基线数值。
 */
export function sweepGridBaselineRef(report: SweepGridReport): SweepGridBaselineRef {
  if (!hasBaselineIdentity(report)) {
    return { present: false, point: undefined };
  }
  const point = report.points.find((item) => item.frozen_identity === report.baseline_frozen_identity);
  return { present: point !== undefined, point };
}

/** 选中格相对当前指标的只读摘要。找不到点时保持缺失。 */
export function buildSweepGridSelectedCellSummary(
  report: SweepGridReport,
  metric: SweepGridMetricId,
  xIndex: number,
  yIndex: number,
): SweepGridSelectedCellSummary {
  const matrix = buildSweepGridMatrix(report, metric);
  const point = sweepGridPointAt(report, xIndex, yIndex);
  const extrema = sweepGridExtremaLabel(matrix.extrema[yIndex]?.[xIndex] ?? null);
  const baseline = sweepGridBaselineRef(report);
  const cellRaw = point === undefined ? "missing" : sweepGridMetricValue(point, metric);
  const baselineRaw = baseline.point === undefined ? "missing" : sweepGridMetricValue(baseline.point, metric);
  return {
    xValue: point === undefined ? publishedSweepGridCell(matrix.xValues[xIndex] ?? "") : publishedSweepGridCell(point.x_value),
    yValue: point === undefined ? publishedSweepGridCell(matrix.yValues[yIndex] ?? "") : publishedSweepGridCell(point.y_value),
    metricLabel: sweepGridMetricLabel(metric),
    metricUnit: sweepGridMetricUnit(metric),
    cellValue: shownPublished(cellRaw),
    extrema,
    baselineValue: baseline.present ? shownPublished(baselineRaw) : SWEEP_GRID_MARKDOWN_MISSING,
    delta: baseline.present ? deltaText(baselineRaw, cellRaw) : SWEEP_GRID_MARKDOWN_MISSING,
    baselinePresent: baseline.present,
    found: point !== undefined,
  };
}

/**
 * 详情条上的选中格说明。保留既有已发表原文，并在基线参照存在时附带中立差值。
 */
export function formatSweepGridSelectedCellDetail(
  report: SweepGridReport,
  metric: SweepGridMetricId,
  xIndex: number,
  yIndex: number,
): string {
  const summary = buildSweepGridSelectedCellSummary(report, metric, xIndex, yIndex);
  const point = sweepGridPointAt(report, xIndex, yIndex);
  if (point === undefined) {
    return `选中工况：missing。${SWEEP_GRID_MARKDOWN_HONESTY} 浏览器不重算，不排名。`;
  }
  const metrics = SWEEP_GRID_METRICS.map((item) => {
    const shown = sweepGridMetricValue(point, item.id);
    return `${item.label} ${shown}`;
  }).join("；");
  const extrema = summary.extrema.length === 0 ? "" : `当前指标极值标注 ${summary.extrema}。`;
  const baseline = summary.baselinePresent
    ? `相对方案 A 冻结基线：当前指标格子 ${summary.cellValue}，基线 ${summary.baselineValue}，格子 − 基线 ${summary.delta}。`
    : "";
  return [
    `选中工况：轨道高度 ${publishedSweepGridCell(point.x_value)} m，升交点地方时 LTAN ${publishedSweepGridCell(point.y_value)} h。`,
    `${metrics}。`,
    extrema,
    baseline,
    "simulated，unverified，SAT-REQ-007: not_satisfied，Stage F: not_met。浏览器不重算，不排名。",
  ].join("");
}

/**
 * 当前指标矩阵 + 当前选中格的确定性中文 Markdown。
 * 格子只抄已发表原文。缺值在矩阵里保持 missing。不重算，不排名。
 */
export function formatSweepGridCopyMarkdown(
  report: SweepGridReport,
  metric: SweepGridMetricId,
  selectedX: number,
  selectedY: number,
): string {
  const matrix = buildSweepGridMatrix(report, metric);
  const label = sweepGridMetricLabel(metric);
  const unit = sweepGridMetricUnit(metric);
  const summary = buildSweepGridSelectedCellSummary(report, metric, selectedX, selectedY);
  const lines: string[] = [];
  lines.push(`# 二维权衡矩阵 · ${label}`, "");
  lines.push(`- 源夹具: \`sweep-grid-altitude-ltan.json\``);
  lines.push(`- 指标: ${label}（\`${metric}\`）`);
  lines.push(`- 单位: ${unit}`);
  lines.push(`- 基线方案: \`${publishedText(report.baseline_name)}\`（\`${publishedText(report.baseline_id)}\`）`);
  lines.push(`- 基线冻结身份: \`${publishedText(report.baseline_frozen_identity)}\``);
  lines.push(`- 基础方案源 SHA-256: \`${publishedText(report.baseline_source_sha256)}\``);
  lines.push(`- 行: \`${matrix.yParam}\`；列: \`${matrix.xParam}\``);
  lines.push("- 这是中立工程表。浏览器不重算，不排名，不打分。", "");
  const header = [`\`${matrix.yParam}\` \\ \`${matrix.xParam}\``, ...matrix.xValues.map((value) => publishedSweepGridCell(value))];
  lines.push(`| ${header.join(" | ")} |`);
  lines.push(`|${header.map(() => "---").join("|")}|`);
  for (let yIndex = 0; yIndex < matrix.yValues.length; yIndex += 1) {
    const yValue = publishedSweepGridCell(matrix.yValues[yIndex] ?? "");
    const cells = (matrix.cells[yIndex] ?? []).map((cell, xIndex) => markdownMatrixCell(
      cell,
      matrix.extrema[yIndex]?.[xIndex] ?? null,
    ));
    lines.push(`| ${[yValue, ...cells].join(" | ")} |`);
  }
  lines.push("");
  lines.push("## 当前选中格", "");
  if (!summary.found) {
    lines.push("- 选中格: missing");
    lines.push(`- 当前指标: ${SWEEP_GRID_MARKDOWN_MISSING}`);
  } else {
    lines.push(`- 轨道高度: ${summary.xValue} m`);
    lines.push(`- 升交点地方时 LTAN: ${summary.yValue} h`);
    lines.push(`- 当前指标: ${summary.cellValue} ${unit}`);
    lines.push(`- 极值标注: ${summary.extrema.length === 0 ? "无" : summary.extrema}`);
    const point = sweepGridPointAt(report, selectedX, selectedY);
    if (point !== undefined) {
      for (const item of SWEEP_GRID_METRICS) {
        lines.push(`- ${item.label}: ${publishedSweepGridCell(sweepGridMetricValue(point, item.id))} ${item.unit}`);
      }
    }
  }
  if (summary.baselinePresent) {
    lines.push("");
    lines.push("## 相对方案 A 冻结基线", "");
    lines.push("- 差值: 格子 − 基线");
    lines.push(`- 基线当前指标: ${summary.baselineValue} ${unit}`);
    lines.push(`- 格子 − 基线: ${summary.delta}`);
    lines.push("- 缺值保持缺失，不参与减法。这是中立数值差，不是排名。");
  }
  lines.push("");
  lines.push("## 诚实与边界", "");
  lines.push("- simulated");
  lines.push("- unverified");
  lines.push("- SAT-REQ-007: not_satisfied");
  lines.push("- Stage F: not_met");
  lines.push(`- output_marking: ${report.honesty.output_marking}`);
  lines.push(`- scientific_status: ${report.honesty.scientific_status}`);
  lines.push(`- ${report.honesty.note}`);
  lines.push("- 浏览器不重算、不排名、不打分。");
  lines.push(`- ${SWEEP_GRID_MARKDOWN_HONESTY}`);
  return `${lines.join("\n")}\n`;
}

function markdownMatrixCell(value: string, mark: "min" | "max" | null): string {
  const shown = publishedSweepGridCell(value);
  const extrema = sweepGridExtremaLabel(mark);
  return extrema.length === 0 ? shown : `${shown}（${extrema}）`;
}

function hasBaselineIdentity(report: SweepGridReport): boolean {
  return report.baseline_id.trim().length > 0
    && report.baseline_frozen_identity.trim().length > 0
    && report.baseline_source_sha256.trim().length > 0;
}

function shownPublished(raw: string): string {
  const shown = publishedSweepGridCell(raw);
  return shown === "missing" ? SWEEP_GRID_MARKDOWN_MISSING : shown;
}

function publishedText(value: string): string {
  const trimmed = value.trim();
  return trimmed.length === 0 ? "missing" : trimmed;
}

function deltaText(baseRaw: string, cellRaw: string): string {
  const base = parsePublishedFinite(publishedSweepGridCell(baseRaw));
  const cell = parsePublishedFinite(publishedSweepGridCell(cellRaw));
  if (base === null || cell === null) return SWEEP_GRID_MARKDOWN_MISSING;
  const delta = cell - base;
  if (!Number.isFinite(delta)) return SWEEP_GRID_MARKDOWN_MISSING;
  const places = Math.max(decimalPlaces(baseRaw), decimalPlaces(cellRaw));
  const text = delta.toFixed(places);
  if (places === 0) return text === "-0" ? "0" : text;
  return text === `-0.${"0".repeat(places)}` ? `0.${"0".repeat(places)}` : text;
}

function decimalPlaces(raw: string): number {
  const published = publishedSweepGridCell(raw);
  const dot = published.indexOf(".");
  return dot === -1 ? 0 : published.length - dot - 1;
}
