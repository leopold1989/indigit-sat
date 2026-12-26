import { FULL_BRIEF_FILENAME, formatFullEngineeringBriefMarkdown, type FullBriefFixtureState } from "./ui/full-brief.ts";
import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import { compareDeltaFocusLabel, formatCompareDeltaMarkdown } from "./ui/compare-delta-markdown.ts";
import { formatCompareMetricCopyFromParsed } from "./ui/metric-copy.ts";
import { COMPARE_BRIEF_FILENAME, formatCompareBrief } from "./compare-export.ts";
import { COMPARE_BRIEF_KEY_NAMES, publishedScanDirection } from "./compare-published.ts";
import { h } from "./dom.ts";
import {
  differenceColumnLabel,
  displayCliNumber,
  quantityLabel,
  schemeSideLabel,
} from "./labels.ts";
import { differenceText, findQuantity, unchangedNames } from "./partition.ts";
import { bindTradeInspect, READING_KICKER, readingInspectFacts } from "./trade-inspect.ts";
import {
  bindDownload,
  briefButton,
  liveStatus,
} from "./render-compare-shared.ts";
import {
  batchCompareFailed,
  batchCompareLoaded,
  batchComparePending,
} from "./render-compare-batch.ts";
import {
  sweepFailed,
  sweepLoaded,
  sweepPending,
} from "./render-compare-sweep.ts";
import {
  sweepGridFailed,
  sweepGridLoaded,
  sweepGridPending,
} from "./render-compare-sweep-grid.ts";
import { schemeInputDiffCard } from "./render-compare-input-diff.ts";
import {
  keyDeltaValue,
  leadEclipseCard,
  leadQuantityCard,
  leadTemperatureCard,
  metricCopyControls,
  metricCopyStatus,
} from "./render-compare-lead.ts";
import { compareQuantityMeta, currentCompareDeltaFocus } from "./render-compare-scan.ts";
import type { BatchCompareReport, ParsedCompare, ScreenFixture, SweepGridReport, SweepReport } from "./types.ts";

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
    ...compareQuantityMeta(compare, name),
    ownerVisible: false,
  }));
  return line;
}
