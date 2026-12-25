import { FULL_BRIEF_FILENAME, formatFullEngineeringBriefMarkdown, type FullBriefFixtureState } from "./ui/full-brief.ts";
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
import { tableScroll } from "./ui/table-scroll.ts";
import { COMPARE_BRIEF_FILENAME, formatCompareBrief } from "./compare-export.ts";
import { COMPARE_BRIEF_KEY_NAMES, publishedScanDirection } from "./compare-published.ts";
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
  type CompareFocusId,
} from "./ui/compare-focus.ts";
import {
  parseCompareViewState,
} from "./ui/view-hash.ts";
import {
  bindDownload,
  briefButton,
  compareActionBar,
  labeledGapCell,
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
    compareActionBar([copy], copyStatus),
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
  return labeledGapCell(value, label, SCHEME_INPUT_DIFF_MISSING);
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
