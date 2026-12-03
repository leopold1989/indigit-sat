import { h } from "./dom.ts";
import { differenceColumnLabel, displayCliNumber, quantityLabel, roleLabel, schemeSideLabel, signLabel, verdictLabel } from "./labels.ts";
import { differenceText, findQuantity, isListedUnchanged, TEMPERATURE_QUANTITIES, unchangedNames } from "./partition.ts";
import type { CompareCell, ParsedCompare, RefinementRow } from "./types.ts";

/**
 * 悬停和焦点只补已经发表、但当前这一行没有写出来的字段。
 * 不另判结论，也不给 eclipse_verdict 上色。
 */
export interface InspectFact {
  label: string;
  value: string;
}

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

export function publishedRaw(cell: CompareCell): string {
  if (!cell.present || cell.raw === "missing") return "缺失";
  return cell.raw;
}

function withUnit(text: string, unit: string): string {
  if (text === "缺失" || text === "不变" || unit.length === 0) return text;
  return `${text} ${unit}`;
}

function pushSide(
  facts: InspectFact[],
  label: string,
  cell: CompareCell,
  shown: string | undefined,
  unit: string,
  emit: string | undefined,
): void {
  const displayed = emit ?? displayCliNumber(cell.raw, cell.present);
  const raw = publishedRaw(cell);
  if (shown === undefined) facts.push({ label, value: withUnit(displayed, unit) });
  const already = shown ?? displayed;
  if (already !== raw) facts.push({ label: `命令行原文 · ${label}`, value: withUnit(raw, unit) });
}

export function readingInspectFacts(input: {
  sideA: string;
  sideB: string;
  differenceLabel: string;
  schemeA: CompareCell;
  schemeB: CompareCell;
  difference: CompareCell;
  unit: string;
  shownA?: string;
  shownB?: string;
  shownDifference?: string;
  /** 差值还没出现在这一行上时使用。列入 unchanged_quantities 的量传「不变」。 */
  emitDifference?: string;
  role?: string;
  sign?: string;
  owner?: string;
  ownerVisible: boolean;
}): InspectFact[] {
  const facts: InspectFact[] = [];
  pushSide(facts, input.sideA, input.schemeA, input.shownA, input.unit, undefined);
  pushSide(facts, input.sideB, input.schemeB, input.shownB, input.unit, undefined);
  pushSide(facts, input.differenceLabel, input.difference, input.shownDifference, input.unit, input.emitDifference);
  if (input.role !== undefined && input.role.length > 0) facts.push({ label: "角色", value: roleLabel(input.role) });
  if (input.sign !== undefined && input.sign.length > 0) facts.push({ label: "符号", value: signLabel(input.sign) });
  if (!input.ownerVisible && input.owner !== undefined && input.owner.length > 0) {
    facts.push({ label: "所有者", value: input.owner });
  }
  return facts;
}

/** 格子里已经有两侧和差值时使用。差值跟界面一样，点名的量是「不变」。 */
export function visibleRowInspectFacts(
  compare: ParsedCompare,
  row: {
    name: string;
    unit: string;
    schemeA: CompareCell;
    schemeB: CompareCell;
    difference: CompareCell;
    role?: string;
    sign?: string;
    owner?: string;
  },
  ownerVisible: boolean,
): InspectFact[] {
  return readingInspectFacts({
    sideA: schemeSideLabel(compare.differenceClass, "a"),
    sideB: schemeSideLabel(compare.differenceClass, "b"),
    differenceLabel: differenceColumnLabel(compare.differenceClass),
    schemeA: row.schemeA,
    schemeB: row.schemeB,
    difference: row.difference,
    unit: row.unit,
    shownA: displayCliNumber(row.schemeA.raw, row.schemeA.present),
    shownB: displayCliNumber(row.schemeB.raw, row.schemeB.present),
    shownDifference: differenceText(unchangedNames(compare.unchangedQuantities), row.name, row.difference),
    role: row.role,
    sign: row.sign,
    owner: row.owner,
    ownerVisible,
  });
}

export function singleCellInspectFacts(label: string, cell: CompareCell, unit: string): InspectFact[] {
  const facts: InspectFact[] = [];
  pushSide(facts, label, cell, displayCliNumber(cell.raw, cell.present), unit, undefined);
  return facts;
}

/** 一轨细化表只有命令行原文可能比格子里的数字更全。没有多出来的原文就不造浮层。 */
export function refinementInspectFacts(row: RefinementRow): InspectFact[] {
  const facts: InspectFact[] = [];
  const cells = [
    { label: "粗", cell: row.base },
    { label: "细", cell: row.fine },
    { label: "绝对差", cell: row.absDelta },
  ];
  for (const item of cells) {
    pushSide(facts, item.label, item.cell, displayCliNumber(item.cell.raw, item.cell.present), row.unit, undefined);
  }
  return facts;
}

function pushHeadline(facts: InspectFact[], compare: ParsedCompare, name: string): void {
  const row = findQuantity(compare, name);
  if (row === undefined) return;
  const label = quantityLabel(name);
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  const listed = isListedUnchanged(unchangedNames(compare.unchangedQuantities), name);
  facts.push({ label: `${label} · ${sideA}`, value: withUnit(displayCliNumber(row.schemeA.raw, row.schemeA.present), row.unit) });
  facts.push({ label: `${label} · ${sideB}`, value: withUnit(displayCliNumber(row.schemeB.raw, row.schemeB.present), row.unit) });
  const differenceShown = listed ? "不变" : displayCliNumber(row.difference.raw, row.difference.present);
  facts.push({ label: `${label} · ${differenceLabel}`, value: withUnit(differenceShown, row.unit) });
  const raw = publishedRaw(row.difference);
  if (differenceShown !== raw) {
    facts.push({ label: `${label} · 命令行原文 · ${differenceLabel}`, value: withUnit(raw, row.unit) });
  }
  for (const [side, cell] of [
    [sideA, row.schemeA],
    [sideB, row.schemeB],
  ] as const) {
    const shown = displayCliNumber(cell.raw, cell.present);
    const sideRaw = publishedRaw(cell);
    if (shown !== sideRaw) facts.push({ label: `${label} · 命令行原文 · ${side}`, value: withUnit(sideRaw, row.unit) });
  }
}

/** 因素或工况夹具已经读入之后，按钮上没有这些数，浮层才列出。 */
export function sweepInspectFacts(compare: ParsedCompare): InspectFact[] {
  const facts: InspectFact[] = [];
  pushHeadline(facts, compare, "power_margin_w");
  pushHeadline(facts, compare, "eclipse_energy_margin_j");
  for (const name of TEMPERATURE_QUANTITIES) {
    const onLedger = compare.ledger.some((row) => row.name === name);
    const onValues = compare.rows.some((row) => row.name === name);
    if (!onLedger && !onValues) continue;
    pushHeadline(facts, compare, name);
  }
  if (compare.eclipseVerdictA.length > 0) {
    facts.push({
      label: `${schemeSideLabel(compare.differenceClass, "a")} · eclipse_verdict`,
      value: verdictLabel(compare.eclipseVerdictA),
    });
  }
  if (compare.eclipseVerdictB.length > 0) {
    facts.push({
      label: `${schemeSideLabel(compare.differenceClass, "b")} · eclipse_verdict`,
      value: verdictLabel(compare.eclipseVerdictB),
    });
  }
  return facts;
}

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
