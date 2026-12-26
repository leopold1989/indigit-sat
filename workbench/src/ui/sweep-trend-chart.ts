import type { SweepPoint, SweepReport } from "../types.ts";
import {
  SWEEP_TREND_EMPTY_TEXT,
  SWEEP_TREND_VIEWBOX,
  buildSweepTrendChartModel,
  formatSvgNumber,
  parsePublishedFinite,
  type SweepTrendChartModel,
  type SweepTrendChartSpec,
  type SweepTrendInputPoint,
  type SweepTrendMappedPoint,
  type SweepTrendSegment,
  type SweepTrendSeriesModel,
  type SweepTrendSeriesSpec,
  type SweepTrendTick,
} from "./sweep-trend-chart-model.ts";

/**
 * 把 Go 已发表的扫频点位映射到 SVG 视图坐标。
 * 只读原文格子。missing 或非有限值断开折线，不插值、不拟合、不补 0。
 */

export {
  SWEEP_TREND_EMPTY_TEXT,
  SWEEP_TREND_VIEWBOX,
  parsePublishedFinite,
  formatSvgNumber,
  buildSweepTrendChartModel,
};
export type {
  SweepTrendInputPoint,
  SweepTrendSeriesSpec,
  SweepTrendChartSpec,
  SweepTrendMappedPoint,
  SweepTrendSegment,
  SweepTrendSeriesModel,
  SweepTrendTick,
  SweepTrendChartModel,
};

export const SWEEP_TREND_HONESTY =
  "趋势图只映射 Go 已发表点位。夹具未发表单圈能量净余量 Wh 与最低荷电状态 %，这两项保持 missing。浏览器不换算、不插值、不拟合、不重算。missing 或非有限值处折线断开。simulated，unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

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

function selectedSweepTrendX(model: SweepTrendChartModel, selectedIndex: number): number | null {
  for (const series of model.series) {
    const point = series.points.find((item) => item.index === selectedIndex);
    if (point !== undefined && Number.isFinite(point.sx)) return point.sx;
  }
  return null;
}

function escapeXml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&apos;");
}