import { h } from "./dom.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { differenceColumnLabel, displayCliNumber, quantityLabel, schemeSideLabel } from "./labels.ts";
import { unchangedNames } from "./partition.ts";
import { bindTradeInspect, READING_KICKER, refinementInspectFacts, visibleRowInspectFacts, readingInspectFacts } from "./trade-inspect.ts";
import type { CompareCell, CompareRow, EclipseEnergyRow, LedgerRow, ParsedCompare } from "./types.ts";
import { numberCell, presentedDifferenceCell, textCell } from "./render-audit-cells.ts";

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

export function domainTable(compare: ParsedCompare): HTMLElement {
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

export function ledgerTable(compare: ParsedCompare, rows: LedgerRow[]): HTMLElement {
  return annotatedTable(compare, rows, "单位和所有者来自命令行。角色与符号留在命令行原文里。列入 unchanged_quantities 的差值写成不变。");
}

export function eclipseTable(compare: ParsedCompare): HTMLElement {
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

export function unchangedRow(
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

export function refinementTable(compare: ParsedCompare): HTMLElement {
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