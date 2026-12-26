import { h } from "./dom.ts";
import { displayCliNumber, quantityLabel } from "./labels.ts";
import { parseCompare } from "./parse-compare.ts";
import { differenceText, temperatureLedgerRows, unchangedNames } from "./partition.ts";
import { failedShell } from "./render-shell.ts";
import { scanLine } from "./render-reading.ts";
import { readingMarks } from "./render-secondary-shared.ts";

/** `#conductance-network`：只呈现已发表的线性导热对照。浏览器不解这个网络。 */

export function networkLoaded(text: string): HTMLElement {
  let compare: ReturnType<typeof parseCompare>;
  try {
    compare = parseCompare(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "导热网络对照读不出来";
    return networkFailed(message);
  }
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const lines = [
    ...temperatureLedgerRows(compare.ledger),
    ...compare.ledger.filter((row) => row.name === "array_generation_w" || row.name === "power_margin_w"),
    ...compare.eclipseEnergy,
  ];
  return h("section", { className: "card card-span-6 reading", attrs: { id: "conductance-network" } }, [
    h("h2", { text: "导热网络" }),
    h("p", {
      className: "card-note",
      text: "已发表的线性导热。节点只是帆板、本体和散热面。浏览器只显示命令行原文，不解这个网络，也不把差值为 0 的发电或地影焦耳改写成不变。",
    }),
    readingMarks(compare.scientificStatus, compare.outputMarking),
    h("div", { className: "conductance-network-export-host", attrs: { id: "conductance-network-export" } }),
    h("div", { className: "scan" }, [
      scanLine("difference_class", compare.differenceClass),
      scanLine("single_factor", compare.singleFactor === "" ? "缺失" : compare.singleFactor),
      scanLine("changed_inputs", compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ")),
      ...lines.map((row) => scanLine(
        quantityLabel(row.name),
        `${compare.schemeA.id} ${displayCliNumber(row.schemeA.raw, row.schemeA.present)} ${row.unit} · ${compare.schemeB.id} ${displayCliNumber(row.schemeB.raw, row.schemeB.present)} ${row.unit} · 对照 ${differenceText(unchanged, row.name, row.difference)}`,
      )),
    ]),
    h("ul", { className: "notes" }, compare.notes.filter((note) => note.includes("线性导热网络")).map((note) => h("li", { text: note }))),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "命令行原文" }),
      h("pre", { text }),
    ]),
  ]);
}

export function networkFailed(message: string): HTMLElement {
  return failedShell("conductance-network", "导热网络", message, "card-span-6");
}
