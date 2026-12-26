import { parsePublishedFinite } from "../published.ts";
import { buildSweepTrendChartModelBody } from "./sweep-trend-chart-model-build.ts";

export const SWEEP_TREND_VIEWBOX = "0 0 400 210";
export const SWEEP_TREND_EMPTY_TEXT = "没有可绘制的已发表有效点。缺值保持 missing，不补 0。";

export { parsePublishedFinite };

export interface SweepTrendInputPoint {
  index: number;
  xRaw: string;
  values: Record<string, string>;
}

export interface SweepTrendSeriesSpec {
  key: string;
  label: string;
  unit: string;
  dash?: boolean;
}

export interface SweepTrendChartSpec {
  id: string;
  title: string;
  xLabel: string;
  yLabel: string;
  points: SweepTrendInputPoint[];
  series: SweepTrendSeriesSpec[];
  includeZeroBaseline?: boolean;
}

export interface SweepTrendMappedPoint {
  index: number;
  xRaw: string;
  yRaw: string;
  x: number;
  y: number;
  sx: number;
  sy: number;
  title: string;
}

export interface SweepTrendSegment {
  points: SweepTrendMappedPoint[];
  polyline: string;
  path: string;
}

export interface SweepTrendSeriesModel {
  key: string;
  label: string;
  unit: string;
  dash: boolean;
  validCount: number;
  segments: SweepTrendSegment[];
  points: SweepTrendMappedPoint[];
  publishedCells: string[];
}

export interface SweepTrendTick {
  value: number;
  label: string;
  sx: number;
  sy: number;
}

export interface SweepTrendChartModel {
  id: string;
  title: string;
  xLabel: string;
  yLabel: string;
  empty: boolean;
  emptyText: string;
  viewBox: string;
  width: number;
  height: number;
  plotLeft: number;
  plotRight: number;
  plotTop: number;
  plotBottom: number;
  xMin: number;
  xMax: number;
  yMin: number;
  yMax: number;
  xZeroSpan: boolean;
  yZeroSpan: boolean;
  zeroBaselineY: number | null;
  series: SweepTrendSeriesModel[];
  xTicks: SweepTrendTick[];
  yTicks: SweepTrendTick[];
  ariaLabel: string;
}

export function formatSvgNumber(value: number): string {
  if (!Number.isFinite(value)) {
    throw new Error("SVG 坐标不是有限值");
  }
  const rounded = Math.round(value * 1000) / 1000;
  if (!Number.isFinite(rounded)) {
    throw new Error("SVG 坐标不是有限值");
  }
  return String(rounded);
}

export function buildSweepTrendChartModel(spec: SweepTrendChartSpec): SweepTrendChartModel {
  return buildSweepTrendChartModelBody(spec);
}