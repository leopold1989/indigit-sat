import { h } from "./dom.ts";
import { stateLine } from "./state-line.ts";
import {
  CASE_VIEWS,
  caseKeyFromHash,
  casePanelId,
  caseTabId,
  caseView,
  isCaseKey,
} from "./partition.ts";
import type { CaseKey } from "./partition.ts";
import { bindTradeInspect, clearTradeInspect, SWEEP_KICKER, sweepInspectFacts } from "./trade-inspect.ts";
import type { CaseFixture, ParsedCompare } from "./types.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import { revealCaseControl } from "./render-audit.ts";
import { emptyPanel, failPanel, showPanel } from "./render-audit-shared.ts";
import { casesExportBar } from "./render-cases-export.ts";
import { moveWithinCases } from "./render-cases-keys.ts";
import { casePanel } from "./render-cases-panel.ts";

/**
 * 命名工况 #cases。只在打开工况时随 render-audit-views 懒块载入。
 * 只呈现已经发表的夹具。浏览器不求解。
 */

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
