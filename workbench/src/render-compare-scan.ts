/**
 * `#compare` 主对照扫描行、输入差异空状态与聚焦读取。
 * 只转写已发表原文，不求解，不改写缺值。
 */

import {
  SCHEME_INPUT_DIFF_IDENTICAL_NOTE,
  SCHEME_INPUT_DIFF_VIEW_ALL,
  SCHEME_INPUT_DIFF_VIEW_DIFF,
  filterSchemeInputDiffRows,
  type SchemeInputDiffReport,
  type SchemeInputDiffViewId,
} from "./ui/scheme-input-diff.ts";
import { COMPARE_FOCUS_ALL, type CompareFocusId } from "./ui/compare-focus.ts";
import { parseCompareViewState } from "./ui/view-hash.ts";
import type { ParsedCompare } from "./types.ts";

/** 扫描行里，缺失和不变不跟单位。无量纲单位 1 不重复写在数字后面。 */
export function compareScanValue(value: string, unit: string): string {
  if (value === "缺失" || value === "不变" || unit.length === 0 || unit === "1") return value;
  return `${value} ${unit}`;
}

export function compareQuantityMeta(
  compare: ParsedCompare,
  name: string,
): { role?: string; sign?: string; owner?: string } {
  const ledger = compare.ledger.find((item) => item.name === name);
  if (ledger !== undefined) return { role: ledger.role, sign: ledger.sign, owner: ledger.owner };
  const energy = compare.eclipseEnergy.find((item) => item.name === name);
  if (energy !== undefined) return { role: energy.role, sign: energy.sign, owner: energy.owner };
  return {};
}

export function currentCompareDeltaFocus(): CompareFocusId {
  if (typeof location === "undefined") return COMPARE_FOCUS_ALL;
  return parseCompareViewState(location.hash).focus;
}

export function schemeInputDiffFilterStatus(view: SchemeInputDiffViewId): string {
  return view === SCHEME_INPUT_DIFF_VIEW_ALL ? "当前显示全部参数" : "当前显示仅差异";
}

export function schemeInputDiffEmptyState(
  report: SchemeInputDiffReport,
  view: SchemeInputDiffViewId,
): { hidden: boolean; text: string } {
  const visible = filterSchemeInputDiffRows(report.rows, view);
  if (report.identical) {
    return { hidden: false, text: SCHEME_INPUT_DIFF_IDENTICAL_NOTE };
  }
  if (visible.length === 0) {
    return { hidden: false, text: "当前筛选没有差异行。" };
  }
  return { hidden: true, text: "" };
}

export function isSchemeInputDiffViewId(value: string): value is SchemeInputDiffViewId {
  return value === SCHEME_INPUT_DIFF_VIEW_DIFF || value === SCHEME_INPUT_DIFF_VIEW_ALL;
}
