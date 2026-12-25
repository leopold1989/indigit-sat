import { csvField } from "./csv.ts";
import { parsePublishedFinite, publishedCell } from "./published.ts";
import type { SweepGridPoint, SweepGridReport } from "./types.ts";
import { SWEEP_DETAIL_HONESTY } from "./ui/sweep-detail-honesty.ts";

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

export const SWEEP_GRID_METRICS = [
  { id: "illumination_sunlit_fraction", label: "日照分数", unit: "1" },
  { id: "eclipse_duration_s", label: "地影时长 s", unit: "s" },
  { id: "power_margin_w", label: "功率裕度 W", unit: "W" },
  { id: "body_temperature_envelope_low_k", label: "本体低 K", unit: "K" },
  { id: "array_temperature_envelope_low_k", label: "帆板低 K", unit: "K" },
] as const;

export type SweepGridMetricId = (typeof SWEEP_GRID_METRICS)[number]["id"];
export type SweepGridExtremaMark = "min" | "max";
export type SweepGridCrosshairKind = "selected" | "row" | "column" | "none";

export const SWEEP_GRID_DETAIL_HONESTY = SWEEP_DETAIL_HONESTY;

/** 已发表格子保持原文。空串写成 missing，不填 0。 */
export function publishedSweepGridCell(value: string): string {
  return publishedCell(value);
}

export function isSweepGridMetricId(value: string): value is SweepGridMetricId {
  return SWEEP_GRID_METRICS.some((metric) => metric.id === value);
}

export function sweepGridMetricLabel(metric: SweepGridMetricId): string {
  return SWEEP_GRID_METRICS.find((item) => item.id === metric)?.label ?? metric;
}

export function sweepGridMetricUnit(metric: SweepGridMetricId): string {
  return SWEEP_GRID_METRICS.find((item) => item.id === metric)?.unit ?? "missing";
}

/** 只抄该点已发表格子。missing 仍是 missing。 */
export function sweepGridMetricValue(point: SweepGridPoint, metric: SweepGridMetricId): string {
  return publishedSweepGridCell(point[metric]);
}

export interface SweepGridMatrix {
  xParam: string;
  yParam: string;
  xValues: string[];
  yValues: string[];
  cells: string[][];
  intensities: Array<Array<number | null>>;
  extrema: Array<Array<SweepGridExtremaMark | null>>;
  equalFinite: boolean;
}

export interface SweepGridExtremaIndex {
  minIndexes: number[];
  maxIndexes: number[];
  labeled: boolean;
}

/**
 * 把已发表网格点排成 y 行 × x 列矩阵。
 * 格子只抄原文。色阶只映射当前指标的已发表有限值，不排名，也不涂及格线。
 */
export function buildSweepGridMatrix(report: SweepGridReport, metric: SweepGridMetricId): SweepGridMatrix {
  const cells: string[][] = [];
  const raw: string[] = [];
  for (let yIndex = 0; yIndex < report.y_values.length; yIndex += 1) {
    const row: string[] = [];
    for (let xIndex = 0; xIndex < report.x_values.length; xIndex += 1) {
      const point = report.points[yIndex * report.x_values.length + xIndex];
      const shown = point === undefined ? "missing" : sweepGridMetricValue(point, metric);
      row.push(shown);
      raw.push(shown);
    }
    cells.push(row);
  }
  const intensitiesFlat = sweepGridNormalize(raw);
  const extremaFlat = sweepGridExtremaMarks(raw);
  const range = sweepGridFiniteRange(raw);
  const intensities: Array<Array<number | null>> = [];
  const extrema: Array<Array<SweepGridExtremaMark | null>> = [];
  for (let yIndex = 0; yIndex < cells.length; yIndex += 1) {
    const start = yIndex * report.x_values.length;
    const end = start + report.x_values.length;
    intensities.push(intensitiesFlat.slice(start, end));
    extrema.push(extremaFlat.slice(start, end));
  }
  return {
    xParam: report.x_param,
    yParam: report.y_param,
    xValues: [...report.x_values],
    yValues: [...report.y_values],
    cells,
    intensities,
    extrema,
    equalFinite: range !== null && range.min === range.max,
  };
}

function publishedFiniteValues(values: readonly string[]): Array<number | null> {
  return values.map((value) => parseFinite(publishedSweepGridCell(value)));
}

/** 当前指标已发表有限值的最小与最大。没有有效格时返回 null。 */
export function sweepGridFiniteRange(values: readonly string[]): { min: number; max: number; count: number } | null {
  const finite = publishedFiniteValues(values).filter((value): value is number => value !== null);
  if (finite.length === 0) return null;
  return { min: Math.min(...finite), max: Math.max(...finite), count: finite.length };
}

/**
 * 把当前指标已发表有限值线性归一化到 0..1。
 * missing 或无效格返回 null，不插值。全相等时有效格统一为 0，避免除零。
 */
export function sweepGridNormalize(values: readonly string[]): Array<number | null> {
  const nums = publishedFiniteValues(values);
  const range = sweepGridFiniteRange(values);
  if (range === null) return nums.map(() => null);
  if (range.min === range.max) return nums.map((value) => (value === null ? null : 0));
  const span = range.max - range.min;
  return nums.map((value) => {
    if (value === null) return null;
    const t = (value - range.min) / span;
    return Number.isFinite(t) ? t : null;
  });
}

/** 当前指标最小/最大格的扁平索引。全相等或无有效格时不标注。 */
export function sweepGridExtremaIndexes(values: readonly string[]): SweepGridExtremaIndex {
  const nums = publishedFiniteValues(values);
  const range = sweepGridFiniteRange(values);
  if (range === null || range.min === range.max) {
    return { minIndexes: [], maxIndexes: [], labeled: false };
  }
  const minIndexes: number[] = [];
  const maxIndexes: number[] = [];
  for (const [index, value] of nums.entries()) {
    if (value === range.min) minIndexes.push(index);
    if (value === range.max) maxIndexes.push(index);
  }
  return { minIndexes, maxIndexes, labeled: minIndexes.length > 0 && maxIndexes.length > 0 };
}

/** 与格子一一对应的中立极值标注。不作最优或推荐。 */
export function sweepGridExtremaMarks(values: readonly string[]): Array<SweepGridExtremaMark | null> {
  const indexes = sweepGridExtremaIndexes(values);
  return values.map((_, index) => {
    if (indexes.minIndexes.includes(index)) return "min";
    if (indexes.maxIndexes.includes(index)) return "max";
    return null;
  });
}

export function sweepGridExtremaLabel(mark: SweepGridExtremaMark | null): string {
  if (mark === "min") return "最小";
  if (mark === "max") return "最大";
  return "";
}

export function sweepGridPointAt(report: SweepGridReport, xIndex: number, yIndex: number): SweepGridPoint | undefined {
  return report.points.find((point) => point.x_index === xIndex && point.y_index === yIndex);
}

/**
 * 选中格的行列十字角色。选中格本身单独标出，同行或同列不含选中格。
 * 只根据行列序号判定，不评分，也不改数值。
 */
export function sweepGridCrosshairKind(
  xIndex: number,
  yIndex: number,
  selectedX: number,
  selectedY: number,
): SweepGridCrosshairKind {
  if (xIndex === selectedX && yIndex === selectedY) return "selected";
  if (yIndex === selectedY) return "row";
  if (xIndex === selectedX) return "column";
  return "none";
}

/** 行首或列首是否落在当前选中格的十字上。 */
export function sweepGridHeaderCrosshair(
  axis: "row" | "column",
  axisIndex: number,
  selectedX: number,
  selectedY: number,
): boolean {
  return axis === "row" ? axisIndex === selectedY : axisIndex === selectedX;
}

/** 方向键在矩阵内移动选中格。越界时停在边缘。 */
export function moveSweepGridSelection(
  xIndex: number,
  yIndex: number,
  key: string,
  xSteps: number,
  ySteps: number,
): { xIndex: number; yIndex: number } {
  let nextX = xIndex;
  let nextY = yIndex;
  if (key === "ArrowLeft") nextX = Math.max(0, xIndex - 1);
  if (key === "ArrowRight") nextX = Math.min(xSteps - 1, xIndex + 1);
  if (key === "ArrowUp") nextY = Math.max(0, yIndex - 1);
  if (key === "ArrowDown") nextY = Math.min(ySteps - 1, yIndex + 1);
  return { xIndex: nextX, yIndex: nextY };
}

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

function parseFinite(raw: string): number | null {
  return parsePublishedFinite(raw);
}
