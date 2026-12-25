/** `#compare` 一维参数扫频趋势图、点详情与表格。只呈现已发表 JSON。 */

import { formatSweepCsv, sweepCsvFilename } from "./sweep-export.ts";
import {
  SWEEP_POINT_DETAIL_METRICS,
  formatSweepFocusMarkdown,
  formatSweepPointDetail,
  isSweepPointNavKey,
  moveSweepPointSelection,
} from "./ui/sweep-point-focus.ts";
import { bindCompareCopyFeedback } from "./ui/compare-copy-feedback.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { renderSweepTrendCharts } from "./ui/sweep-trend-chart.ts";
import { publishedCell } from "./published.ts";
import { h } from "./dom.ts";
import { deferredShell, failedShell } from "./render-shell.ts";
import {
  bindDownload,
  compareActionBar,
  formatPublishedHonestyLine,
  liveStatus,
  publishedNumCell,
  syncIndexedSelection,
} from "./render-compare-shared.ts";
import type { SweepPoint, SweepReport } from "./types.ts";

const SWEEP_TABLE_METRICS = SWEEP_POINT_DETAIL_METRICS.slice(0, 10);

export function sweepPending(): HTMLElement {
  return deferredShell(
    "sweep-preview",
    "参数扫频预览（Go 预计算 · 方案 A）",
    "打开方案对照时读取 Go 预计算的方案 A 扫频 JSON。",
    "sweep-preview-status",
  );
}

export function sweepFailed(message: string): HTMLElement {
  return failedShell("sweep-preview", "参数扫频预览（Go 预计算 · 方案 A）", message, "card-span-6");
}

/** 只呈现已经发表的方案 A 扫频 JSON。不排名，不涂通过或失败，缺值保持 missing。 */
export function sweepLoaded(altitude: SweepReport, ltan: SweepReport): HTMLElement {
  let current = altitude;
  let selectedIndex: number | null = null;
  const tableHost = tableScroll("参数扫频表，可横向滚动");
  const chartHost = h("div", {
    className: "sweep-trend-host",
    attrs: {
      tabindex: "0",
      role: "group",
      "aria-label": "扫频趋势图。点击数据点，或用左右方向键、Home、End 选择已发表工况点。Escape 清除选中。",
    },
  });
  const honestyLine = h("p", { className: "card-note" });
  const note = h("p", { className: "card-note" });
  const rangeLine = h("p", { className: "card-note" });
  const baselineLine = h("p", { className: "hash" });
  const detail = h("p", {
    className: "sweep-preview-detail",
    attrs: { id: "sweep-preview-detail", "aria-live": "polite", "aria-atomic": "true" },
  });
  const status = liveStatus();
  const download = h("button", {
    text: "下载当前扫频 CSV",
    attrs: { type: "button", id: "sweep-download-csv", "aria-label": "下载当前扫频 CSV" },
  });
  const copyMarkdown = h("button", {
    text: "复制当前扫频 Markdown",
    attrs: { type: "button", id: "sweep-copy-markdown", "aria-label": "复制当前扫频 Markdown" },
  });
  const resetFocus = h("button", {
    text: "重置选中",
    attrs: { type: "button", id: "sweep-clear-focus", "aria-label": "重置当前扫频选中工况点" },
  });
  const altitudeButton = h("button", {
    text: "轨道高度 altitude_m",
    attrs: { type: "button", id: "sweep-param-altitude", "aria-pressed": "true" },
  });
  const ltanButton = h("button", {
    text: "升交点地方时 ltan_hours",
    attrs: { type: "button", id: "sweep-param-ltan", "aria-pressed": "false" },
  });
  const paintDetail = (): void => {
    detail.textContent = formatSweepPointDetail(current, selectedIndex);
  };
  const paintCharts = (): void => {
    chartHost.innerHTML = renderSweepTrendCharts(current, selectedIndex);
  };
  const paintTable = (focusRow: boolean): void => {
    tableHost.replaceChildren(sweepTable(current, selectedIndex, (index, focus) => {
      selectPoint(index, focus);
    }));
    syncSweepPointSelection(tableHost, selectedIndex, focusRow);
  };
  const selectPoint = (index: number | null, focusRow: boolean): void => {
    selectedIndex = index;
    paintCharts();
    paintTable(focusRow);
    paintDetail();
  };
  const show = (report: SweepReport): void => {
    current = report;
    selectedIndex = null;
    altitudeButton.setAttribute("aria-pressed", report.param === "altitude_m" ? "true" : "false");
    ltanButton.setAttribute("aria-pressed", report.param === "ltan_hours" ? "true" : "false");
    rangeLine.textContent = `扫频参数 ${report.param}，从 ${report.from} 到 ${report.to}，步长 ${report.step}，共 ${String(report.point_count)} 点。`;
    baselineLine.textContent = `基线冻结身份 ${report.baseline_frozen_identity}`;
    honestyLine.textContent = formatPublishedHonestyLine(report.honesty);
    note.textContent = report.honesty.note;
    paintCharts();
    paintTable(false);
    paintDetail();
    status.textContent = "";
    status.classList.remove("mark-gap");
  };
  const onNavKey = (event: KeyboardEvent, fromRow: boolean): void => {
    if (!isSweepPointNavKey(event.key)) return;
    if (event.key === "Escape" && selectedIndex === null) return;
    event.preventDefault();
    event.stopPropagation();
    selectedIndex = moveSweepPointSelection(selectedIndex, event.key, current.points.length);
    paintCharts();
    paintTable(fromRow || selectedIndex !== null);
    paintDetail();
    if (selectedIndex === null) chartHost.focus();
  };
  altitudeButton.addEventListener("click", () => {
    show(altitude);
  });
  ltanButton.addEventListener("click", () => {
    show(ltan);
  });
  resetFocus.addEventListener("click", () => {
    selectPoint(null, false);
  });
  chartHost.addEventListener("click", (event) => {
    const target = event.target instanceof Element ? event.target.closest("[data-sweep-index]") : null;
    if (!(target instanceof Element)) return;
    const index = Number(target.getAttribute("data-sweep-index"));
    if (!Number.isInteger(index)) return;
    selectPoint(index, false);
  });
  chartHost.addEventListener("keydown", (event) => {
    onNavKey(event, false);
  });
  tableHost.addEventListener("keydown", (event) => {
    onNavKey(event, true);
  });
  bindCompareCopyFeedback(copyMarkdown, status, () => formatSweepFocusMarkdown(current), { okText: "已复制当前扫频 Markdown" });
  bindDownload(download, status, () => sweepCsvFilename(current.param), () => formatSweepCsv(current), "text/csv");
  show(altitude);
  const details = h("details", { className: "card-fold sweep-preview-fold", attrs: { open: "open" } }, [
    h("summary", { text: "参数扫频预览（Go 预计算 · 方案 A）" }),
    h("p", {
      className: "card-note",
      text: "方案 A 沿轨道高度或升交点地方时 LTAN 的已发表日照分数、地影时长、发电、母线负载、功率裕度、地影结论和温度包络。数字来自 Go 的 sat sweep。浏览器不重算，不排名，也不把地影结论涂成通过或失败。缺值保持 missing。趋势图只映射已发表点位，missing 处折线断开。点击趋势图数据点或表格行，或用左右方向键、Home、End 选择已发表工况点；Escape 或重置选中恢复未选中。详情条只抄该点已发表原文，missing 显示为缺失。",
    }),
    h("div", {
      className: "sweep-toggle",
      attrs: { role: "group", "aria-label": "扫频参数" },
    }, [altitudeButton, ltanButton]),
    rangeLine,
    baselineLine,
    honestyLine,
    chartHost,
    detail,
    compareActionBar([copyMarkdown, download, resetFocus], status),
    tableHost,
    note,
  ]);
  const section = h("section", {
    className: "card card-span-6 reading sweep-preview",
    attrs: { id: "sweep-preview" },
  }, [
    h("h2", { text: "参数扫频预览（Go 预计算 · 方案 A）" }),
    details,
  ]);
  section.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || selectedIndex === null) return;
    if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLSelectElement) return;
    event.preventDefault();
    event.stopPropagation();
    selectPoint(null, false);
  });
  return section;
}

function sweepTable(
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

function syncSweepPointSelection(host: HTMLElement, selectedIndex: number | null, focusRow: boolean): void {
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
