/**
 * `#compare` 四方案权衡表的只读列排序与行参照高亮。
 * 只解析 Go 已发表数字文本。missing 或非有限值在升序和降序下都排在末位。
 * 相等值保持原始预设顺序。不排名，不重算，也不改写导出顺序。
 */

import type { BatchCompareRow } from "../types.ts";
import type { CompareTableMetric } from "./compare-focus.ts";

export const BATCH_COMPARE_SORT_NONE = "none";
export const BATCH_COMPARE_SORT_ASCENDING = "ascending";
export const BATCH_COMPARE_SORT_DESCENDING = "descending";

export type BatchCompareSortDirection =
  | typeof BATCH_COMPARE_SORT_NONE
  | typeof BATCH_COMPARE_SORT_ASCENDING
  | typeof BATCH_COMPARE_SORT_DESCENDING;

export interface BatchCompareSortState {
  metric: CompareTableMetric | null;
  direction: BatchCompareSortDirection;
}

export const BATCH_COMPARE_SORT_DEFAULT: BatchCompareSortState = {
  metric: null,
  direction: BATCH_COMPARE_SORT_NONE,
};

export const BATCH_COMPARE_SORTABLE_METRICS = [
  "altitude_m",
  "ltan_hours",
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "array_generation_w",
  "bus_load_w",
  "power_margin_w",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
] as const;

export type BatchCompareSortableMetric = (typeof BATCH_COMPARE_SORTABLE_METRICS)[number];

const PUBLISHED_NUMBER = /^-?(?:0|[1-9]\d*)(?:\.\d+)?$/;

export function isBatchCompareSortableMetric(value: string): value is BatchCompareSortableMetric {
  return (BATCH_COMPARE_SORTABLE_METRICS as readonly string[]).includes(value);
}

/** 已发表数字保持有限值。missing、空串或非有限值返回 null，不改写成 0。 */
export function parseBatchComparePublishedNumber(raw: string): number | null {
  if (raw.length === 0 || raw === "missing") return null;
  if (!PUBLISHED_NUMBER.test(raw)) return null;
  const value = Number(raw);
  if (!Number.isFinite(value)) return null;
  return value;
}

export function batchCompareMetricText(row: BatchCompareRow, metric: BatchCompareSortableMetric): string {
  return row[metric];
}

export function nextBatchCompareSort(
  current: BatchCompareSortState,
  metric: CompareTableMetric,
): BatchCompareSortState {
  if (!isBatchCompareSortableMetric(metric)) return current;
  if (current.metric !== metric || current.direction === BATCH_COMPARE_SORT_NONE) {
    return { metric, direction: BATCH_COMPARE_SORT_ASCENDING };
  }
  if (current.direction === BATCH_COMPARE_SORT_ASCENDING) {
    return { metric, direction: BATCH_COMPARE_SORT_DESCENDING };
  }
  return BATCH_COMPARE_SORT_DEFAULT;
}

export function restoreBatchCompareSort(): BatchCompareSortState {
  return BATCH_COMPARE_SORT_DEFAULT;
}

export function batchCompareAriaSort(
  state: BatchCompareSortState,
  metric: CompareTableMetric,
): BatchCompareSortDirection {
  if (!isBatchCompareSortableMetric(metric)) return BATCH_COMPARE_SORT_NONE;
  if (state.metric !== metric || state.direction === BATCH_COMPARE_SORT_NONE) {
    return BATCH_COMPARE_SORT_NONE;
  }
  return state.direction;
}

export function batchCompareSortMark(direction: BatchCompareSortDirection): string {
  if (direction === BATCH_COMPARE_SORT_ASCENDING) return "↑";
  if (direction === BATCH_COMPARE_SORT_DESCENDING) return "↓";
  return "";
}

export function isBatchCompareDefaultOrder(state: BatchCompareSortState): boolean {
  return state.metric === null || state.direction === BATCH_COMPARE_SORT_NONE;
}

/**
 * 按已发表数字做稳定排序。默认顺序原样返回。
 * missing 与非有限值始终在末位；数值相等时保持输入顺序。
 */
export function sortBatchCompareRows(
  rows: readonly BatchCompareRow[],
  state: BatchCompareSortState,
): BatchCompareRow[] {
  if (isBatchCompareDefaultOrder(state) || state.metric === null || !isBatchCompareSortableMetric(state.metric)) {
    return rows.slice();
  }
  const metric = state.metric;
  const descending = state.direction === BATCH_COMPARE_SORT_DESCENDING;
  return rows
    .map((row, originalIndex) => ({
      row,
      originalIndex,
      value: parseBatchComparePublishedNumber(batchCompareMetricText(row, metric)),
    }))
    .sort((left, right) => {
      const leftMissing = left.value === null;
      const rightMissing = right.value === null;
      if (leftMissing && rightMissing) return left.originalIndex - right.originalIndex;
      if (leftMissing) return 1;
      if (rightMissing) return -1;
      if (left.value === right.value) return left.originalIndex - right.originalIndex;
      const delta = (left.value ?? 0) - (right.value ?? 0);
      return descending ? -delta : delta;
    })
    .map((item) => item.row);
}

export function batchCompareSortAnnouncement(
  state: BatchCompareSortState,
  metricLabel: string,
): string {
  if (isBatchCompareDefaultOrder(state)) {
    return "已恢复默认预设顺序。复制与下载仍按原始发表顺序。";
  }
  const order = state.direction === BATCH_COMPARE_SORT_ASCENDING ? "升序" : "降序";
  return `已按 ${metricLabel} ${order}排列。缺值 missing 排在末位。这是阅读顺序，不排名。复制与下载仍按原始发表顺序。`;
}

/** 最多同时高亮一行。再次点同一方案则取消。 */
export function toggleBatchCompareRowFocus(current: string | null, schemeId: string): string | null {
  if (schemeId.length === 0) return current;
  return current === schemeId ? null : schemeId;
}

export function batchCompareRowFocusAnnouncement(schemeName: string, focused: boolean): string {
  if (!focused) return "已取消参照高亮。";
  return `已将 ${schemeName} 标为参照行。`;
}
