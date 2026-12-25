import { h } from "./dom.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { differenceColumnLabel, displayCliNumber, quantityLabel, schemeSideLabel, verdictLabel } from "./labels.ts";
import {
  caseTabId,
  differenceText,
  factorTabId,
  isListedUnchanged,
  listedUnchanged,
  temperatureLedgerRows,
  unchangedNames,
  wattLedgerRows,
} from "./partition.ts";
import type { CaseKey, FactorKey } from "./partition.ts";
import { bindTradeInspect, READING_KICKER, refinementInspectFacts, visibleRowInspectFacts, readingInspectFacts } from "./trade-inspect.ts";
import type { CompareCell, CompareRow, EclipseEnergyRow, LedgerRow, ParsedCompare } from "./types.ts";

/**
 * 账本、对照表与滚动辅助。只在打开账本与记录、对照或工况时载入。
 * 只呈现已经发表的夹具。浏览器不求解。
 */

const UNCHANGED_EMPTY = "这一对照的命令行没有列出 unchanged_quantities。没有被点名的差值仍显示命令行原文；原文为 0 也不在这里改写成不变。";

export function presentedDifferenceCell(
  name: string,
  cell: CompareCell,
  scientificStatus: string,
  marking: string,
  unchanged: readonly string[],
  label: string,
): HTMLTableCellElement {
  const listed = isListedUnchanged(unchanged, name);
  const title = listed ? `命令行原文 ${cell.raw}。该量列入 unchanged_quantities，不是变化。` : cell.raw;
  return h("td", { className: listed ? "diff-unchanged" : undefined, attrs: { "data-label": label, "data-status": scientificStatus } }, [
    h("span", { className: "num", text: differenceText(unchanged, name, cell), attrs: { title: `${title} · ${marking}` } }),
  ]);
}

export function quantitySheet(title: string, caption: string, rows: CompareRow[], compare: ParsedCompare, headingTag: "h2" | "h4"): HTMLElement {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  return h("div", { className: "sheet" }, [
    h(headingTag, { text: title }),
    tableScroll(`${title}对照表，可横向滚动`, [
      h("table", { className: "compact-table" }, [
        h("caption", { text: caption }),
        h("thead", {}, [
          h("tr", {}, [
            h("th", { text: "量", attrs: { scope: "col" } }),
            h("th", { text: "单位", attrs: { scope: "col" } }),
            h("th", { text: "标记", attrs: { scope: "col" } }),
            h("th", { text: sideA, attrs: { scope: "col" } }),
            h("th", { text: sideB, attrs: { scope: "col" } }),
            h("th", { text: differenceLabel, attrs: { scope: "col" } }),
          ]),
        ]),
        h(
          "tbody",
          {},
          rows.map((row) => quantitySheetRow(compare, row, sideA, sideB, differenceLabel, unchanged)),
        ),
      ]),
    ]),
  ]);
}

export function ledgerCard(compare: ParsedCompare): HTMLElement {
  return wattPartition(compare, "h2", "ledger");
}

export function supportingCards(compare: ParsedCompare): HTMLElement[] {
  return [
    unchangedPartition(compare, "h2", "unchanged"),
    h("section", { className: "card card-span-6", attrs: { id: "domains" } }, [
      h("h2", { text: "适用域" }),
      domainTable(compare),
    ]),
    h("section", { className: "card card-span-6", attrs: { id: "refinement" } }, [
      h("h2", { text: "一轨采样与时间细化" }),
      h("p", {
        text: `共享采样时刻是 ${compare.sharedSampleTimes}。样本公式 ${compare.samplePsiFormula}。发表样本 ${compare.samplesPerOrbit}，细化样本 ${compare.refinementSamples}，标记 ${compare.refinementMarking}。`,
      }),
      h("p", { className: "hash", text: `样本时刻 ${compare.sampleTimesSha256}` }),
      refinementTable(compare),
    ]),
  ];
}

export function eclipseEnergyTable(compare: ParsedCompare): HTMLElement {
  return eclipseTable(compare);
}

export function temperatureEnvelopeTable(compare: ParsedCompare): HTMLElement {
  const rows = temperatureLedgerRows(compare.ledger);
  if (rows.length === 0) return h("p", { text: "命令行 ledger 没有温度包络。" });
  return ledgerTable(compare, rows);
}

/** 把选中按钮所在分组留在粘性顶栏下面。不滚动面板本身，避免按钮被顶出视口。 */
export function revealFactorControl(key: FactorKey): void {
  const tab = document.getElementById(factorTabId(key));
  if (!(tab instanceof HTMLElement)) return;
  const header = document.querySelector("header.top");
  const headerBottom = header instanceof HTMLElement ? header.getBoundingClientRect().bottom : 0;
  const group = tab.closest(".factor-group");
  const target = group instanceof HTMLElement ? group : tab;
  target.style.scrollMarginTop = `${Math.ceil(headerBottom + 12)}px`;
  target.scrollIntoView({ block: "start", inline: "nearest" });
}

/** 把工况一节的标题留在粘性顶栏下面，避免只露出按钮。 */
export function revealCaseControl(key: CaseKey): void {
  const tab = document.getElementById(caseTabId(key));
  const section = document.getElementById("cases");
  if (!(tab instanceof HTMLElement) || !(section instanceof HTMLElement)) return;
  const header = document.querySelector("header.top");
  const headerBottom = header instanceof HTMLElement ? header.getBoundingClientRect().bottom : 0;
  section.style.scrollMarginTop = `${Math.ceil(headerBottom + 12)}px`;
  section.scrollIntoView({ block: "start", inline: "nearest" });
}

export function wattPartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  const rows = wattLedgerRows(compare.ledger);
  const body: Node[] = [];
  if (rows.length === 0) body.push(h("p", { text: "命令行 ledger 没有单位为 W 的行。" }));
  else body.push(ledgerTable(compare, rows));
  return partition(headingTag, "瓦特账本", id, body);
}

export function eclipsePartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  return partition(headingTag, "地影能量", id, [
    h("div", { className: "verdict-grid" }, [
      verdictCard(schemeSideLabel(compare.differenceClass, "a"), compare.eclipseVerdictA),
      verdictCard(schemeSideLabel(compare.differenceClass, "b"), compare.eclipseVerdictB),
    ]),
    eclipseTable(compare),
  ]);
}

export function temperaturePartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  const rows = temperatureLedgerRows(compare.ledger);
  const body: Node[] = [];
  if (rows.length === 0) body.push(h("p", { text: "命令行 ledger 没有温度包络。" }));
  else body.push(ledgerTable(compare, rows));
  return partition(headingTag, "温度包络", id, body);
}

export function unchangedPartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  const listed = listedUnchanged(compare);
  if (listed.length === 0) {
    return partition(headingTag, "不变的量", id, [h("p", { text: UNCHANGED_EMPTY })]);
  }
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  return partition(headingTag, "不变的量", id, [
    tableScroll("不变的量表，可横向滚动", [
      h("table", { className: "compact-table" }, [
        h("caption", { text: "unchanged_quantities。对照列写成不变。" }),
        h("thead", {}, [
          h("tr", {}, [
            h("th", { text: "量", attrs: { scope: "col" } }),
            h("th", { text: "单位", attrs: { scope: "col" } }),
            h("th", { text: "标记", attrs: { scope: "col" } }),
            h("th", { text: sideA, attrs: { scope: "col" } }),
            h("th", { text: sideB, attrs: { scope: "col" } }),
            h("th", { text: "对照", attrs: { scope: "col" } }),
          ]),
        ]),
        h(
          "tbody",
          {},
          listed.map((item) => unchangedRow(compare, item, sideA, sideB)),
        ),
      ]),
    ]),
  ]);
}

function partition(headingTag: "h2" | "h4", title: string, id: string | undefined, body: Node[]): HTMLElement {
  const heading = h(headingTag, { text: title });
  if (id === undefined) return h("div", { className: "sheet partition" }, [heading, ...body]);
  return h("section", { className: "card card-span-6", attrs: { id } }, [heading, ...body]);
}

function verdictCard(side: string, verdict: string): HTMLElement {
  return h("article", { className: "verdict-card" }, [
    h("p", { className: "verdict-side", text: `${side} · eclipse_verdict` }),
    h("p", { className: "num", text: verdictLabel(verdict) }),
  ]);
}

function domainTable(compare: ParsedCompare): HTMLElement {
  return tableScroll("适用域表，可横向滚动", [
    h("table", {}, [
      h("caption", { text: "参与模型及其适用域。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "模型", attrs: { scope: "col" } }),
          h("th", { text: "适用域", attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        compare.domains.map((line) =>
          h("tr", {}, [
            h("th", { text: line.model, attrs: { scope: "row" } }),
            h("td", { className: "domain-text", text: line.text }),
          ]),
        ),
      ),
    ]),
  ]);
}

function ledgerTable(compare: ParsedCompare, rows: LedgerRow[]): HTMLElement {
  return annotatedTable(compare, rows, "单位和所有者来自命令行。角色与符号留在命令行原文里。列入 unchanged_quantities 的差值写成不变。");
}

function eclipseTable(compare: ParsedCompare): HTMLElement {
  return annotatedTable(compare, compare.eclipseEnergy, "地影能量来自命令行 eclipse_energy，单位 J，契约名 eclipse_joule。符号是 not_in_power_total。列入 unchanged_quantities 的差值写成不变。");
}

function annotatedTable(compare: ParsedCompare, rows: Array<LedgerRow | EclipseEnergyRow>, caption: string): HTMLElement {
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  return tableScroll("对照账本表，可横向滚动", [
    h("table", { className: "compact-table" }, [
      h("caption", { text: caption }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "项", attrs: { scope: "col" } }),
          h("th", { text: sideA, attrs: { scope: "col" } }),
          h("th", { text: sideB, attrs: { scope: "col" } }),
          h("th", { text: differenceLabel, attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        rows.map((row) => annotatedLine(compare, row)),
      ),
    ]),
  ]);
}

function annotatedLine(compare: ParsedCompare, row: LedgerRow | EclipseEnergyRow): HTMLTableRowElement {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  const line = h("tr", {}, [
    h("th", { className: "ledger-name", attrs: { scope: "row" } }, [
      h("span", { className: "ledger-title", text: quantityLabel(row.name) }),
      h("span", { className: "ledger-meta", text: `${row.unit} · 所有者 ${row.owner}` }),
    ]),
    numberCell(row.schemeA, compare.scientificStatus, row.marking, sideA),
    numberCell(row.schemeB, compare.scientificStatus, row.marking, sideB),
    presentedDifferenceCell(row.name, row.difference, compare.scientificStatus, row.marking, unchanged, differenceLabel),
  ]);
  bindTradeInspect(line, READING_KICKER, visibleRowInspectFacts(compare, row, true));
  return line;
}

function quantitySheetRow(
  compare: ParsedCompare,
  row: CompareRow,
  sideA: string,
  sideB: string,
  differenceLabel: string,
  unchanged: readonly string[],
): HTMLTableRowElement {
  const line = h("tr", {}, [
    h("th", { className: "ledger-name", text: quantityLabel(row.name), attrs: { scope: "row" } }),
    textCell(row.unit, "单位"),
    textCell(row.marking, "标记"),
    numberCell(row.schemeA, compare.scientificStatus, row.marking, sideA),
    numberCell(row.schemeB, compare.scientificStatus, row.marking, sideB),
    presentedDifferenceCell(row.name, row.difference, compare.scientificStatus, row.marking, unchanged, differenceLabel),
  ]);
  bindTradeInspect(line, READING_KICKER, visibleRowInspectFacts(compare, row, true));
  return line;
}

function unchangedRow(
  compare: ParsedCompare,
  item: { name: string; label: string; unit: string; marking: string; schemeA: CompareCell; schemeB: CompareCell; differenceRaw: string },
  sideA: string,
  sideB: string,
): HTMLTableRowElement {
  const difference: CompareCell = { raw: item.differenceRaw, present: item.differenceRaw !== "missing" };
  const line = h("tr", {}, [
    h("th", { className: "ledger-name", text: item.label, attrs: { scope: "row" } }),
    textCell(item.unit, "单位"),
    textCell(item.marking, "标记"),
    numberCell(item.schemeA, compare.scientificStatus, item.marking, sideA),
    numberCell(item.schemeB, compare.scientificStatus, item.marking, sideB),
    presentedDifferenceCell(item.name, difference, compare.scientificStatus, item.marking, [item.name], "对照"),
  ]);
  bindTradeInspect(line, READING_KICKER, readingInspectFacts({
    sideA,
    sideB,
    differenceLabel: "对照",
    schemeA: item.schemeA,
    schemeB: item.schemeB,
    difference,
    unit: item.unit,
    shownA: displayCliNumber(item.schemeA.raw, item.schemeA.present),
    shownB: displayCliNumber(item.schemeB.raw, item.schemeB.present),
    shownDifference: "不变",
    ownerVisible: true,
  }));
  return line;
}

function refinementTable(compare: ParsedCompare): HTMLElement {
  return tableScroll("一轨采样与时间细化表，可横向滚动", [
    h("table", {}, [
      h("caption", { text: "同一方案在两个样本数下的绝对差。浏览器不比较这两个数。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "量", attrs: { scope: "col" } }),
          h("th", { text: "单位", attrs: { scope: "col" } }),
          h("th", { text: "方案", attrs: { scope: "col" } }),
          h("th", { text: "粗样本", attrs: { scope: "col" } }),
          h("th", { text: "细样本", attrs: { scope: "col" } }),
          h("th", { text: "粗", attrs: { scope: "col" } }),
          h("th", { text: "细", attrs: { scope: "col" } }),
          h("th", { text: "绝对差", attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        compare.refinement.map((row) => {
          const line = h("tr", {}, [
            h("th", { text: quantityLabel(row.name), attrs: { scope: "row" } }),
            h("td", { text: row.unit }),
            h("td", { text: row.scheme }),
            h("td", { text: row.baseSamples }),
            h("td", { text: row.fineSamples }),
            numberCell(row.base, compare.scientificStatus, compare.refinementMarking),
            numberCell(row.fine, compare.scientificStatus, compare.refinementMarking),
            numberCell(row.absDelta, compare.scientificStatus, compare.refinementMarking),
          ]);
          bindTradeInspect(line, READING_KICKER, refinementInspectFacts(row));
          return line;
        }),
      ),
    ]),
  ]);
}

function textCell(text: string, label: string): HTMLTableCellElement {
  return h("td", { text, attrs: { "data-label": label } });
}

function numberCell(cell: CompareCell, scientificStatus: string, marking: string, label?: string): HTMLTableCellElement {
  const attrs: Record<string, string> = { "data-status": scientificStatus };
  if (label !== undefined) attrs["data-label"] = label;
  return h("td", { attrs }, [
    h("span", { className: "num", text: displayCliNumber(cell.raw, cell.present), attrs: { title: `${cell.raw} · ${marking}` } }),
  ]);
}
