import { csvField } from "../csv.ts";
import {
  publishedMarking,
  publishedStatus,
} from "./summary-export-format.ts";
import {
  LAUNCH_EXPORT_CSV_FILENAME,
  LAUNCH_EXPORT_CSV_HEADER,
  LAUNCH_EXPORT_HONESTY,
  LAUNCH_EXPORT_MARKDOWN_FILENAME,
  LAUNCH_EXPORT_SCOPE_NOTE,
} from "./launch-export-constants.ts";
import { honestyCsvRecord, reportCsvRecord } from "./launch-export-csv.ts";
import { reportMarkdown } from "./launch-export-markdown.ts";
import { publishedReports } from "./launch-export-normalize.ts";

export {
  LAUNCH_EXPORT_CSV_FILENAME,
  LAUNCH_EXPORT_CSV_HEADER,
  LAUNCH_EXPORT_HONESTY,
  LAUNCH_EXPORT_MARKDOWN_FILENAME,
  LAUNCH_EXPORT_MISSING,
  LAUNCH_EXPORT_SCOPE_NOTE,
} from "./launch-export-constants.ts";

export function launchExportMarkdownFilename(): string {
  return LAUNCH_EXPORT_MARKDOWN_FILENAME;
}

export function launchExportCsvFilename(): string {
  return LAUNCH_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表发射约束夹具写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算一致性，不补造。
 */
export function formatLaunchExportMarkdown(published: unknown): string {
  const reports = publishedReports(published);
  const first = reports[0];
  const lines: string[] = [
    "# 发射约束只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(first?.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(first?.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${LAUNCH_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的质量、包络、入轨假定、一致性结论与方案冻结身份。浏览器不求解运载，不重算入轨，也不改写轨道高度或升交点地方时 LTAN。缺值保持 missing。",
    "",
  ];
  if (reports.length === 0) {
    lines.push(...reportMarkdown(undefined));
  } else {
    for (const report of reports) lines.push(...reportMarkdown(report));
  }
  lines.push(LAUNCH_EXPORT_SCOPE_NOTE, LAUNCH_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

/**
 * 把已发表发射约束写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatLaunchExportCsv(published: unknown): string {
  const reports = publishedReports(published);
  const records: string[][] = [LAUNCH_EXPORT_CSV_HEADER.map((name) => name)];
  if (reports.length === 0) {
    records.push(reportCsvRecord(undefined));
  } else {
    for (const report of reports) records.push(reportCsvRecord(report));
  }
  records.push(honestyCsvRecord());
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}