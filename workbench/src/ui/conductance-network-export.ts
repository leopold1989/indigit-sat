import { csvField } from "../csv.ts";
import {
  CONDUCTANCE_NETWORK_EXPORT_HEADER_FIELDS,
  CONDUCTANCE_NETWORK_EXPORT_MISSING,
  publishedRecord,
  type CompareExportRow,
  type ConductanceNetworkExportRecord,
  type LedgerExportRow,
  type RefinementExportRow,
} from "./conductance-network-export-parse.ts";
import {
  markdownMissingCell as markdownCell,
  publishedMarking,
  publishedMissingText as publishedText,
  publishedStatus,
} from "./summary-export-format.ts";

export { CONDUCTANCE_NETWORK_EXPORT_MISSING } from "./conductance-network-export-parse.ts";

/** 导热网络摘要必须带上的诚实边界。仿真不得写成测量。 */
export const CONDUCTANCE_NETWORK_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 这份对照不是科学验收。浏览器不解这个网络。 */
export const CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE =
  "这不是科学验收。浏览器不解这个网络。这份已发表的线性导热网络对照不是第三十一个授权因素，也不是一般 N 节点热网络。不声称 SAT-REQ-007 或 Stage F 通过。";

export const CONDUCTANCE_NETWORK_EXPORT_MARKDOWN_FILENAME = "indigit-sat-conductance-network.md";
export const CONDUCTANCE_NETWORK_EXPORT_CSV_FILENAME = "indigit-sat-conductance-network.csv";

export const CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER = [
  "record_type",
  "model_id",
  "scientific_status",
  "output_marking",
  "node_kind",
  "beta_mapping",
  "difference_class",
  "single_factor",
  "scheme_a_id",
  "scheme_a_frozen_identity",
  "scheme_a_source_sha256",
  "scheme_b_id",
  "scheme_b_frozen_identity",
  "scheme_b_source_sha256",
  "changed_inputs",
  "samples_per_orbit",
  "sample_span",
  "shared_sample_times",
  "sample_psi_formula",
  "sample_times_sha256",
  "sample_psi_first_rad",
  "sample_psi_last_rad",
  "refinement_samples",
  "refinement_marking",
  "eclipse_verdict_a",
  "eclipse_verdict_b",
  "section",
  "quantity",
  "unit",
  "marking",
  "scheme",
  "role",
  "sign",
  "owner",
  "scheme_a",
  "scheme_b",
  "difference",
  "base_samples",
  "fine_samples",
  "base",
  "fine",
  "abs_delta",
  "sat_req_007",
  "stage_f",
] as const;

const HEADER_FIELDS = CONDUCTANCE_NETWORK_EXPORT_HEADER_FIELDS;

export function conductanceNetworkExportMarkdownFilename(): string {
  return CONDUCTANCE_NETWORK_EXPORT_MARKDOWN_FILENAME;
}

export function conductanceNetworkExportCsvFilename(): string {
  return CONDUCTANCE_NETWORK_EXPORT_CSV_FILENAME;
}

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

/**
 * 把已发表导热网络对照写成 CSV。
 * 对照头只写一次。对照行不重复适用域或注释。字段按 RFC 4180 转义。
 */
export function formatConductanceNetworkExportCsv(published: unknown): string {
  const record = publishedRecord(published);
  const records: string[][] = [CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.map((name) => name)];
  records.push(headerCsvRecord(record));
  records.push(schemeCsvRecord(record, "scheme_a"));
  records.push(schemeCsvRecord(record, "scheme_b"));
  if (record.rows.length === 0) {
    records.push(compareCsvRecord("value", undefined));
  } else {
    for (const row of record.rows) records.push(compareCsvRecord("value", row));
  }
  if (record.auxiliary.length === 0) {
    records.push(compareCsvRecord("auxiliary", undefined));
  } else {
    for (const row of record.auxiliary) records.push(compareCsvRecord("auxiliary", row));
  }
  if (record.ledger.length === 0) {
    records.push(ledgerCsvRecord("ledger", undefined));
  } else {
    for (const row of record.ledger) records.push(ledgerCsvRecord("ledger", row));
  }
  if (record.eclipse_energy.length === 0) {
    records.push(ledgerCsvRecord("eclipse_energy", undefined));
  } else {
    for (const row of record.eclipse_energy) records.push(ledgerCsvRecord("eclipse_energy", row));
  }
  if (record.refinement.length === 0) {
    records.push(refinementCsvRecord(undefined));
  } else {
    for (const row of record.refinement) records.push(refinementCsvRecord(row));
  }
  records.push(honestyCsvRecord());
  return `${records.map((row) => row.map(csvField).join(",")).join("\n")}\n`;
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

function csvColumn(name: (typeof CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER)[number]): number {
  return CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.indexOf(name);
}

function blankCsvRecord(): string[] {
  return Array.from({ length: CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length }, () => CONDUCTANCE_NETWORK_EXPORT_MISSING);
}

function headerCsvRecord(record: ConductanceNetworkExportRecord): string[] {
  const row = blankCsvRecord();
  row[0] = "header";
  HEADER_FIELDS.forEach(([snake], index) => {
    row[index + 1] = record[snake];
  });
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}

function schemeCsvRecord(record: ConductanceNetworkExportRecord, side: "scheme_a" | "scheme_b"): string[] {
  const row = blankCsvRecord();
  row[0] = "scheme";
  row[2] = publishedStatus(record.scientific_status);
  row[3] = publishedMarking(record.output_marking);
  if (side === "scheme_a") {
    row[csvColumn("scheme_a_id")] = record.scheme_a_id;
    row[csvColumn("scheme_a_frozen_identity")] = record.scheme_a_frozen_identity;
    row[csvColumn("scheme_a_source_sha256")] = record.scheme_a_source_sha256;
  } else {
    row[csvColumn("scheme_b_id")] = record.scheme_b_id;
    row[csvColumn("scheme_b_frozen_identity")] = record.scheme_b_frozen_identity;
    row[csvColumn("scheme_b_source_sha256")] = record.scheme_b_source_sha256;
  }
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}

function compareCsvRecord(section: string, row: CompareExportRow | undefined): string[] {
  const out = blankCsvRecord();
  out[0] = section;
  out[26] = section;
  out[27] = publishedText(row?.quantity);
  out[28] = publishedText(row?.unit);
  out[29] = publishedText(row?.marking);
  out[34] = publishedText(row?.scheme_a);
  out[35] = publishedText(row?.scheme_b);
  out[36] = publishedText(row?.difference);
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return out;
}

function ledgerCsvRecord(section: string, row: LedgerExportRow | undefined): string[] {
  const out = blankCsvRecord();
  out[0] = section;
  out[26] = section;
  out[27] = publishedText(row?.quantity);
  out[28] = publishedText(row?.unit);
  out[29] = publishedText(row?.marking);
  out[31] = publishedText(row?.role);
  out[32] = publishedText(row?.sign);
  out[33] = publishedText(row?.owner);
  out[34] = publishedText(row?.scheme_a);
  out[35] = publishedText(row?.scheme_b);
  out[36] = publishedText(row?.difference);
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return out;
}

function refinementCsvRecord(row: RefinementExportRow | undefined): string[] {
  const out = blankCsvRecord();
  out[0] = "refinement";
  out[26] = "refinement";
  out[27] = publishedText(row?.quantity);
  out[28] = publishedText(row?.unit);
  out[30] = publishedText(row?.scheme);
  out[37] = publishedText(row?.base_samples);
  out[38] = publishedText(row?.fine_samples);
  out[39] = publishedText(row?.base);
  out[40] = publishedText(row?.fine);
  out[41] = publishedText(row?.abs_delta);
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return out;
}

function honestyCsvRecord(): string[] {
  const note = [CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE, CONDUCTANCE_NETWORK_EXPORT_HONESTY, "缺值保持 missing"].join("；");
  const row = blankCsvRecord();
  row[0] = "honesty";
  row[1] = "只读摘要";
  row[2] = note;
  row[3] = "simulated";
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}