import { h } from "./dom.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { schemeSideLabel, verdictLabel } from "./labels.ts";
import { listedUnchanged, temperatureLedgerRows, wattLedgerRows } from "./partition.ts";
import type { ParsedCompare } from "./types.ts";
import { domainTable, eclipseTable, ledgerTable, refinementTable, unchangedRow } from "./render-audit-tables.ts";

const UNCHANGED_EMPTY = "这一对照的命令行没有列出 unchanged_quantities。没有被点名的差值仍显示命令行原文；原文为 0 也不在这里改写成不变。";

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