import { catalogCard } from "./render-catalog.ts";
import { screeningCard } from "./render-screening.ts";
import { FULL_BRIEF_FILENAME, formatFullEngineeringBriefMarkdown, type FullBriefFixtureState } from "./ui/full-brief.ts";
import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import { COMPARE_BRIEF_FILENAME, formatCompareBrief } from "./compare-export.ts";
import { h } from "./dom.ts";
import {
  batchCompareFailed,
  batchCompareLoaded,
  batchComparePending,
} from "./render-compare-batch.ts";
import { schemeInputDiffCard } from "./render-compare-input-diff.ts";
import { keyDeltaCard } from "./render-compare-key-delta.ts";
import { compareQuantityMeta, currentCompareDeltaFocus } from "./render-compare-scan.ts";
import {
  leadEclipseCard,
  leadQuantityCard,
  leadTemperatureCard,
} from "./render-compare-lead.ts";
import {
  bindDownload,
  briefButton,
  liveStatus,
} from "./render-compare-shared.ts";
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
import type { BatchCompareReport, ParsedCompare, ScreenFixture, SweepGridReport, SweepReport } from "./types.ts";

const compareLeadScanFacade: [typeof compareQuantityMeta, typeof currentCompareDeltaFocus] = [
  compareQuantityMeta,
  currentCompareDeltaFocus,
];
if (compareLeadScanFacade.length < 2) {
  throw new Error("compare lead scan facade wiring");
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
    root: compareLeadRoot(compare, fixture, batchCompareNode, sweepNode, sweepGridNode, () => {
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

function compareLeadRoot(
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
    catalogCard(() => {}).root,
    schemeInputDiffCard(compare, fixture),
    h("div", { className: "lead-trades" }, [
      leadQuantityCard("功率裕度", compare, "power_margin_w"),
      leadEclipseCard(compare),
      leadTemperatureCard(compare),
    ]),
    batchCompare,
    screeningCard().root,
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