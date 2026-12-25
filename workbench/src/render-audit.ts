import { h } from "./dom.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import {
  FACTOR_FILTER_ALL,
  factorFilterCatalog,
  factorFilterDomains,
  factorFilterIsActive,
  factorHitCounter,
  filterFactors,
} from "./factor-filter.ts";
import { stateLine } from "./state-line.ts";
import { differenceColumnLabel, displayCliNumber, quantityLabel, schemeSideLabel, verdictLabel } from "./labels.ts";
import {
  CASE_VIEWS,
  caseKeyFromHash,
  casePanelId,
  caseTabId,
  caseView,
  differenceText,
  FACTOR_GROUPS,
  factorKeyFromHash,
  factorPanelId,
  factorTabId,
  factorView,
  isCaseKey,
  isFactorKey,
  isListedUnchanged,
  listedUnchanged,
  otherValueRows,
  temperatureLedgerRows,
  unchangedNames,
  wattLedgerRows,
} from "./partition.ts";
import type { CaseKey, FactorKey } from "./partition.ts";
import { bindTradeInspect, clearTradeInspect, READING_KICKER, refinementInspectFacts, SWEEP_KICKER, sweepInspectFacts, visibleRowInspectFacts, readingInspectFacts } from "./trade-inspect.ts";
import type { CaseFactorLine, CaseFixture, CompareCell, CompareRow, EclipseEnergyRow, FactorFixture, LedgerRow, ParsedCompare } from "./types.ts";
import { bindCopyButton } from "./clipboard.ts";
import { downloadFixtureFile } from "./download.ts";
import {
  casesExportCsvFilename,
  casesExportMarkdownFilename,
  formatCasesExportCsv,
  formatCasesExportMarkdown,
} from "./ui/cases-export.ts";
import { formatFactorFilterSummaryMarkdown } from "./ui/factor-filter-summary.ts";
import {
  FACTORS_EXPORT_KIND_ALL,
  factorsExportCsvFilename,
  factorsExportMarkdownFilename,
  factorsExportRowFromFilterItem,
  formatFactorsExportCsv,
  formatFactorsExportMarkdown,
} from "./ui/factors-export.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import {
  parseFactorsViewState,
  replaceViewHash,
  serializeFactorsViewHash,
} from "./ui/view-hash.ts";

const UNCHANGED_EMPTY = "这一对照的命令行没有列出 unchanged_quantities。没有被点名的差值仍显示命令行原文；原文为 0 也不在这里改写成不变。";
const OTHER_INTRO = "命令行 value 段里除温度包络以外的行。温度在上面的分区。列入 unchanged_quantities 的差值写成不变。";
const AUXILIARY_INTRO = "命令行 auxiliary 段。辅助输出不加入账本合计。列入 unchanged_quantities 的差值写成不变。";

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

export function quantitySheet(title: string, caption: string, rows: CompareRow[], compare: ParsedCompare, headingTag: "h2" | "h4"): HTMLElement {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  return h("div", { className: "sheet" }, [
    h(headingTag, { text: title }),
    tableScroll(`${title}对照表，可横向滚动`, [
      h("table", { className: "compact-table" }, [
        h("caption", { text: caption }),
        h("thead", {}, [
          h("tr", {}, [
            h("th", { text: "量", attrs: { scope: "col" } }),
            h("th", { text: "单位", attrs: { scope: "col" } }),
            h("th", { text: "标记", attrs: { scope: "col" } }),
            h("th", { text: sideA, attrs: { scope: "col" } }),
            h("th", { text: sideB, attrs: { scope: "col" } }),
            h("th", { text: differenceLabel, attrs: { scope: "col" } }),
          ]),
        ]),
        h(
          "tbody",
          {},
          rows.map((row) => quantitySheetRow(compare, row, sideA, sideB, differenceLabel, unchanged)),
        ),
      ]),
    ]),
  ]);
}

export function ledgerCard(compare: ParsedCompare): HTMLElement {
  return wattPartition(compare, "h2", "ledger");
}

export function supportingCards(compare: ParsedCompare): HTMLElement[] {
  return [
    unchangedPartition(compare, "h2", "unchanged"),
    h("section", { className: "card card-span-6", attrs: { id: "domains" } }, [
      h("h2", { text: "适用域" }),
      domainTable(compare),
    ]),
    h("section", { className: "card card-span-6", attrs: { id: "refinement" } }, [
      h("h2", { text: "一轨采样与时间细化" }),
      h("p", {
        text: `共享采样时刻是 ${compare.sharedSampleTimes}。样本公式 ${compare.samplePsiFormula}。发表样本 ${compare.samplesPerOrbit}，细化样本 ${compare.refinementSamples}，标记 ${compare.refinementMarking}。`,
      }),
      h("p", { className: "hash", text: `样本时刻 ${compare.sampleTimesSha256}` }),
      refinementTable(compare),
    ]),
  ];
}

export function eclipseEnergyTable(compare: ParsedCompare): HTMLElement {
  return eclipseTable(compare);
}

export function temperatureEnvelopeTable(compare: ParsedCompare): HTMLElement {
  const rows = temperatureLedgerRows(compare.ledger);
  if (rows.length === 0) return h("p", { text: "命令行 ledger 没有温度包络。" });
  return ledgerTable(compare, rows);
}

/** 把选中按钮所在分组留在粘性顶栏下面。不滚动面板本身，避免按钮被顶出视口。 */
export function revealFactorControl(key: FactorKey): void {
  const tab = document.getElementById(factorTabId(key));
  if (!(tab instanceof HTMLElement)) return;
  const header = document.querySelector("header.top");
  const headerBottom = header instanceof HTMLElement ? header.getBoundingClientRect().bottom : 0;
  const group = tab.closest(".factor-group");
  const target = group instanceof HTMLElement ? group : tab;
  target.style.scrollMarginTop = `${Math.ceil(headerBottom + 12)}px`;
  target.scrollIntoView({ block: "start", inline: "nearest" });
}

/** 把工况一节的标题留在粘性顶栏下面，避免只露出按钮。 */
export function revealCaseControl(key: CaseKey): void {
  const tab = document.getElementById(caseTabId(key));
  const section = document.getElementById("cases");
  if (!(tab instanceof HTMLElement) || !(section instanceof HTMLElement)) return;
  const header = document.querySelector("header.top");
  const headerBottom = header instanceof HTMLElement ? header.getBoundingClientRect().bottom : 0;
  section.style.scrollMarginTop = `${Math.ceil(headerBottom + 12)}px`;
  section.scrollIntoView({ block: "start", inline: "nearest" });
}

export function caseSection(request: (key: CaseKey) => void): {
  section: HTMLElement;
  fill: (key: CaseKey, fixture: CaseFixture) => void;
  fail: (key: CaseKey, message: string) => void;
} {
  const tabs = CASE_VIEWS.map((view) => {
    const tab = h("button", {
      className: "factor-tab",
      text: view.label,
      attrs: {
        type: "button",
        role: "tab",
        id: caseTabId(view.key),
        "aria-controls": casePanelId(view.key),
        "aria-selected": "false",
        tabindex: "-1",
      },
    });
    tab.dataset.case = view.key;
    return tab;
  });
  const tablist = h("div", { className: "factor-tabs", attrs: { role: "tablist", "aria-label": "命名工况" } }, tabs);
  tablist.addEventListener("keydown", (event) => {
    moveWithinCases(event, tabs, (key, tab) => {
      // 选中状态写在这一次按键里。随后的 hashchange 再写一次，并更新侧栏当前项。
      select(key);
      const next = `#${casePanelId(key)}`;
      if (location.hash !== next) location.hash = next;
      tab.focus();
    });
  });
  const panels = CASE_VIEWS.map((view) => emptyPanel(casePanelId(view.key), caseTabId(view.key), "case", view.key));
  const waiting = stateLine("待读取", "还没有打开具体一项。点一个按钮后才读取已发表原文。", "pending");
  const loadedCases: Partial<Record<CaseKey, ParsedCompare>> = {};
  const exportInput = (): Record<string, ParsedCompare | undefined> => ({
    hottest: loadedCases.hottest,
    coldest: loadedCases.coldest,
    unpowered: loadedCases.unpowered,
  });
  const requestAllCases = (): void => {
    for (const view of CASE_VIEWS) request(view.key);
  };

  const select = (key: CaseKey): void => {
    waiting.hidden = true;
    for (const tab of tabs) {
      const on = tab.dataset.case === key;
      tab.setAttribute("aria-selected", on ? "true" : "false");
      tab.tabIndex = on ? 0 : -1;
    }
    showPanel(panels, "case", key);
    requestAllCases();
  };

  const fill = (key: CaseKey, fixture: CaseFixture): void => {
    loadedCases[key] = fixture.compare;
    const panel = panels.find((item) => item.dataset.case === key);
    if (panel === undefined) return;
    const built = casePanel(caseView(key).title, fixture);
    panel.replaceChildren(...built.childNodes);
    panel.dataset.loaded = "true";
    const tab = tabs.find((item) => item.dataset.case === key);
    if (tab !== undefined) bindTradeInspect(tab, SWEEP_KICKER, sweepInspectFacts(fixture.compare));
  };

  const fail = (key: CaseKey, message: string): void => {
    delete loadedCases[key];
    failPanel(panels, "case", key, message);
    const tab = tabs.find((item) => item.dataset.case === key);
    if (tab !== undefined) clearTradeInspect(tab);
  };

  const showFromHash = (hash: string, scroll: boolean): void => {
    if (hashRouteId(hash) === "cases") requestAllCases();
    const key = caseKeyFromHash(hash);
    if (key === undefined) return;
    select(key);
    if (!scroll) return;
    revealCaseControl(key);
  };

  for (const tab of tabs) {
    tab.addEventListener("click", () => {
      const key = tab.dataset.case;
      if (!isCaseKey(key)) return;
      const next = `#${casePanelId(key)}`;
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

  const initial = caseKeyFromHash(location.hash);
  if (hashRouteId(location.hash) === "cases") requestAllCases();
  if (initial !== undefined) select(initial);
  else {
    const first = tabs[0];
    if (first) first.tabIndex = 0;
  }

  const section = h("section", { className: "card card-span-6", attrs: { id: "cases" } }, [
    h("h2", { text: "工况" }),
    casesExportBar(exportInput, requestAllCases),
    tablist,
    waiting,
    ...panels,
  ]);
  return { section, fill, fail };
}

function casesExportBar(
  readPublished: () => Record<string, ParsedCompare | undefined>,
  requestAllCases: () => void,
): HTMLElement {
  const copySummary = h("button", {
    className: "ghost",
    text: "复制摘要 Markdown",
    attrs: { type: "button", id: "cases-copy-markdown", "aria-label": "复制命名工况摘要 Markdown" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "cases-download-markdown", "aria-label": "下载命名工况 Markdown 摘要" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "cases-download-csv", "aria-label": "下载命名工况 CSV 摘要" },
  });
  const status = h("p", {
    className: "cases-export-status summary-export-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  const published = (): Record<string, ParsedCompare | undefined> => {
    requestAllCases();
    return readPublished();
  };
  bindCopyButton(copySummary, status, () => formatCasesExportMarkdown(published()), "已复制摘要 Markdown");
  downloadMarkdown.addEventListener("click", () => {
    const name = casesExportMarkdownFilename();
    downloadFixtureFile(name, formatCasesExportMarkdown(published()), "text/markdown");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  downloadCsv.addEventListener("click", () => {
    const name = casesExportCsvFilename();
    downloadFixtureFile(name, formatCasesExportCsv(published()), "text/csv");
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
  return h("div", { className: "cases-export summary-export" }, [
    h("div", { className: "cases-export-actions summary-export-actions", attrs: { role: "group", "aria-label": "命名工况只读摘要导出" } }, [
      copySummary,
      downloadMarkdown,
      downloadCsv,
    ]),
    status,
  ]);
}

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
      const tab = h("button", {
        className: "factor-tab",
        text: view.label,
        attrs: {
          type: "button",
          role: "tab",
          id: factorTabId(view.key),
          "aria-controls": factorPanelId(view.key),
          "aria-selected": "false",
          tabindex: "-1",
        },
      });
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

  const counter = h("p", {
    className: "factor-filter-count",
    text: factorHitCounter(catalog.length),
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  const search = h("input", {
    className: "factor-filter-search",
    attrs: {
      type: "search",
      id: "factor-filter-search",
      placeholder: "检索因素名、编号或说明",
      "aria-label": "检索单因素",
      autocomplete: "off",
    },
  });
  search.value = filterKeyword;
  const reset = h("button", {
    className: "ghost",
    text: "清空筛选",
    attrs: { type: "button", id: "factor-filter-reset", "aria-label": "清空筛选" },
  });
  reset.hidden = true;
  const copySummary = h("button", {
    className: "ghost",
    text: "复制当前筛选摘要",
    attrs: { type: "button", id: "factor-filter-copy-summary", "aria-label": "复制当前筛选摘要" },
  });
  const downloadMarkdown = h("button", {
    className: "ghost",
    text: "下载 Markdown",
    attrs: { type: "button", id: "factor-filter-download-markdown", "aria-label": "下载当前筛选 Markdown 工程表" },
  });
  const downloadCsv = h("button", {
    className: "ghost",
    text: "下载 CSV",
    attrs: { type: "button", id: "factor-filter-download-csv", "aria-label": "下载当前筛选 CSV 工程表" },
  });
  const copyStatus = h("p", {
    className: "factor-filter-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  const pills = factorFilterDomains().map((domain) => {
    const pill = h("button", {
      className: "factor-filter-pill",
      text: domain,
      attrs: {
        type: "button",
        "aria-pressed": domain === FACTOR_FILTER_ALL ? "true" : "false",
        "aria-label": `按领域筛选：${domain}`,
      },
    });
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

function emptyPanel(id: string, labelledBy: string, datasetKey: "case" | "factor", datasetValue: string): HTMLElement {
  const panel = h("article", { className: "factor-panel" });
  panel.id = id;
  panel.dataset[datasetKey] = datasetValue;
  panel.setAttribute("role", "tabpanel");
  panel.setAttribute("aria-labelledby", labelledBy);
  panel.tabIndex = 0;
  panel.hidden = true;
  panel.append(stateLine("待读取", "打开这一项时才读取已发表原文。", "pending"));
  return panel;
}

function showPanel(panels: readonly HTMLElement[], datasetKey: "case" | "factor", key: string): void {
  for (const panel of panels) {
    const on = panel.dataset[datasetKey] === key;
    panel.hidden = !on;
    if (on && panel.dataset.loaded !== "true") {
      panel.replaceChildren(stateLine("正在读取", "正在读取这一份夹具…", "loading"));
    }
  }
}

function failPanel(panels: readonly HTMLElement[], datasetKey: "case" | "factor", key: string, message: string): void {
  const panel = panels.find((item) => item.dataset[datasetKey] === key);
  if (panel === undefined) return;
  delete panel.dataset.loaded;
  panel.replaceChildren(
    stateLine("读取失败", message, "error"),
    h("p", { className: "card-note", text: "这一份夹具没有载入，没有写出替代内容。" }),
  );
}

function moveWithinCases(
  event: KeyboardEvent,
  tabs: readonly HTMLButtonElement[],
  choose: (key: CaseKey, tab: HTMLButtonElement) => void,
): void {
  const current = tabs.findIndex((tab) => tab.getAttribute("aria-selected") === "true");
  const last = tabs.length - 1;
  let next: number;
  if (event.key === "ArrowRight" || event.key === "ArrowDown") next = current < 0 ? 0 : (current + 1) % tabs.length;
  else if (event.key === "ArrowLeft" || event.key === "ArrowUp") next = current < 0 ? last : (current - 1 + tabs.length) % tabs.length;
  else if (event.key === "Home") next = 0;
  else if (event.key === "End") next = last;
  else return;
  event.preventDefault();
  const tab = tabs[next];
  const key = tab?.dataset.case;
  if (tab === undefined || !isCaseKey(key)) return;
  choose(key, tab);
}

function casePanel(title: string, fixture: CaseFixture): HTMLElement {
  const compare = fixture.compare;
  const changed = compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ");
  return h("article", { className: "factor-panel" }, [
    h("h3", { text: title }),
    h("p", {
      text: `初态 ${compare.caseBase || "缺失"} 是 ${compare.schemeA.id || "缺失"}。套用后是 ${compare.schemeB.id || "缺失"}。假定值来自下面的 case_factors，来源保持 assumed。温度、发电和地影能量是命令行原文。`,
    }),
    h("p", { text: caseNote(compare) }),
    caseFactorTable(compare.caseFactors),
    wattPartition(compare, "h4"),
    eclipsePartition(compare, "h4"),
    temperaturePartition(compare, "h4"),
    unchangedPartition(compare, "h4"),
    quantitySheet("其他对照量", OTHER_INTRO, otherValueRows(compare.rows), compare, "h4"),
    quantitySheet("辅助输出", AUXILIARY_INTRO, compare.auxiliary, compare, "h4"),
    h("details", {}, [
      h("summary", { text: "这一工况的命令行原文" }),
      h("dl", { className: "meta" }, [
        h("dt", { text: "analysis_case" }),
        h("dd", { text: compare.analysisCase || "缺失" }),
        h("dt", { text: "difference_class" }),
        h("dd", { text: compare.differenceClass }),
        h("dt", { text: "single_factor" }),
        h("dd", { text: compare.singleFactor }),
        h("dt", { text: "changed_inputs" }),
        h("dd", { text: changed }),
      ]),
      h("pre", { text: fixture.cli_text }),
    ]),
  ]);
}

function caseNote(compare: ParsedCompare): string {
  const note = compare.notes.find((item) => item.startsWith("命名工况"));
  return note ?? "工况说明缺失";
}

function caseFactorTable(factors: readonly CaseFactorLine[]): HTMLElement {
  return tableScroll("工况因素表，可横向滚动", [
    h("table", { className: "compact-table case-factor-table" }, [
      h("caption", { text: "命令行 case_factors。浏览器不把这些假定值写进方案。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "因素", attrs: { scope: "col" } }),
          h("th", { text: "路径", attrs: { scope: "col" } }),
          h("th", { text: "假定值", attrs: { scope: "col" } }),
          h("th", { text: "单位", attrs: { scope: "col" } }),
          h("th", { text: "来源", attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        factors.map((factor) =>
          h("tr", {}, [
            h("th", { text: factor.factor, attrs: { scope: "row" } }),
            h("td", { text: factor.path }),
            h("td", { className: "num", text: factor.value }),
            h("td", { text: factor.unit }),
            h("td", { text: factor.source }),
          ]),
        ),
      ),
    ]),
  ]);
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

function wattPartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  const rows = wattLedgerRows(compare.ledger);
  const body: Node[] = [];
  if (rows.length === 0) body.push(h("p", { text: "命令行 ledger 没有单位为 W 的行。" }));
  else body.push(ledgerTable(compare, rows));
  return partition(headingTag, "瓦特账本", id, body);
}

function eclipsePartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  return partition(headingTag, "地影能量", id, [
    h("div", { className: "verdict-grid" }, [
      verdictCard(schemeSideLabel(compare.differenceClass, "a"), compare.eclipseVerdictA),
      verdictCard(schemeSideLabel(compare.differenceClass, "b"), compare.eclipseVerdictB),
    ]),
    eclipseTable(compare),
  ]);
}

function temperaturePartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  const rows = temperatureLedgerRows(compare.ledger);
  const body: Node[] = [];
  if (rows.length === 0) body.push(h("p", { text: "命令行 ledger 没有温度包络。" }));
  else body.push(ledgerTable(compare, rows));
  return partition(headingTag, "温度包络", id, body);
}

function unchangedPartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  const listed = listedUnchanged(compare);
  if (listed.length === 0) {
    return partition(headingTag, "不变的量", id, [h("p", { text: UNCHANGED_EMPTY })]);
  }
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  return partition(headingTag, "不变的量", id, [
    tableScroll("不变的量表，可横向滚动", [
      h("table", { className: "compact-table" }, [
        h("caption", { text: "unchanged_quantities。对照列写成不变。" }),
        h("thead", {}, [
          h("tr", {}, [
            h("th", { text: "量", attrs: { scope: "col" } }),
            h("th", { text: "单位", attrs: { scope: "col" } }),
            h("th", { text: "标记", attrs: { scope: "col" } }),
            h("th", { text: sideA, attrs: { scope: "col" } }),
            h("th", { text: sideB, attrs: { scope: "col" } }),
            h("th", { text: "对照", attrs: { scope: "col" } }),
          ]),
        ]),
        h(
          "tbody",
          {},
          listed.map((item) => unchangedRow(compare, item, sideA, sideB)),
        ),
      ]),
    ]),
  ]);
}

function partition(headingTag: "h2" | "h4", title: string, id: string | undefined, body: Node[]): HTMLElement {
  const heading = h(headingTag, { text: title });
  if (id === undefined) return h("div", { className: "sheet partition" }, [heading, ...body]);
  return h("section", { className: "card card-span-6", attrs: { id } }, [heading, ...body]);
}

function verdictCard(side: string, verdict: string): HTMLElement {
  return h("article", { className: "verdict-card" }, [
    h("p", { className: "verdict-side", text: `${side} · eclipse_verdict` }),
    h("p", { className: "num", text: verdictLabel(verdict) }),
  ]);
}

function domainTable(compare: ParsedCompare): HTMLElement {
  return tableScroll("适用域表，可横向滚动", [
    h("table", {}, [
      h("caption", { text: "参与模型及其适用域。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "模型", attrs: { scope: "col" } }),
          h("th", { text: "适用域", attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        compare.domains.map((line) =>
          h("tr", {}, [
            h("th", { text: line.model, attrs: { scope: "row" } }),
            h("td", { className: "domain-text", text: line.text }),
          ]),
        ),
      ),
    ]),
  ]);
}

function ledgerTable(compare: ParsedCompare, rows: LedgerRow[]): HTMLElement {
  return annotatedTable(compare, rows, "单位和所有者来自命令行。角色与符号留在命令行原文里。列入 unchanged_quantities 的差值写成不变。");
}

function eclipseTable(compare: ParsedCompare): HTMLElement {
  return annotatedTable(compare, compare.eclipseEnergy, "地影能量来自命令行 eclipse_energy，单位 J，契约名 eclipse_joule。符号是 not_in_power_total。列入 unchanged_quantities 的差值写成不变。");
}

function annotatedTable(compare: ParsedCompare, rows: Array<LedgerRow | EclipseEnergyRow>, caption: string): HTMLElement {
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  return tableScroll("对照账本表，可横向滚动", [
    h("table", { className: "compact-table" }, [
      h("caption", { text: caption }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "项", attrs: { scope: "col" } }),
          h("th", { text: sideA, attrs: { scope: "col" } }),
          h("th", { text: sideB, attrs: { scope: "col" } }),
          h("th", { text: differenceLabel, attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        rows.map((row) => annotatedLine(compare, row)),
      ),
    ]),
  ]);
}

function annotatedLine(compare: ParsedCompare, row: LedgerRow | EclipseEnergyRow): HTMLTableRowElement {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  const line = h("tr", {}, [
    h("th", { className: "ledger-name", attrs: { scope: "row" } }, [
      h("span", { className: "ledger-title", text: quantityLabel(row.name) }),
      h("span", { className: "ledger-meta", text: `${row.unit} · 所有者 ${row.owner}` }),
    ]),
    numberCell(row.schemeA, compare.scientificStatus, row.marking, sideA),
    numberCell(row.schemeB, compare.scientificStatus, row.marking, sideB),
    presentedDifferenceCell(row.name, row.difference, compare.scientificStatus, row.marking, unchanged, differenceLabel),
  ]);
  bindTradeInspect(line, READING_KICKER, visibleRowInspectFacts(compare, row, true));
  return line;
}

function quantitySheetRow(
  compare: ParsedCompare,
  row: CompareRow,
  sideA: string,
  sideB: string,
  differenceLabel: string,
  unchanged: readonly string[],
): HTMLTableRowElement {
  const line = h("tr", {}, [
    h("th", { className: "ledger-name", text: quantityLabel(row.name), attrs: { scope: "row" } }),
    textCell(row.unit, "单位"),
    textCell(row.marking, "标记"),
    numberCell(row.schemeA, compare.scientificStatus, row.marking, sideA),
    numberCell(row.schemeB, compare.scientificStatus, row.marking, sideB),
    presentedDifferenceCell(row.name, row.difference, compare.scientificStatus, row.marking, unchanged, differenceLabel),
  ]);
  bindTradeInspect(line, READING_KICKER, visibleRowInspectFacts(compare, row, true));
  return line;
}

function unchangedRow(
  compare: ParsedCompare,
  item: { name: string; label: string; unit: string; marking: string; schemeA: CompareCell; schemeB: CompareCell; differenceRaw: string },
  sideA: string,
  sideB: string,
): HTMLTableRowElement {
  const difference: CompareCell = { raw: item.differenceRaw, present: item.differenceRaw !== "missing" };
  const line = h("tr", {}, [
    h("th", { className: "ledger-name", text: item.label, attrs: { scope: "row" } }),
    textCell(item.unit, "单位"),
    textCell(item.marking, "标记"),
    numberCell(item.schemeA, compare.scientificStatus, item.marking, sideA),
    numberCell(item.schemeB, compare.scientificStatus, item.marking, sideB),
    presentedDifferenceCell(item.name, difference, compare.scientificStatus, item.marking, [item.name], "对照"),
  ]);
  bindTradeInspect(line, READING_KICKER, readingInspectFacts({
    sideA,
    sideB,
    differenceLabel: "对照",
    schemeA: item.schemeA,
    schemeB: item.schemeB,
    difference,
    unit: item.unit,
    shownA: displayCliNumber(item.schemeA.raw, item.schemeA.present),
    shownB: displayCliNumber(item.schemeB.raw, item.schemeB.present),
    shownDifference: "不变",
    ownerVisible: true,
  }));
  return line;
}

function refinementTable(compare: ParsedCompare): HTMLElement {
  return tableScroll("一轨采样与时间细化表，可横向滚动", [
    h("table", {}, [
      h("caption", { text: "同一方案在两个样本数下的绝对差。浏览器不比较这两个数。" }),
      h("thead", {}, [
        h("tr", {}, [
          h("th", { text: "量", attrs: { scope: "col" } }),
          h("th", { text: "单位", attrs: { scope: "col" } }),
          h("th", { text: "方案", attrs: { scope: "col" } }),
          h("th", { text: "粗样本", attrs: { scope: "col" } }),
          h("th", { text: "细样本", attrs: { scope: "col" } }),
          h("th", { text: "粗", attrs: { scope: "col" } }),
          h("th", { text: "细", attrs: { scope: "col" } }),
          h("th", { text: "绝对差", attrs: { scope: "col" } }),
        ]),
      ]),
      h(
        "tbody",
        {},
        compare.refinement.map((row) => {
          const line = h("tr", {}, [
            h("th", { text: quantityLabel(row.name), attrs: { scope: "row" } }),
            h("td", { text: row.unit }),
            h("td", { text: row.scheme }),
            h("td", { text: row.baseSamples }),
            h("td", { text: row.fineSamples }),
            numberCell(row.base, compare.scientificStatus, compare.refinementMarking),
            numberCell(row.fine, compare.scientificStatus, compare.refinementMarking),
            numberCell(row.absDelta, compare.scientificStatus, compare.refinementMarking),
          ]);
          bindTradeInspect(line, READING_KICKER, refinementInspectFacts(row));
          return line;
        }),
      ),
    ]),
  ]);
}

function textCell(text: string, label: string): HTMLTableCellElement {
  return h("td", { text, attrs: { "data-label": label } });
}

function numberCell(cell: CompareCell, scientificStatus: string, marking: string, label?: string): HTMLTableCellElement {
  const attrs: Record<string, string> = { "data-status": scientificStatus };
  if (label !== undefined) attrs["data-label"] = label;
  return h("td", { attrs }, [
    h("span", { className: "num", text: displayCliNumber(cell.raw, cell.present), attrs: { title: `${cell.raw} · ${marking}` } }),
  ]);
}
