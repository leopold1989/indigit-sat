import { csvField } from "./csv.ts";
import type { SweepGridPoint, SweepGridReport } from "./types.ts";
import { SWEEP_DETAIL_HONESTY } from "./ui/sweep-detail-honesty.ts";
import {
  buildSweepGridMatrix,
  publishedSweepGridCell,
  sweepGridMetricLabel,
  sweepGridMetricUnit,
  sweepGridMetricValue,
  sweepGridPointAt,
  type SweepGridMetricId,
} from "./sweep-grid-matrix.ts";
import { SWEEP_GRID_METRICS } from "./sweep-grid-metrics.ts";

export const SWEEP_GRID_CSV_FILENAME = "indigit-sat-sweep-grid-altitude-ltan.csv";

export const SWEEP_GRID_CSV_HEADER = [
  "x_param",
  "x_value",
  "y_param",
  "y_value",
  "frozen_identity",
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "array_generation_w",
  "bus_load_w",
  "power_margin_w",
  "eclipse_verdict",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

export { SWEEP_GRID_METRICS } from "./sweep-grid-metrics.ts";
export type {
  SweepGridMetricId,
  SweepGridExtremaMark,
  SweepGridCrosshairKind,
} from "./sweep-grid-matrix.ts";
export {
  publishedSweepGridCell,
  isSweepGridMetricId,
  sweepGridMetricLabel,
  sweepGridMetricUnit,
  sweepGridMetricValue,
  buildSweepGridMatrix,
  sweepGridFiniteRange,
  sweepGridNormalize,
  sweepGridExtremaIndexes,
  sweepGridExtremaMarks,
  sweepGridExtremaLabel,
  sweepGridPointAt,
  sweepGridCrosshairKind,
  sweepGridHeaderCrosshair,
  moveSweepGridSelection,
} from "./sweep-grid-matrix.ts";
export type { SweepGridMatrix, SweepGridExtremaIndex } from "./sweep-grid-matrix.ts";

export const SWEEP_GRID_DETAIL_HONESTY = SWEEP_DETAIL_HONESTY;

/**
 * 选中格的只读工况详情。只抄该点已发表原文与诚实边界。
 * 找不到点时保持 missing，不编造数字。
 */
export function formatSweepGridCellDetail(report: SweepGridReport, xIndex: number, yIndex: number): string {
  const point = sweepGridPointAt(report, xIndex, yIndex);
  if (point === undefined) {
    return `选中工况：missing。${SWEEP_GRID_DETAIL_HONESTY}`;
  }
  const metrics = SWEEP_GRID_METRICS.map((metric) => {
    const shown = sweepGridMetricValue(point, metric.id);
    return `${metric.label} ${shown}`;
  }).join("；");
  return [
    `选中工况：轨道高度 ${publishedSweepGridCell(point.x_value)} m，升交点地方时 LTAN ${publishedSweepGridCell(point.y_value)} h。`,
    `${metrics}。`,
    SWEEP_GRID_DETAIL_HONESTY,
  ].join("");
}

/**
 * 把当前指标的已发表 5×5 格子写成中文 Markdown 表。
 * 行列坐标与格子只抄原文。缺值保持 missing。不重算，不排名。
 */
export function formatSweepGridMetricMarkdown(report: SweepGridReport, metric: SweepGridMetricId): string {
  const matrix = buildSweepGridMatrix(report, metric);
  const label = sweepGridMetricLabel(metric);
  const unit = sweepGridMetricUnit(metric);
  const lines: string[] = [];
  lines.push(`# 二维权衡矩阵 · ${label}`, "");
  lines.push(`- 指标: ${label}（\`${metric}\`）`);
  lines.push(`- 单位: ${unit}`);
  lines.push(`- 基线方案: \`${report.baseline_name}\`（\`${report.baseline_id}\`）`);
  lines.push(`- 基线冻结身份: \`${report.baseline_frozen_identity}\``);
  lines.push(`- 基础方案源 SHA-256: \`${report.baseline_source_sha256}\``);
  lines.push(`- 行: \`${matrix.yParam}\`；列: \`${matrix.xParam}\``);
  lines.push("- 这是中立工程表。浏览器不重算，不排名。", "");
  const header = [`\`${matrix.yParam}\` \\ \`${matrix.xParam}\``, ...matrix.xValues.map((value) => publishedSweepGridCell(value))];
  lines.push(`| ${header.join(" | ")} |`);
  lines.push(`|${header.map(() => "---").join("|")}|`);
  for (let yIndex = 0; yIndex < matrix.yValues.length; yIndex += 1) {
    const yValue = publishedSweepGridCell(matrix.yValues[yIndex] ?? "");
    const cells = (matrix.cells[yIndex] ?? []).map((cell) => publishedSweepGridCell(cell));
    lines.push(`| ${[yValue, ...cells].join(" | ")} |`);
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
  lines.push("- 浏览器不重算、不排名。");
  return `${lines.join("\n")}\n`;
}

/**
 * 写出与 sat sweep-grid --format csv 相同的网格表。
 * 每一行都带诚实列。缺值保持 missing。
 */
export function formatSweepGridCsv(report: SweepGridReport): string {
  const records = [SWEEP_GRID_CSV_HEADER.map((name) => name), ...report.points.map((point) => csvRow(report, point))];
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

function csvRow(report: SweepGridReport, point: SweepGridPoint): string[] {
  return [
    report.x_param,
    publishedSweepGridCell(point.x_value),
    report.y_param,
    publishedSweepGridCell(point.y_value),
    point.frozen_identity,
    publishedSweepGridCell(point.illumination_sunlit_fraction),
    publishedSweepGridCell(point.eclipse_duration_s),
    publishedSweepGridCell(point.array_generation_w),
    publishedSweepGridCell(point.bus_load_w),
    publishedSweepGridCell(point.power_margin_w),
    publishedSweepGridCell(point.eclipse_energy_verdict),
    publishedSweepGridCell(point.body_temperature_envelope_low_k),
    publishedSweepGridCell(point.body_temperature_envelope_high_k),
    publishedSweepGridCell(point.array_temperature_envelope_low_k),
    publishedSweepGridCell(point.array_temperature_envelope_high_k),
    report.honesty.output_marking,
    report.honesty.scientific_status,
    report.honesty.sat_req_007,
    report.honesty.stage_f,
  ];
}
