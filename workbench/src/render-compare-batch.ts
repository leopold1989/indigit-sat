/** `#compare` 多方案权衡表、列视图、排序、行聚焦与两两差值。只呈现已发表 JSON。 */

import { BATCH_COMPARE_CSV_FILENAME, formatBatchCompareCsv, formatBatchCompareMarkdown } from "./batch-compare-export.ts";
import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import {
  BATCH_PAIR_DIFF_DEFAULT_BASE,
  BATCH_PAIR_DIFF_DEFAULT_COMPARE,
  BATCH_PAIR_DIFF_HONESTY,
  BATCH_PAIR_DIFF_MISSING,
  BATCH_PAIR_DIFF_SAME_NOTE,
  batchPairDiffSchemeOptions,
  buildBatchPairDiff,
  formatBatchPairDiffMarkdown,
  swapBatchPairDiffSelection,
  type BatchPairDiffReport,
} from "./ui/batch-pair-diff.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { publishedCell } from "./published.ts";
import { h } from "./dom.ts";
import {
  COMPARE_FOCUS_ALL,
  COMPARE_FOCUS_OPTIONS,
  COMPARE_TABLE_METRICS,
  applyCompareFocus,
  compareMetricDimension,
  type CompareTableMetric,
} from "./ui/compare-focus.ts";
import {
  BATCH_COMPARE_SORT_DEFAULT,
  batchCompareAriaSort,
  batchCompareRowFocusAnnouncement,
  batchCompareSortAnnouncement,
  batchCompareSortMark,
  isBatchCompareDefaultOrder,
  isBatchCompareSortableMetric,
  nextBatchCompareSort,
  restoreBatchCompareSort,
  sortBatchCompareRows,
  toggleBatchCompareRowFocus,
  type BatchCompareSortState,
} from "./ui/batch-compare-sort.ts";
import {
  BATCH_COMPARE_COLUMN_VIEW_ALL,
  BATCH_COMPARE_COLUMN_VIEW_OPTIONS,
  batchCompareColumnViewAnnouncement,
  batchCompareColumnVisible,
  batchCompareExtremaByScheme,
  batchCompareExtremaLabel,
  batchCompareExtremaTitle,
  isBatchCompareColumnViewId,
  reconcileBatchCompareSortForColumnView,
  type BatchCompareColumnViewId,
  type BatchCompareExtremaMark,
} from "./ui/batch-compare-view.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import {
  parseCompareViewState,
  replaceViewHash,
  serializeCompareViewHash,
} from "./ui/view-hash.ts";
import { deferredShell, failedShell } from "./render-shell.ts";
import {
  bindDownload,
  compareActionBar,
  formatPublishedHonestyLine,
  labeledGapCell,
  liveStatus,
  publishedNumSpan,
} from "./render-compare-shared.ts";
import type { BatchCompareReport, BatchCompareRow } from "./types.ts";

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

function batchPairDiffHost(report: BatchCompareReport): HTMLElement {
  const options = batchPairDiffSchemeOptions(report);
  let baseId = options.some((item) => item.schemeId === BATCH_PAIR_DIFF_DEFAULT_BASE)
    ? BATCH_PAIR_DIFF_DEFAULT_BASE
    : (options[0]?.schemeId ?? BATCH_PAIR_DIFF_DEFAULT_BASE);
  let compareId = options.some((item) => item.schemeId === BATCH_PAIR_DIFF_DEFAULT_COMPARE)
    ? BATCH_PAIR_DIFF_DEFAULT_COMPARE
    : (options[1]?.schemeId ?? options[0]?.schemeId ?? BATCH_PAIR_DIFF_DEFAULT_COMPARE);
  const pairStatus = liveStatus("compare-brief-status batch-pair-diff-status");
  const copyStatus = liveStatus("compare-brief-status batch-pair-diff-copy-status");
  const tableHost = h("div", { className: "batch-pair-diff-table-host" });
  const sameNote = h("p", {
    className: "card-note batch-pair-diff-same",
    attrs: { id: "batch-pair-diff-same" },
  });
  const baseSelect = pairDiffSelect("batch-pair-diff-base", "基准方案", options, baseId);
  const compareSelect = pairDiffSelect("batch-pair-diff-compare", "对比方案", options, compareId);
  const swap = h("button", {
    className: "ghost",
    text: "互换",
    attrs: { type: "button", id: "batch-pair-diff-swap", "aria-label": "互换基准方案与对比方案" },
  });
  const copy = h("button", {
    text: "复制该对方案差值 Markdown",
    attrs: { type: "button", id: "batch-pair-diff-copy-markdown", "aria-label": "复制该对方案差值 Markdown" },
  });
  const currentReport = (): BatchPairDiffReport => buildBatchPairDiff(report, baseId, compareId);
  bindCompareCopyFeedback(copy, copyStatus, () => formatBatchPairDiffMarkdown(currentReport()), { okText: "已复制该对方案差值 Markdown" });
  const applyPair = (): void => {
    baseSelect.value = baseId;
    compareSelect.value = compareId;
    const pair = currentReport();
    renderBatchPairDiffTable(tableHost, sameNote, pair);
    pairStatus.textContent = pair.sameScheme
      ? BATCH_PAIR_DIFF_SAME_NOTE
      : `当前对照 ${pair.base.schemeName} 与 ${pair.compare.schemeName}。差值是中立的对比 − 基准。`;
  };
  baseSelect.addEventListener("change", () => {
    baseId = baseSelect.value;
    applyPair();
  });
  compareSelect.addEventListener("change", () => {
    compareId = compareSelect.value;
    applyPair();
  });
  swap.addEventListener("click", () => {
    const next = swapBatchPairDiffSelection({ baseId, compareId });
    baseId = next.baseId;
    compareId = next.compareId;
    applyPair();
    swap.focus();
  });
  applyPair();
  return h("div", { className: "batch-pair-diff", attrs: { id: "batch-pair-diff" } }, [
    h("h3", { text: "两套预设方案只读差值" }),
    h("p", {
      className: "card-note",
      text: "从已加载的四方案预计算汇总里任选基准方案与对比方案。差值是中立的对比 − 基准。缺值保持缺失，不参与减法。不排名，不求解。",
    }),
    h("div", { className: "batch-pair-diff-controls" }, [
      labeledPairDiffSelect("基准方案", baseSelect),
      labeledPairDiffSelect("对比方案", compareSelect),
      swap,
    ]),
    pairStatus,
    sameNote,
    tableHost,
    compareActionBar([copy], copyStatus),
    h("p", { className: "card-note", text: BATCH_PAIR_DIFF_HONESTY }),
  ]);
}

function pairDiffSelect(
  id: string,
  label: string,
  options: readonly { schemeId: string; schemeName: string }[],
  selected: string,
): HTMLSelectElement {
  const select = h("select", {
    attrs: { id, "aria-label": label },
  });
  for (const option of options) {
    const node = h("option", {
      text: `${option.schemeName} · ${option.schemeId}`,
      attrs: { value: option.schemeId },
    });
    if (option.schemeId === selected) node.selected = true;
    select.append(node);
  }
  return select;
}

function labeledPairDiffSelect(label: string, select: HTMLSelectElement): HTMLElement {
  return h("label", { className: "batch-pair-diff-label" }, [
    h("span", { text: label }),
    select,
  ]);
}

function renderBatchPairDiffTable(
  host: HTMLElement,
  sameNote: HTMLElement,
  report: BatchPairDiffReport,
): void {
  sameNote.textContent = report.sameScheme ? BATCH_PAIR_DIFF_SAME_NOTE : "";
  sameNote.hidden = !report.sameScheme;
  const table = h("table", { className: "batch-pair-diff-table compact-table" });
  table.append(h("thead", {}, [
    h("tr", {}, [
      h("th", { text: "指标" }),
      h("th", { text: "单位" }),
      h("th", { text: "基准" }),
      h("th", { text: "对比" }),
      h("th", { text: "差值 对比 − 基准" }),
    ]),
  ]));
  const body = h("tbody");
  for (const row of report.rows) {
    body.append(h("tr", { className: "batch-pair-diff-row" }, [
      h("th", { text: row.name, attrs: { "data-label": "指标" } }),
      batchPairDiffCell(row.unit, "单位"),
      batchPairDiffCell(row.base, "基准"),
      batchPairDiffCell(row.compare, "对比"),
      batchPairDiffCell(row.delta, "差值 对比 − 基准"),
    ]));
  }
  table.append(body);
  host.replaceChildren(tableScroll("两套预设方案只读差值表，可横向滚动", [table]));
}

function batchPairDiffCell(value: string, label: string): HTMLElement {
  return labeledGapCell(value, label, BATCH_PAIR_DIFF_MISSING);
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

function batchCompareColumnViewBar(): HTMLElement {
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

function applyBatchCompareColumnViewChrome(root: HTMLElement, view: BatchCompareColumnViewId): void {
  for (const button of root.querySelectorAll<HTMLButtonElement>("button[data-batch-compare-column-view]")) {
    const id = button.dataset.batchCompareColumnView ?? "";
    button.setAttribute("aria-pressed", id === view ? "true" : "false");
  }
}

function applyBatchCompareColumnView(table: HTMLElement, view: BatchCompareColumnViewId): void {
  table.dataset.columnView = view;
  for (const cell of table.querySelectorAll<HTMLElement>("[data-compare-metric]")) {
    const metric = cell.dataset.compareMetric ?? "";
    cell.classList.toggle("batch-compare-col-hidden", !batchCompareColumnVisible(metric, view));
  }
}

function compareFocusBar(): HTMLElement {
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

const BATCH_COMPARE_METRIC_LABELS: Record<CompareTableMetric, string> = {
  scheme: "方案",
  altitude_m: "高度 m",
  ltan_hours: "LTAN h",
  illumination_sunlit_fraction: "日照分数",
  eclipse_duration_s: "地影时长 s",
  array_generation_w: "发电 W",
  bus_load_w: "母线负载 W",
  power_margin_w: "功率裕度 W",
  eclipse_verdict: "地影结论",
  body_temperature_envelope_low_k: "本体低 K",
  body_temperature_envelope_high_k: "本体高 K",
  array_temperature_envelope_low_k: "帆板低 K",
  array_temperature_envelope_high_k: "帆板高 K",
};

function batchCompareMetricLabel(metric: CompareTableMetric): string {
  return BATCH_COMPARE_METRIC_LABELS[metric];
}

function batchCompareTable(report: BatchCompareReport): HTMLElement {
  const header = h("tr", {}, COMPARE_TABLE_METRICS.map((metric) => batchCompareHeader(metric)));
  return h("table", { className: "batch-compare-table" }, [
    h("thead", {}, [header]),
    h("tbody", {}, report.rows.map((row) => batchCompareTableRow(row, false, batchCompareExtremaByScheme(report.rows)))),
  ]);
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

function renderBatchCompareBody(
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

function applyBatchCompareSortChrome(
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
