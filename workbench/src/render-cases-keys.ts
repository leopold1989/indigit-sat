import { isCaseKey } from "./partition.ts";
import type { CaseKey } from "./partition.ts";

/** 命名工况标签键盘移动。不改已发表对照。 */

export function moveWithinCases(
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
