import { BATCH_COMPARE_CSV_FILENAME, formatBatchCompareCsv, formatBatchCompareMarkdown } from "./batch-compare-export.ts";
import { formatSweepCsv, sweepCsvFilename } from "./sweep-export.ts";
import {
  SWEEP_POINT_DETAIL_METRICS,
  formatSweepFocusMarkdown,
  formatSweepPointDetail,
  isSweepPointNavKey,
  moveSweepPointSelection,
} from "./ui/sweep-point-focus.ts";
import {
  SWEEP_GRID_CSV_FILENAME,
  SWEEP_GRID_METRICS,
  buildSweepGridMatrix,
  formatSweepGridCsv,
  isSweepGridMetricId,
  moveSweepGridSelection,
  sweepGridCrosshairKind,
  sweepGridExtremaLabel,
  sweepGridHeaderCrosshair,
  sweepGridMetricLabel,
  type SweepGridExtremaMark,
  type SweepGridMetricId,
} from "./sweep-grid-export.ts";
import {
  formatSweepGridCopyMarkdown,
  formatSweepGridSelectedCellDetail,
} from "./ui/sweep-grid-markdown.ts";
import { FULL_BRIEF_FILENAME, formatFullEngineeringBriefMarkdown, type FullBriefFixtureState } from "./ui/full-brief.ts";
import { renderSweepTrendCharts } from "./ui/sweep-trend-chart.ts";
import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import { compareDeltaFocusLabel, formatCompareDeltaMarkdown } from "./ui/compare-delta-markdown.ts";
import { formatCompareMetricCopyFromParsed } from "./ui/metric-copy.ts";
import {
  SCHEME_INPUT_DIFF_HONESTY,
  SCHEME_INPUT_DIFF_IDENTICAL_NOTE,
  SCHEME_INPUT_DIFF_MISSING,
  SCHEME_INPUT_DIFF_VIEW_ALL,
  SCHEME_INPUT_DIFF_VIEW_DIFF,
  SCHEME_INPUT_DIFF_VIEW_OPTIONS,
  buildSchemeInputDiff,
  filterSchemeInputDiffRows,
  formatSchemeInputDiffMarkdown,
  type SchemeInputDiffReport,
  type SchemeInputDiffViewId,
} from "./ui/scheme-input-diff.ts";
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
import { COMPARE_BRIEF_FILENAME, formatCompareBrief } from "./compare-export.ts";
import { COMPARE_BRIEF_KEY_NAMES, publishedScanDirection } from "./compare-published.ts";
import { downloadFixtureFile } from "./download.ts";
import { publishedCell } from "./published.ts";
import { h } from "./dom.ts";
import { eclipseEnergyTable, temperatureEnvelopeTable } from "./render-audit.ts";
import {
  differenceColumnLabel,
  displayCliNumber,
  quantityLabel,
  schemeSideLabel,
  verdictLabel,
} from "./labels.ts";
import { differenceText, findQuantity, temperatureLedgerRows, unchangedNames } from "./partition.ts";
import { bindTradeInspect, READING_KICKER, readingInspectFacts } from "./trade-inspect.ts";
import {
  COMPARE_FOCUS_ALL,
  COMPARE_FOCUS_OPTIONS,
  COMPARE_TABLE_METRICS,
  applyCompareFocus,
  compareMetricDimension,
  type CompareFocusId,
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
import type { BatchCompareReport, BatchCompareRow, ParsedCompare, ScreenFixture, SweepGridReport, SweepPoint, SweepReport } from "./types.ts";

const LIVE_STATUS_ATTRS = { role: "status", "aria-live": "polite", "aria-atomic": "true" } as const;

const SWEEP_TABLE_METRICS = SWEEP_POINT_DETAIL_METRICS.slice(0, 10);

function liveStatus(className = "compare-brief-status"): HTMLElement {
  return h("p", { className, attrs: { ...LIVE_STATUS_ATTRS } });
}

function briefButton(text: string, id: string, ariaLabel = text): HTMLButtonElement {
  return h("button", {
    text,
    attrs: { type: "button", id, "aria-label": ariaLabel },
  });
}

function formatPublishedHonestyLine(honesty: {
  output_marking: string;
  scientific_status: string;
  sat_req_007: string;
  stage_f: string;
}): string {
  return `output_marking: ${honesty.output_marking} · scientific_status: ${honesty.scientific_status} · SAT-REQ-007: ${honesty.sat_req_007} · Stage F: ${honesty.stage_f}`;
}


export interface CompareLeadMount {
  root: HTMLElement;
  batchCompareNode: HTMLElement;
  sweepNode: HTMLElement;
  sweepGridNode: HTMLElement;
}

export interface CompareLeadBriefState {
  batchCompare: FullBriefFixtureState<BatchCompareReport>;
  sweepAltitude: FullBriefFixtureState<SweepReport>;
  sweepLtan: FullBriefFixtureState<SweepReport>;
}

/** 装配 #compare 只读对照、参数差异、四方案表与扫频占位。不求解。 */
export function mountCompareLead(
  compare: ParsedCompare,
  fixture: ScreenFixture,
  readBriefState: () => CompareLeadBriefState,
): CompareLeadMount {
  const batchCompareNode = batchComparePending();
  batchCompareNode.classList.remove("card-span-3");
  batchCompareNode.classList.add("card-span-6");
  const sweepNode = sweepPending();
  sweepNode.classList.remove("card-span-3");
  sweepNode.classList.add("card-span-6");
  const sweepGridNode = sweepGridPending();
  sweepGridNode.classList.remove("card-span-3");
  sweepGridNode.classList.add("card-span-6");
  return {
    root: leadTrades(compare, fixture, batchCompareNode, sweepNode, sweepGridNode, () => {
      const brief = readBriefState();
      return formatFullEngineeringBriefMarkdown({
        compare,
        batchCompare: brief.batchCompare,
        sweepAltitude: brief.sweepAltitude,
        sweepLtan: brief.sweepLtan,
      });
    }),
    batchCompareNode,
    sweepNode,
    sweepGridNode,
  };
}

export function renderBatchCompareLoaded(report: BatchCompareReport): HTMLElement {
  return batchCompareLoaded(report);
}

export function renderBatchCompareFailed(message: string): HTMLElement {
  return batchCompareFailed(message);
}

export function renderSweepLoaded(altitude: SweepReport, ltan: SweepReport): HTMLElement {
  return sweepLoaded(altitude, ltan);
}

export function renderSweepFailed(message: string): HTMLElement {
  return sweepFailed(message);
}

export function renderSweepGridLoaded(report: SweepGridReport): HTMLElement {
  return sweepGridLoaded(report);
}

export function renderSweepGridFailed(message: string): HTMLElement {
  return sweepGridFailed(message);
}

function leadTrades(
  compare: ParsedCompare,
  fixture: ScreenFixture,
  batchCompare: HTMLElement,
  sweepPreview: HTMLElement,
  sweepGrid: HTMLElement,
  readFullBrief: () => string,
): HTMLElement {
  return h("div", { className: "compare-lead", attrs: { id: "compare" } }, [
    compareBriefBar(compare, readFullBrief),
    keyDeltaCard(compare),
    schemeInputDiffCard(compare, fixture),
    h("div", { className: "lead-trades" }, [
      leadQuantityCard("功率裕度", compare, "power_margin_w"),
      leadEclipseCard(compare),
      leadTemperatureCard(compare),
    ]),
    batchCompare,
    sweepPreview,
    sweepGrid,
  ]);
}

function schemeInputDiffCard(compare: ParsedCompare, fixture: ScreenFixture): HTMLElement {
  const report = buildSchemeInputDiff({
    schemeA: fixture.scheme_a,
    schemeB: fixture.scheme_b,
    schemeAId: compare.schemeA.id,
    schemeBId: compare.schemeB.id,
    schemeASourceSha256: compare.schemeA.sourceSha256,
    schemeBSourceSha256: compare.schemeB.sourceSha256,
    schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
    schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
  });
  let view: SchemeInputDiffViewId = SCHEME_INPUT_DIFF_VIEW_DIFF;
  const filterStatus = liveStatus("compare-brief-status scheme-input-diff-filter-status");
  const copyStatus = liveStatus("compare-brief-status scheme-input-diff-copy-status");
  const tableHost = h("div", { className: "scheme-input-diff-table-host" });
  const empty = h("p", {
    className: "card-note scheme-input-diff-empty",
    attrs: { id: "scheme-input-diff-empty" },
  });
  const buttons = SCHEME_INPUT_DIFF_VIEW_OPTIONS.map((option) =>
    h("button", {
      text: option.label,
      attrs: {
        type: "button",
        id: `scheme-input-diff-${option.id}`,
        "data-scheme-input-diff-view": option.id,
        "aria-pressed": option.id === view ? "true" : "false",
        "aria-label": option.label,
      },
    }),
  );
  const copy = h("button", {
    text: "复制参数差异 Markdown",
    attrs: { type: "button", id: "scheme-input-diff-copy-markdown", "aria-label": "复制参数差异 Markdown" },
  });
  bindCompareCopyFeedback(copy, copyStatus, () => formatSchemeInputDiffMarkdown(report, view), { okText: "已复制参数差异 Markdown" });
  const applyView = (): void => {
    for (const button of buttons) {
      const pressed = button.getAttribute("data-scheme-input-diff-view") === view;
      button.setAttribute("aria-pressed", pressed ? "true" : "false");
    }
    renderSchemeInputDiffTable(tableHost, empty, report, view);
    filterStatus.textContent = view === SCHEME_INPUT_DIFF_VIEW_ALL ? "当前显示全部参数" : "当前显示仅差异";
  };
  for (const button of buttons) {
    button.addEventListener("click", () => {
      const next = button.getAttribute("data-scheme-input-diff-view") ?? "";
      if (next !== SCHEME_INPUT_DIFF_VIEW_DIFF && next !== SCHEME_INPUT_DIFF_VIEW_ALL) return;
      view = next;
      applyView();
    });
  }
  applyView();
  return h("article", { className: "card scheme-input-diff", attrs: { id: "scheme-input-diff" } }, [
    h("h2", { text: "方案 A / B 输入参数差异" }),
    h("p", {
      className: "card-note",
      text: "只读已加载方案夹具里真实存在的输入字段。缺值保持缺失。差值是中立的 B − A，不排名。浏览器不求解。",
    }),
    h("p", { className: "hash", text: `方案 A ${report.identityA.schemeId} · 源 ${report.identityA.sourceSha256}` }),
    h("p", { className: "hash", text: `方案 B ${report.identityB.schemeId} · 源 ${report.identityB.sourceSha256}` }),
    h("p", { className: "card-note", text: SCHEME_INPUT_DIFF_HONESTY }),
    h("div", { className: "scheme-input-diff-toggle", attrs: { role: "group", "aria-label": "输入参数差异筛选" } }, buttons),
    filterStatus,
    empty,
    tableHost,
    h("div", { className: "compare-brief" }, [
      h("div", { className: "compare-brief-actions" }, [copy]),
      copyStatus,
    ]),
  ]);
}

function renderSchemeInputDiffTable(
  host: HTMLElement,
  empty: HTMLElement,
  report: SchemeInputDiffReport,
  view: SchemeInputDiffViewId,
): void {
  const visible = filterSchemeInputDiffRows(report.rows, view);
  host.replaceChildren();
  if (report.identical) {
    empty.hidden = false;
    empty.textContent = SCHEME_INPUT_DIFF_IDENTICAL_NOTE;
  } else if (visible.length === 0) {
    empty.hidden = false;
    empty.textContent = "当前筛选没有差异行。";
  } else {
    empty.hidden = true;
    empty.textContent = "";
  }
  if (report.rows.length === 0) return;
  const table = h("table", { className: "scheme-input-diff-table compact-table" });
  table.append(
    h("thead", {}, [
      h("tr", {}, ["参数", "单位", "方案 A", "方案 B", "差值 B − A"].map((label) => h("th", { text: label }))),
    ]),
  );
  const body = h("tbody");
  for (const row of report.rows) {
    const hidden = view === SCHEME_INPUT_DIFF_VIEW_DIFF && row.same;
    body.append(
      h("tr", {
        className: row.same ? "scheme-input-diff-row scheme-input-diff-same" : "scheme-input-diff-row scheme-input-diff-changed",
        attrs: {
          "data-same": row.same ? "true" : "false",
          ...(hidden ? { hidden: "hidden" } : {}),
        },
      }, [
        h("th", { text: row.name, attrs: { "data-label": "参数" } }),
        schemeInputDiffCell(row.unit, "单位"),
        schemeInputDiffCell(row.schemeA, "方案 A"),
        schemeInputDiffCell(row.schemeB, "方案 B"),
        schemeInputDiffCell(row.delta, "差值 B − A"),
      ]),
    );
  }
  table.append(body);
  host.append(tableScroll("方案 A / B 输入参数差异表，可横向滚动", [table]));
}

function schemeInputDiffCell(value: string, label: string): HTMLElement {
  return h("td", {
    className: value === SCHEME_INPUT_DIFF_MISSING ? "mark-gap" : undefined,
    text: value,
    attrs: { "data-label": label },
  });
}

function batchComparePending(): HTMLElement {
  return deferredShell(
    "batch-compare",
    "多方案权衡汇总",
    "打开方案对照时读取 Go 预计算的多方案权衡 JSON。",
    "batch-compare-status",
  );
}

function batchCompareFailed(message: string): HTMLElement {
  return failedShell("batch-compare", "多方案权衡汇总", message, "card-span-6");
}

/** 只呈现已经发表的多方案权衡 JSON。不排名，不涂通过或失败，缺值保持 missing。 */
function batchCompareLoaded(report: BatchCompareReport): HTMLElement {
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
  return h("div", { className: "compare-brief" }, [
    h("div", { className: "compare-brief-actions" }, [copy, download]),
    status,
  ]);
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
    h("div", { className: "compare-brief" }, [
      h("div", { className: "compare-brief-actions" }, [copy]),
      copyStatus,
    ]),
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
  return h("td", {
    className: value === BATCH_PAIR_DIFF_MISSING ? "mark-gap" : undefined,
    text: value,
    attrs: { "data-label": label },
  });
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

function publishedNumSpan(shown: string): HTMLElement {
  return h("span", {
    className: shown === "missing" ? "num mark-gap" : "num",
    text: shown,
  });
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

function sweepPending(): HTMLElement {
  return deferredShell(
    "sweep-preview",
    "参数扫频预览（Go 预计算 · 方案 A）",
    "打开方案对照时读取 Go 预计算的方案 A 扫频 JSON。",
    "sweep-preview-status",
  );
}

function sweepFailed(message: string): HTMLElement {
  return failedShell("sweep-preview", "参数扫频预览（Go 预计算 · 方案 A）", message, "card-span-6");
}

/** 只呈现已经发表的方案 A 扫频 JSON。不排名，不涂通过或失败，缺值保持 missing。 */
function sweepLoaded(altitude: SweepReport, ltan: SweepReport): HTMLElement {
  let current = altitude;
  let selectedIndex: number | null = null;
  const tableHost = tableScroll("参数扫频表，可横向滚动");
  const chartHost = h("div", {
    className: "sweep-trend-host",
    attrs: {
      tabindex: "0",
      role: "group",
      "aria-label": "扫频趋势图。点击数据点，或用左右方向键、Home、End 选择已发表工况点。Escape 清除选中。",
    },
  });
  const honestyLine = h("p", { className: "card-note" });
  const note = h("p", { className: "card-note" });
  const rangeLine = h("p", { className: "card-note" });
  const baselineLine = h("p", { className: "hash" });
  const detail = h("p", {
    className: "sweep-preview-detail",
    attrs: { id: "sweep-preview-detail", "aria-live": "polite", "aria-atomic": "true" },
  });
  const status = liveStatus();
  const download = h("button", {
    text: "下载当前扫频 CSV",
    attrs: { type: "button", id: "sweep-download-csv", "aria-label": "下载当前扫频 CSV" },
  });
  const copyMarkdown = h("button", {
    text: "复制当前扫频 Markdown",
    attrs: { type: "button", id: "sweep-copy-markdown", "aria-label": "复制当前扫频 Markdown" },
  });
  const resetFocus = h("button", {
    text: "重置选中",
    attrs: { type: "button", id: "sweep-clear-focus", "aria-label": "重置当前扫频选中工况点" },
  });
  const altitudeButton = h("button", {
    text: "轨道高度 altitude_m",
    attrs: { type: "button", id: "sweep-param-altitude", "aria-pressed": "true" },
  });
  const ltanButton = h("button", {
    text: "升交点地方时 ltan_hours",
    attrs: { type: "button", id: "sweep-param-ltan", "aria-pressed": "false" },
  });
  const paintDetail = (): void => {
    detail.textContent = formatSweepPointDetail(current, selectedIndex);
  };
  const paintCharts = (): void => {
    chartHost.innerHTML = renderSweepTrendCharts(current, selectedIndex);
  };
  const paintTable = (focusRow: boolean): void => {
    tableHost.replaceChildren(sweepTable(current, selectedIndex, (index, focus) => {
      selectPoint(index, focus);
    }));
    syncSweepPointSelection(tableHost, selectedIndex, focusRow);
  };
  const selectPoint = (index: number | null, focusRow: boolean): void => {
    selectedIndex = index;
    paintCharts();
    paintTable(focusRow);
    paintDetail();
  };
  const show = (report: SweepReport): void => {
    current = report;
    selectedIndex = null;
    altitudeButton.setAttribute("aria-pressed", report.param === "altitude_m" ? "true" : "false");
    ltanButton.setAttribute("aria-pressed", report.param === "ltan_hours" ? "true" : "false");
    rangeLine.textContent = `扫频参数 ${report.param}，从 ${report.from} 到 ${report.to}，步长 ${report.step}，共 ${String(report.point_count)} 点。`;
    baselineLine.textContent = `基线冻结身份 ${report.baseline_frozen_identity}`;
    honestyLine.textContent = formatPublishedHonestyLine(report.honesty);
    note.textContent = report.honesty.note;
    paintCharts();
    paintTable(false);
    paintDetail();
    status.textContent = "";
    status.classList.remove("mark-gap");
  };
  const onNavKey = (event: KeyboardEvent, fromRow: boolean): void => {
    if (!isSweepPointNavKey(event.key)) return;
    if (event.key === "Escape" && selectedIndex === null) return;
    event.preventDefault();
    event.stopPropagation();
    selectedIndex = moveSweepPointSelection(selectedIndex, event.key, current.points.length);
    paintCharts();
    paintTable(fromRow || selectedIndex !== null);
    paintDetail();
    if (selectedIndex === null) chartHost.focus();
  };
  altitudeButton.addEventListener("click", () => {
    show(altitude);
  });
  ltanButton.addEventListener("click", () => {
    show(ltan);
  });
  resetFocus.addEventListener("click", () => {
    selectPoint(null, false);
  });
  chartHost.addEventListener("click", (event) => {
    const target = event.target instanceof Element ? event.target.closest("[data-sweep-index]") : null;
    if (!(target instanceof Element)) return;
    const index = Number(target.getAttribute("data-sweep-index"));
    if (!Number.isInteger(index)) return;
    selectPoint(index, false);
  });
  chartHost.addEventListener("keydown", (event) => {
    onNavKey(event, false);
  });
  tableHost.addEventListener("keydown", (event) => {
    onNavKey(event, true);
  });
  bindCompareCopyFeedback(copyMarkdown, status, () => formatSweepFocusMarkdown(current), { okText: "已复制当前扫频 Markdown" });
  bindDownload(download, status, () => sweepCsvFilename(current.param), () => formatSweepCsv(current), "text/csv");
  show(altitude);
  const details = h("details", { className: "card-fold sweep-preview-fold", attrs: { open: "open" } }, [
    h("summary", { text: "参数扫频预览（Go 预计算 · 方案 A）" }),
    h("p", {
      className: "card-note",
      text: "方案 A 沿轨道高度或升交点地方时 LTAN 的已发表日照分数、地影时长、发电、母线负载、功率裕度、地影结论和温度包络。数字来自 Go 的 sat sweep。浏览器不重算，不排名，也不把地影结论涂成通过或失败。缺值保持 missing。趋势图只映射已发表点位，missing 处折线断开。点击趋势图数据点或表格行，或用左右方向键、Home、End 选择已发表工况点；Escape 或重置选中恢复未选中。详情条只抄该点已发表原文，missing 显示为缺失。",
    }),
    h("div", {
      className: "sweep-toggle",
      attrs: { role: "group", "aria-label": "扫频参数" },
    }, [altitudeButton, ltanButton]),
    rangeLine,
    baselineLine,
    honestyLine,
    chartHost,
    detail,
    h("div", { className: "compare-brief" }, [
      h("div", { className: "compare-brief-actions" }, [copyMarkdown, download, resetFocus]),
      status,
    ]),
    tableHost,
    note,
  ]);
  const section = h("section", {
    className: "card card-span-6 reading sweep-preview",
    attrs: { id: "sweep-preview" },
  }, [
    h("h2", { text: "参数扫频预览（Go 预计算 · 方案 A）" }),
    details,
  ]);
  section.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || selectedIndex === null) return;
    if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLSelectElement) return;
    event.preventDefault();
    event.stopPropagation();
    selectPoint(null, false);
  });
  return section;
}

function sweepTable(
  report: SweepReport,
  selectedIndex: number | null,
  onSelect: (index: number, focusRow: boolean) => void,
): HTMLElement {
  const header = h("tr", {}, [
    h("th", { text: report.param }),
    ...SWEEP_TABLE_METRICS.map((metric) => h("th", { text: metric.label })),
  ]);
  return h("table", {
    className: "sweep-preview-table",
    attrs: { "aria-label": "参数扫频工况表" },
  }, [
    h("thead", {}, [header]),
    h("tbody", {}, report.points.map((point) => sweepTableRow(point, point.index, selectedIndex === point.index, onSelect))),
  ]);
}

function sweepTableRow(
  point: SweepPoint,
  index: number,
  selected: boolean,
  onSelect: (index: number, focusRow: boolean) => void,
): HTMLElement {
  const row = h("tr", {
    className: selected ? "sweep-preview-row-selected" : "",
    attrs: {
      tabindex: selected || index === 0 ? "0" : "-1",
      "aria-selected": selected ? "true" : "false",
      "data-sweep-index": String(index),
      "aria-label": `扫频工况点 ${publishedCell(point.param_value)}`,
    },
  }, [
    h("th", { className: "sweep-preview-param" }, [
      h("span", { className: "sweep-preview-value", text: publishedCell(point.param_value) }),
      h("span", { className: "hash", text: point.frozen_identity }),
    ]),
    ...SWEEP_TABLE_METRICS.map((metric) => sweepCell(String(point[metric.key]))),
  ]);
  row.addEventListener("click", () => {
    onSelect(index, true);
  });
  row.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onSelect(index, true);
    }
  });
  return row;
}

function syncSweepPointSelection(host: HTMLElement, selectedIndex: number | null, focusRow: boolean): void {
  const rows = [...host.querySelectorAll<HTMLElement>("tbody tr[data-sweep-index]")];
  for (const [index, row] of rows.entries()) {
    const selected = selectedIndex === index;
    row.tabIndex = selected || (selectedIndex === null && index === 0) ? 0 : -1;
    row.setAttribute("aria-selected", selected ? "true" : "false");
    row.classList.toggle("sweep-preview-row-selected", selected);
    if (selected && focusRow) row.focus();
  }
}

function sweepCell(value: string): HTMLElement {
  return h("td", {}, [publishedNumSpan(publishedCell(value))]);
}

function sweepGridPending(): HTMLElement {
  return deferredShell(
    "sweep-grid",
    "二维权衡矩阵（Go 预计算 · 方案 A）",
    "打开方案对照时读取 Go 预计算的方案 A 二维网格 JSON。",
    "sweep-grid-status",
  );
}

function sweepGridFailed(message: string): HTMLElement {
  return failedShell("sweep-grid", "二维权衡矩阵（Go 预计算 · 方案 A）", message, "card-span-6");
}

/** 只呈现已经发表的方案 A 二维网格 JSON。不排名，不涂通过或失败，缺值保持 missing。 */
function sweepGridLoaded(report: SweepGridReport): HTMLElement {
  let current: SweepGridMetricId = "illumination_sunlit_fraction";
  let selectedX = 0;
  let selectedY = 0;
  const tableHost = tableScroll("二维权衡矩阵，可横向滚动");
  const metricLine = h("p", { className: "card-note" });
  const detail = h("p", {
    className: "sweep-grid-detail",
    attrs: { id: "sweep-grid-detail", "aria-live": "polite", "aria-atomic": "true" },
  });
  const buttons = SWEEP_GRID_METRICS.map((metric) => h("button", {
    text: metric.label,
    attrs: {
      type: "button",
      id: `sweep-grid-metric-${metric.id}`,
      "aria-pressed": metric.id === current ? "true" : "false",
      "aria-label": `显示${metric.label}`,
    },
  }));
  const status = liveStatus();
  const copyMarkdown = h("button", {
    text: "复制当前矩阵 Markdown",
    attrs: { type: "button", id: "sweep-grid-copy-markdown", "aria-label": "复制当前矩阵 Markdown" },
  });
  const copy = h("button", {
    text: "复制 CSV",
    attrs: { type: "button", id: "sweep-grid-copy-csv", "aria-label": "复制二维权衡矩阵 CSV" },
  });
  const download = h("button", {
    text: "下载 CSV",
    attrs: { type: "button", id: "sweep-grid-download-csv", "aria-label": "下载二维权衡矩阵 CSV" },
  });
  const paintDetail = (): void => {
    detail.textContent = formatSweepGridSelectedCellDetail(report, current, selectedX, selectedY);
  };
  const show = (metric: SweepGridMetricId): void => {
    current = metric;
    for (const [index, button] of buttons.entries()) {
      const id = SWEEP_GRID_METRICS[index]?.id;
      button.setAttribute("aria-pressed", id === metric ? "true" : "false");
    }
    metricLine.textContent = `当前指标 ${sweepGridMetricLabel(metric)}（${metric}）。行是 ${report.y_param}，列是 ${report.x_param}。`;
    const restoreFocus = tableHost.contains(document.activeElement)
      && document.activeElement instanceof HTMLElement
      && document.activeElement.classList.contains("sweep-grid-cell");
    tableHost.replaceChildren(sweepGridTable(report, metric, selectedX, selectedY, (xIndex, yIndex, focusCell) => {
      selectedX = xIndex;
      selectedY = yIndex;
      paintDetail();
      syncSweepGridSelection(tableHost, selectedX, selectedY, focusCell);
    }));
    paintDetail();
    if (restoreFocus) syncSweepGridSelection(tableHost, selectedX, selectedY, true);
    status.textContent = "";
    status.classList.remove("mark-gap");
  };
  for (const [index, button] of buttons.entries()) {
    button.addEventListener("click", () => {
      const id = SWEEP_GRID_METRICS[index]?.id;
      if (id === undefined || !isSweepGridMetricId(id)) return;
      show(id);
    });
  }
  bindCompareCopyFeedback(
    copyMarkdown,
    status,
    () => formatSweepGridCopyMarkdown(report, current, selectedX, selectedY),
    { okText: "已复制当前矩阵 Markdown" },
  );
  bindCompareCopyFeedback(copy, status, () => formatSweepGridCsv(report), { okText: "已复制 CSV" });
  bindDownload(download, status, SWEEP_GRID_CSV_FILENAME, () => formatSweepGridCsv(report), "text/csv");
  show(current);
  const details = h("details", { className: "card-fold sweep-grid-fold", attrs: { open: "open" } }, [
    h("summary", { text: "二维权衡矩阵（Go 预计算 · 方案 A）" }),
    h("p", {
      className: "card-note",
      text: "方案 A 在轨道高度 × 升交点地方时 LTAN 网格上的已发表日照分数、地影时长、功率裕度和本体/帆板温度包络低值。数字来自 Go 的 sat sweep-grid。浏览器不重算，不排名，也不把结论涂成通过或失败。缺值保持 missing。低饱和底色只表示当前指标已发表数值的相对层次。最小与最大只标当前指标的中立极值。点选或用方向键、Enter、Space 选中格子后，对应行首、列首与同行同列给出柔和十字引导，下方详情条列出该点已发表原文。夹具存在方案 A 基线参照时，详情条附带中立的格子 − 基线差值；缺值保持缺失，不参与减法。可复制当前矩阵 Markdown，内容随当前指标与选中格同步。",
    }),
    h("p", {
      className: "card-note",
      text: `X 轴 ${report.x_param} 从 ${report.x_min} 到 ${report.x_max}，${String(report.x_steps)} 步；Y 轴 ${report.y_param} 从 ${report.y_min} 到 ${report.y_max}，${String(report.y_steps)} 步；共 ${String(report.point_count)} 点。`,
    }),
    h("p", { className: "hash", text: `基线冻结身份 ${report.baseline_frozen_identity}` }),
    h("p", { className: "hash", text: `基础方案源 SHA-256 ${report.baseline_source_sha256}` }),
    h("p", {
      className: "card-note",
      text: `simulated · unverified · SAT-REQ-007: not_satisfied · Stage F: not_met · output_marking: ${report.honesty.output_marking} · scientific_status: ${report.honesty.scientific_status}`,
    }),
    h("div", {
      className: "sweep-grid-toggle",
      attrs: { role: "group", "aria-label": "二维权衡矩阵指标" },
    }, buttons),
    metricLine,
    h("div", { className: "compare-brief" }, [
      h("div", { className: "compare-brief-actions" }, [copyMarkdown, copy, download]),
      status,
    ]),
    tableHost,
    detail,
    h("p", { className: "card-note", text: report.honesty.note }),
  ]);
  return h("section", {
    className: "card card-span-6 reading sweep-grid",
    attrs: { id: "sweep-grid" },
  }, [
    h("h2", { text: "二维权衡矩阵（Go 预计算 · 方案 A）" }),
    details,
  ]);
}

function sweepGridTable(
  report: SweepGridReport,
  metric: SweepGridMetricId,
  selectedX: number,
  selectedY: number,
  onSelect: (xIndex: number, yIndex: number, focusCell: boolean) => void,
): HTMLElement {
  const matrix = buildSweepGridMatrix(report, metric);
  const header = h("tr", {}, [
    h("th", { text: `${matrix.yParam} \\ ${matrix.xParam}` }),
    ...matrix.xValues.map((value, xIndex) => {
      const th = h("th", {
        text: value,
        attrs: { "data-x-index": String(xIndex) },
      });
      if (sweepGridHeaderCrosshair("column", xIndex, selectedX, selectedY)) {
        th.classList.add("sweep-grid-cross-header");
      }
      return th;
    }),
  ]);
  return h("table", {
    className: "sweep-grid-table",
    attrs: { role: "grid", "aria-label": "二维权衡矩阵工况格" },
  }, [
    h("caption", { className: "sweep-grid-caption", text: `${sweepGridMetricLabel(metric)} · ${metric}` }),
    h("thead", {}, [header]),
    h("tbody", {}, matrix.yValues.map((yValue, yIndex) => {
      const axis = h("th", {
        className: "sweep-grid-axis",
        text: yValue,
        attrs: { "data-y-index": String(yIndex) },
      });
      if (sweepGridHeaderCrosshair("row", yIndex, selectedX, selectedY)) {
        axis.classList.add("sweep-grid-cross-header");
      }
      return h("tr", {}, [
        axis,
        ...(matrix.cells[yIndex] ?? []).map((value, xIndex) => sweepGridCell({
          value,
          intensity: matrix.intensities[yIndex]?.[xIndex] ?? null,
          equalFinite: matrix.equalFinite,
          extrema: matrix.extrema[yIndex]?.[xIndex] ?? null,
          selected: xIndex === selectedX && yIndex === selectedY,
          selectedX,
          selectedY,
          xIndex,
          yIndex,
          xValue: matrix.xValues[xIndex] ?? "missing",
          yValue,
          xSteps: matrix.xValues.length,
          ySteps: matrix.yValues.length,
          onSelect,
        })),
      ]);
    })),
  ]);
}

function sweepGridCell(input: {
  value: string;
  intensity: number | null;
  equalFinite: boolean;
  extrema: SweepGridExtremaMark | null;
  selected: boolean;
  selectedX: number;
  selectedY: number;
  xIndex: number;
  yIndex: number;
  xValue: string;
  yValue: string;
  xSteps: number;
  ySteps: number;
  onSelect: (xIndex: number, yIndex: number, focusCell: boolean) => void;
}): HTMLElement {
  const shown = publishedCell(input.value);
  const extremaText = sweepGridExtremaLabel(input.extrema);
  const children: Node[] = [publishedNumSpan(shown)];
  if (extremaText.length > 0) {
    children.push(h("span", { className: "sweep-grid-extrema", text: extremaText }));
  }
  const cell = h("td", {
    className: "sweep-grid-cell",
    attrs: {
      tabindex: input.selected ? "0" : "-1",
      role: "gridcell",
      "aria-selected": input.selected ? "true" : "false",
      "data-x-index": String(input.xIndex),
      "data-y-index": String(input.yIndex),
      "aria-label": sweepGridCellLabel(input.xValue, input.yValue, shown, extremaText),
    },
  }, children);
  if (shown !== "missing" && input.intensity !== null && Number.isFinite(input.intensity)) {
    if (input.equalFinite) {
      cell.classList.add("sweep-grid-heat-equal");
    } else {
      cell.classList.add("sweep-grid-heat");
      cell.style.setProperty("--sweep-grid-t", String(input.intensity));
    }
  }
  applySweepGridCrosshairClass(cell, input.xIndex, input.yIndex, input.selectedX, input.selectedY);
  cell.addEventListener("click", () => {
    input.onSelect(input.xIndex, input.yIndex, true);
  });
  cell.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      input.onSelect(input.xIndex, input.yIndex, true);
      return;
    }
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight" && event.key !== "ArrowUp" && event.key !== "ArrowDown") {
      return;
    }
    event.preventDefault();
    const next = moveSweepGridSelection(input.xIndex, input.yIndex, event.key, input.xSteps, input.ySteps);
    input.onSelect(next.xIndex, next.yIndex, true);
  });
  return cell;
}

function sweepGridCellLabel(xValue: string, yValue: string, shown: string, extremaText: string): string {
  const extrema = extremaText.length === 0 ? "" : `，${extremaText}`;
  return `轨道高度 ${xValue} m，升交点地方时 LTAN ${yValue} h，当前指标 ${shown}${extrema}`;
}

function applySweepGridCrosshairClass(
  cell: HTMLElement,
  xIndex: number,
  yIndex: number,
  selectedX: number,
  selectedY: number,
): void {
  cell.classList.remove("sweep-grid-cross-row", "sweep-grid-cross-col");
  const kind = sweepGridCrosshairKind(xIndex, yIndex, selectedX, selectedY);
  if (kind === "row") cell.classList.add("sweep-grid-cross-row");
  if (kind === "column") cell.classList.add("sweep-grid-cross-col");
}

function syncSweepGridSelection(host: HTMLElement, xIndex: number, yIndex: number, focusCell: boolean): void {
  for (const cell of host.querySelectorAll<HTMLElement>(".sweep-grid-cell")) {
    const selected = cell.dataset.xIndex === String(xIndex) && cell.dataset.yIndex === String(yIndex);
    cell.tabIndex = selected ? 0 : -1;
    cell.setAttribute("aria-selected", selected ? "true" : "false");
    applySweepGridCrosshairClass(
      cell,
      Number(cell.dataset.xIndex),
      Number(cell.dataset.yIndex),
      xIndex,
      yIndex,
    );
    if (selected && focusCell) cell.focus();
  }
  for (const header of host.querySelectorAll<HTMLElement>("thead th[data-x-index]")) {
    header.classList.toggle(
      "sweep-grid-cross-header",
      sweepGridHeaderCrosshair("column", Number(header.dataset.xIndex), xIndex, yIndex),
    );
  }
  for (const header of host.querySelectorAll<HTMLElement>("th.sweep-grid-axis[data-y-index]")) {
    header.classList.toggle(
      "sweep-grid-cross-header",
      sweepGridHeaderCrosshair("row", Number(header.dataset.yIndex), xIndex, yIndex),
    );
  }
}

function bindDownload(
  button: HTMLElement,
  status: HTMLElement,
  filename: string | (() => string),
  readBody: () => string,
  mediaType: "text/markdown" | "text/csv",
): void {
  button.addEventListener("click", () => {
    const name = typeof filename === "function" ? filename() : filename;
    downloadFixtureFile(name, readBody(), mediaType);
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
}

/** 只格式化已经加载的主对照。完整简报在点击时读取当前夹具状态。复制和下载都不调用 sat，也不重算。 */
function compareBriefBar(compare: ParsedCompare, readFullBrief: () => string): HTMLElement {
  const status = liveStatus();
  const copy = briefButton("复制 Markdown 简报", "compare-copy-brief", "复制 Markdown 简报");
  const download = briefButton("下载 .md 文件", "compare-download-brief", "下载方案对照 Markdown 文件");
  const printBrief = briefButton("打印简报", "compare-print-brief", "打印工程简报");
  const copyFull = briefButton("复制完整简报（Markdown）", "compare-copy-full-brief", "复制完整简报（Markdown）");
  const downloadFull = briefButton("下载完整简报（.md）", "compare-download-full-brief", "下载完整简报（.md）");
  printBrief.addEventListener("click", () => {
    if (typeof window !== "undefined" && typeof window.print === "function") {
      window.print();
    }
  });
  bindCompareCopyFeedback(copy, status, () => formatCompareBrief(compare));
  bindDownload(download, status, COMPARE_BRIEF_FILENAME, () => formatCompareBrief(compare), "text/markdown");
  bindCompareCopyFeedback(copyFull, status, readFullBrief);
  bindDownload(downloadFull, status, FULL_BRIEF_FILENAME, readFullBrief, "text/markdown");
  return h("div", { className: "compare-brief compare-brief-bar" }, [
    h("div", { className: "compare-brief-actions" }, [copy, download, printBrief, copyFull, downloadFull]),
    status,
  ]);
}

/** 只读命令行已经发表的两侧和差值。方向只看差值原文的正负，不重算。 */
function keyDeltaCard(compare: ParsedCompare): HTMLElement {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  const copyStatus = liveStatus("compare-brief-status metric-copy-status key-delta-copy-status");
  const copy = h("button", {
    className: "ghost",
    text: "复制差值摘要（Markdown）",
    attrs: {
      type: "button",
      id: "compare-copy-delta-markdown",
      "aria-label": "复制差值摘要（Markdown）",
    },
  });
  bindCompareCopyFeedback(
    copy,
    copyStatus,
    () => formatCompareDeltaMarkdown(compare, currentCompareDeltaFocus()),
    { okText: () => `已复制差值摘要 Markdown（${compareDeltaFocusLabel(currentCompareDeltaFocus())}）` },
  );
  return h("article", { className: "card key-deltas" }, [
    h("div", { className: "lead-card-head" }, [
      h("h2", { text: "关键差值" }),
      h("span", { className: "metric-copy-controls" }, [copy, copyStatus]),
    ]),
    h("p", {
      className: "card-note",
      text: "日照分数、地影时长、发电、功率裕度和温度包络。数字是命令行原文。方向只读已发表差值的正负，不重算，也不把结论涂成通过或失败。复制摘要随当前维度聚焦筛选，只转写当前范围的已发表直读项。",
    }),
    h(
      "div",
      { className: "key-delta-list" },
      COMPARE_BRIEF_KEY_NAMES.map((name) => keyDeltaRow(compare, name, unchanged, sideA, sideB, differenceLabel)),
    ),
  ]);
}

function currentCompareDeltaFocus(): CompareFocusId {
  if (typeof location === "undefined") return COMPARE_FOCUS_ALL;
  return parseCompareViewState(location.hash).focus;
}

function keyDeltaRow(
  compare: ParsedCompare,
  name: string,
  unchanged: readonly string[],
  sideA: string,
  sideB: string,
  differenceLabel: string,
): HTMLElement {
  const label = quantityLabel(name);
  const status = metricCopyStatus();
  const copy = metricCopyControls(label, status, () => formatCompareMetricCopyFromParsed(compare, name));
  const row = findQuantity(compare, name);
  if (row === undefined) {
    return h("div", { className: "key-delta-row" }, [
      h("span", { className: "key-delta-name", text: label }),
      h("span", { className: "mark-gap", text: "缺失" }),
      copy,
    ]);
  }
  const shownA = displayCliNumber(row.schemeA.raw, row.schemeA.present);
  const shownB = displayCliNumber(row.schemeB.raw, row.schemeB.present);
  const shownDifference = differenceText(unchanged, name, row.difference);
  const cue = publishedScanDirection(compare.differenceClass, name, row.difference, unchanged);
  const line = h("div", { className: "key-delta-row" }, [
    h("span", { className: "key-delta-name", text: label }),
    keyDeltaValue(sideA, shownA, row.unit),
    keyDeltaValue(sideB, shownB, row.unit),
    keyDeltaValue(differenceLabel, shownDifference, row.unit),
    h("span", {
      className: cue === "缺失" ? "key-delta-cue mark-gap" : "key-delta-cue",
      text: cue,
    }),
    copy,
  ]);
  bindTradeInspect(line, READING_KICKER, readingInspectFacts({
    sideA,
    sideB,
    differenceLabel,
    schemeA: row.schemeA,
    schemeB: row.schemeB,
    difference: row.difference,
    unit: row.unit,
    shownA,
    shownB,
    shownDifference,
    ...quantityMeta(compare, name),
    ownerVisible: false,
  }));
  return line;
}

function scanLine(label: string, value: string): HTMLElement {
  return h("p", { className: "scan-line" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: value.includes("缺失") ? "mark-gap" : undefined, text: value }),
  ]);
}

function keyDeltaValue(label: string, value: string, unit: string): HTMLElement {
  return h("span", { className: "key-delta-value" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: value.includes("缺失") ? "mark-gap" : undefined, text: scanValue(value, unit) }),
  ]);
}

/** 扫描行里，缺失和不变不跟单位。无量纲单位 1 不重复写在数字后面。 */
function scanValue(value: string, unit: string): string {
  if (value === "缺失" || value === "不变" || unit.length === 0 || unit === "1") return value;
  return `${value} ${unit}`;
}

function leadQuantityCard(title: string, compare: ParsedCompare, name: string): HTMLElement {
  const row = findQuantity(compare, name);
  const status = metricCopyStatus();
  return h("article", { className: "card lead-card" }, [
    leadCardHead(title, quantityLabel(name), compare, name, status),
    h("div", { className: "scan-block" }, leadLines(compare, name, row)),
  ]);
}

function leadEclipseCard(compare: ParsedCompare): HTMLElement {
  const row = findQuantity(compare, "eclipse_energy_margin_j");
  const status = metricCopyStatus();
  return h("article", { className: "card lead-card", attrs: { id: "eclipse-energy" } }, [
    h("div", { className: "lead-card-head" }, [
      h("h2", { text: "地影能量" }),
      metricCopyControls(quantityLabel("eclipse_energy_margin_j"), status, () => formatCompareMetricCopyFromParsed(compare, "eclipse_energy_margin_j")),
    ]),
    h("div", { className: "scan-block" }, leadLines(compare, "eclipse_energy_margin_j", row)),
    h("p", { className: "lead-side", text: `${schemeSideLabel(compare.differenceClass, "a")} ${verdictLabel(compare.eclipseVerdictA)}` }),
    h("p", { className: "lead-side", text: `${schemeSideLabel(compare.differenceClass, "b")} ${verdictLabel(compare.eclipseVerdictB)}` }),
    h("details", { className: "card-fold", attrs: { "data-fold": "eclipse-energy" } }, [
      h("summary", { text: "对照表" }),
      eclipseEnergyTable(compare),
    ]),
  ]);
}

function leadTemperatureCard(compare: ParsedCompare): HTMLElement {
  const rows = temperatureLedgerRows(compare.ledger);
  const body = rows.length === 0
    ? [h("p", { text: "命令行没有温度包络。" })]
    : rows.map((row) => temperatureLeadLine(compare, row));
  const children: Node[] = [h("h2", { text: "温度包络" }), h("div", { className: "scan-block" }, body)];
  if (rows.length > 0) {
    children.push(
      h("details", { className: "card-fold", attrs: { "data-fold": "temperature" } }, [
        h("summary", { text: "对照表" }),
        temperatureEnvelopeTable(compare),
      ]),
    );
  }
  return h("article", { className: "card lead-card", attrs: { id: "temperature" } }, children);
}

function leadCardHead(
  title: string,
  metricLabel: string,
  compare: ParsedCompare,
  name: string,
  status: HTMLElement,
): HTMLElement {
  return h("div", { className: "lead-card-head" }, [
    h("h2", { text: title }),
    metricCopyControls(metricLabel, status, () => formatCompareMetricCopyFromParsed(compare, name)),
  ]);
}

function leadLines(compare: ParsedCompare, name: string, row: ReturnType<typeof findQuantity>): HTMLElement[] {
  if (row === undefined) return [h("p", { className: "mark-gap", text: "缺失" })];
  const unit = row.unit;
  const shownA = displayCliNumber(row.schemeA.raw, row.schemeA.present);
  const shownB = displayCliNumber(row.schemeB.raw, row.schemeB.present);
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const shownDifference = differenceText(unchanged, name, row.difference);
  const cue = publishedScanDirection(compare.differenceClass, name, row.difference, unchanged);
  const lines = [
    leadLine(schemeSideLabel(compare.differenceClass, "a"), shownA, unit, false),
    leadLine(schemeSideLabel(compare.differenceClass, "b"), shownB, unit, false),
    leadLine(differenceColumnLabel(compare.differenceClass), shownDifference, unit, true),
    leadLine("方向", cue, "", false),
  ];
  const facts = readingInspectFacts({
    sideA: schemeSideLabel(compare.differenceClass, "a"),
    sideB: schemeSideLabel(compare.differenceClass, "b"),
    differenceLabel: differenceColumnLabel(compare.differenceClass),
    schemeA: row.schemeA,
    schemeB: row.schemeB,
    difference: row.difference,
    unit,
    shownA,
    shownB,
    shownDifference,
    ...quantityMeta(compare, name),
    ownerVisible: false,
  });
  for (const line of lines) bindTradeInspect(line, READING_KICKER, facts);
  return lines;
}

function temperatureLeadLine(
  compare: ParsedCompare,
  row: ReturnType<typeof temperatureLedgerRows>[number],
): HTMLElement {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const shownDifference = differenceText(unchanged, row.name, row.difference);
  const cue = publishedScanDirection(compare.differenceClass, row.name, row.difference, unchanged);
  const shownA = displayCliNumber(row.schemeA.raw, row.schemeA.present);
  const shownB = displayCliNumber(row.schemeB.raw, row.schemeB.present);
  const label = quantityLabel(row.name);
  const status = metricCopyStatus();
  const line = scanLine(
    label,
    `${scanValue(shownA, row.unit)} / ${scanValue(shownB, row.unit)} · ${differenceColumnLabel(compare.differenceClass)} ${scanValue(shownDifference, row.unit)} · ${cue}`,
  );
  line.append(metricCopyControls(label, status, () => formatCompareMetricCopyFromParsed(compare, row.name)));
  bindTradeInspect(line, READING_KICKER, readingInspectFacts({
    sideA: schemeSideLabel(compare.differenceClass, "a"),
    sideB: schemeSideLabel(compare.differenceClass, "b"),
    differenceLabel: differenceColumnLabel(compare.differenceClass),
    schemeA: row.schemeA,
    schemeB: row.schemeB,
    difference: row.difference,
    unit: row.unit,
    emitDifference: differenceText(unchangedNames(compare.unchangedQuantities), row.name, row.difference),
    role: row.role,
    sign: row.sign,
    owner: row.owner,
    ownerVisible: false,
  }));
  return line;
}

function metricCopyStatus(): HTMLElement {
  return liveStatus("compare-brief-status metric-copy-status");
}

function metricCopyControls(label: string, status: HTMLElement, readText: () => string): HTMLElement {
  return h("span", { className: "metric-copy-controls" }, [
    metricCopyButton(label, status, readText),
    status,
  ]);
}

function metricCopyButton(label: string, status: HTMLElement, readText: () => string): HTMLElement {
  const button = h("button", {
    className: "ghost metric-copy",
    text: "复制",
    attrs: { type: "button", "aria-label": `复制${label}` },
  });
  bindCompareCopyFeedback(button, status, readText, {
    okText: `已复制${label}`,
    stopPropagation: true,
    beforeStatus: () => {
      if (typeof document === "undefined") return;
      for (const node of document.querySelectorAll(".metric-copy-status")) {
        if (node !== status) {
          node.textContent = "";
          node.classList.remove("mark-gap");
        }
      }
    },
  });
  return button;
}

function quantityMeta(compare: ParsedCompare, name: string): { role?: string; sign?: string; owner?: string } {
  const ledger = compare.ledger.find((item) => item.name === name);
  if (ledger !== undefined) return { role: ledger.role, sign: ledger.sign, owner: ledger.owner };
  const energy = compare.eclipseEnergy.find((item) => item.name === name);
  if (energy !== undefined) return { role: energy.role, sign: energy.sign, owner: energy.owner };
  return {};
}

function leadLine(label: string, value: string, unit: string, primary: boolean): HTMLElement {
  const names: string[] = [];
  if (primary) names.push("lead-figure");
  if (value.includes("缺失")) names.push("mark-gap");
  return h("p", { className: "scan-line" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: names.length > 0 ? names.join(" ") : undefined, text: scanValue(value, unit) }),
  ]);
}
