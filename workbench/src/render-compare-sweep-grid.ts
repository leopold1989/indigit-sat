/** `#compare` 二维扫频矩阵、十字准星与格子详情。只呈现已发表 JSON。 */

import {
  SWEEP_GRID_CSV_FILENAME,
  SWEEP_GRID_METRICS,
  buildSweepGridMatrix,
  formatSweepGridCsv,
  isSweepGridMetricId,
  moveSweepGridSelection,
  sweepGridCrosshairKind,
  sweepGridExtremaLabel,
  sweepGridHeaderCrosshair,
  sweepGridMetricLabel,
  type SweepGridExtremaMark,
  type SweepGridMetricId,
} from "./sweep-grid-export.ts";
import {
  formatSweepGridCopyMarkdown,
  formatSweepGridSelectedCellDetail,
} from "./ui/sweep-grid-markdown.ts";
import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { publishedCell } from "./published.ts";
import { h } from "./dom.ts";
import { deferredShell, failedShell } from "./render-shell.ts";
import {
  bindDownload,
  compareActionBar,
  liveStatus,
  publishedNumSpan,
  syncIndexedSelection,
} from "./render-compare-shared.ts";
import type { SweepGridReport } from "./types.ts";

export function sweepGridPending(): HTMLElement {
  return deferredShell(
    "sweep-grid",
    "二维权衡矩阵（Go 预计算 · 方案 A）",
    "打开方案对照时读取 Go 预计算的方案 A 二维网格 JSON。",
    "sweep-grid-status",
  );
}

export function sweepGridFailed(message: string): HTMLElement {
  return failedShell("sweep-grid", "二维权衡矩阵（Go 预计算 · 方案 A）", message, "card-span-6");
}

/** 只呈现已经发表的方案 A 二维网格 JSON。不排名，不涂通过或失败，缺值保持 missing。 */
export function sweepGridLoaded(report: SweepGridReport): HTMLElement {
  let current: SweepGridMetricId = "illumination_sunlit_fraction";
  let selectedX = 0;
  let selectedY = 0;
  const tableHost = tableScroll("二维权衡矩阵，可横向滚动");
  const metricLine = h("p", { className: "card-note" });
  const detail = h("p", {
    className: "sweep-grid-detail",
    attrs: { id: "sweep-grid-detail", "aria-live": "polite", "aria-atomic": "true" },
  });
  const buttons = SWEEP_GRID_METRICS.map((metric) => h("button", {
    text: metric.label,
    attrs: {
      type: "button",
      id: `sweep-grid-metric-${metric.id}`,
      "aria-pressed": metric.id === current ? "true" : "false",
      "aria-label": `显示${metric.label}`,
    },
  }));
  const status = liveStatus();
  const copyMarkdown = h("button", {
    text: "复制当前矩阵 Markdown",
    attrs: { type: "button", id: "sweep-grid-copy-markdown", "aria-label": "复制当前矩阵 Markdown" },
  });
  const copy = h("button", {
    text: "复制 CSV",
    attrs: { type: "button", id: "sweep-grid-copy-csv", "aria-label": "复制二维权衡矩阵 CSV" },
  });
  const download = h("button", {
    text: "下载 CSV",
    attrs: { type: "button", id: "sweep-grid-download-csv", "aria-label": "下载二维权衡矩阵 CSV" },
  });
  const paintDetail = (): void => {
    detail.textContent = formatSweepGridSelectedCellDetail(report, current, selectedX, selectedY);
  };
  const show = (metric: SweepGridMetricId): void => {
    current = metric;
    for (const [index, button] of buttons.entries()) {
      const id = SWEEP_GRID_METRICS[index]?.id;
      button.setAttribute("aria-pressed", id === metric ? "true" : "false");
    }
    metricLine.textContent = `当前指标 ${sweepGridMetricLabel(metric)}（${metric}）。行是 ${report.y_param}，列是 ${report.x_param}。`;
    const restoreFocus = tableHost.contains(document.activeElement)
      && document.activeElement instanceof HTMLElement
      && document.activeElement.classList.contains("sweep-grid-cell");
    tableHost.replaceChildren(sweepGridTable(report, metric, selectedX, selectedY, (xIndex, yIndex, focusCell) => {
      selectedX = xIndex;
      selectedY = yIndex;
      paintDetail();
      syncSweepGridSelection(tableHost, selectedX, selectedY, focusCell);
    }));
    paintDetail();
    if (restoreFocus) syncSweepGridSelection(tableHost, selectedX, selectedY, true);
    status.textContent = "";
    status.classList.remove("mark-gap");
  };
  for (const [index, button] of buttons.entries()) {
    button.addEventListener("click", () => {
      const id = SWEEP_GRID_METRICS[index]?.id;
      if (id === undefined || !isSweepGridMetricId(id)) return;
      show(id);
    });
  }
  bindCompareCopyFeedback(
    copyMarkdown,
    status,
    () => formatSweepGridCopyMarkdown(report, current, selectedX, selectedY),
    { okText: "已复制当前矩阵 Markdown" },
  );
  bindCompareCopyFeedback(copy, status, () => formatSweepGridCsv(report), { okText: "已复制 CSV" });
  bindDownload(download, status, SWEEP_GRID_CSV_FILENAME, () => formatSweepGridCsv(report), "text/csv");
  show(current);
  const details = h("details", { className: "card-fold sweep-grid-fold", attrs: { open: "open" } }, [
    h("summary", { text: "二维权衡矩阵（Go 预计算 · 方案 A）" }),
    h("p", {
      className: "card-note",
      text: "方案 A 在轨道高度 × 升交点地方时 LTAN 网格上的已发表日照分数、地影时长、功率裕度和本体/帆板温度包络低值。数字来自 Go 的 sat sweep-grid。浏览器不重算，不排名，也不把结论涂成通过或失败。缺值保持 missing。低饱和底色只表示当前指标已发表数值的相对层次。最小与最大只标当前指标的中立极值。点选或用方向键、Enter、Space 选中格子后，对应行首、列首与同行同列给出柔和十字引导，下方详情条列出该点已发表原文。夹具存在方案 A 基线参照时，详情条附带中立的格子 − 基线差值；缺值保持缺失，不参与减法。可复制当前矩阵 Markdown，内容随当前指标与选中格同步。",
    }),
    h("p", {
      className: "card-note",
      text: `X 轴 ${report.x_param} 从 ${report.x_min} 到 ${report.x_max}，${String(report.x_steps)} 步；Y 轴 ${report.y_param} 从 ${report.y_min} 到 ${report.y_max}，${String(report.y_steps)} 步；共 ${String(report.point_count)} 点。`,
    }),
    h("p", { className: "hash", text: `基线冻结身份 ${report.baseline_frozen_identity}` }),
    h("p", { className: "hash", text: `基础方案源 SHA-256 ${report.baseline_source_sha256}` }),
    h("p", {
      className: "card-note",
      text: `simulated · unverified · SAT-REQ-007: not_satisfied · Stage F: not_met · output_marking: ${report.honesty.output_marking} · scientific_status: ${report.honesty.scientific_status}`,
    }),
    h("div", {
      className: "sweep-grid-toggle",
      attrs: { role: "group", "aria-label": "二维权衡矩阵指标" },
    }, buttons),
    metricLine,
    compareActionBar([copyMarkdown, copy, download], status),
    tableHost,
    detail,
    h("p", { className: "card-note", text: report.honesty.note }),
  ]);
  return h("section", {
    className: "card card-span-6 reading sweep-grid",
    attrs: { id: "sweep-grid" },
  }, [
    h("h2", { text: "二维权衡矩阵（Go 预计算 · 方案 A）" }),
    details,
  ]);
}

function sweepGridTable(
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

function syncSweepGridSelection(host: HTMLElement, xIndex: number, yIndex: number, focusCell: boolean): void {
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
