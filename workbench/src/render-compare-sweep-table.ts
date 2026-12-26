import {
  SWEEP_POINT_DETAIL_METRICS,
} from "./ui/sweep-point-focus.ts";
import { publishedCell } from "./published.ts";
import { h } from "./dom.ts";
import {
  publishedNumCell,
  syncIndexedSelection,
} from "./render-compare-shared.ts";
import type { SweepPoint, SweepReport } from "./types.ts";

const SWEEP_TABLE_METRICS = SWEEP_POINT_DETAIL_METRICS.slice(0, 10);

export function sweepTable(
  report: SweepReport,
  selectedIndex: number | null,
  onSelect: (index: number, focusRow: boolean) => void,
): HTMLElement {
  const header = h("tr", {}, [
    h("th", { text: report.param }),
    ...SWEEP_TABLE_METRICS.map((metric) => h("th", { text: metric.label })),
  ]);
  return h("table", {
    className: "sweep-preview-table",
    attrs: { "aria-label": "参数扫频工况表" },
  }, [
    h("thead", {}, [header]),
    h("tbody", {}, report.points.map((point) => sweepTableRow(point, point.index, selectedIndex === point.index, onSelect))),
  ]);
}

function sweepTableRow(
  point: SweepPoint,
  index: number,
  selected: boolean,
  onSelect: (index: number, focusRow: boolean) => void,
): HTMLElement {
  const row = h("tr", {
    className: selected ? "sweep-preview-row-selected" : "",
    attrs: {
      tabindex: selected || index === 0 ? "0" : "-1",
      "aria-selected": selected ? "true" : "false",
      "data-sweep-index": String(index),
      "aria-label": `扫频工况点 ${publishedCell(point.param_value)}`,
    },
  }, [
    h("th", { className: "sweep-preview-param" }, [
      h("span", { className: "sweep-preview-value", text: publishedCell(point.param_value) }),
      h("span", { className: "hash", text: point.frozen_identity }),
    ]),
    ...SWEEP_TABLE_METRICS.map((metric) => sweepCell(String(point[metric.key]))),
  ]);
  row.addEventListener("click", () => {
    onSelect(index, true);
  });
  row.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onSelect(index, true);
    }
  });
  return row;
}

export function syncSweepPointSelection(host: HTMLElement, selectedIndex: number | null, focusRow: boolean): void {
  const rows = [...host.querySelectorAll<HTMLElement>("tbody tr[data-sweep-index]")];
  for (const [index, row] of rows.entries()) {
    row.classList.toggle("sweep-preview-row-selected", selectedIndex === index);
  }
  syncIndexedSelection(rows, (_row, index) => selectedIndex === index, {
    idleIndex: selectedIndex === null ? 0 : undefined,
    focusSelected: focusRow,
  });
}

function sweepCell(value: string): HTMLElement {
  return publishedNumCell(value);
}
