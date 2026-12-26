import {
  buildSweepGridMatrix,
  moveSweepGridSelection,
  sweepGridCrosshairKind,
  sweepGridExtremaLabel,
  sweepGridHeaderCrosshair,
  sweepGridMetricLabel,
  type SweepGridExtremaMark,
  type SweepGridMetricId,
} from "./sweep-grid-export.ts";
import { publishedCell } from "./published.ts";
import { h } from "./dom.ts";
import {
  publishedNumSpan,
  syncIndexedSelection,
} from "./render-compare-shared.ts";
import type { SweepGridReport } from "./types.ts";

export function sweepGridTable(
  report: SweepGridReport,
  metric: SweepGridMetricId,
  selectedX: number,
  selectedY: number,
  onSelect: (xIndex: number, yIndex: number, focusCell: boolean) => void,
): HTMLElement {
  const matrix = buildSweepGridMatrix(report, metric);
  const header = h("tr", {}, [
    h("th", { text: `${matrix.yParam} \\ ${matrix.xParam}` }),
    ...matrix.xValues.map((value, xIndex) => {
      const th = h("th", {
        text: value,
        attrs: { "data-x-index": String(xIndex) },
      });
      if (sweepGridHeaderCrosshair("column", xIndex, selectedX, selectedY)) {
        th.classList.add("sweep-grid-cross-header");
      }
      return th;
    }),
  ]);
  return h("table", {
    className: "sweep-grid-table",
    attrs: { role: "grid", "aria-label": "二维权衡矩阵工况格" },
  }, [
    h("caption", { className: "sweep-grid-caption", text: `${sweepGridMetricLabel(metric)} · ${metric}` }),
    h("thead", {}, [header]),
    h("tbody", {}, matrix.yValues.map((yValue, yIndex) => {
      const axis = h("th", {
        className: "sweep-grid-axis",
        text: yValue,
        attrs: { "data-y-index": String(yIndex) },
      });
      if (sweepGridHeaderCrosshair("row", yIndex, selectedX, selectedY)) {
        axis.classList.add("sweep-grid-cross-header");
      }
      return h("tr", {}, [
        axis,
        ...(matrix.cells[yIndex] ?? []).map((value, xIndex) => sweepGridCell({
          value,
          intensity: matrix.intensities[yIndex]?.[xIndex] ?? null,
          equalFinite: matrix.equalFinite,
          extrema: matrix.extrema[yIndex]?.[xIndex] ?? null,
          selected: xIndex === selectedX && yIndex === selectedY,
          selectedX,
          selectedY,
          xIndex,
          yIndex,
          xValue: matrix.xValues[xIndex] ?? "missing",
          yValue,
          xSteps: matrix.xValues.length,
          ySteps: matrix.yValues.length,
          onSelect,
        })),
      ]);
    })),
  ]);
}

function sweepGridCell(input: {
  value: string;
  intensity: number | null;
  equalFinite: boolean;
  extrema: SweepGridExtremaMark | null;
  selected: boolean;
  selectedX: number;
  selectedY: number;
  xIndex: number;
  yIndex: number;
  xValue: string;
  yValue: string;
  xSteps: number;
  ySteps: number;
  onSelect: (xIndex: number, yIndex: number, focusCell: boolean) => void;
}): HTMLElement {
  const shown = publishedCell(input.value);
  const extremaText = sweepGridExtremaLabel(input.extrema);
  const children: Node[] = [publishedNumSpan(shown)];
  if (extremaText.length > 0) {
    children.push(h("span", { className: "sweep-grid-extrema", text: extremaText }));
  }
  const cell = h("td", {
    className: "sweep-grid-cell",
    attrs: {
      tabindex: input.selected ? "0" : "-1",
      role: "gridcell",
      "aria-selected": input.selected ? "true" : "false",
      "data-x-index": String(input.xIndex),
      "data-y-index": String(input.yIndex),
      "aria-label": sweepGridCellLabel(input.xValue, input.yValue, shown, extremaText),
    },
  }, children);
  if (shown !== "missing" && input.intensity !== null && Number.isFinite(input.intensity)) {
    if (input.equalFinite) {
      cell.classList.add("sweep-grid-heat-equal");
    } else {
      cell.classList.add("sweep-grid-heat");
      cell.style.setProperty("--sweep-grid-t", String(input.intensity));
    }
  }
  applySweepGridCrosshairClass(cell, input.xIndex, input.yIndex, input.selectedX, input.selectedY);
  cell.addEventListener("click", () => {
    input.onSelect(input.xIndex, input.yIndex, true);
  });
  cell.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      input.onSelect(input.xIndex, input.yIndex, true);
      return;
    }
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight" && event.key !== "ArrowUp" && event.key !== "ArrowDown") {
      return;
    }
    event.preventDefault();
    const next = moveSweepGridSelection(input.xIndex, input.yIndex, event.key, input.xSteps, input.ySteps);
    input.onSelect(next.xIndex, next.yIndex, true);
  });
  return cell;
}

function sweepGridCellLabel(xValue: string, yValue: string, shown: string, extremaText: string): string {
  const extrema = extremaText.length === 0 ? "" : `，${extremaText}`;
  return `轨道高度 ${xValue} m，升交点地方时 LTAN ${yValue} h，当前指标 ${shown}${extrema}`;
}

function applySweepGridCrosshairClass(
  cell: HTMLElement,
  xIndex: number,
  yIndex: number,
  selectedX: number,
  selectedY: number,
): void {
  cell.classList.remove("sweep-grid-cross-row", "sweep-grid-cross-col");
  const kind = sweepGridCrosshairKind(xIndex, yIndex, selectedX, selectedY);
  if (kind === "row") cell.classList.add("sweep-grid-cross-row");
  if (kind === "column") cell.classList.add("sweep-grid-cross-col");
}

export function syncSweepGridSelection(host: HTMLElement, xIndex: number, yIndex: number, focusCell: boolean): void {
  const cells = [...host.querySelectorAll<HTMLElement>(".sweep-grid-cell")];
  for (const cell of cells) {
    applySweepGridCrosshairClass(
      cell,
      Number(cell.dataset.xIndex),
      Number(cell.dataset.yIndex),
      xIndex,
      yIndex,
    );
  }
  syncIndexedSelection(
    cells,
    (cell) => cell.dataset.xIndex === String(xIndex) && cell.dataset.yIndex === String(yIndex),
    { focusSelected: focusCell },
  );
  for (const header of host.querySelectorAll<HTMLElement>("thead th[data-x-index]")) {
    header.classList.toggle(
      "sweep-grid-cross-header",
      sweepGridHeaderCrosshair("column", Number(header.dataset.xIndex), xIndex, yIndex),
    );
  }
  for (const header of host.querySelectorAll<HTMLElement>("th.sweep-grid-axis[data-y-index]")) {
    header.classList.toggle(
      "sweep-grid-cross-header",
      sweepGridHeaderCrosshair("row", Number(header.dataset.yIndex), xIndex, yIndex),
    );
  }
}
