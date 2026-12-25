import {
  FACTOR_FILTER_ALL,
  FACTOR_FILTER_TOTAL,
  factorHitCounter,
  type FactorFilterItem,
  type FactorFilterQuery,
} from "../factor-filter.ts";

/** 筛选摘要必须带上的诚实边界。仿真不得写成测量。 */
export const FACTOR_FILTER_SUMMARY_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

export interface FactorFilterSummaryInput {
  query: FactorFilterQuery;
  hits: readonly FactorFilterItem[];
  total?: number;
}

/**
 * 把当前筛选命中的授权因素写成中文 Markdown 摘要。
 * 只抄目录里已经发表的编号、名称、说明和分组，不重算、不补数值。
 * 缺值保持 missing。
 */
export function formatFactorFilterSummaryMarkdown(input: FactorFilterSummaryInput): string {
  const total = input.total ?? FACTOR_FILTER_TOTAL;
  const keyword = publishedField(input.query.keyword);
  const group = publishedField(input.query.domain.trim().length === 0 ? FACTOR_FILTER_ALL : input.query.domain);
  const hits = input.hits;
  const lines: string[] = [
    "# 只改一项筛选摘要",
    "",
    `- 筛选词: ${keyword}`,
    `- 分组: ${group}`,
    `- 命中: ${String(hits.length)} / ${String(total)} 项（${factorHitCounter(hits.length, total)}）`,
    "- 输出标记: `simulated`",
    "- 科学状态: `unverified`",
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    "",
    "这些条目来自已经登记的授权因素目录。数值对照仍是 simulated，科学状态仍是 unverified。缺值保持 missing。浏览器不求解，也不改写三十项授权因素。",
    "",
    "## 命中因素",
    "",
  ];
  if (hits.length === 0) {
    lines.push("当前筛选没有命中因素。", "");
  } else {
    lines.push("| 编号 | 名称 | 说明 | 分组 |");
    lines.push("|---|---|---|---|");
    for (const item of hits) {
      lines.push(
        `| \`${publishedField(item.key)}\` | ${publishedField(item.label)} | ${publishedField(item.title)} | ${publishedField(item.domain)} |`,
      );
    }
    lines.push("");
  }
  lines.push(FACTOR_FILTER_SUMMARY_HONESTY, "");
  lines.push("SAT-REQ-007: not_satisfied。Stage F: not_met。");
  return `${lines.join("\n")}\n`;
}

function publishedField(value: string): string {
  const trimmed = value.trim();
  return trimmed.length === 0 ? "missing" : trimmed;
}
