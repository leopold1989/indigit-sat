import { h } from "./dom.ts";
import { displayCliNumber } from "./labels.ts";
import { differenceText, isListedUnchanged } from "./partition.ts";
import type { CompareCell } from "./types.ts";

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

export function textCell(text: string, label: string): HTMLTableCellElement {
  return h("td", { text, attrs: { "data-label": label } });
}

export function numberCell(cell: CompareCell, scientificStatus: string, marking: string, label?: string): HTMLTableCellElement {
  const attrs: Record<string, string> = { "data-status": scientificStatus };
  if (label !== undefined) attrs["data-label"] = label;
  return h("td", { attrs }, [
    h("span", { className: "num", text: displayCliNumber(cell.raw, cell.present), attrs: { title: `${cell.raw} · ${marking}` } }),
  ]);
}