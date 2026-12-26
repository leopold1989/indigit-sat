import type { FactorKey } from "./partition.ts";
import { isFactorKey } from "./partition.ts";

export function factorsHashWritable(id: string): boolean {
  return id === "compare" || id === "factors" || id === "cases" || id.startsWith("factor-") || id.startsWith("case-");
}

export function firstVisibleFactorTab(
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

export function focusFactorTab(tab: HTMLButtonElement): void {
  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const header = document.querySelector("header.top");
  const headerBottom = header instanceof HTMLElement ? header.getBoundingClientRect().bottom : 0;
  tab.style.scrollMarginTop = `${Math.ceil(headerBottom + 12)}px`;
  tab.scrollIntoView({ block: "nearest", inline: "nearest", behavior: reduce ? "auto" : "smooth" });
  tab.focus();
}

export function moveWithinGroup(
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