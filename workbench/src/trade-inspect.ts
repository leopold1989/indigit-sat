import { h } from "./dom.ts";
import type { InspectFact } from "./trade-inspect-facts.ts";

/**
 * 悬停和焦点只补已经发表、但当前这一行没有写出来的字段。
 * 不另判结论，也不给 eclipse_verdict 上色。
 */

export type { InspectFact } from "./trade-inspect-facts.ts";
export {
  publishedRaw,
  readingInspectFacts,
  visibleRowInspectFacts,
  singleCellInspectFacts,
  refinementInspectFacts,
  sweepInspectFacts,
} from "./trade-inspect-facts.ts";

export const READING_KICKER = "这一行还没写在格子里的已发表字段";
export const SWEEP_KICKER = "这一项已经读入的发表值";

const PANEL_ID = "trade-inspect-panel";

interface BoundInspect {
  kicker: string;
  facts: readonly InspectFact[];
}

const bound = new WeakMap<HTMLElement, BoundInspect>();
let panelEl: HTMLDivElement | undefined;
let openHost: HTMLElement | undefined;
let listening = false;

function factLine(fact: InspectFact): HTMLElement {
  const missing = fact.value === "缺失" || fact.value.startsWith("缺失 ");
  const strong = missing
    ? h("strong", { className: "mark-gap", text: fact.value })
    : h("strong", { text: fact.value });
  return h("p", { className: "scan-line" }, [
    h("span", { className: "lead-side", text: fact.label }),
    strong,
  ]);
}

export function bindTradeInspect(host: HTMLElement, kicker: string, facts: readonly InspectFact[]): void {
  if (facts.length === 0) {
    clearTradeInspect(host);
    return;
  }
  bound.set(host, { kicker, facts });
  host.classList.add("trade-inspect");
  const tab = host.getAttribute("role") === "tab";
  host.dataset.tradeHost = tab ? "tab" : "row";
  if (!tab && host.tabIndex < 0) host.tabIndex = 0;
}

export function clearTradeInspect(host: HTMLElement): void {
  bound.delete(host);
  host.classList.remove("trade-inspect");
  if (host.dataset.tradeHost === "row") host.removeAttribute("tabindex");
  delete host.dataset.tradeHost;
  if (openHost === host) hideInspect();
}

function ensurePanel(): HTMLDivElement {
  if (panelEl !== undefined) return panelEl;
  const panel = h("div", {
    className: "trade-inspect-panel",
    attrs: { id: PANEL_ID, role: "tooltip", "aria-hidden": "true", "data-open": "false" },
  });
  panelEl = panel;
  return panel;
}

function hostFrom(target: EventTarget | null): HTMLElement | undefined {
  if (!(target instanceof Element)) return undefined;
  const found = target.closest(".trade-inspect");
  return found instanceof HTMLElement ? found : undefined;
}

function panelHolds(target: EventTarget | null): boolean {
  return panelEl !== undefined && target instanceof Node && panelEl.contains(target);
}

function showInspect(host: HTMLElement): void {
  const entry = bound.get(host);
  if (entry === undefined || entry.facts.length === 0) {
    hideInspect();
    return;
  }
  const panel = ensurePanel();
  if (openHost !== undefined && openHost !== host) openHost.removeAttribute("aria-describedby");
  openHost = host;
  panel.replaceChildren(
    h("p", { className: "trade-inspect-kicker", text: entry.kicker }),
    ...entry.facts.map((fact) => factLine(fact)),
  );
  panel.setAttribute("aria-hidden", "false");
  host.setAttribute("aria-describedby", PANEL_ID);
  placeInspect(host, panel);
  panel.dataset.open = "true";
}

function hideInspect(): void {
  if (openHost !== undefined) openHost.removeAttribute("aria-describedby");
  openHost = undefined;
  if (panelEl === undefined) return;
  panelEl.dataset.open = "false";
  panelEl.setAttribute("aria-hidden", "true");
}

function placeInspect(host: HTMLElement, panel: HTMLElement): void {
  const margin = 8;
  const rect = host.getBoundingClientRect();
  const width = panel.offsetWidth;
  const height = panel.offsetHeight;
  let left = rect.left;
  if (left + width > window.innerWidth - margin) left = window.innerWidth - margin - width;
  if (left < margin) left = margin;
  let top = rect.bottom + 4;
  if (top + height > window.innerHeight - margin) {
    const above = rect.top - height - 4;
    top = above >= margin ? above : margin;
  }
  panel.style.left = `${Math.round(left)}px`;
  panel.style.top = `${Math.round(top)}px`;
}

function staysOpen(next: EventTarget | null): boolean {
  if (!(next instanceof Node)) return false;
  if (openHost?.contains(next) === true) return true;
  return panelHolds(next);
}

/** 浮层挂在 body 上，避免被表格横滚裁掉，也不把页面撑宽。 */
export function mountTradeInspect(): void {
  const panel = ensurePanel();
  if (panel.parentElement === null) document.body.append(panel);
  if (listening) return;
  listening = true;
  document.addEventListener("mouseover", (event) => {
    const host = hostFrom(event.target);
    if (host !== undefined) showInspect(host);
  });
  document.addEventListener("mouseout", (event) => {
    if (staysOpen(event.relatedTarget)) return;
    const fromHost = hostFrom(event.target);
    if (fromHost === openHost || panelHolds(event.target)) hideInspect();
  });
  document.addEventListener("focusin", (event) => {
    const host = hostFrom(event.target);
    if (host !== undefined) showInspect(host);
  });
  document.addEventListener("focusout", (event) => {
    if (staysOpen(event.relatedTarget)) return;
    if (hostFrom(event.target) === openHost) hideInspect();
  });
  window.addEventListener("scroll", (event) => {
    if (panelEl !== undefined && event.target instanceof Node && panelEl.contains(event.target)) return;
    if (openHost !== undefined && panelEl !== undefined && openHost.isConnected) {
      placeInspect(openHost, panelEl);
      return;
    }
    hideInspect();
  }, true);
  window.addEventListener("resize", () => {
    hideInspect();
  });
}
