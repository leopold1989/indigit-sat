/** `#compare` 功率裕度、地影能量、温度包络与单条复制。只呈现已发表对照，不求解。 */

import { formatCompareMetricCopyFromParsed } from "./ui/metric-copy.ts";
import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import { publishedScanDirection } from "./compare-published.ts";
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
import { compareQuantityMeta, compareScanValue } from "./render-compare-scan.ts";
import { liveStatus } from "./render-compare-shared.ts";
import type { ParsedCompare } from "./types.ts";

export function leadQuantityCard(title: string, compare: ParsedCompare, name: string): HTMLElement {
  const row = findQuantity(compare, name);
  const status = metricCopyStatus();
  return h("article", { className: "card lead-card" }, [
    leadCardHead(title, quantityLabel(name), compare, name, status),
    h("div", { className: "scan-block" }, leadLines(compare, name, row)),
  ]);
}

export function leadEclipseCard(compare: ParsedCompare): HTMLElement {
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

export function leadTemperatureCard(compare: ParsedCompare): HTMLElement {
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

export function scanLine(label: string, value: string): HTMLElement {
  return h("p", { className: "scan-line" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: value.includes("缺失") ? "mark-gap" : undefined, text: value }),
  ]);
}

export function keyDeltaValue(label: string, value: string, unit: string): HTMLElement {
  return h("span", { className: "key-delta-value" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: value.includes("缺失") ? "mark-gap" : undefined, text: compareScanValue(value, unit) }),
  ]);
}

export function metricCopyStatus(): HTMLElement {
  return liveStatus("compare-brief-status metric-copy-status");
}

export function metricCopyControls(label: string, status: HTMLElement, readText: () => string): HTMLElement {
  return h("span", { className: "metric-copy-controls" }, [
    metricCopyButton(label, status, readText),
    status,
  ]);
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
    ...compareQuantityMeta(compare, name),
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
    `${compareScanValue(shownA, row.unit)} / ${compareScanValue(shownB, row.unit)} · ${differenceColumnLabel(compare.differenceClass)} ${compareScanValue(shownDifference, row.unit)} · ${cue}`,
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

function leadLine(label: string, value: string, unit: string, primary: boolean): HTMLElement {
  const names: string[] = [];
  if (primary) names.push("lead-figure");
  if (value.includes("缺失")) names.push("mark-gap");
  return h("p", { className: "scan-line" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: names.length > 0 ? names.join(" ") : undefined, text: compareScanValue(value, unit) }),
  ]);
}
