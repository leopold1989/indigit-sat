/**
 * `#compare` 四方案权衡表的只读列视图与中立数值极值。
 * 只筛选可见列、只比较 Go 已发表有限数字。missing 不参与极值。
 * 最小与最大不是优劣排名。不改数值，也不改写导出顺序。
 */

import type { BatchCompareRow } from "../types.ts";
import {
  BATCH_COMPARE_SORTABLE_METRICS,
  BATCH_COMPARE_SORT_NONE,
  isBatchCompareSortableMetric,
  parseBatchComparePublishedNumber,
  restoreBatchCompareSort,
  type BatchCompareSortableMetric,
  type BatchCompareSortState,
} from "./batch-compare-sort.ts";
import { COMPARE_TABLE_METRICS, type CompareTableMetric } from "./compare-focus.ts";

export const BATCH_COMPARE_COLUMN_VIEW_ALL = "all";
export const BATCH_COMPARE_COLUMN_VIEW_CORE = "core";

export type BatchCompareColumnViewId =
  | typeof BATCH_COMPARE_COLUMN_VIEW_ALL
  | typeof BATCH_COMPARE_COLUMN_VIEW_CORE;

export interface BatchCompareColumnViewOption {
  id: BatchCompareColumnViewId;
  label: string;
}

export const BATCH_COMPARE_COLUMN_VIEW_OPTIONS: readonly BatchCompareColumnViewOption[] = [
  { id: BATCH_COMPARE_COLUMN_VIEW_ALL, label: "全部指标" },
  { id: BATCH_COMPARE_COLUMN_VIEW_CORE, label: "核心指标" },
];

/**
 * 核心指标突出轨道–能源–热主线：高度、LTAN、日照、地影时长、功率裕度与温度包络。
 * 方案列始终保留。发电、母线负载与地影结论留在全部指标。
 */
export const BATCH_COMPARE_CORE_METRICS = [
  "scheme",
  "altitude_m",
  "ltan_hours",
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "power_margin_w",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
] as const;

export type BatchCompareCoreMetric = (typeof BATCH_COMPARE_CORE_METRICS)[number];

export const BATCH_COMPARE_EXTREMA_MIN = "min";
export const BATCH_COMPARE_EXTREMA_MAX = "max";

export type BatchCompareExtremaMark =
  | typeof BATCH_COMPARE_EXTREMA_MIN
  | typeof BATCH_COMPARE_EXTREMA_MAX;

export interface BatchCompareExtremaIndex {
  minIndexes: number[];
  maxIndexes: number[];
  labeled: boolean;
}

export function isBatchCompareColumnViewId(value: string): value is BatchCompareColumnViewId {
  return BATCH_COMPARE_COLUMN_VIEW_OPTIONS.some((option) => option.id === value);
}

export function isBatchCompareCoreMetric(value: string): value is BatchCompareCoreMetric {
  return (BATCH_COMPARE_CORE_METRICS as readonly string[]).includes(value);
}

/** 方案列始终保留。核心指标只显示主线列。 */
export function batchCompareColumnVisible(metric: string, view: BatchCompareColumnViewId): boolean {
  if (view === BATCH_COMPARE_COLUMN_VIEW_ALL) return true;
  return isBatchCompareCoreMetric(metric);
}

export function batchCompareVisibleMetrics(view: BatchCompareColumnViewId): readonly CompareTableMetric[] {
  return COMPARE_TABLE_METRICS.filter((metric) => batchCompareColumnVisible(metric, view));
}

/**
 * 若当前排序列在新列视图中被隐藏，回到默认预设顺序。
 * 不崩溃，也不把隐藏列继续当作排序键。
 */
export function reconcileBatchCompareSortForColumnView(
  state: BatchCompareSortState,
  view: BatchCompareColumnViewId,
): { state: BatchCompareSortState; restored: boolean } {
  if (state.metric === null || state.direction === BATCH_COMPARE_SORT_NONE) {
    return { state, restored: false };
  }
  if (batchCompareColumnVisible(state.metric, view)) {
    return { state, restored: false };
  }
  return { state: restoreBatchCompareSort(), restored: true };
}

export function batchCompareColumnViewAnnouncement(
  view: BatchCompareColumnViewId,
  sortRestored: boolean,
): string {
  const viewText = view === BATCH_COMPARE_COLUMN_VIEW_CORE
    ? "已切换到核心指标，突出轨道、能源与热主线列。复制与下载仍导出全部指标的原始发表顺序。"
    : "已显示全部指标。复制与下载仍按原始发表顺序。";
  if (!sortRestored) return viewText;
  return `${viewText}当前排序列已隐藏，已恢复默认预设顺序。`;
}

/** 已发表数字保持有限值。missing、空串或非有限值返回 null，不改写成 0。 */
export function parseBatchCompareExtremaNumber(raw: string): number | null {
  return parseBatchComparePublishedNumber(raw);
}

/**
 * 一列已发表有限值的最小与最大索引。
 * 少于 2 个不同有限值时不标注。missing 不参与。并列最小或最大全部标出。
 */
export function batchCompareExtremaIndexes(values: readonly string[]): BatchCompareExtremaIndex {
  const nums = values.map((value) => parseBatchCompareExtremaNumber(value));
  const finite = nums.filter((value): value is number => value !== null);
  if (finite.length < 2) {
    return { minIndexes: [], maxIndexes: [], labeled: false };
  }
  const min = Math.min(...finite);
  const max = Math.max(...finite);
  if (min === max) {
    return { minIndexes: [], maxIndexes: [], labeled: false };
  }
  const minIndexes: number[] = [];
  const maxIndexes: number[] = [];
  for (const [index, value] of nums.entries()) {
    if (value === min) minIndexes.push(index);
    if (value === max) maxIndexes.push(index);
  }
  return { minIndexes, maxIndexes, labeled: minIndexes.length > 0 && maxIndexes.length > 0 };
}

/** 与行一一对应的中立极值标注。不作最优或推荐。 */
export function batchCompareExtremaMarks(values: readonly string[]): Array<BatchCompareExtremaMark | null> {
  const indexes = batchCompareExtremaIndexes(values);
  return values.map((_, index) => {
    if (indexes.minIndexes.includes(index)) return BATCH_COMPARE_EXTREMA_MIN;
    if (indexes.maxIndexes.includes(index)) return BATCH_COMPARE_EXTREMA_MAX;
    return null;
  });
}

export function batchCompareExtremaMarksForMetric(
  rows: readonly BatchCompareRow[],
  metric: string,
): Array<BatchCompareExtremaMark | null> {
  if (!isBatchCompareSortableMetric(metric)) {
    return rows.map(() => null);
  }
  return batchCompareExtremaMarks(rows.map((row) => row[metric]));
}

export function batchCompareExtremaByScheme(
  rows: readonly BatchCompareRow[],
): Record<BatchCompareSortableMetric, ReadonlyMap<string, BatchCompareExtremaMark>> {
  const result = {} as Record<BatchCompareSortableMetric, ReadonlyMap<string, BatchCompareExtremaMark>>;
  for (const metric of BATCH_COMPARE_SORTABLE_METRICS) {
    const marks = batchCompareExtremaMarksForMetric(rows, metric);
    const byScheme = new Map<string, BatchCompareExtremaMark>();
    for (const [index, row] of rows.entries()) {
      const mark = marks[index];
      if (mark !== null && mark !== undefined) byScheme.set(row.scheme_id, mark);
    }
    result[metric] = byScheme;
  }
  return result;
}

export function batchCompareExtremaLabel(mark: BatchCompareExtremaMark | null): string {
  if (mark === BATCH_COMPARE_EXTREMA_MIN) return "最小";
  if (mark === BATCH_COMPARE_EXTREMA_MAX) return "最大";
  return "";
}

export function batchCompareExtremaTitle(mark: BatchCompareExtremaMark | null): string {
  if (mark === BATCH_COMPARE_EXTREMA_MIN) return "本列最小（中立数值极值，非优劣排名）";
  if (mark === BATCH_COMPARE_EXTREMA_MAX) return "本列最大（中立数值极值，非优劣排名）";
  return "";
}
