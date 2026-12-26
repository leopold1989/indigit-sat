import { csvField } from "../csv.ts";
import {
  publishedMarking,
  publishedStatus,
} from "./summary-export-format.ts";
import { publishedReports } from "./reference-eclipse-export-parse.ts";
import { reportMarkdown } from "./reference-eclipse-export-markdown.ts";
import {
  REFERENCE_ECLIPSE_EXPORT_CSV_HEADER,
  honestyCsvRecord,
  reportCsvRecord,
} from "./reference-eclipse-export-csv.ts";

/** 地影参考摘要必须带上的诚实边界。仿真不得写成测量。 */
export const REFERENCE_ECLIPSE_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 权威仍是已发表圆柱本影。参考圆锥本影不写回光照、地影或能量账。 */
export const REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE =
  "权威地影时长仍是已发表的圆柱本影；参考圆锥本影单独标记，不写回光照、地影或能量账。这不是阶段 F，也不是飞行预测。浏览器不重算。";

export const REFERENCE_ECLIPSE_EXPORT_MARKDOWN_FILENAME = "indigit-sat-reference-eclipse.md";
export const REFERENCE_ECLIPSE_EXPORT_CSV_FILENAME = "indigit-sat-reference-eclipse.csv";
export const REFERENCE_ECLIPSE_EXPORT_MISSING = "missing";

export { REFERENCE_ECLIPSE_EXPORT_CSV_HEADER } from "./reference-eclipse-export-csv.ts";

export function referenceEclipseExportMarkdownFilename(): string {
  return REFERENCE_ECLIPSE_EXPORT_MARKDOWN_FILENAME;
}

export function referenceEclipseExportCsvFilename(): string {
  return REFERENCE_ECLIPSE_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表地影参考夹具写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算时长或差值。
 */
export function formatReferenceEclipseExportMarkdown(published: unknown): string {
  const reports = publishedReports(published);
  const first = reports[0];
  const lines: string[] = [
    "# 地影参考只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(first?.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(first?.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的地影参考夹具：方案冻结身份、源 SHA-256、已发表圆柱本影时长、参考圆锥本影时长与已发表差值。浏览器不重算时长或差值。缺值保持 missing。",
    "",
  ];
  if (reports.length === 0) {
    lines.push(...reportMarkdown(undefined));
  } else {
    for (const report of reports) lines.push(...reportMarkdown(report));
  }
  lines.push(REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE, REFERENCE_ECLIPSE_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

/**
 * 把已发表地影参考写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatReferenceEclipseExportCsv(published: unknown): string {
  const reports = publishedReports(published);
  const records: string[][] = [REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.map((name) => name)];
  if (reports.length === 0) {
    records.push(reportCsvRecord(undefined));
  } else {
    for (const report of reports) records.push(reportCsvRecord(report));
  }
  records.push(honestyCsvRecord(
    REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.length,
    REFERENCE_ECLIPSE_EXPORT_MISSING,
    REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE,
    REFERENCE_ECLIPSE_EXPORT_HONESTY,
  ));
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}
