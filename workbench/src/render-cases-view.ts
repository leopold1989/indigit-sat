import { h } from "./dom.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { stateLine } from "./state-line.ts";
import {
  CASE_VIEWS,
  caseKeyFromHash,
  casePanelId,
  caseTabId,
  caseView,
  isCaseKey,
  otherValueRows,
} from "./partition.ts";
import type { CaseKey } from "./partition.ts";
import { bindTradeInspect, clearTradeInspect, SWEEP_KICKER, sweepInspectFacts } from "./trade-inspect.ts";
import type { CaseFactorLine, CaseFixture, ParsedCompare } from "./types.ts";
import { bindCopyButton } from "./clipboard.ts";
import { downloadFixtureFile } from "./download.ts";
import {
  casesExportCsvFilename,
  casesExportMarkdownFilename,
  formatCasesExportCsv,
  formatCasesExportMarkdown,
} from "./ui/cases-export.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import {
  eclipsePartition,
  quantitySheet,
  revealCaseControl,
  temperaturePartition,
  unchangedPartition,
  wattPartition,
} from "./render-audit.ts";
import { AUXILIARY_INTRO, OTHER_INTRO, emptyPanel, failPanel, showPanel } from "./render-audit-shared.ts";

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
