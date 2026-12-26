/** `#compare` 二维扫频矩阵、十字准星与格子详情。只呈现已发表 JSON。 */

import {
  SWEEP_GRID_CSV_FILENAME,
  SWEEP_GRID_METRICS,
  formatSweepGridCsv,
  isSweepGridMetricId,
  sweepGridMetricLabel,
  type SweepGridMetricId,
} from "./sweep-grid-export.ts";
import { sweepGridTable, syncSweepGridSelection } from "./render-compare-sweep-grid-table.ts";
import {
  formatSweepGridCopyMarkdown,
  formatSweepGridSelectedCellDetail,
} from "./ui/sweep-grid-markdown.ts";
import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { h } from "./dom.ts";
import { deferredShell, failedShell } from "./render-shell.ts";
import {
  bindDownload,
  compareActionBar,
  liveStatus,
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

