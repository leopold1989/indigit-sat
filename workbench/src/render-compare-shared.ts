/**
 * `#compare` 子面板共用的状态行、导出绑定、已发表数字格与选中态同步。
 * 只装配 DOM，不求解，不改写已发表原文。
 */

import { downloadFixtureFile } from "./download.ts";
import { h } from "./dom.ts";
import { publishedCell } from "./published.ts";

const LIVE_STATUS_ATTRS = { role: "status", "aria-live": "polite", "aria-atomic": "true" } as const;

export function liveStatus(className = "compare-brief-status"): HTMLElement {
  return h("p", { className, attrs: { ...LIVE_STATUS_ATTRS } });
}

export function briefButton(text: string, id: string, ariaLabel = text): HTMLButtonElement {
  return h("button", {
    text,
    attrs: { type: "button", id, "aria-label": ariaLabel },
  });
}

export function formatPublishedHonestyLine(honesty: {
  output_marking: string;
  scientific_status: string;
  sat_req_007: string;
  stage_f: string;
}): string {
  return `output_marking: ${honesty.output_marking} · scientific_status: ${honesty.scientific_status} · SAT-REQ-007: ${honesty.sat_req_007} · Stage F: ${honesty.stage_f}`;
}

export function publishedNumSpan(shown: string): HTMLElement {
  return h("span", {
    className: shown === "missing" ? "num mark-gap" : "num",
    text: shown,
  });
}

export function publishedNumCell(value: string): HTMLElement {
  return h("td", {}, [publishedNumSpan(publishedCell(value))]);
}

/** 差值表单元格。缺值写成「缺失」并加上 mark-gap，不改写成 0。 */
export function labeledGapCell(value: string, label: string, missingToken: string): HTMLElement {
  return h("td", {
    className: value === missingToken ? "mark-gap" : undefined,
    text: value,
    attrs: { "data-label": label },
  });
}

export function compareActionBar(buttons: HTMLElement[], status: HTMLElement): HTMLElement {
  return h("div", { className: "compare-brief" }, [
    h("div", { className: "compare-brief-actions" }, buttons),
    status,
  ]);
}

export function bindDownload(
  button: HTMLElement,
  status: HTMLElement,
  filename: string | (() => string),
  readBody: () => string,
  mediaType: "text/markdown" | "text/csv",
): void {
  button.addEventListener("click", () => {
    const name = typeof filename === "function" ? filename() : filename;
    downloadFixtureFile(name, readBody(), mediaType);
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
}

/** 行或列选中后同步 tabindex、aria-selected 与可选焦点。不改数字。 */
export function syncIndexedSelection(
  nodes: readonly HTMLElement[],
  isSelected: (node: HTMLElement, index: number) => boolean,
  options: { idleIndex?: number; focusSelected?: boolean } = {},
): void {
  const idleIndex = options.idleIndex;
  const focusSelected = options.focusSelected === true;
  for (const [index, node] of nodes.entries()) {
    const selected = isSelected(node, index);
    const tabbable = selected || (idleIndex !== undefined && index === idleIndex);
    node.tabIndex = tabbable ? 0 : -1;
    node.setAttribute("aria-selected", selected ? "true" : "false");
    if (selected && focusSelected) node.focus();
  }
}
