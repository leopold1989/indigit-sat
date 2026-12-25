import { publishedCompareCell } from "../compare-published.ts";
import { differenceColumnLabel, quantityLabel, schemeSideLabel } from "../labels.ts";
import { findQuantity, isListedUnchanged, unchangedNames } from "../partition.ts";
import type { ParsedCompare } from "../types.ts";

/** 单条指标复制必须带上的诚实边界。仿真不得写成测量。 */
export const METRIC_COPY_HONESTY = "simulated / unverified";

export interface CompareMetricCopyInput {
  label: string;
  unit: string;
  sideA: string;
  sideB: string;
  differenceLabel: string;
  schemeA: string;
  schemeB: string;
  difference: string;
}

/**
 * 把一条已发表对照量写成单行工程摘要。
 * 只拼接已经给出的原文，不重算差值。缺失保持 missing。
 */
export function formatCompareMetricCopyLine(input: CompareMetricCopyInput): string {
  return [
    input.label,
    `${input.sideA} ${withUnit(input.schemeA, input.unit)}`,
    `${input.sideB} ${withUnit(input.schemeB, input.unit)}`,
    `${input.differenceLabel} ${withUnit(input.difference, input.unit)}`,
    METRIC_COPY_HONESTY,
  ].join(" · ");
}

/** 从已经解析的主对照抄一条指标。找不到该量时两侧与差值都写成 missing。 */
export function formatCompareMetricCopyFromParsed(compare: ParsedCompare, name: string): string {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  const row = findQuantity(compare, name);
  if (row === undefined) {
    return formatCompareMetricCopyLine({
      label: quantityLabel(name),
      unit: "",
      sideA,
      sideB,
      differenceLabel,
      schemeA: "missing",
      schemeB: "missing",
      difference: "missing",
    });
  }
  return formatCompareMetricCopyLine({
    label: quantityLabel(name),
    unit: row.unit,
    sideA,
    sideB,
    differenceLabel,
    schemeA: publishedCompareCell(row.schemeA),
    schemeB: publishedCompareCell(row.schemeB),
    difference: isListedUnchanged(unchanged, name) ? "不变" : publishedCompareCell(row.difference),
  });
}

function withUnit(value: string, unit: string): string {
  if (value === "missing" || value === "不变" || unit.length === 0 || unit === "1") return value;
  return `${value} ${unit}`;
}
