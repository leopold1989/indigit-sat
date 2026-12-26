import { h } from "./dom.ts";
import { FACTOR_GROUPS, factorPanelId, factorTabId, factorView } from "./partition.ts";
import type { FactorKey } from "./partition.ts";
import { emptyPanel } from "./render-audit-shared.ts";
import { moveWithinGroup } from "./render-factors-keyboard.ts";

/** 只改一项分组标签与空面板。只呈现已经发表的夹具。浏览器不求解。 */

export function buildFactorGroups(
  visibleKeys: () => Set<string>,
  onMove: (key: FactorKey, tab: HTMLButtonElement) => void,
): {
  groups: HTMLButtonElement[][];
  groupNodes: HTMLElement[];
  tabs: HTMLButtonElement[];
  panels: HTMLElement[];
} {
  const groups: HTMLButtonElement[][] = [];
  const groupNodes: HTMLElement[] = [];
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
      moveWithinGroup(event, visibleTabs, onMove);
    });
    groupNodes.push(h("div", { className: "factor-group" }, [
      h("p", { className: "factor-group-label", text: group.label }),
      tablist,
    ]));
  }
  const tabs = groups.flat();
  const panels = FACTOR_GROUPS.flatMap((group) => group.keys.map((key) => emptyPanel(factorPanelId(key), factorTabId(key), "factor", key)));
  return { groups, groupNodes, tabs, panels };
}
