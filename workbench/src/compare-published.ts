import { schemeSideLabel } from "./labels.ts";
import type { CompareCell } from "./types.ts";

/** 与 #compare 关键差值同一组已发表量。这里只抄原文，不重算。 */
export const COMPARE_BRIEF_KEY_NAMES = [
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "array_generation_w",
  "power_margin_w",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
] as const;

export function publishedCompareCell(cell: CompareCell): string {
  if (!cell.present || cell.raw === "missing" || cell.raw.length === 0) return "missing";
  return cell.raw;
}

export type PublishedDeltaKind = "unchanged" | "missing" | "same" | "lower" | "higher";

/**
 * 方向只读已发表差值原文的正负。点名不变的量写成不变。
 * 原文为 0 但没有被点名时记为两侧数字相同。
 */
export function publishedDeltaKind(
  name: string,
  cell: { raw: string; present: boolean },
  unchanged: readonly string[],
): PublishedDeltaKind {
  if (unchanged.includes(name)) return "unchanged";
  if (!cell.present || cell.raw === "missing") return "missing";
  const raw = cell.raw;
  const negative = raw.startsWith("-");
  const digits = (negative ? raw.slice(1) : raw).replace(".", "");
  if (digits.length > 0 && /^0+$/.test(digits)) return "same";
  return negative ? "lower" : "higher";
}

/** Markdown 简报方向。低于/高于与方案侧标签之间不留空格。 */
export function publishedBriefDirection(
  differenceClass: string,
  name: string,
  cell: CompareCell,
  unchanged: readonly string[],
): string {
  return formatPublishedDelta(differenceClass, publishedDeltaKind(name, cell, unchanged), false);
}

/** 页面关键差值方向。低于/高于与方案侧标签之间留空格。 */
export function publishedScanDirection(
  differenceClass: string,
  name: string,
  cell: { raw: string; present: boolean },
  unchanged: readonly string[],
): string {
  return formatPublishedDelta(differenceClass, publishedDeltaKind(name, cell, unchanged), true);
}

function formatPublishedDelta(differenceClass: string, kind: PublishedDeltaKind, spaced: boolean): string {
  if (kind === "unchanged") return "不变";
  if (kind === "missing") return "缺失";
  if (kind === "same") return "两侧数字相同";
  const higher = schemeSideLabel(differenceClass, "b");
  const lower = schemeSideLabel(differenceClass, "a");
  const gap = spaced ? " " : "";
  return kind === "lower" ? `${higher} 低于${gap}${lower}` : `${higher} 高于${gap}${lower}`;
}
