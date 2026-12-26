import { h } from "./dom.ts";
import { FACTOR_FILTER_ALL, factorFilterCatalog, filterFactors } from "./factor-filter.ts";
import { stateLine } from "./state-line.ts";
import { factorKeyFromHash, factorPanelId, factorView, isFactorKey } from "./partition.ts";
import type { FactorKey } from "./partition.ts";
import { revealFactorControl } from "./render-audit-scroll.ts";
import { bindTradeInspect, clearTradeInspect, SWEEP_KICKER, sweepInspectFacts } from "./trade-inspect.ts";
import type { FactorFixture } from "./types.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import { parseFactorsViewState, replaceViewHash, serializeFactorsViewHash } from "./ui/view-hash.ts";
import { failPanel, showPanel } from "./render-audit-shared.ts";
import { factorsHashWritable } from "./render-factors-keyboard.ts";
import { factorPanel } from "./render-factors-panel.ts";
import { bindFactorFilterActions } from "./render-factors-actions.ts";
import { applyFactorFilterVisibility, buildFactorFilterBar } from "./render-factors-filter.ts";
import { buildFactorGroups } from "./render-factors-tabs.ts";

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
  const restored = parseFactorsViewState(location.hash);
  let filterDomain = restored.group;
  let filterKeyword = restored.q;
  let selectedKey: FactorKey | undefined;

  const visibleKeys = (): Set<string> => {
    return new Set(filterFactors(catalog, { domain: filterDomain, keyword: filterKeyword }).map((item) => item.key));
  };

  const { groups, groupNodes, tabs, panels } = buildFactorGroups(visibleKeys, (key, tab) => {
    select(key);
    const next = serializeFactorsViewHash({ q: filterKeyword, group: filterDomain }, factorPanelId(key));
    if (location.hash !== next) location.hash = next;
    tab.focus();
  });
  const waiting = stateLine("待读取", "还没有打开具体一项。点一个按钮后才读取已发表原文。", "pending");

  const { filterBar, search, reset, copySummary, downloadMarkdown, downloadCsv, copyStatus, counter, pills } = buildFactorFilterBar(
    catalog.length,
    filterKeyword,
    (domain) => {
      filterDomain = domain;
      applyFilter();
    },
  );

  const persistFilterHash = (): void => {
    const id = hashRouteId(location.hash);
    if (!factorsHashWritable(id)) return;
    const route = id.startsWith("factor-") ? id : "factors";
    replaceViewHash(serializeFactorsViewHash({ q: filterKeyword, group: filterDomain }, route));
  };

  const applyFilter = (persist = true): void => {
    const shown = visibleKeys();
    const query = { domain: filterDomain, keyword: filterKeyword };
    applyFactorFilterVisibility({
      groups,
      groupNodes,
      pills,
      counter,
      reset,
      shown,
      filterDomain,
      query,
      selectedKey,
      select,
    });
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

  bindFactorFilterActions({
    catalog,
    groups,
    search,
    reset,
    copySummary,
    downloadMarkdown,
    downloadCsv,
    copyStatus,
    visibleKeys,
    readFilter: () => ({ domain: filterDomain, keyword: filterKeyword }),
    writeFilter: (domain, keyword) => {
      filterDomain = domain;
      filterKeyword = keyword;
    },
    applyFilter: () => {
      applyFilter();
    },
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
