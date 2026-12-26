import { h } from "./dom.ts";
import { displayCliNumber } from "./labels.ts";
import { publishedMark } from "./parse-launch.ts";
import { honestyChip } from "./render-reading.ts";

/** 次级审计视图共用的已发表量排版。不求解，缺值保持缺失。 */

export function blankAsMissing(word: string): string {
  return word === "" ? "缺失" : word;
}

export function publishedQuantity(value: string, unit: string): string {
  if (value === "" || unit === "") return "缺失";
  return `${displayCliNumber(value, true)} ${unit}`;
}

export function publishedLocalTime(value: string, unit: string, nodeKind: string): string {
  const quantity = publishedQuantity(value, unit);
  if (quantity === "缺失" && nodeKind === "") return "缺失";
  return `${quantity} · ${publishedMark(nodeKind)}`;
}

export function readingMarks(scientificStatus: string, outputMarking: string): HTMLElement {
  return h("div", { className: "reading-marks" }, [
    honestyChip(publishedMark(scientificStatus)),
    honestyChip(publishedMark(outputMarking)),
  ]);
}
