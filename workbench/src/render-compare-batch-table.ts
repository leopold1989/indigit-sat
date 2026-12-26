/** `#compare` 四方案权衡表、列视图、排序标记与中立极值。只呈现已发表 JSON。 */

import { publishedCell } from "./published.ts";
import { h } from "./dom.ts";
import {
  COMPARE_FOCUS_ALL,
  COMPARE_FOCUS_OPTIONS,
  COMPARE_TABLE_METRICS,
  compareMetricDimension,
  type CompareTableMetric,
} from "./ui/compare-focus.ts";
import {
  batchCompareAriaSort,
  batchCompareSortMark,
  isBatchCompareDefaultOrder,
  isBatchCompareSortableMetric,
  sortBatchCompareRows,
  type BatchCompareSortState,
} from "./ui/batch-compare-sort.ts";
import {
  BATCH_COMPARE_COLUMN_VIEW_ALL,
  BATCH_COMPARE_COLUMN_VIEW_OPTIONS,
  batchCompareColumnVisible,
  batchCompareExtremaByScheme,
  batchCompareExtremaLabel,
  batchCompareExtremaTitle,
  type BatchCompareColumnViewId,
  type BatchCompareExtremaMark,
} from "./ui/batch-compare-view.ts";
import { batchCompareMetricLabel } from "./render-compare-batch-logic.ts";
import { publishedNumSpan } from "./render-compare-shared.ts";
import type { BatchCompareReport, BatchCompareRow } from "./types.ts";

export { batchCompareMetricLabel };

export function batchCompareColumnViewBar(): HTMLElement {
  return h("div", {
    className: "segmented batch-compare-column-view",
    attrs: { role: "group", "aria-label": "对照表列视图" },
  }, BATCH_COMPARE_COLUMN_VIEW_OPTIONS.map((option) => {
    const button = h("button", {
      className: "ghost",
      text: option.label,
      attrs: {
        type: "button",
        "aria-pressed": option.id === BATCH_COMPARE_COLUMN_VIEW_ALL ? "true" : "false",
        "aria-label": option.label,
      },
    });
    button.dataset.batchCompareColumnView = option.id;
    return button;
  }));
}

export function applyBatchCompareColumnViewChrome(root: HTMLElement, view: BatchCompareColumnViewId): void {
  for (const button of root.querySelectorAll<HTMLButtonElement>("button[data-batch-compare-column-view]")) {
    const id = button.dataset.batchCompareColumnView ?? "";
    button.setAttribute("aria-pressed", id === view ? "true" : "false");
  }
}

export function applyBatchCompareColumnView(table: HTMLElement, view: BatchCompareColumnViewId): void {
  table.dataset.columnView = view;
  for (const cell of table.querySelectorAll<HTMLElement>("[data-compare-metric]")) {
    const metric = cell.dataset.compareMetric ?? "";
    cell.classList.toggle("batch-compare-col-hidden", !batchCompareColumnVisible(metric, view));
  }
}

export function compareFocusBar(): HTMLElement {
  return h("div", {
    className: "compare-focus",
    attrs: { role: "group", "aria-label": "对照表维度聚焦" },
  }, COMPARE_FOCUS_OPTIONS.map((option) => {
    const button = h("button", {
      className: "ghost",
      text: option.label,
      attrs: {
        type: "button",
        "aria-pressed": option.id === COMPARE_FOCUS_ALL ? "true" : "false",
        "aria-label": `聚焦${option.label}`,
      },
    });
    button.dataset.compareFocus = option.id;
    return button;
  }));
}

export function batchCompareTable(report: BatchCompareReport): HTMLElement {
  const header = h("tr", {}, COMPARE_TABLE_METRICS.map((metric) => batchCompareHeader(metric)));
  return h("table", { className: "batch-compare-table" }, [
    h("thead", {}, [header]),
    h("tbody", {}, report.rows.map((row) => batchCompareTableRow(row, false, batchCompareExtremaByScheme(report.rows)))),
  ]);
}

export function renderBatchCompareBody(
  table: HTMLElement,
  report: BatchCompareReport,
  sortState: BatchCompareSortState,
  focusedSchemeId: string | null,
): void {
  const tbody = table.querySelector("tbody");
  if (tbody === null) return;
  const ordered = sortBatchCompareRows(report.rows, sortState);
  const extrema = batchCompareExtremaByScheme(report.rows);
  tbody.replaceChildren(...ordered.map((row) => batchCompareTableRow(row, focusedSchemeId === row.scheme_id, extrema)));
}

export function applyBatchCompareSortChrome(
  table: HTMLElement,
  restore: HTMLButtonElement,
  sortState: BatchCompareSortState,
): void {
  for (const header of table.querySelectorAll<HTMLTableCellElement>("th[aria-sort]")) {
    const metric = header.dataset.compareMetric ?? "";
    const direction = isBatchCompareSortableMetric(metric)
      ? batchCompareAriaSort(sortState, metric)
      : "none";
    header.setAttribute("aria-sort", direction);
    const mark = header.querySelector(".batch-compare-sort-mark");
    if (mark !== null) mark.textContent = batchCompareSortMark(direction);
  }
  restore.disabled = isBatchCompareDefaultOrder(sortState);
}

function batchCompareHeader(metric: CompareTableMetric): HTMLElement {
  const text = batchCompareMetricLabel(metric);
  const cell = h("th");
  tagCompareMetric(cell, metric);
  if (!isBatchCompareSortableMetric(metric)) {
    cell.textContent = text;
    return cell;
  }
  cell.setAttribute("aria-sort", "none");
  const button = h("button", {
    className: "ghost batch-compare-sort",
    attrs: { type: "button", "aria-label": `按 ${text} 排序` },
  }, [
    h("span", { className: "batch-compare-sort-label", text }),
    h("span", { className: "batch-compare-sort-mark", attrs: { "aria-hidden": "true" } }),
  ]);
  button.dataset.compareSort = metric;
  cell.append(button);
  return cell;
}

function batchCompareTableRow(
  row: BatchCompareRow,
  focused: boolean,
  extrema: ReturnType<typeof batchCompareExtremaByScheme>,
): HTMLElement {
  const focus = h("button", {
    className: "ghost batch-compare-row-focus",
    attrs: {
      type: "button",
      "aria-pressed": focused ? "true" : "false",
      "aria-label": `参照高亮 ${row.scheme_name}`,
    },
  }, [
    h("span", { className: "batch-compare-name", text: `${row.scheme_name} · ${row.scheme_id}` }),
  ]);
  focus.dataset.schemeId = row.scheme_id;
  focus.dataset.schemeName = row.scheme_name;
  const scheme = h("th", { className: "batch-compare-scheme" }, [
    focus,
    h("span", { className: "hash", text: row.frozen_identity }),
  ]);
  tagCompareMetric(scheme, "scheme");
  const markOf = (metric: CompareTableMetric): BatchCompareExtremaMark | null => {
    if (!isBatchCompareSortableMetric(metric)) return null;
    return extrema[metric].get(row.scheme_id) ?? null;
  };
  const cells: HTMLElement[] = [scheme];
  for (const metric of COMPARE_TABLE_METRICS) {
    if (metric === "scheme") continue;
    cells.push(batchCompareCell(row[metric], metric, metric === "eclipse_verdict" ? null : markOf(metric)));
  }
  const tr = h("tr", focused ? { className: "batch-compare-row-focused" } : {}, cells);
  tr.dataset.schemeId = row.scheme_id;
  return tr;
}

function tagCompareMetric(cell: HTMLElement, metric: CompareTableMetric): void {
  cell.dataset.compareMetric = metric;
  cell.dataset.compareDimension = compareMetricDimension(metric);
}

function batchCompareCell(
  value: string,
  metric: CompareTableMetric,
  mark: BatchCompareExtremaMark | null,
): HTMLElement {
  const shown = publishedCell(value);
  const children: HTMLElement[] = [publishedNumSpan(shown)];
  const title = batchCompareExtremaTitle(mark);
  const label = batchCompareExtremaLabel(mark);
  if (shown !== "missing" && mark !== null && title.length > 0 && label.length > 0) {
    children.push(h("span", { className: "batch-compare-extrema", text: label }));
  }
  const cell = h("td", {}, children);
  tagCompareMetric(cell, metric);
  if (shown !== "missing" && mark !== null && title.length > 0) {
    cell.classList.add(mark === "min" ? "batch-compare-extrema-min" : "batch-compare-extrema-max");
    cell.setAttribute("title", title);
  }
  return cell;
}
