import { parsePublishedFinite, publishedCell } from "./published.ts";
import type { SweepGridPoint, SweepGridReport } from "./types.ts";
import { SWEEP_GRID_METRICS } from "./sweep-grid-metrics.ts";

export type SweepGridMetricId = (typeof SWEEP_GRID_METRICS)[number]["id"];
export type SweepGridExtremaMark = "min" | "max";
export type SweepGridCrosshairKind = "selected" | "row" | "column" | "none";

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

function parseFinite(raw: string): number | null {
  return parsePublishedFinite(raw);
}

