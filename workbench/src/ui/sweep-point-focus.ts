import { publishedCell } from "../published.ts";
import { formatSweepMarkdown } from "../sweep-export.ts";
import type { SweepPoint, SweepReport } from "../types.ts";
import { SWEEP_DETAIL_HONESTY } from "./sweep-detail-honesty.ts";

/**
 * 一维扫频逐点聚焦的纯逻辑。
 * 只读已发表格子。不插值、不补算、不排名，也不依赖 DOM。
 */

export const SWEEP_POINT_DETAIL_HONESTY = SWEEP_DETAIL_HONESTY;

export const SWEEP_POINT_DETAIL_IDLE =
  "未选中工况点。点击趋势图数据点或表格行，或用左右方向键、Home、End 选择已发表点。Escape 或重置选中恢复未选中。";

export interface SweepPointMetric {
  key: keyof SweepPoint;
  label: string;
}

/** 详情条列出的已发表关键指标。顺序与扫频表一致，并补上趋势图用到的摄氏温度包络。 */
export const SWEEP_POINT_DETAIL_METRICS: readonly SweepPointMetric[] = [
  { key: "illumination_sunlit_fraction", label: "日照分数" },
  { key: "eclipse_duration_s", label: "地影时长 s" },
  { key: "array_generation_w", label: "发电 W" },
  { key: "bus_load_w", label: "母线负载 W" },
  { key: "power_margin_w", label: "功率裕度 W" },
  { key: "eclipse_energy_verdict", label: "地影结论" },
  { key: "body_temperature_envelope_low_k", label: "本体低 K" },
  { key: "body_temperature_envelope_high_k", label: "本体高 K" },
  { key: "array_temperature_envelope_low_k", label: "帆板低 K" },
  { key: "array_temperature_envelope_high_k", label: "帆板高 K" },
  { key: "temp_min_c", label: "温度低值 °C" },
  { key: "temp_max_c", label: "温度高值 °C" },
];

/** 已发表格子保持原文。空串写成 missing，不填 0。 */
export function publishedSweepFocusCell(value: string): string {
  return publishedCell(value);
}

/** 详情条把 missing 写成「缺失」。Markdown 仍保留 missing。 */
export function sweepPointShownValue(value: string): string {
  return publishedSweepFocusCell(value) === "missing" ? "缺失" : publishedSweepFocusCell(value);
}

export function sweepParamAxisLabel(param: string): string {
  if (param === "ltan_hours") return "升交点地方时 LTAN";
  if (param === "altitude_m") return "轨道高度";
  return param;
}

export function sweepParamAxisUnit(param: string): string {
  if (param === "ltan_hours") return "h";
  if (param === "altitude_m") return "m";
  return "";
}

export function sweepPointAt(report: SweepReport, index: number): SweepPoint | undefined {
  if (!Number.isInteger(index) || index < 0 || index >= report.points.length) return undefined;
  return report.points[index];
}

export function clampSweepPointIndex(index: number, count: number): number | null {
  if (!Number.isInteger(count) || count <= 0) return null;
  if (!Number.isInteger(index)) return null;
  if (index < 0) return 0;
  if (index >= count) return count - 1;
  return index;
}

/**
 * 方向键、Home、End 切换选中点。Escape 清除选中。
 * 尚未选中时，ArrowRight / Home 落到首点，ArrowLeft / End 落到末点。
 * 越界停在边缘。不循环，也不改数值。
 */
export function moveSweepPointSelection(
  current: number | null,
  key: string,
  count: number,
): number | null {
  if (!Number.isInteger(count) || count <= 0) return null;
  if (key === "Escape") return null;
  const last = count - 1;
  if (current === null) {
    if (key === "ArrowRight" || key === "Home") return 0;
    if (key === "ArrowLeft" || key === "End") return last;
    return null;
  }
  const index = clampSweepPointIndex(current, count);
  if (index === null) return null;
  if (key === "Home") return 0;
  if (key === "End") return last;
  if (key === "ArrowLeft") return Math.max(0, index - 1);
  if (key === "ArrowRight") return Math.min(last, index + 1);
  return index;
}

export function isSweepPointNavKey(key: string): boolean {
  return key === "ArrowLeft" || key === "ArrowRight" || key === "Home" || key === "End" || key === "Escape";
}

/**
 * 选中点的只读工况详情。只抄该点已发表原文。
 * missing 显示「缺失」。找不到点时保持缺失，不编造数字。
 */
export function formatSweepPointDetail(report: SweepReport, index: number | null): string {
  if (index === null) return SWEEP_POINT_DETAIL_IDLE;
  const point = sweepPointAt(report, index);
  if (point === undefined) {
    return `选中工况：缺失。${SWEEP_POINT_DETAIL_HONESTY}`;
  }
  const axis = sweepParamAxisLabel(report.param);
  const unit = sweepParamAxisUnit(report.param);
  const axisValue = sweepPointShownValue(point.param_value);
  const axisText = unit.length === 0 ? `${axis} ${axisValue}` : `${axis} ${axisValue} ${unit}`;
  const metrics = SWEEP_POINT_DETAIL_METRICS.map((metric) => {
    const raw = point[metric.key];
    const shown = typeof raw === "string" ? sweepPointShownValue(raw) : "缺失";
    return `${metric.label} ${shown}`;
  }).join("；");
  return [`选中工况：${axisText}。`, `${metrics}。`, SWEEP_POINT_DETAIL_HONESTY].join("");
}

/**
 * 当前扫频维度的完整只读 Markdown 摘要。
 * 复用已有扫频 Markdown：自变量列、已发表指标列、missing 原样保留，并写下诚实声明。
 */
export function formatSweepFocusMarkdown(report: SweepReport): string {
  return formatSweepMarkdown(report);
}
