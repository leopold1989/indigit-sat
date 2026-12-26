/** `#compare` 两套预设方案只读差值。只呈现已加载 batch-compare 行，不求解。 */

import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import {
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
import { h } from "./dom.ts";
import {
  batchPairDiffStatusText,
  defaultBatchPairDiffIds,
} from "./render-compare-batch-logic.ts";
import {
  compareActionBar,
  labeledGapCell,
  liveStatus,
} from "./render-compare-shared.ts";
import type { BatchCompareReport } from "./types.ts";

export function batchPairDiffHost(report: BatchCompareReport): HTMLElement {
  const options = batchPairDiffSchemeOptions(report);
  const defaults = defaultBatchPairDiffIds(options);
  let baseId = defaults.baseId;
  let compareId = defaults.compareId;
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
    pairStatus.textContent = batchPairDiffStatusText(pair);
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
