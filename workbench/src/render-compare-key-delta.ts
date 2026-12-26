import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import { compareDeltaFocusLabel, formatCompareDeltaMarkdown } from "./ui/compare-delta-markdown.ts";
import { formatCompareMetricCopyFromParsed } from "./ui/metric-copy.ts";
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
  keyDeltaValue,
  metricCopyControls,
  metricCopyStatus,
} from "./render-compare-lead.ts";
import { compareQuantityMeta, currentCompareDeltaFocus } from "./render-compare-scan.ts";
import { liveStatus } from "./render-compare-shared.ts";
import type { ParsedCompare } from "./types.ts";

/** 只读命令行已经发表的两侧和差值。方向只看差值原文的正负，不重算。 */
export function keyDeltaCard(compare: ParsedCompare): HTMLElement {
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