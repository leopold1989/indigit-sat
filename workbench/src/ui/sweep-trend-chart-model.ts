import { parsePublishedFinite } from "../published.ts";
import { buildSweepTrendChartModelBody } from "./sweep-trend-chart-model-build.ts";
import type { SweepTrendChartModel, SweepTrendChartSpec } from "./sweep-trend-chart-model-types.ts";

export const SWEEP_TREND_VIEWBOX = "0 0 400 210";
export const SWEEP_TREND_EMPTY_TEXT = "没有可绘制的已发表有效点。缺值保持 missing，不补 0。";

export { parsePublishedFinite };

export type {
  SweepTrendInputPoint,
  SweepTrendSeriesSpec,
  SweepTrendChartSpec,
  SweepTrendMappedPoint,
  SweepTrendSegment,
  SweepTrendSeriesModel,
  SweepTrendTick,
  SweepTrendChartModel,
} from "./sweep-trend-chart-model-types.ts";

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