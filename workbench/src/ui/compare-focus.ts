/**
 * `#compare` 四方案对照表的只读维度聚焦。
 * 只按已发表列名归类，不改数值、单位或诚实标识，也不参与完整简报导出。
 */

export const COMPARE_FOCUS_ALL = "all";
export const COMPARE_FOCUS_ORBIT = "orbit-eclipse";
export const COMPARE_FOCUS_ENERGY = "energy-power";
export const COMPARE_FOCUS_THERMAL = "thermal";

export type CompareFocusId =
  | typeof COMPARE_FOCUS_ALL
  | typeof COMPARE_FOCUS_ORBIT
  | typeof COMPARE_FOCUS_ENERGY
  | typeof COMPARE_FOCUS_THERMAL;

export type CompareMetricDimension = "identity" | typeof COMPARE_FOCUS_ORBIT | typeof COMPARE_FOCUS_ENERGY | typeof COMPARE_FOCUS_THERMAL;

export interface CompareFocusOption {
  id: CompareFocusId;
  label: string;
}

export const COMPARE_FOCUS_OPTIONS: readonly CompareFocusOption[] = [
  { id: COMPARE_FOCUS_ALL, label: "全部" },
  { id: COMPARE_FOCUS_ORBIT, label: "轨道与地影" },
  { id: COMPARE_FOCUS_ENERGY, label: "能源与功率" },
  { id: COMPARE_FOCUS_THERMAL, label: "热控包络" },
];

export const COMPARE_TABLE_METRICS = [
  "scheme",
  "altitude_m",
  "ltan_hours",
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
] as const;

export type CompareTableMetric = (typeof COMPARE_TABLE_METRICS)[number];

const METRIC_DIMENSION: Record<CompareTableMetric, CompareMetricDimension> = {
  scheme: "identity",
  altitude_m: COMPARE_FOCUS_ORBIT,
  ltan_hours: COMPARE_FOCUS_ORBIT,
  illumination_sunlit_fraction: COMPARE_FOCUS_ORBIT,
  eclipse_duration_s: COMPARE_FOCUS_ORBIT,
  array_generation_w: COMPARE_FOCUS_ENERGY,
  bus_load_w: COMPARE_FOCUS_ENERGY,
  power_margin_w: COMPARE_FOCUS_ENERGY,
  eclipse_verdict: COMPARE_FOCUS_ENERGY,
  body_temperature_envelope_low_k: COMPARE_FOCUS_THERMAL,
  body_temperature_envelope_high_k: COMPARE_FOCUS_THERMAL,
  array_temperature_envelope_low_k: COMPARE_FOCUS_THERMAL,
  array_temperature_envelope_high_k: COMPARE_FOCUS_THERMAL,
};

export function isCompareFocusId(value: string): value is CompareFocusId {
  return COMPARE_FOCUS_OPTIONS.some((option) => option.id === value);
}

export function isCompareTableMetric(value: string): value is CompareTableMetric {
  return (COMPARE_TABLE_METRICS as readonly string[]).includes(value);
}

export function compareMetricDimension(metric: string): CompareMetricDimension | "unknown" {
  if (!isCompareTableMetric(metric)) return "unknown";
  return METRIC_DIMENSION[metric];
}

/** 方案列始终保留。选中某一维度时，其余指标列只做视觉淡化，原文仍在。 */
export function compareMetricVisible(metric: string, focus: CompareFocusId): boolean {
  if (focus === COMPARE_FOCUS_ALL) return true;
  const dimension = compareMetricDimension(metric);
  return dimension === "identity" || dimension === focus;
}

export function compareFocusMetrics(focus: CompareFocusId): readonly CompareTableMetric[] {
  return COMPARE_TABLE_METRICS.filter((metric) => compareMetricVisible(metric, focus));
}

export function applyCompareFocus(root: HTMLElement, focus: CompareFocusId): void {
  root.dataset.compareFocus = focus;
  for (const cell of root.querySelectorAll<HTMLElement>("[data-compare-metric]")) {
    const metric = cell.dataset.compareMetric ?? "";
    cell.classList.toggle("compare-metric-dimmed", !compareMetricVisible(metric, focus));
  }
  for (const button of root.querySelectorAll<HTMLButtonElement>("button[data-compare-focus]")) {
    const id = button.dataset.compareFocus ?? "";
    button.setAttribute("aria-pressed", id === focus ? "true" : "false");
  }
}
