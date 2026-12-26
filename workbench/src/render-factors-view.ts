import { h } from "./dom.ts";
import { FACTOR_FILTER_ALL, factorFilterCatalog, factorFilterDomains, factorFilterIsActive, factorHitCounter, filterFactors } from "./factor-filter.ts";
import { stateLine } from "./state-line.ts";
import { FACTOR_GROUPS, factorKeyFromHash, factorPanelId, factorTabId, factorView, isFactorKey, otherValueRows } from "./partition.ts";
import type { FactorKey } from "./partition.ts";
import { bindTradeInspect, clearTradeInspect, SWEEP_KICKER, sweepInspectFacts } from "./trade-inspect.ts";
import type { FactorFixture } from "./types.ts";
import { bindCopyButton } from "./clipboard.ts";
import { downloadFixtureFile } from "./download.ts";
import { formatFactorFilterSummaryMarkdown } from "./ui/factor-filter-summary.ts";
import { FACTORS_EXPORT_KIND_ALL, factorsExportCsvFilename, factorsExportMarkdownFilename, factorsExportRowFromFilterItem, formatFactorsExportCsv, formatFactorsExportMarkdown } from "./ui/factors-export.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import { parseFactorsViewState, replaceViewHash, serializeFactorsViewHash } from "./ui/view-hash.ts";
import { eclipsePartition, quantitySheet, revealFactorControl, temperaturePartition, unchangedPartition, wattPartition } from "./render-audit.ts";
import { AUXILIARY_INTRO, OTHER_INTRO, emptyPanel, failPanel, showPanel } from "./render-audit-shared.ts";

/**
 * 只改一项 #factors。只在打开因素对照时随 render-audit-views 懒块载入。
 * 只呈现已经发表的夹具。浏览器不求解。
 */

export function factorSection(request: (key: FactorKey) => void): {
  section: HTMLElement;
  fill: (key: FactorKey, fixture: FactorFixture) => void;
  fail: (key: FactorKey, message: string) => void;
} {
  const catalog = factorFilterCatalog();
  const groups: HTMLButtonElement[][] = [];
  const groupNodes: HTMLElement[] = [];
  const restored = parseFactorsViewState(location.hash);
  let filterDomain = restored.group;
  let filterKeyword = restored.q;
  let selectedKey: FactorKey | undefined;

  const visibleKeys = (): Set<string> => {
    return new Set(filterFactors(catalog, { domain: filterDomain, keyword: filterKeyword }).map((item) => item.key));
  };

  for (const group of FACTOR_GROUPS) {
    const groupTabs = group.keys.map((key) => {
      const view = factorView(key);
      const tab = h("button", { className: "factor-tab", text: view.label, attrs: { type: "button", role: "tab", id: factorTabId(view.key), "aria-controls": factorPanelId(view.key), "aria-selected": "false", tabindex: "-1" } });
      tab.dataset.factor = view.key;
      return tab;
    });
    groups.push(groupTabs);
    const tablist = h("div", { className: "factor-tabs", attrs: { role: "tablist", "aria-label": group.label } }, groupTabs);
    tablist.addEventListener("keydown", (event) => {
      const shown = visibleKeys();
      const visibleTabs = groupTabs.filter((tab) => {
        const key = tab.dataset.factor;
        return key !== undefined && shown.has(key) && !tab.hidden;
      });
      moveWithinGroup(event, visibleTabs, (key, tab) => {
        // 选中状态写在这一次按键里。随后的 hashchange 再写一次，并更新侧栏当前项。
        select(key);
        const next = serializeFactorsViewHash({ q: filterKeyword, group: filterDomain }, factorPanelId(key));
        if (location.hash !== next) location.hash = next;
        tab.focus();
      });
    });
    groupNodes.push(h("div", { className: "factor-group" }, [
      h("p", { className: "factor-group-label", text: group.label }),
      tablist,
    ]));
  }
  const tabs = groups.flat();
  const panels = FACTOR_GROUPS.flatMap((group) => group.keys.map((key) => emptyPanel(factorPanelId(key), factorTabId(key), "factor", key)));
  const waiting = stateLine("待读取", "还没有打开具体一项。点一个按钮后才读取已发表原文。", "pending");

  const counter = h("p", { className: "factor-filter-count", text: factorHitCounter(catalog.length), attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" } });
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
      filterDomain = domain;
      applyFilter();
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

  const persistFilterHash = (): void => {
    const id = hashRouteId(location.hash);
    if (!factorsHashWritable(id)) return;
    const route = id.startsWith("factor-") ? id : "factors";
    replaceViewHash(serializeFactorsViewHash({ q: filterKeyword, group: filterDomain }, route));
  };

  const applyFilter = (persist = true): void => {
    const shown = visibleKeys();
    const query = { domain: filterDomain, keyword: filterKeyword };
    for (const pill of pills) {
      pill.setAttribute("aria-pressed", pill.dataset.domain === filterDomain ? "true" : "false");
    }
    for (const [index] of FACTOR_GROUPS.entries()) {
      const groupTabs = groups[index] ?? [];
      let visibleInGroup = 0;
      for (const tab of groupTabs) {
        const key = tab.dataset.factor;
        const on = key !== undefined && shown.has(key);
        tab.hidden = !on;
        if (on) visibleInGroup += 1;
      }
      const node = groupNodes[index];
      if (node !== undefined) node.hidden = visibleInGroup === 0;
    }
    counter.textContent = factorHitCounter(shown.size);
    reset.hidden = !factorFilterIsActive(query);
    if (selectedKey !== undefined) select(selectedKey);
    else {
      for (const groupTabs of groups) {
        const firstVisible = groupTabs.find((tab) => !tab.hidden);
        for (const tab of groupTabs) tab.tabIndex = tab === firstVisible ? 0 : -1;
      }
    }
    if (persist) persistFilterHash();
  };

  const select = (key: FactorKey): void => {
    selectedKey = key;
    waiting.hidden = true;
    const shown = visibleKeys();
    for (const groupTabs of groups) {
      const selectedInGroup = groupTabs.some((tab) => tab.dataset.factor === key);
      const firstVisible = groupTabs.find((tab) => {
        const tabKey = tab.dataset.factor;
        return tabKey !== undefined && shown.has(tabKey) && !tab.hidden;
      });
      for (const tab of groupTabs) {
        const on = tab.dataset.factor === key;
        tab.setAttribute("aria-selected", on ? "true" : "false");
        if (on && !tab.hidden) tab.tabIndex = 0;
        else if (!selectedInGroup && tab === firstVisible) tab.tabIndex = 0;
        else tab.tabIndex = -1;
      }
    }
    showPanel(panels, "factor", key);
    request(key);
  };

  search.addEventListener("input", () => {
    filterKeyword = search.value;
    applyFilter();
  });
  search.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      event.preventDefault();
      const first = firstVisibleFactorTab(groups, visibleKeys());
      if (first === undefined) return;
      focusFactorTab(first);
      return;
    }
    if (event.key !== "Escape") return;
    if (search.value.length === 0 && filterKeyword.length === 0) return;
    event.preventDefault();
    event.stopPropagation();
    filterKeyword = "";
    search.value = "";
    applyFilter();
  });
  reset.addEventListener("click", () => {
    filterDomain = FACTOR_FILTER_ALL;
    filterKeyword = "";
    search.value = "";
    applyFilter();
    search.focus();
  });
  bindCopyButton(copySummary, copyStatus, () => {
    const hits = filterFactors(catalog, { domain: filterDomain, keyword: filterKeyword });
    return formatFactorFilterSummaryMarkdown({
      query: { domain: filterDomain, keyword: filterKeyword },
      hits,
    });
  }, "已复制当前筛选摘要");
  const currentExportInput = () => {
    const hits = filterFactors(catalog, { domain: filterDomain, keyword: filterKeyword }).map((item) =>
      factorsExportRowFromFilterItem(item),
    );
    return {
      query: { group: filterDomain, kind: FACTORS_EXPORT_KIND_ALL, keyword: filterKeyword },
      hits,
    };
  };
  downloadMarkdown.addEventListener("click", () => {
    const name = factorsExportMarkdownFilename();
    downloadFixtureFile(name, formatFactorsExportMarkdown(currentExportInput()), "text/markdown");
    copyStatus.textContent = `已下载 ${name}`;
    copyStatus.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = factorsExportCsvFilename();
    downloadFixtureFile(name, formatFactorsExportCsv(currentExportInput()), "text/csv");
    copyStatus.textContent = `已下载 ${name}`;
    copyStatus.classList.remove("mark-gap");
  });

  const fill = (key: FactorKey, fixture: FactorFixture): void => {
    const panel = panels.find((item) => item.dataset.factor === key);
    if (panel === undefined) return;
    const built = factorPanel(factorView(key).title, fixture);
    panel.replaceChildren(...built.childNodes);
    panel.dataset.loaded = "true";
    const tab = tabs.find((item) => item.dataset.factor === key);
    if (tab !== undefined) bindTradeInspect(tab, SWEEP_KICKER, sweepInspectFacts(fixture.compare));
  };

  const fail = (key: FactorKey, message: string): void => {
    failPanel(panels, "factor", key, message);
    const tab = tabs.find((item) => item.dataset.factor === key);
    if (tab !== undefined) clearTradeInspect(tab);
  };

  const restoreFilterFromHash = (hash: string): void => {
    const id = hashRouteId(hash);
    if (id !== "factors" && !id.startsWith("factor-")) return;
    const next = parseFactorsViewState(hash);
    if (next.group === filterDomain && next.q === filterKeyword && search.value === next.q) return;
    filterDomain = next.group;
    filterKeyword = next.q;
    search.value = next.q;
    applyFilter(false);
  };

  const showFromHash = (hash: string, scroll: boolean): void => {
    restoreFilterFromHash(hash);
    const key = factorKeyFromHash(hash);
    if (key === undefined) return;
    if (!visibleKeys().has(key)) {
      filterDomain = FACTOR_FILTER_ALL;
      filterKeyword = "";
      search.value = "";
      applyFilter();
    }
    select(key);
    if (!scroll) return;
    revealFactorControl(key);
  };

  for (const tab of tabs) {
    tab.addEventListener("click", () => {
      const key = tab.dataset.factor;
      if (!isFactorKey(key)) return;
      const next = serializeFactorsViewHash({ q: filterKeyword, group: filterDomain }, factorPanelId(key));
      if (location.hash === next) {
        select(key);
        return;
      }
      location.hash = next;
    });
  }

  window.addEventListener("hashchange", () => {
    showFromHash(location.hash, true);
  });

  const initial = factorKeyFromHash(location.hash);
  if (initial !== undefined) {
    applyFilter(false);
    select(initial);
  } else applyFilter(hashRouteId(location.hash) === "factors" || restored.q.length > 0 || restored.group !== FACTOR_FILTER_ALL);

  const section = h("section", { className: "card card-span-6", attrs: { id: "factors" } }, [
    h("h2", { text: "只改一项" }),
    filterBar,
    h("div", { className: "factor-groups" }, groupNodes),
    waiting,
    ...panels,
  ]);
  return { section, fill, fail };
}

function factorsHashWritable(id: string): boolean {
  return id === "compare" || id === "factors" || id === "cases" || id.startsWith("factor-") || id.startsWith("case-");
}

function firstVisibleFactorTab(
  groups: readonly (readonly HTMLButtonElement[])[],
  shown: ReadonlySet<string>,
): HTMLButtonElement | undefined {
  for (const groupTabs of groups) {
    for (const tab of groupTabs) {
      const key = tab.dataset.factor;
      if (key !== undefined && shown.has(key) && !tab.hidden) return tab;
    }
  }
  return undefined;
}

function focusFactorTab(tab: HTMLButtonElement): void {
  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const header = document.querySelector("header.top");
  const headerBottom = header instanceof HTMLElement ? header.getBoundingClientRect().bottom : 0;
  tab.style.scrollMarginTop = `${Math.ceil(headerBottom + 12)}px`;
  tab.scrollIntoView({ block: "nearest", inline: "nearest", behavior: reduce ? "auto" : "smooth" });
  tab.focus();
}

function moveWithinGroup(
  event: KeyboardEvent,
  groupTabs: readonly HTMLButtonElement[],
  choose: (key: FactorKey, tab: HTMLButtonElement) => void,
): void {
  const current = groupTabs.findIndex((tab) => tab.getAttribute("aria-selected") === "true");
  const last = groupTabs.length - 1;
  let next: number;
  if (event.key === "ArrowRight" || event.key === "ArrowDown") next = current < 0 ? 0 : (current + 1) % groupTabs.length;
  else if (event.key === "ArrowLeft" || event.key === "ArrowUp") next = current < 0 ? last : (current - 1 + groupTabs.length) % groupTabs.length;
  else if (event.key === "Home") next = 0;
  else if (event.key === "End") next = last;
  else return;
  event.preventDefault();
  const tab = groupTabs[next];
  const key = tab?.dataset.factor;
  if (tab === undefined || !isFactorKey(key)) return;
  choose(key, tab);
}

function factorPanel(title: string, fixture: FactorFixture): HTMLElement {
  const compare = fixture.compare;
  const changed = compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ");
  return h("article", { className: "factor-panel" }, [
    h("h3", { text: title }),
    h("p", {
      text: `初态是 ${compare.derivedBase || "缺失"}，授权参数 ${compare.derivedFactor || "缺失"} 的取值来自 ${compare.derivedOther || "缺失"}。派生来源 ${compare.derivedSource || "缺失"}。`,
    }),
    wattPartition(compare, "h4"),
    eclipsePartition(compare, "h4"),
    temperaturePartition(compare, "h4"),
    unchangedPartition(compare, "h4"),
    quantitySheet("其他对照量", OTHER_INTRO, otherValueRows(compare.rows), compare, "h4"),
    quantitySheet("辅助输出", AUXILIARY_INTRO, compare.auxiliary, compare, "h4"),
    h("details", {}, [
      h("summary", { text: "这一对照的命令行原文" }),
      h("dl", { className: "meta" }, [
        h("dt", { text: "scheme_a.id" }),
        h("dd", { text: compare.schemeA.id }),
        h("dt", { text: "scheme_b.id" }),
        h("dd", { text: compare.schemeB.id }),
        h("dt", { text: "difference_class" }),
        h("dd", { text: compare.differenceClass }),
        h("dt", { text: "single_factor" }),
        h("dd", { text: compare.singleFactor }),
        h("dt", { text: "changed_inputs" }),
        h("dd", { text: changed }),
        h("dt", { text: "shared_sample_times" }),
        h("dd", { text: compare.sharedSampleTimes }),
      ]),
      h("pre", { text: fixture.cli_text }),
    ]),
  ]);
}
