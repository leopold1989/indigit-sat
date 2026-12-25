/**
 * `#compare` 关键差值直读卡的只读中文 Markdown 摘要。
 * 只转写已经加载的已发表对照原文与既有方向文案，不重算，不排名，不涂通过或失败。
 * 缺值保持 missing。
 */

import {
  COMPARE_BRIEF_KEY_NAMES,
  publishedBriefDirection,
  publishedCompareCell,
} from "../compare-published.ts";
import { quantityLabel } from "../labels.ts";
import { findQuantity, unchangedNames } from "../partition.ts";
import type { ParsedCompare } from "../types.ts";
import {
  COMPARE_FOCUS_ALL,
  COMPARE_FOCUS_ENERGY,
  COMPARE_FOCUS_ORBIT,
  COMPARE_FOCUS_THERMAL,
  type CompareFocusId,
} from "./compare-focus.ts";
import { identityPrefix } from "./provenance-summary.ts";

export const COMPARE_DELTA_FOCUS_ATTITUDE = "attitude";

export type CompareDeltaFocusId = CompareFocusId | typeof COMPARE_DELTA_FOCUS_ATTITUDE;

export const COMPARE_DELTA_MARKDOWN_MISSING = "missing";
export const COMPARE_DELTA_MARKDOWN_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。不是科学验收。";

const FOCUS_LABEL: Record<CompareDeltaFocusId, string> = {
  [COMPARE_FOCUS_ALL]: "全部",
  [COMPARE_FOCUS_ORBIT]: "轨道",
  [COMPARE_FOCUS_ENERGY]: "能源",
  [COMPARE_FOCUS_THERMAL]: "热",
  [COMPARE_DELTA_FOCUS_ATTITUDE]: "姿态",
};

const FOCUS_KEY_NAMES: Record<CompareDeltaFocusId, readonly string[]> = {
  [COMPARE_FOCUS_ALL]: COMPARE_BRIEF_KEY_NAMES,
  [COMPARE_FOCUS_ORBIT]: ["illumination_sunlit_fraction", "eclipse_duration_s"],
  [COMPARE_FOCUS_ENERGY]: ["array_generation_w", "power_margin_w"],
  [COMPARE_FOCUS_THERMAL]: [
    "body_temperature_envelope_low_k",
    "body_temperature_envelope_high_k",
    "array_temperature_envelope_low_k",
    "array_temperature_envelope_high_k",
  ],
  [COMPARE_DELTA_FOCUS_ATTITUDE]: [],
};

export function isCompareDeltaFocusId(value: string): value is CompareDeltaFocusId {
  return value === COMPARE_DELTA_FOCUS_ATTITUDE
    || value === COMPARE_FOCUS_ALL
    || value === COMPARE_FOCUS_ORBIT
    || value === COMPARE_FOCUS_ENERGY
    || value === COMPARE_FOCUS_THERMAL;
}

export function compareDeltaFocusLabel(focus: CompareDeltaFocusId): string {
  return FOCUS_LABEL[focus];
}

/** 当前维度范围内的关键差值直读项。姿态范围没有这 8 项里的量。 */
export function compareDeltaKeyNames(focus: CompareDeltaFocusId): readonly string[] {
  return FOCUS_KEY_NAMES[focus];
}

/**
 * 把已经解析的主对照写成精简中文 Markdown。
 * 单元格保留命令行原文。missing 仍是 missing。不把字符串再解析成新的浮点结果。
 */
export function formatCompareDeltaMarkdown(
  compare: ParsedCompare,
  focus: CompareDeltaFocusId = COMPARE_FOCUS_ALL,
): string {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const names = compareDeltaKeyNames(focus);
  const rangeLabel = compareDeltaFocusLabel(focus);
  const lines: string[] = [];
  lines.push(`# 关键差值摘要 · ${rangeLabel}`, "");
  lines.push("- 来源: 工作台已加载的已发表对照夹具");
  lines.push(`- 维度范围: ${rangeLabel}`);
  lines.push(`- 方案 A: \`${publishedText(compare.schemeA.id)}\``);
  lines.push(`- 方案 A 冻结身份前缀: \`${identityPrefix(compare.schemeA.frozenIdentity)}\``);
  lines.push(`- 方案 B: \`${publishedText(compare.schemeB.id)}\``);
  lines.push(`- 方案 B 冻结身份前缀: \`${identityPrefix(compare.schemeB.frozenIdentity)}\``);
  lines.push("- 这是只读直读摘要。浏览器不重算，不排名，不涂通过或失败。缺值保持 `missing`。", "");

  lines.push("## 直读差值", "");
  if (names.length === 0) {
    lines.push("当前维度范围没有关键差值直读项。", "");
  } else {
    lines.push("| 量 | 单位 | 方案 A | 方案 B | 差值 | 方向 |");
    lines.push("|---|---|---|---|---|---|");
    for (const name of names) {
      lines.push(deltaLine(compare, name, unchanged));
    }
    lines.push("");
  }

  lines.push("## 诚实与边界", "");
  lines.push("- `simulated`");
  lines.push("- `unverified`");
  lines.push("- SAT-REQ-007: not_satisfied");
  lines.push("- Stage F: not_met");
  lines.push("- 不是科学验收");
  lines.push(`- ${COMPARE_DELTA_MARKDOWN_HONESTY}`);
  return `${lines.join("\n")}\n`;
}

function deltaLine(compare: ParsedCompare, name: string, unchanged: readonly string[]): string {
  const label = quantityLabel(name);
  const shownName = label === name ? `\`${name}\`` : `${label} \`${name}\``;
  const row = findQuantity(compare, name);
  if (row === undefined) {
    return `| ${shownName} | ${COMPARE_DELTA_MARKDOWN_MISSING} | ${COMPARE_DELTA_MARKDOWN_MISSING} | ${COMPARE_DELTA_MARKDOWN_MISSING} | ${COMPARE_DELTA_MARKDOWN_MISSING} | 缺失 |`;
  }
  return `| ${shownName} | ${publishedText(row.unit)} | ${publishedCompareCell(row.schemeA)} | ${publishedCompareCell(row.schemeB)} | ${publishedCompareCell(row.difference)} | ${publishedBriefDirection(compare.differenceClass, name, row.difference, unchanged)} |`;
}

function publishedText(value: string): string {
  const trimmed = value.trim();
  return trimmed.length === 0 ? COMPARE_DELTA_MARKDOWN_MISSING : trimmed;
}
