import { parsePublishedFinite, publishedCell as publishedShown } from "../published.ts";
import type { SweepPoint, SweepReport } from "../types.ts";

/**
 * 把 Go 已发表的扫频点位映射到 SVG 视图坐标。
 * 只读原文格子。missing 或非有限值断开折线，不插值、不拟合、不补 0。
 */

export const SWEEP_TREND_VIEWBOX = "0 0 400 210";
export const SWEEP_TREND_EMPTY_TEXT = "没有可绘制的已发表有效点。缺值保持 missing，不补 0。";
export const SWEEP_TREND_HONESTY =
  "趋势图只映射 Go 已发表点位。夹具未发表单圈能量净余量 Wh 与最低荷电状态 %，这两项保持 missing。浏览器不换算、不插值、不拟合、不重算。missing 或非有限值处折线断开。simulated，unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

const VIEW_WIDTH = 400;
const VIEW_HEIGHT = 210;
const PLOT_LEFT = 62;
const PLOT_RIGHT = 378;
const PLOT_TOP = 22;
const PLOT_BOTTOM = 158;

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

export function sweepTrendChartsFromReport(report: SweepReport): SweepTrendChartModel[] {
  const points = report.points.map((point) => inputPointFromSweep(point));
  const xLabel = report.param === "ltan_hours" ? "升交点地方时 LTAN h" : "轨道高度 m";
  return [
    buildSweepTrendChartModel({
      id: "sweep-trend-power-margin",
      title: "功率裕度",
      xLabel,
      yLabel: "W",
      points,
      series: [{ key: "power_margin_w", label: "功率裕度", unit: "W" }],
      includeZeroBaseline: true,
    }),
    buildSweepTrendChartModel({
      id: "sweep-trend-generation",
      title: "轨道平均发电",
      xLabel,
      yLabel: "W",
      points,
      series: [{ key: "array_generation_w", label: "发电", unit: "W" }],
      includeZeroBaseline: true,
    }),
    buildSweepTrendChartModel({
      id: "sweep-trend-temperature",
      title: "温度上下界包络",
      xLabel,
      yLabel: "°C",
      points,
      series: [
        { key: "temp_min_c", label: "温度低值", unit: "°C" },
        { key: "temp_max_c", label: "温度高值", unit: "°C", dash: true },
      ],
      includeZeroBaseline: true,
    }),
  ];
}

export function renderSweepTrendSvg(model: SweepTrendChartModel, selectedIndex: number | null = null): string {
  if (model.empty) {
    return `<p class="sweep-trend-empty mark-gap">${escapeXml(model.emptyText)}</p>`;
  }
  const parts: string[] = [];
  parts.push(
    `<svg class="sweep-trend-svg" viewBox="${escapeXml(model.viewBox)}" width="100%" role="img" aria-label="${escapeXml(model.ariaLabel)}" xmlns="http://www.w3.org/2000/svg">`,
  );
  parts.push(`<title>${escapeXml(model.ariaLabel)}</title>`);
  parts.push(
    `<rect class="sweep-trend-plot" x="${formatSvgNumber(model.plotLeft)}" y="${formatSvgNumber(model.plotTop)}" width="${formatSvgNumber(model.plotRight - model.plotLeft)}" height="${formatSvgNumber(model.plotBottom - model.plotTop)}"></rect>`,
  );
  parts.push(
    `<line class="sweep-trend-axis" x1="${formatSvgNumber(model.plotLeft)}" y1="${formatSvgNumber(model.plotBottom)}" x2="${formatSvgNumber(model.plotRight)}" y2="${formatSvgNumber(model.plotBottom)}"></line>`,
  );
  parts.push(
    `<line class="sweep-trend-axis" x1="${formatSvgNumber(model.plotLeft)}" y1="${formatSvgNumber(model.plotTop)}" x2="${formatSvgNumber(model.plotLeft)}" y2="${formatSvgNumber(model.plotBottom)}"></line>`,
  );
  if (model.zeroBaselineY !== null) {
    parts.push(
      `<line class="sweep-trend-zero" x1="${formatSvgNumber(model.plotLeft)}" y1="${formatSvgNumber(model.zeroBaselineY)}" x2="${formatSvgNumber(model.plotRight)}" y2="${formatSvgNumber(model.zeroBaselineY)}"></line>`,
    );
    parts.push(
      `<text class="sweep-trend-zero-label" x="${formatSvgNumber(model.plotLeft + 4)}" y="${formatSvgNumber(model.zeroBaselineY - 3)}" text-anchor="start">0</text>`,
    );
  }
  for (const tick of model.yTicks) {
    parts.push(
      `<text class="sweep-trend-tick" x="${formatSvgNumber(model.plotLeft - 4)}" y="${formatSvgNumber(tick.sy + 3)}" text-anchor="end">${escapeXml(tick.label)}</text>`,
    );
  }
  for (const tick of model.xTicks) {
    parts.push(
      `<text class="sweep-trend-tick" x="${formatSvgNumber(tick.sx)}" y="${formatSvgNumber(model.plotBottom + 14)}" text-anchor="middle">${escapeXml(tick.label)}</text>`,
    );
  }
  parts.push(
    `<text class="sweep-trend-axis-label" x="${formatSvgNumber((model.plotLeft + model.plotRight) / 2)}" y="${formatSvgNumber(model.height - 6)}" text-anchor="middle">${escapeXml(model.xLabel)}</text>`,
  );
  parts.push(
    `<text class="sweep-trend-axis-label" x="12" y="${formatSvgNumber((model.plotTop + model.plotBottom) / 2)}" text-anchor="middle" transform="rotate(-90 12 ${formatSvgNumber((model.plotTop + model.plotBottom) / 2)})">${escapeXml(model.yLabel)}</text>`,
  );

  const selectedSx = selectedIndex === null ? null : selectedSweepTrendX(model, selectedIndex);
  if (selectedSx !== null) {
    parts.push(
      `<line class="sweep-trend-guide" x1="${formatSvgNumber(selectedSx)}" y1="${formatSvgNumber(model.plotTop)}" x2="${formatSvgNumber(selectedSx)}" y2="${formatSvgNumber(model.plotBottom)}"></line>`,
    );
  }
  model.series.forEach((series) => {
    const seriesClass = series.dash ? "sweep-trend-series sweep-trend-series-dash" : "sweep-trend-series";
    for (const segment of series.segments) {
      if (segment.points.length >= 2) {
        parts.push(`<polyline class="${seriesClass}" fill="none" points="${escapeXml(segment.polyline)}"></polyline>`);
      }
    }
    series.points.forEach((point) => {
      const selected = selectedIndex !== null && point.index === selectedIndex;
      const dotClass = `sweep-trend-dot${series.dash ? " sweep-trend-dot-dash" : ""}${selected ? " is-selected" : ""}`;
      parts.push(
        `<circle class="${dotClass}" data-sweep-index="${String(point.index)}" cx="${formatSvgNumber(point.sx)}" cy="${formatSvgNumber(point.sy)}" r="3"><title>${escapeXml(point.title)}</title></circle>`,
      );
      if (selected) {
        parts.push(
          `<circle class="sweep-trend-dot-ring" data-sweep-index="${String(point.index)}" cx="${formatSvgNumber(point.sx)}" cy="${formatSvgNumber(point.sy)}" r="5.5"></circle>`,
        );
      }
    });
  });
  parts.push("</svg>");
  const svg = parts.join("");
  if (svgHasNonFinite(svg)) {
    throw new Error("趋势图 SVG 含有非有限坐标");
  }
  return svg;
}

export function renderSweepTrendCharts(report: SweepReport, selectedIndex: number | null = null): string {
  const charts = sweepTrendChartsFromReport(report);
  const cards = charts.map((chart) => {
    const legend = chart.series
      .map((series) => `<span class="sweep-trend-legend-item${series.dash ? " is-dash" : ""}">${escapeXml(series.label)} ${escapeXml(series.unit)}</span>`)
      .join("");
    return `<article class="sweep-trend-card" id="${escapeXml(chart.id)}"><h3>${escapeXml(chart.title)}</h3><p class="sweep-trend-legend">${legend}</p>${renderSweepTrendSvg(chart, selectedIndex)}${renderSweepTrendValues(chart)}</article>`;
  });
  const html = `<div class="sweep-trend-grid">${cards.join("")}</div><p class="card-note sweep-trend-honesty">${escapeXml(SWEEP_TREND_HONESTY)}</p>`;
  if (svgHasNonFinite(html)) {
    throw new Error("趋势图输出含有非有限坐标");
  }
  return html;
}

function renderSweepTrendValues(chart: SweepTrendChartModel): string {
  if (chart.empty) return "";
  const lines = chart.series.map((series) => {
    return `<p class="sweep-trend-values"><span>${escapeXml(series.label)}</span> ${escapeXml(series.publishedCells.join(" · "))}</p>`;
  });
  return lines.join("");
}

export function svgHasNonFinite(text: string): boolean {
  return /NaN|Infinity|-Infinity/.test(text);
}

function inputPointFromSweep(point: SweepPoint): SweepTrendInputPoint {
  return {
    index: point.index,
    xRaw: point.param_value,
    values: {
      power_margin_w: point.power_margin_w,
      array_generation_w: point.array_generation_w,
      temp_min_c: point.temp_min_c,
      temp_max_c: point.temp_max_c,
    },
  };
}

function selectedSweepTrendX(model: SweepTrendChartModel, selectedIndex: number): number | null {
  for (const series of model.series) {
    const point = series.points.find((item) => item.index === selectedIndex);
    if (point !== undefined && Number.isFinite(point.sx)) return point.sx;
  }
  return null;
}

function publishedCell(value: string | undefined): string {
  return publishedShown(value ?? "");
}

function emptyModel(spec: SweepTrendChartSpec): SweepTrendChartModel {
  return {
    id: spec.id,
    title: spec.title,
    xLabel: spec.xLabel,
    yLabel: spec.yLabel,
    empty: true,
    emptyText: SWEEP_TREND_EMPTY_TEXT,
    viewBox: SWEEP_TREND_VIEWBOX,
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
    ariaLabel: `${spec.title}。${SWEEP_TREND_EMPTY_TEXT}`,
  };
}

function mapX(value: number, min: number, max: number, zeroSpan: boolean): number {
  if (zeroSpan) return (PLOT_LEFT + PLOT_RIGHT) / 2;
  return PLOT_LEFT + ((value - min) / (max - min)) * (PLOT_RIGHT - PLOT_LEFT);
}

function mapY(value: number, min: number, max: number, zeroSpan: boolean): number {
  if (zeroSpan) return (PLOT_TOP + PLOT_BOTTOM) / 2;
  return PLOT_BOTTOM - ((value - min) / (max - min)) * (PLOT_BOTTOM - PLOT_TOP);
}

function segmentFromPoints(points: SweepTrendMappedPoint[]): SweepTrendSegment {
  const polyline = points.map((point) => `${formatSvgNumber(point.sx)},${formatSvgNumber(point.sy)}`).join(" ");
  const path = points
    .map((point, index) => `${index === 0 ? "M" : "L"} ${formatSvgNumber(point.sx)} ${formatSvgNumber(point.sy)}`)
    .join(" ");
  return { points, polyline, path };
}

function axisTicks(values: number[], min: number, max: number, zeroSpan: boolean, axis: "x" | "y"): SweepTrendTick[] {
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

function assertFiniteModel(model: SweepTrendChartModel): void {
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

function escapeXml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&apos;");
}
