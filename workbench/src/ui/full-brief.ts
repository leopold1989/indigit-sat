import { formatBatchCompareMarkdown } from "../batch-compare-export.ts";
import { formatCompareBrief } from "../compare-export.ts";
import { formatSweepMarkdown } from "../sweep-export.ts";
import type { BatchCompareReport, ParsedCompare, SweepReport } from "../types.ts";

export const FULL_BRIEF_FILENAME = "indigit-sat-full-brief.md";

const HONESTY_NOTE =
  "计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些数字不是测量，也不是独立验证参考。缺失保持缺失。浏览器只组装已经加载的 Go 预计算夹具，不重算、不插值、不排名。";

/** 一份夹具在完整简报里的读取状态。待读取与读取失败都不编造数据。 */
export type FullBriefFixtureState<T> =
  | { status: "pending" }
  | { status: "failed"; reason: string }
  | { status: "loaded"; value: T };

export interface FullEngineeringBriefInput {
  compare: ParsedCompare;
  batchCompare: FullBriefFixtureState<BatchCompareReport>;
  sweepAltitude: FullBriefFixtureState<SweepReport>;
  sweepLtan: FullBriefFixtureState<SweepReport>;
}

/**
 * 把已经加载的主对照、四方案权衡表和方案 A 扫频夹具组装成一份中文 Markdown 完整工程简报。
 * 未加载或读取失败的小节如实写出待读取或读取失败原因。不重算，不补 0，不写时间戳。
 */
export function formatFullEngineeringBriefMarkdown(input: FullEngineeringBriefInput): string {
  const lines: string[] = [];
  lines.push("# 完整离线工程简报", "");
  lines.push("- 来源: 工作台已加载的 Go 预计算夹具");
  lines.push("- 主对照: 方案 A 与方案 B 已发表对照");
  lines.push("- 多方案权衡: `batch-compare.json`");
  lines.push("- 方案 A 扫频: `sweep-altitude.json`、`sweep-ltan.json`");
  lines.push("- 输出标记: `simulated`");
  lines.push("- 科学状态: `unverified`");
  lines.push("- SAT-REQ-007: not_satisfied");
  lines.push("- Stage F: not_met");
  lines.push(`- ${HONESTY_NOTE}`, "");

  lines.push("## 主方案对照", "");
  lines.push(formatCompareBrief(input.compare).trimEnd(), "");

  lines.push("## 四套冻结预设方案权衡表", "");
  writeFixtureSection(lines, "batch-compare.json", input.batchCompare, formatBatchCompareMarkdown);

  lines.push("## 方案 A 轨道高度扫频", "");
  writeFixtureSection(lines, "sweep-altitude.json", input.sweepAltitude, formatSweepMarkdown);

  lines.push("## 方案 A 升交点地方时扫频", "");
  writeFixtureSection(lines, "sweep-ltan.json", input.sweepLtan, formatSweepMarkdown);

  lines.push("## 诚实与边界", "");
  lines.push("- `simulated`");
  lines.push("- `unverified`");
  lines.push("- SAT-REQ-007: not_satisfied");
  lines.push("- Stage F: not_met");
  lines.push(`- ${HONESTY_NOTE}`);

  return `${lines.join("\n")}\n`;
}

function writeFixtureSection<T>(
  lines: string[],
  fixtureName: string,
  state: FullBriefFixtureState<T>,
  format: (value: T) => string,
): void {
  if (state.status === "pending") {
    lines.push("待读取", "");
    lines.push(`\`${fixtureName}\` 尚未加载完成。本节不编造数据。`, "");
    return;
  }
  if (state.status === "failed") {
    const reason = state.reason.trim().length === 0 ? "未给出原因" : state.reason.trim();
    lines.push(`读取失败：${reason}`, "");
    lines.push(`\`${fixtureName}\` 读取失败。本节不编造数据。`, "");
    return;
  }
  lines.push(format(state.value).trimEnd(), "");
}
