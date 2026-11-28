import { h } from "./dom.ts";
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
import type { CaseFactorLine, CaseFixture, CompareCell, CompareRow, EclipseEnergyRow, FactorFixture, LedgerRow, ParsedCompare } from "./types.ts";

const WATT_INTRO = "这张表只收命令行 ledger 里单位为 W 的行。系统合计是命令行已经写出的格子。浏览器不把功率端口加总。光照、地影时长和温度包络不在这张表里。";
const ECLIPSE_INTRO = "地影能量来自命令行 eclipse_energy 段，单位是焦耳（J）。契约名是 eclipse_joule。eclipse_verdict 是命令行已经写出的 carries 或 deficit。浏览器不把这些焦耳加进 power_margin_w，也不根据余量重判。";
const TEMPERATURE_INTRO = "默认温度是两个稳态节点的包络，单位 K，来自命令行 ledger 的 thermal 行。顺序是本体节点低值、本体节点高值、帆板节点低值、帆板节点高值。所有者分别是 body_node 和 array_node。这两个节点不交换热量。可选本体到散热面导热为正时，同一段再显示散热节点低值和高值，所有者是 radiator_node；导热为 0 的对照没有这两行。符号是 not_in_power_total。缺温度保持缺失，不写成 0 K。浏览器不重算温度。";
const UNCHANGED_INTRO = "这些名称来自命令行 unchanged_quantities。差值为 0，这里写成不变，不写成变化。方案 A 和方案 B 的格子仍是命令行原文。";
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
    h("div", { className: "sheet-scroll" }, [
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
          rows.map((row) =>
            h("tr", {}, [
              h("th", { className: "ledger-name", text: quantityLabel(row.name), attrs: { scope: "row" } }),
              textCell(row.unit, "单位"),
              textCell(row.marking, "标记"),
              numberCell(row.schemeA, compare.scientificStatus, row.marking, sideA),
              numberCell(row.schemeB, compare.scientificStatus, row.marking, sideB),
              presentedDifferenceCell(row.name, row.difference, compare.scientificStatus, row.marking, unchanged, differenceLabel),
            ]),
          ),
        ),
      ]),
    ]),
  ]);
}

export function auditNodes(compare: ParsedCompare): HTMLElement[] {
  return [
    wattPartition(compare, "h2", "ledger"),
    eclipsePartition(compare, "h2", "eclipse-energy"),
    temperaturePartition(compare, "h2", "temperature"),
    unchangedPartition(compare, "h2", "unchanged"),
    h("div", { className: "sheet", attrs: { id: "domains" } }, [
      h("h2", { text: "适用域" }),
      h("p", { text: "每一行是命令行 domain 段的原文。这是工程记录，不是领域评审通过。" }),
      domainTable(compare),
    ]),
    h("div", { className: "sheet", attrs: { id: "refinement" } }, [
      h("h2", { text: "一轨采样与时间细化" }),
      h("p", {
        text: `共享采样时刻是 ${compare.sharedSampleTimes}。样本公式 ${compare.samplePsiFormula}。发表样本 ${compare.samplesPerOrbit}，细化样本 ${compare.refinementSamples}，标记 ${compare.refinementMarking}。`,
      }),
      h("p", { className: "hash", text: `样本时刻 ${compare.sampleTimesSha256}` }),
      refinementTable(compare),
    ]),
  ];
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

  const select = (key: CaseKey): void => {
    for (const tab of tabs) {
      const on = tab.dataset.case === key;
      tab.setAttribute("aria-selected", on ? "true" : "false");
      tab.tabIndex = on ? 0 : -1;
    }
    showPanel(panels, "case", key);
    request(key);
  };

  const fill = (key: CaseKey, fixture: CaseFixture): void => {
    const panel = panels.find((item) => item.dataset.case === key);
    if (panel === undefined) return;
    const built = casePanel(caseView(key).title, fixture);
    panel.replaceChildren(...built.childNodes);
    panel.dataset.loaded = "true";
  };

  const fail = (key: CaseKey, message: string): void => {
    failPanel(panels, "case", key, message);
  };

  const showFromHash = (hash: string, scroll: boolean): void => {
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
  if (initial !== undefined) select(initial);
  else {
    const first = tabs[0];
    if (first) first.tabIndex = 0;
  }

  const section = h("section", { className: "panel", attrs: { id: "cases" } }, [
    h("div", { className: "heading" }, [
      h("div", {}, [
        h("small", { text: "命名工况" }),
        h("h2", { text: "最热、最冷、整轨断电" }),
        h("p", {
          text: "三份工况只组合已经授权的因素，假定值写在命令行 case_factors 里。用这些按钮切换 apply-case 夹具。方案列里的初态是套用前的方案，工况是套用后的派生方案。这不是单因素结论，也不是同时改高度和 LTAN 的方案差值。",
        }),
      ]),
    ]),
    h("div", { className: "factor-group" }, [
      h("p", { className: "factor-group-label", text: "工况" }),
      tablist,
    ]),
    ...panels,
  ]);
  return { section, fill, fail };
}

export function factorSection(request: (key: FactorKey) => void): {
  section: HTMLElement;
  fill: (key: FactorKey, fixture: FactorFixture) => void;
  fail: (key: FactorKey, message: string) => void;
} {
  const groups: HTMLButtonElement[][] = [];
  const groupNodes: HTMLElement[] = [];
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
      moveWithinGroup(event, groupTabs, (key, tab) => {
        // 选中状态写在这一次按键里。随后的 hashchange 再写一次，并更新侧栏当前项。
        select(key);
        const next = `#${factorPanelId(key)}`;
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

  const select = (key: FactorKey): void => {
    for (const groupTabs of groups) {
      const selectedInGroup = groupTabs.some((tab) => tab.dataset.factor === key);
      for (const [index, tab] of groupTabs.entries()) {
        const on = tab.dataset.factor === key;
        tab.setAttribute("aria-selected", on ? "true" : "false");
        tab.tabIndex = on || (!selectedInGroup && index === 0) ? 0 : -1;
      }
    }
    showPanel(panels, "factor", key);
    request(key);
  };

  const fill = (key: FactorKey, fixture: FactorFixture): void => {
    const panel = panels.find((item) => item.dataset.factor === key);
    if (panel === undefined) return;
    const built = factorPanel(factorView(key).title, fixture);
    panel.replaceChildren(...built.childNodes);
    panel.dataset.loaded = "true";
  };

  const fail = (key: FactorKey, message: string): void => {
    failPanel(panels, "factor", key, message);
  };

  const showFromHash = (hash: string, scroll: boolean): void => {
    const key = factorKeyFromHash(hash);
    if (key === undefined) return;
    select(key);
    if (!scroll) return;
    revealFactorControl(key);
  };

  for (const tab of tabs) {
    tab.addEventListener("click", () => {
      const key = tab.dataset.factor;
      if (!isFactorKey(key)) return;
      const next = `#${factorPanelId(key)}`;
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
  if (initial !== undefined) select(initial);
  else {
    for (const groupTabs of groups) {
      const first = groupTabs[0];
      if (first) first.tabIndex = 0;
    }
  }

  const section = h("section", { className: "panel", attrs: { id: "factors" } }, [
    h("div", { className: "heading" }, [
      h("div", {}, [
        h("small", { text: "SAT-REQ-005" }),
        h("h2", { text: "单因素对照" }),
        h("p", {
          text: "三十份对照按子系统分成五组：轨道与光照、姿态与指向、负载与蓄电池、帆板发电、热控。一次显示一项。用本组按钮，或左侧「只改一项」，切换已经生成的 compare-factor 夹具。命名工况在上面一节，不占这三十个按钮。成像过境仍是 #access。",
        }),
        h("details", {}, [
          h("summary", { text: "不在浏览器里重算" }),
          h("p", {
            text: "同时改高度和 LTAN 的主对照仍是方案差值。浏览器不派生方案，不旋转法向，不把发电法向换成太阳方向，不把容量乘可用比例，不把可用比例乘进可用能量，不把充放电效率乘进可用能量，不把宽度乘高度，不把电池效率乘进发电，不把效率温度系数乘进发电，不把装填因子乘进发电，不把入射角修正乘进发电，不把寿命末期退化乘进发电，不把线损乘进发电，不把设计裕度乘进发电，不把本体到散热面导热写进温度，不把帆板到本体导热写进温度，不把帆板太阳吸收率写进热残差，不把基板太阳吸收率写进热残差，不把帆板红外发射率、本体太阳吸收率或本体红外发射率写进热账，不把地影负载乘地影时长，不把发射率写进热辐射或地球红外吸收，不把太阳吸收率写进太阳直射或反照吸收，不把地球反照率写进包络反照吸收，不把假定地球红外通量写进包络地球红外吸收，不把赤纬写进 β，也不重算发电、地影能量或温度。",
          }),
        ]),
      ]),
    ]),
    h("div", { className: "factor-groups" }, groupNodes),
    ...panels,
  ]);
  return { section, fill, fail };
}

function emptyPanel(id: string, labelledBy: string, datasetKey: "case" | "factor", datasetValue: string): HTMLElement {
  const panel = h("article", { className: "factor-panel" });
  panel.id = id;
  panel.dataset[datasetKey] = datasetValue;
  panel.setAttribute("role", "tabpanel");
  panel.setAttribute("aria-labelledby", labelledBy);
  panel.tabIndex = 0;
  panel.hidden = true;
  panel.append(h("p", { className: "info", attrs: { role: "status" }, text: "尚未读取。" }));
  return panel;
}

function showPanel(panels: readonly HTMLElement[], datasetKey: "case" | "factor", key: string): void {
  for (const panel of panels) {
    const on = panel.dataset[datasetKey] === key;
    panel.hidden = !on;
    if (on && panel.dataset.loaded !== "true") {
      panel.replaceChildren(h("p", { attrs: { role: "status" }, text: "正在读取这一份夹具…" }));
    }
  }
}

function failPanel(panels: readonly HTMLElement[], datasetKey: "case" | "factor", key: string, message: string): void {
  const panel = panels.find((item) => item.dataset[datasetKey] === key);
  if (panel === undefined) return;
  delete panel.dataset.loaded;
  panel.replaceChildren(
    h("p", { className: "notice", text: message, attrs: { role: "alert" } }),
    h("p", { text: "这一份夹具没有载入，没有写出替代内容。" }),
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
  return h("div", { className: "sheet-scroll" }, [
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
  const body: Node[] = [h("p", { text: WATT_INTRO })];
  if (rows.length === 0) body.push(h("p", { text: "命令行 ledger 没有单位为 W 的行。" }));
  else body.push(ledgerTable(compare, rows));
  return partition(headingTag, "瓦特账本", id, body);
}

function eclipsePartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  return partition(headingTag, "地影能量", id, [
    h("p", { text: ECLIPSE_INTRO }),
    h("div", { className: "verdict-grid" }, [
      verdictCard(schemeSideLabel(compare.differenceClass, "a"), compare.eclipseVerdictA),
      verdictCard(schemeSideLabel(compare.differenceClass, "b"), compare.eclipseVerdictB),
    ]),
    eclipseTable(compare),
  ]);
}

function temperaturePartition(compare: ParsedCompare, headingTag: "h2" | "h4", id?: string): HTMLElement {
  const rows = temperatureLedgerRows(compare.ledger);
  const body: Node[] = [h("p", { text: TEMPERATURE_INTRO })];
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
    h("p", { text: UNCHANGED_INTRO }),
    h("div", { className: "sheet-scroll" }, [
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
          listed.map((item) =>
            h("tr", {}, [
              h("th", { className: "ledger-name", text: item.label, attrs: { scope: "row" } }),
              textCell(item.unit, "单位"),
              textCell(item.marking, "标记"),
              numberCell(item.schemeA, compare.scientificStatus, item.marking, sideA),
              numberCell(item.schemeB, compare.scientificStatus, item.marking, sideB),
              presentedDifferenceCell(item.name, { raw: item.differenceRaw, present: item.differenceRaw !== "missing" }, compare.scientificStatus, item.marking, [item.name], "对照"),
            ]),
          ),
        ),
      ]),
    ]),
  ]);
}

function partition(headingTag: "h2" | "h4", title: string, id: string | undefined, body: Node[]): HTMLElement {
  return h("div", { className: "sheet partition", attrs: id === undefined ? {} : { id } }, [h(headingTag, { text: title }), ...body]);
}

function verdictCard(side: string, verdict: string): HTMLElement {
  return h("article", { className: "verdict-card" }, [
    h("p", { className: "verdict-side", text: `${side} · eclipse_verdict` }),
    h("p", { className: "num", text: verdictLabel(verdict) }),
  ]);
}

function domainTable(compare: ParsedCompare): HTMLElement {
  return h("div", { className: "sheet-scroll" }, [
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
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  return h("div", { className: "sheet-scroll" }, [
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
        rows.map((row) => annotatedLine(row, compare.scientificStatus, unchanged, differenceLabel, sideA, sideB)),
      ),
    ]),
  ]);
}

function annotatedLine(
  row: LedgerRow | EclipseEnergyRow,
  scientificStatus: string,
  unchanged: readonly string[],
  differenceLabel: string,
  sideA: string,
  sideB: string,
): HTMLTableRowElement {
  return h("tr", {}, [
    h("th", { className: "ledger-name", attrs: { scope: "row" } }, [
      h("span", { className: "ledger-title", text: quantityLabel(row.name) }),
      h("span", { className: "ledger-meta", text: `${row.unit} · 所有者 ${row.owner}` }),
    ]),
    numberCell(row.schemeA, scientificStatus, row.marking, sideA),
    numberCell(row.schemeB, scientificStatus, row.marking, sideB),
    presentedDifferenceCell(row.name, row.difference, scientificStatus, row.marking, unchanged, differenceLabel),
  ]);
}

function refinementTable(compare: ParsedCompare): HTMLElement {
  return h("div", { className: "sheet-scroll" }, [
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
        compare.refinement.map((row) =>
          h("tr", {}, [
            h("th", { text: quantityLabel(row.name), attrs: { scope: "row" } }),
            h("td", { text: row.unit }),
            h("td", { text: row.scheme }),
            h("td", { text: row.baseSamples }),
            h("td", { text: row.fineSamples }),
            numberCell(row.base, compare.scientificStatus, compare.refinementMarking),
            numberCell(row.fine, compare.scientificStatus, compare.refinementMarking),
            numberCell(row.absDelta, compare.scientificStatus, compare.refinementMarking),
          ]),
        ),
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
