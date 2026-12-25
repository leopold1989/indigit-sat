import { csvField } from "./csv.ts";
import { publishedCell } from "./published.ts";
import type { SweepGridPoint, SweepGridReport } from "./types.ts";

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
  { id: "illumination_sunlit_fraction", label: "日照分数" },
  { id: "eclipse_duration_s", label: "地影时长 s" },
  { id: "power_margin_w", label: "功率裕度 W" },
  { id: "body_temperature_envelope_low_k", label: "本体低 K" },
  { id: "array_temperature_envelope_low_k", label: "帆板低 K" },
] as const;

export type SweepGridMetricId = (typeof SWEEP_GRID_METRICS)[number]["id"];
export type SweepGridShade = "low" | "mid" | "high" | "none";

const PUBLISHED_NUMBER = /^-?(?:0|[1-9]\d*)(?:\.\d+)?$/;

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
  shades: SweepGridShade[][];
}

/**
 * 把已发表网格点排成 y 行 × x 列矩阵。
 * 格子只抄原文。低饱和层次只映射当前指标的已发表有限值，不排名，也不涂及格线。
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
  const shadesFlat = sweepGridShadeBands(raw);
  const shades: SweepGridShade[][] = [];
  for (let yIndex = 0; yIndex < cells.length; yIndex += 1) {
    shades.push(shadesFlat.slice(yIndex * report.x_values.length, (yIndex + 1) * report.x_values.length));
  }
  return {
    xParam: report.x_param,
    yParam: report.y_param,
    xValues: [...report.x_values],
    yValues: [...report.y_values],
    cells,
    shades,
  };
}

/** 按当前指标已发表有限值的相对位置给出低饱和层次。missing 保持 none。 */
export function sweepGridShadeBands(values: readonly string[]): SweepGridShade[] {
  const nums = values.map((value) => parseFinite(publishedSweepGridCell(value)));
  const finite = nums.filter((value): value is number => value !== null);
  if (finite.length === 0) return values.map(() => "none");
  const min = Math.min(...finite);
  const max = Math.max(...finite);
  if (min === max) return nums.map((value) => (value === null ? "none" : "mid"));
  return nums.map((value) => {
    if (value === null) return "none";
    const t = (value - min) / (max - min);
    if (t < 1 / 3) return "low";
    if (t < 2 / 3) return "mid";
    return "high";
  });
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
  if (!PUBLISHED_NUMBER.test(raw)) return null;
  const value = Number(raw);
  return Number.isFinite(value) ? value : null;
}
