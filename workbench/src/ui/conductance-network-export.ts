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
  publishedMarking,
  publishedMissingText as publishedText,
  publishedStatus,
} from "./summary-export-format.ts";
import {
  CONDUCTANCE_NETWORK_EXPORT_HONESTY,
  CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE,
} from "./conductance-network-export-markdown.ts";

export { CONDUCTANCE_NETWORK_EXPORT_MISSING } from "./conductance-network-export-parse.ts";
export {
  CONDUCTANCE_NETWORK_EXPORT_HONESTY,
  CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE,
  formatConductanceNetworkExportMarkdown,
} from "./conductance-network-export-markdown.ts";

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
