/** `#compare` 多方案权衡表、列视图、排序、行聚焦与两两差值。只呈现已发表 JSON。 */

import { BATCH_COMPARE_CSV_FILENAME, formatBatchCompareCsv, formatBatchCompareMarkdown } from "./batch-compare-export.ts";
import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { h } from "./dom.ts";
import {
  COMPARE_FOCUS_ALL,
  COMPARE_FOCUS_OPTIONS,
  applyCompareFocus,
} from "./ui/compare-focus.ts";
import {
  BATCH_COMPARE_SORT_DEFAULT,
  batchCompareRowFocusAnnouncement,
  batchCompareSortAnnouncement,
  isBatchCompareDefaultOrder,
  isBatchCompareSortableMetric,
  nextBatchCompareSort,
  restoreBatchCompareSort,
  toggleBatchCompareRowFocus,
  type BatchCompareSortState,
} from "./ui/batch-compare-sort.ts";
import {
  BATCH_COMPARE_COLUMN_VIEW_ALL,
  batchCompareColumnViewAnnouncement,
  batchCompareColumnVisible,
  isBatchCompareColumnViewId,
  reconcileBatchCompareSortForColumnView,
  type BatchCompareColumnViewId,
} from "./ui/batch-compare-view.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import {
  parseCompareViewState,
  replaceViewHash,
  serializeCompareViewHash,
} from "./ui/view-hash.ts";
import { deferredShell, failedShell } from "./render-shell.ts";
import { batchPairDiffHost } from "./render-compare-batch-pair.ts";
import {
  applyBatchCompareColumnView,
  applyBatchCompareColumnViewChrome,
  applyBatchCompareSortChrome,
  batchCompareColumnViewBar,
  batchCompareMetricLabel,
  batchCompareTable,
  compareFocusBar,
  renderBatchCompareBody,
} from "./render-compare-batch-table.ts";
import {
  bindDownload,
  compareActionBar,
  formatPublishedHonestyLine,
  liveStatus,
} from "./render-compare-shared.ts";
import type { BatchCompareReport } from "./types.ts";

export function batchComparePending(): HTMLElement {
  return deferredShell(
    "batch-compare",
    "多方案权衡汇总",
    "打开方案对照时读取 Go 预计算的多方案权衡 JSON。",
    "batch-compare-status",
  );
}

export function batchCompareFailed(message: string): HTMLElement {
  return failedShell("batch-compare", "多方案权衡汇总", message, "card-span-6");
}

/** 只呈现已经发表的多方案权衡 JSON。不排名，不涂通过或失败，缺值保持 missing。 */
export function batchCompareLoaded(report: BatchCompareReport): HTMLElement {
  const details = h("details", { className: "card-fold batch-compare-fold", attrs: { open: "open" } }, [
    h("summary", { text: "多方案权衡汇总" }),
    h("p", {
      className: "card-note",
      text: "四套冻结预设方案的已发表轨道、光照、地影、发电、母线负载、功率裕度和温度包络。数字来自 Go 的 sat batch-compare。浏览器不重算，不排名，也不把地影结论涂成通过或失败。缺值保持 missing。数值列可标出本列最小与最大，这是中立数值极值，不是优劣排名。",
    }),
    h("p", {
      className: "card-note",
      text: formatPublishedHonestyLine(report.honesty),
    }),
    batchCompareActions(report),
    batchCompareFocusHost(report),
    batchPairDiffHost(report),
    h("p", { className: "card-note", text: report.honesty.note }),
  ]);
  const section = h("section", {
    className: "card card-span-6 reading batch-compare",
    attrs: { id: "batch-compare" },
  }, [
    h("h2", { text: "多方案权衡汇总" }),
    details,
  ]);
  return section;
}

function batchCompareActions(report: BatchCompareReport): HTMLElement {
  const status = liveStatus();
  const copy = h("button", {
    text: "复制多方案权衡表（Markdown）",
    attrs: { type: "button", id: "batch-compare-copy-markdown", "aria-label": "复制多方案权衡表（Markdown）" },
  });
  const download = h("button", {
    text: "下载多方案 CSV",
    attrs: { type: "button", id: "batch-compare-download-csv", "aria-label": "下载多方案 CSV" },
  });
  bindCompareCopyFeedback(copy, status, () => formatBatchCompareMarkdown(report));
  bindDownload(download, status, BATCH_COMPARE_CSV_FILENAME, () => formatBatchCompareCsv(report), "text/csv");
  return compareActionBar([copy, download], status);
}

function batchCompareFocusHost(report: BatchCompareReport): HTMLElement {
  const table = batchCompareTable(report);
  const sortStatus = liveStatus("compare-brief-status batch-compare-sort-status");
  const columnViewStatus = liveStatus("compare-brief-status batch-compare-column-view-status");
  const restore = h("button", {
    className: "ghost",
    text: "恢复默认顺序",
    attrs: {
      type: "button",
      id: "batch-compare-restore-order",
      "aria-label": "恢复默认顺序",
      disabled: "disabled",
    },
  });
  const host = h("div", { className: "compare-focus-host", attrs: { "data-compare-focus": COMPARE_FOCUS_ALL } }, [
    compareFocusBar(),
    h("p", {
      className: "card-note",
      text: "维度聚焦只改变对照表的阅读范围。数值、单位与 simulated / unverified 标识保持原文。完整工程简报始终导出全部维度。",
    }),
    batchCompareColumnViewBar(),
    h("p", {
      className: "card-note",
      text: "列视图只控制表格可见列。核心指标突出轨道、能源与热主线。数值列的最小与最大是中立数值极值，不是优劣排名。复制 Markdown 与下载 CSV 始终导出全量原序数据。",
    }),
    columnViewStatus,
    h("div", { className: "batch-compare-sort-bar" }, [
      h("p", {
        className: "card-note",
        text: "列排序只改变阅读顺序。仅解析 Go 已发表数字文本；missing 排在末位。不排名。复制 Markdown 与下载 CSV 仍按原始发表顺序。",
      }),
      restore,
      sortStatus,
    ]),
    tableScroll("多方案权衡表，可横向滚动", [table]),
  ]);
  let sortState: BatchCompareSortState = BATCH_COMPARE_SORT_DEFAULT;
  let focusedSchemeId: string | null = null;
  let columnView: BatchCompareColumnViewId = BATCH_COMPARE_COLUMN_VIEW_ALL;
  const applyTableView = (): void => {
    renderBatchCompareBody(table, report, sortState, focusedSchemeId);
    applyBatchCompareSortChrome(table, restore, sortState);
    applyBatchCompareColumnView(table, columnView);
    applyCompareFocus(host, parseCompareViewState(location.hash).focus);
  };
  const buttons = Array.from(host.querySelectorAll<HTMLButtonElement>("button[data-compare-focus]"));
  for (const button of buttons) {
    button.addEventListener("click", () => {
      const next = button.dataset.compareFocus;
      if (next === undefined) return;
      const focus = COMPARE_FOCUS_OPTIONS.find((option) => option.id === next)?.id;
      if (focus === undefined) return;
      applyCompareFocus(host, focus);
      replaceViewHash(serializeCompareViewHash(focus));
    });
  }
  const columnButtons = Array.from(host.querySelectorAll<HTMLButtonElement>("button[data-batch-compare-column-view]"));
  for (const button of columnButtons) {
    button.addEventListener("click", () => {
      const next = button.dataset.batchCompareColumnView ?? "";
      if (!isBatchCompareColumnViewId(next) || next === columnView) return;
      columnView = next;
      const reconciled = reconcileBatchCompareSortForColumnView(sortState, columnView);
      sortState = reconciled.state;
      applyTableView();
      applyBatchCompareColumnViewChrome(host, columnView);
      columnViewStatus.textContent = batchCompareColumnViewAnnouncement(columnView, reconciled.restored);
      if (reconciled.restored) {
        sortStatus.textContent = batchCompareSortAnnouncement(sortState, "");
      }
      button.focus();
    });
  }
  host.addEventListener("click", (event) => {
    const target = event.target;
    if (!(target instanceof Element)) return;
    const sortButton = target.closest<HTMLButtonElement>("button[data-compare-sort]");
    if (sortButton !== null && host.contains(sortButton)) {
      const metric = sortButton.dataset.compareSort ?? "";
      if (!isBatchCompareSortableMetric(metric)) return;
      if (!batchCompareColumnVisible(metric, columnView)) return;
      sortState = nextBatchCompareSort(sortState, metric);
      applyTableView();
      sortStatus.textContent = batchCompareSortAnnouncement(sortState, batchCompareMetricLabel(metric));
      sortButton.focus();
      return;
    }
    const rowButton = target.closest<HTMLButtonElement>("button.batch-compare-row-focus");
    if (rowButton !== null && host.contains(rowButton)) {
      const schemeId = rowButton.dataset.schemeId ?? "";
      const schemeName = rowButton.dataset.schemeName ?? schemeId;
      focusedSchemeId = toggleBatchCompareRowFocus(focusedSchemeId, schemeId);
      applyTableView();
      sortStatus.textContent = batchCompareRowFocusAnnouncement(schemeName, focusedSchemeId === schemeId);
      host.querySelector<HTMLButtonElement>(`button.batch-compare-row-focus[data-scheme-id="${schemeId}"]`)?.focus();
    }
  });
  restore.addEventListener("click", () => {
    if (isBatchCompareDefaultOrder(sortState)) return;
    sortState = restoreBatchCompareSort();
    applyTableView();
    sortStatus.textContent = batchCompareSortAnnouncement(sortState, "");
  });
  applyTableView();
  applyBatchCompareColumnViewChrome(host, columnView);
  window.addEventListener("hashchange", () => {
    if (hashRouteId(location.hash) !== "compare") return;
    applyCompareFocus(host, parseCompareViewState(location.hash).focus);
  });
  return host;
}
