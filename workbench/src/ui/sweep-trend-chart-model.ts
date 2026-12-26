import { parsePublishedFinite } from "../published.ts";
import {
  PLOT_BOTTOM,
  PLOT_LEFT,
  PLOT_RIGHT,
  PLOT_TOP,
  VIEW_HEIGHT,
  VIEW_WIDTH,
  assertFiniteModel,
  axisTicks,
  emptyModel,
  mapX,
  mapY,
  publishedCell,
} from "./sweep-trend-chart-axes.ts";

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
  const parsed = spec.points.map((point) => ({
    index: point.index,
    xRaw: point.xRaw,
    x: parsePublishedFinite(point.xRaw),
    values: point.values,
  }));

  const seriesFinite = spec.series.map((series) =>
    parsed.map((point) => ({
      ...point,
      yRaw: publishedCell(point.values[series.key]),
      y: parsePublishedFinite(publishedCell(point.values[series.key])),
    })),
  );

  const finiteX = parsed.flatMap((point) => (point.x === null ? [] : [point.x]));
  const finiteY = seriesFinite.flatMap((series) => series.flatMap((point) => (point.y === null || point.x === null ? [] : [point.y])));
  const validCount = finiteY.length;

  if (validCount < 1 || finiteX.length < 1) {
    return emptyModel(spec);
  }

  let xMin = Math.min(...finiteX);
  let xMax = Math.max(...finiteX);
  let yMin = Math.min(...finiteY);
  let yMax = Math.max(...finiteY);
  const includeZero = spec.includeZeroBaseline === true && (yMin <= 0 || yMax <= 0 || finiteY.some((value) => value === 0));
  if (includeZero) {
    yMin = Math.min(yMin, 0);
    yMax = Math.max(yMax, 0);
  }

  const xZeroSpan = xMin === xMax;
  const yZeroSpan = yMin === yMax;
  if (!xZeroSpan) {
    const pad = (xMax - xMin) * 0.04;
    xMin -= pad;
    xMax += pad;
  }
  if (!yZeroSpan) {
    const pad = (yMax - yMin) * 0.08;
    yMin -= pad;
    yMax += pad;
  }

  const series = spec.series.map((seriesSpec, seriesIndex) => {
    const rows = seriesFinite[seriesIndex] ?? [];
    const mappedPoints: SweepTrendMappedPoint[] = [];
    const segments: SweepTrendSegment[] = [];
    let current: SweepTrendMappedPoint[] = [];
    const flush = (): void => {
      if (current.length === 0) return;
      segments.push(segmentFromPoints(current));
      current = [];
    };
    for (const row of rows) {
      if (row.x === null || row.y === null) {
        flush();
        continue;
      }
      const mapped: SweepTrendMappedPoint = {
        index: row.index,
        xRaw: row.xRaw,
        yRaw: row.yRaw,
        x: row.x,
        y: row.y,
        sx: mapX(row.x, xMin, xMax, xZeroSpan),
        sy: mapY(row.y, yMin, yMax, yZeroSpan),
        title: `${spec.xLabel} ${row.xRaw} · ${seriesSpec.label} ${row.yRaw} ${seriesSpec.unit}`,
      };
      mappedPoints.push(mapped);
      current.push(mapped);
    }
    flush();
    return {
      key: seriesSpec.key,
      label: seriesSpec.label,
      unit: seriesSpec.unit,
      dash: seriesSpec.dash === true,
      validCount: mappedPoints.length,
      segments,
      points: mappedPoints,
      publishedCells: rows.map((row) => `${row.xRaw} ${row.yRaw}`),
    };
  });

  const zeroBaselineY = yMin <= 0 && yMax >= 0 ? mapY(0, yMin, yMax, yZeroSpan) : null;
  const xTicks = axisTicks(finiteX, xMin, xMax, xZeroSpan, "x");
  const yTicks = axisTicks(includeZero ? [...finiteY, 0] : finiteY, yMin, yMax, yZeroSpan, "y");
  const ariaLabel = `${spec.title}。横轴 ${spec.xLabel}，纵轴 ${spec.yLabel}。只映射已发表点位。缺值断开。simulated，unverified。`;

  const model: SweepTrendChartModel = {
    id: spec.id,
    title: spec.title,
    xLabel: spec.xLabel,
    yLabel: spec.yLabel,
    empty: false,
    emptyText: "",
    viewBox: SWEEP_TREND_VIEWBOX,
    width: VIEW_WIDTH,
    height: VIEW_HEIGHT,
    plotLeft: PLOT_LEFT,
    plotRight: PLOT_RIGHT,
    plotTop: PLOT_TOP,
    plotBottom: PLOT_BOTTOM,
    xMin,
    xMax,
    yMin,
    yMax,
    xZeroSpan,
    yZeroSpan,
    zeroBaselineY,
    series,
    xTicks,
    yTicks,
    ariaLabel,
  };
  assertFiniteModel(model);
  return model;
}

function segmentFromPoints(points: SweepTrendMappedPoint[]): SweepTrendSegment {
  const polyline = points.map((point) => `${formatSvgNumber(point.sx)},${formatSvgNumber(point.sy)}`).join(" ");
  const path = points
    .map((point, index) => `${index === 0 ? "M" : "L"} ${formatSvgNumber(point.sx)} ${formatSvgNumber(point.sy)}`)
    .join(" ");
  return { points, polyline, path };
}
