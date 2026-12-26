import { caseTabId, factorTabId } from "./partition.ts";
import type { CaseKey, FactorKey } from "./partition.ts";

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