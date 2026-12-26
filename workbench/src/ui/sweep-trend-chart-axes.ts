import { publishedCell as publishedShown } from "../published.ts";

export const VIEW_WIDTH = 400;
export const VIEW_HEIGHT = 210;
export const PLOT_LEFT = 62;
export const PLOT_RIGHT = 378;
export const PLOT_TOP = 22;
export const PLOT_BOTTOM = 158;

export interface SweepTrendAxesTick {
  value: number;
  label: string;
  sx: number;
  sy: number;
}

export interface SweepTrendAxesPoint {
  x: number;
  y: number;
  sx: number;
  sy: number;
}

export interface SweepTrendAxesSeries {
  points: SweepTrendAxesPoint[];
}

export interface SweepTrendAxesModel {
  xMin: number;
  xMax: number;
  yMin: number;
  yMax: number;
  plotLeft: number;
  plotRight: number;
  plotTop: number;
  plotBottom: number;
  zeroBaselineY: number | null;
  series: SweepTrendAxesSeries[];
  xTicks: SweepTrendAxesTick[];
  yTicks: SweepTrendAxesTick[];
}

export interface SweepTrendAxesSeriesSpec {
  key: string;
  label: string;
  unit: string;
  dash?: boolean;
}

export interface SweepTrendAxesInputPoint {
  xRaw: string;
  values: Record<string, string>;
}

export interface SweepTrendAxesSpec {
  id: string;
  title: string;
  xLabel: string;
  yLabel: string;
  points: SweepTrendAxesInputPoint[];
  series: SweepTrendAxesSeriesSpec[];
}

export function publishedCell(value: string | undefined): string {
  return publishedShown(value ?? "");
}

export function emptyModel(spec: SweepTrendAxesSpec): {
  id: string;
  title: string;
  xLabel: string;
  yLabel: string;
  empty: true;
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
  xZeroSpan: true;
  yZeroSpan: true;
  zeroBaselineY: null;
  series: Array<{
    key: string;
    label: string;
    unit: string;
    dash: boolean;
    validCount: number;
    segments: [];
    points: [];
    publishedCells: string[];
  }>;
  xTicks: [];
  yTicks: [];
  ariaLabel: string;
} {
  return {
    id: spec.id,
    title: spec.title,
    xLabel: spec.xLabel,
    yLabel: spec.yLabel,
    empty: true,
    emptyText: "没有可绘制的已发表有效点。缺值保持 missing，不补 0。",
    viewBox: "0 0 400 210",
    width: VIEW_WIDTH,
    height: VIEW_HEIGHT,
    plotLeft: PLOT_LEFT,
    plotRight: PLOT_RIGHT,
    plotTop: PLOT_TOP,
    plotBottom: PLOT_BOTTOM,
    xMin: 0,
    xMax: 0,
    yMin: 0,
    yMax: 0,
    xZeroSpan: true,
    yZeroSpan: true,
    zeroBaselineY: null,
    series: spec.series.map((series) => ({
      key: series.key,
      label: series.label,
      unit: series.unit,
      dash: series.dash === true,
      validCount: 0,
      segments: [],
      points: [],
      publishedCells: spec.points.map((point) => `${point.xRaw} ${publishedCell(point.values[series.key])}`),
    })),
    xTicks: [],
    yTicks: [],
    ariaLabel: `${spec.title}。没有可绘制的已发表有效点。缺值保持 missing，不补 0。`,
  };
}

export function mapX(value: number, min: number, max: number, zeroSpan: boolean): number {
  if (zeroSpan) return (PLOT_LEFT + PLOT_RIGHT) / 2;
  return PLOT_LEFT + ((value - min) / (max - min)) * (PLOT_RIGHT - PLOT_LEFT);
}

export function mapY(value: number, min: number, max: number, zeroSpan: boolean): number {
  if (zeroSpan) return (PLOT_TOP + PLOT_BOTTOM) / 2;
  return PLOT_BOTTOM - ((value - min) / (max - min)) * (PLOT_BOTTOM - PLOT_TOP);
}

export function axisTicks(values: number[], min: number, max: number, zeroSpan: boolean, axis: "x" | "y"): SweepTrendAxesTick[] {
  const unique = [...new Set(values)].sort((a, b) => a - b);
  const picked = unique.length <= 3 ? unique : [unique[0], unique[Math.floor((unique.length - 1) / 2)], unique[unique.length - 1]].filter(
    (value): value is number => value !== undefined,
  );
  return picked.map((value) => ({
    value,
    label: formatTickLabel(value),
    sx: axis === "x" ? mapX(value, min, max, zeroSpan) : PLOT_LEFT,
    sy: axis === "y" ? mapY(value, min, max, zeroSpan) : PLOT_BOTTOM,
  }));
}

function formatTickLabel(value: number): string {
  if (!Number.isFinite(value)) {
    throw new Error("轴刻度不是有限值");
  }
  if (Number.isInteger(value)) return String(value);
  return value.toFixed(3).replace(/\.?0+$/, "");
}

export function assertFiniteModel(model: SweepTrendAxesModel): void {
  const numbers = [
    model.xMin,
    model.xMax,
    model.yMin,
    model.yMax,
    model.plotLeft,
    model.plotRight,
    model.plotTop,
    model.plotBottom,
    ...model.xTicks.flatMap((tick) => [tick.value, tick.sx, tick.sy]),
    ...model.yTicks.flatMap((tick) => [tick.value, tick.sx, tick.sy]),
    ...model.series.flatMap((series) => series.points.flatMap((point) => [point.x, point.y, point.sx, point.sy])),
  ];
  if (model.zeroBaselineY !== null) numbers.push(model.zeroBaselineY);
  if (numbers.some((value) => !Number.isFinite(value))) {
    throw new Error("趋势图模型含有非有限坐标");
  }
}
