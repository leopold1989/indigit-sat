import {
  CONDUCTANCE_NETWORK_EXPORT_HEADER_FIELDS,
  publishedRecord,
  type CompareExportRow,
  type LedgerExportRow,
  type RefinementExportRow,
} from "./conductance-network-export-parse.ts";
import {
  markdownMissingCell as markdownCell,
  publishedMarking,
  publishedMissingText as publishedText,
  publishedStatus,
} from "./summary-export-format.ts";

/** 导热网络摘要必须带上的诚实边界。仿真不得写成测量。 */
export const CONDUCTANCE_NETWORK_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 这份对照不是科学验收。浏览器不解这个网络。 */
export const CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE =
  "这不是科学验收。浏览器不解这个网络。这份已发表的线性导热网络对照不是第三十一个授权因素，也不是一般 N 节点热网络。不声称 SAT-REQ-007 或 Stage F 通过。";

const HEADER_FIELDS = CONDUCTANCE_NETWORK_EXPORT_HEADER_FIELDS;

/**
 * 把已发表导热网络对照写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算，不把原文再解析成浮点数。
 */
export function formatConductanceNetworkExportMarkdown(published: unknown): string {
  const record = publishedRecord(published);
  const lines: string[] = [
    "# 导热网络只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(record.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(record.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的导热网络对照夹具：对照头、两侧方案冻结身份、源 SHA-256、changed_inputs、样本网格身份，以及对照表、辅助量、账本、地影焦耳与时间细化里的已发表行。浏览器不解这个网络。缺值保持 missing。",
    "",
    "## 对照头",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
    ...HEADER_FIELDS.map(([snake]) => `| \`${snake}\` | ${markdownCell(record[snake])} |`),
    "",
    ...schemeMarkdown("scheme_a", record.scheme_a_id, record.scheme_a_frozen_identity, record.scheme_a_source_sha256),
    ...schemeMarkdown("scheme_b", record.scheme_b_id, record.scheme_b_frozen_identity, record.scheme_b_source_sha256),
    "## 对照表",
    "",
    "| quantity | unit | marking | scheme_a | scheme_b | difference |",
    "|---|---|---|---|---|---|",
    ...compareMarkdownRows(record.rows),
    "",
    "## 辅助量",
    "",
    "| quantity | unit | marking | scheme_a | scheme_b | difference |",
    "|---|---|---|---|---|---|",
    ...compareMarkdownRows(record.auxiliary),
    "",
    "## 账本",
    "",
    "| quantity | unit | role | sign | owner | marking | scheme_a | scheme_b | difference |",
    "|---|---|---|---|---|---|---|---|---|",
    ...ledgerMarkdownRows(record.ledger),
    "",
    "## 地影能量",
    "",
    "| quantity | unit | role | sign | owner | marking | scheme_a | scheme_b | difference |",
    "|---|---|---|---|---|---|---|---|---|",
    ...ledgerMarkdownRows(record.eclipse_energy),
    "",
    `- eclipse_verdict scheme_a: ${markdownCell(record.eclipse_verdict_a)}`,
    `- eclipse_verdict scheme_b: ${markdownCell(record.eclipse_verdict_b)}`,
    "",
    "## 时间细化",
    "",
    "| quantity | unit | scheme | base_samples | fine_samples | base | fine | abs_delta |",
    "|---|---|---|---|---|---|---|---|",
    ...refinementMarkdownRows(record.refinement),
    "",
    CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE,
    CONDUCTANCE_NETWORK_EXPORT_HONESTY,
  ];
  return `${lines.join("\n")}\n`;
}

function schemeMarkdown(side: string, id: string, frozen: string, source: string): string[] {
  return [
    `## ${markdownCell(id)}`,
    "",
    `- side: ${side}`,
    `- scheme_id: ${markdownCell(id)}`,
    `- 冻结身份: ${markdownCell(frozen)}`,
    `- 源 SHA-256: ${markdownCell(source)}`,
    "",
  ];
}

function compareMarkdownRows(rows: CompareExportRow[]): string[] {
  if (rows.length === 0) return [compareMarkdownRow(undefined)];
  return rows.map((row) => compareMarkdownRow(row));
}

function compareMarkdownRow(row: CompareExportRow | undefined): string {
  return `| ${markdownCell(publishedText(row?.quantity))} | ${markdownCell(publishedText(row?.unit))} | ${markdownCell(publishedText(row?.marking))} | ${markdownCell(publishedText(row?.scheme_a))} | ${markdownCell(publishedText(row?.scheme_b))} | ${markdownCell(publishedText(row?.difference))} |`;
}

function ledgerMarkdownRows(rows: LedgerExportRow[]): string[] {
  if (rows.length === 0) return [ledgerMarkdownRow(undefined)];
  return rows.map((row) => ledgerMarkdownRow(row));
}

function ledgerMarkdownRow(row: LedgerExportRow | undefined): string {
  return `| ${markdownCell(publishedText(row?.quantity))} | ${markdownCell(publishedText(row?.unit))} | ${markdownCell(publishedText(row?.role))} | ${markdownCell(publishedText(row?.sign))} | ${markdownCell(publishedText(row?.owner))} | ${markdownCell(publishedText(row?.marking))} | ${markdownCell(publishedText(row?.scheme_a))} | ${markdownCell(publishedText(row?.scheme_b))} | ${markdownCell(publishedText(row?.difference))} |`;
}

function refinementMarkdownRows(rows: RefinementExportRow[]): string[] {
  if (rows.length === 0) return [refinementMarkdownRow(undefined)];
  return rows.map((row) => refinementMarkdownRow(row));
}

function refinementMarkdownRow(row: RefinementExportRow | undefined): string {
  return `| ${markdownCell(publishedText(row?.quantity))} | ${markdownCell(publishedText(row?.unit))} | ${markdownCell(publishedText(row?.scheme))} | ${markdownCell(publishedText(row?.base_samples))} | ${markdownCell(publishedText(row?.fine_samples))} | ${markdownCell(publishedText(row?.base))} | ${markdownCell(publishedText(row?.fine))} | ${markdownCell(publishedText(row?.abs_delta))} |`;
}
