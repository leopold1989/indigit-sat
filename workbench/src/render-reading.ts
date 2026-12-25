import { h } from "./dom.ts";
import { displayCliNumber } from "./labels.ts";

/** 次级审计视图与首屏任务卡共用的只读排版。不解析夹具，也不求解。 */

export function noteLine(text: string): HTMLElement {
  const honest = text.includes("缺失") || text.includes("仿真") || text.includes("未验证") || text.includes("假定");
  return h("p", { className: honest ? "reading-honesty" : "card-note", text });
}

export function honestyChip(text: string): HTMLElement {
  const names = ["badge"];
  if (text.includes("仿真")) names.push("badge-sim");
  if (text.includes("缺失")) names.push("mark-gap");
  return h("span", { className: names.join(" "), text });
}

export function scanFact(label: string, value: string, wide: boolean): HTMLElement {
  return h("p", { className: wide ? "scan-fact scan-fact-wide" : "scan-fact" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: value.includes("缺失") ? "mark-gap" : undefined, text: value }),
  ]);
}

export function scanLine(label: string, value: string): HTMLElement {
  return h("p", { className: "scan-line" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: value.includes("缺失") ? "mark-gap" : undefined, text: value }),
  ]);
}

export function blankAsMissing(word: string): string {
  return word === "" ? "缺失" : word;
}

export function publishedQuantity(value: string, unit: string): string {
  if (value === "" || unit === "") return "缺失";
  return `${displayCliNumber(value, true)} ${unit}`;
}
