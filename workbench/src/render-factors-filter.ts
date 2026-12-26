import { h } from "./dom.ts";
import { FACTOR_FILTER_ALL, factorFilterDomains, factorFilterIsActive, factorHitCounter } from "./factor-filter.ts";
import { FACTOR_GROUPS } from "./partition.ts";
import type { FactorKey } from "./partition.ts";

/** 只改一项筛选条与可见性。只暂时收起按钮，不删减授权因素。 */

export function buildFactorFilterBar(catalogLength: number, filterKeyword: string, onDomain: (domain: string) => void): {
  filterBar: HTMLElement;
  search: HTMLInputElement;
  reset: HTMLButtonElement;
  copySummary: HTMLButtonElement;
  downloadMarkdown: HTMLButtonElement;
  downloadCsv: HTMLButtonElement;
  copyStatus: HTMLParagraphElement;
  counter: HTMLParagraphElement;
  pills: HTMLButtonElement[];
} {
  const counter = h("p", { className: "factor-filter-count", text: factorHitCounter(catalogLength), attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" } });
  const search = h("input", { className: "factor-filter-search", attrs: { type: "search", id: "factor-filter-search", placeholder: "检索因素名、编号或说明", "aria-label": "检索单因素", autocomplete: "off" } });
  search.value = filterKeyword;
  const reset = h("button", { className: "ghost", text: "清空筛选", attrs: { type: "button", id: "factor-filter-reset", "aria-label": "清空筛选" } });
  reset.hidden = true;
  const copySummary = h("button", { className: "ghost", text: "复制当前筛选摘要", attrs: { type: "button", id: "factor-filter-copy-summary", "aria-label": "复制当前筛选摘要" } });
  const downloadMarkdown = h("button", { className: "ghost", text: "下载 Markdown", attrs: { type: "button", id: "factor-filter-download-markdown", "aria-label": "下载当前筛选 Markdown 工程表" } });
  const downloadCsv = h("button", { className: "ghost", text: "下载 CSV", attrs: { type: "button", id: "factor-filter-download-csv", "aria-label": "下载当前筛选 CSV 工程表" } });
  const copyStatus = h("p", { className: "factor-filter-status", attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" } });
  const pills = factorFilterDomains().map((domain) => {
    const pill = h("button", { className: "factor-filter-pill", text: domain, attrs: { type: "button", "aria-pressed": domain === FACTOR_FILTER_ALL ? "true" : "false", "aria-label": `按领域筛选：${domain}` } });
    pill.dataset.domain = domain;
    pill.addEventListener("click", () => {
      onDomain(domain);
    });
    return pill;
  });
  const filterBar = h("div", { className: "factor-filter" }, [
    h("div", { className: "factor-filter-pills", attrs: { role: "group", "aria-label": "按领域筛选" } }, pills),
    search,
    counter,
    reset,
    copySummary,
    downloadMarkdown,
    downloadCsv,
    copyStatus,
  ]);
  return { filterBar, search, reset, copySummary, downloadMarkdown, downloadCsv, copyStatus, counter, pills };
}

export function applyFactorFilterVisibility(opts: {
  groups: HTMLButtonElement[][];
  groupNodes: HTMLElement[];
  pills: HTMLButtonElement[];
  counter: HTMLElement;
  reset: HTMLButtonElement;
  shown: ReadonlySet<string>;
  filterDomain: string;
  query: { domain: string; keyword: string };
  selectedKey: FactorKey | undefined;
  select: (key: FactorKey) => void;
}): void {
  for (const pill of opts.pills) {
    pill.setAttribute("aria-pressed", pill.dataset.domain === opts.filterDomain ? "true" : "false");
  }
  for (const [index] of FACTOR_GROUPS.entries()) {
    const groupTabs = opts.groups[index] ?? [];
    let visibleInGroup = 0;
    for (const tab of groupTabs) {
      const key = tab.dataset.factor;
      const on = key !== undefined && opts.shown.has(key);
      tab.hidden = !on;
      if (on) visibleInGroup += 1;
    }
    const node = opts.groupNodes[index];
    if (node !== undefined) node.hidden = visibleInGroup === 0;
  }
  opts.counter.textContent = factorHitCounter(opts.shown.size);
  opts.reset.hidden = !factorFilterIsActive(opts.query);
  if (opts.selectedKey !== undefined) opts.select(opts.selectedKey);
  else {
    for (const groupTabs of opts.groups) {
      const firstVisible = groupTabs.find((tab) => !tab.hidden);
      for (const tab of groupTabs) tab.tabIndex = tab === firstVisible ? 0 : -1;
    }
  }
}
