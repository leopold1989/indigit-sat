import { csvField } from "../csv.ts";
import {
  VALIDATION_EXPORT_MISSING,
  publishedRecord,
  type ValidationExportRecord,
  type ValidationExportRow,
  type ValidationExportScheme,
} from "./validation-export-parse.ts";
import {
  publishedMarking,
  publishedMissingText as publishedText,
  publishedSatReq,
  publishedStageF,
  publishedStatus,
} from "./summary-export-format.ts";
import {
  VALIDATION_EXPORT_HONESTY,
  VALIDATION_EXPORT_SCOPE_NOTE,
} from "./validation-export-markdown.ts";
import { VALIDATION_EXPORT_CSV_HEADER } from "./validation-export-csv.ts";

export { VALIDATION_EXPORT_MISSING } from "./validation-export-parse.ts";
export {
  VALIDATION_EXPORT_HONESTY,
  VALIDATION_EXPORT_SCOPE_NOTE,
  formatValidationExportMarkdown,
} from "./validation-export-markdown.ts";

export const VALIDATION_EXPORT_MARKDOWN_FILENAME = "indigit-sat-validation.md";
export const VALIDATION_EXPORT_CSV_FILENAME = "indigit-sat-validation.csv";

export { VALIDATION_EXPORT_CSV_HEADER } from "./validation-export-csv.ts";

export function validationExportMarkdownFilename(): string {
  return VALIDATION_EXPORT_MARKDOWN_FILENAME;
}

export function validationExportCsvFilename(): string {
  return VALIDATION_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表验证清单写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatValidationExportCsv(published: unknown): string {
  const record = publishedRecord(published);
  const records: string[][] = [VALIDATION_EXPORT_CSV_HEADER.map((name) => name)];
  records.push(ledgerCsvRecord(record));
  if (record.schemes.length === 0) {
    records.push(schemeCsvRecord(record, undefined));
    records.push(inventoryCsvRecord(record, undefined, undefined));
  } else {
    for (const scheme of record.schemes) {
      records.push(schemeCsvRecord(record, scheme));
      if (scheme.rows.length === 0) {
        records.push(inventoryCsvRecord(record, scheme, undefined));
      } else {
        for (const row of scheme.rows) records.push(inventoryCsvRecord(record, scheme, row));
      }
    }
  }
  records.push(honestyCsvRecord());
  return `${records.map((row) => row.map(csvField).join(",")).join("\n")}\n`;
}

function ledgerCsvRecord(record: ValidationExportRecord): string[] {
  return [
    "ledger",
    record.role,
    publishedStatus(record.scientific_status),
    publishedMarking(record.output_marking),
    publishedSatReq(record.sat_req_007),
    publishedStageF(record.stage_f_exit),
    record.accuracy_gate,
    record.calibration_source_role,
    record.validation_source_role,
    record.calibration_source,
    record.validation_source,
    record.calibration_set,
    record.independent_validation_set,
    record.literature_role,
    record.registered_literature,
    record.reference_measurement,
    record.error,
    record.uncertainty,
    record.simulated_as_measurement,
    record.simulated_as_validation_reference,
    record.optional_eclipse_reference,
    record.time_refinement,
    record.authorized_factors,
    record.energy_ledger,
    record.orbit_inputs,
    record.scheme_count,
    record.quantity_count,
    record.note,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    "simulated",
    "unverified",
    "not_satisfied",
    "not_met",
  ];
}

function schemeCsvRecord(record: ValidationExportRecord, scheme: ValidationExportScheme | undefined): string[] {
  return [
    "scheme",
    record.role,
    publishedStatus(scheme?.scientific_status ?? record.scientific_status),
    publishedMarking(scheme?.output_marking ?? record.output_marking),
    publishedSatReq(record.sat_req_007),
    publishedStageF(record.stage_f_exit),
    record.accuracy_gate,
    record.calibration_source_role,
    record.validation_source_role,
    record.calibration_source,
    record.validation_source,
    record.calibration_set,
    record.independent_validation_set,
    record.literature_role,
    record.registered_literature,
    record.reference_measurement,
    record.error,
    record.uncertainty,
    record.simulated_as_measurement,
    record.simulated_as_validation_reference,
    record.optional_eclipse_reference,
    record.time_refinement,
    record.authorized_factors,
    record.energy_ledger,
    record.orbit_inputs,
    record.scheme_count,
    record.quantity_count,
    record.note,
    publishedText(scheme?.scheme_id),
    publishedText(scheme?.frozen_identity),
    publishedText(scheme?.source_sha256),
    publishedText(scheme?.node_kind),
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    VALIDATION_EXPORT_MISSING,
    "simulated",
    "unverified",
    "not_satisfied",
    "not_met",
  ];
}

function inventoryCsvRecord(
  record: ValidationExportRecord,
  scheme: ValidationExportScheme | undefined,
  row: ValidationExportRow | undefined,
): string[] {
  return [
    "inventory",
    record.role,
    publishedStatus(row?.scientific_status ?? scheme?.scientific_status ?? record.scientific_status),
    publishedMarking(row?.output_marking ?? scheme?.output_marking ?? record.output_marking),
    publishedSatReq(record.sat_req_007),
    publishedStageF(record.stage_f_exit),
    record.accuracy_gate,
    record.calibration_source_role,
    record.validation_source_role,
    record.calibration_source,
    record.validation_source,
    record.calibration_set,
    record.independent_validation_set,
    record.literature_role,
    record.registered_literature,
    record.reference_measurement,
    record.error,
    record.uncertainty,
    record.simulated_as_measurement,
    record.simulated_as_validation_reference,
    record.optional_eclipse_reference,
    record.time_refinement,
    record.authorized_factors,
    record.energy_ledger,
    record.orbit_inputs,
    record.scheme_count,
    record.quantity_count,
    record.note,
    publishedText(scheme?.scheme_id),
    publishedText(scheme?.frozen_identity),
    publishedText(scheme?.source_sha256),
    publishedText(scheme?.node_kind),
    publishedText(row?.group),
    publishedText(row?.quantity),
    publishedText(row?.unit),
    publishedText(row?.model_output),
    publishedText(row?.output_marking),
    publishedText(row?.scientific_status),
    publishedText(row?.reference_measurement),
    publishedText(row?.error),
    publishedText(row?.uncertainty),
    publishedText(row?.calibration_source),
    publishedText(row?.validation_source),
    "simulated",
    "unverified",
    "not_satisfied",
    "not_met",
  ];
}

function honestyCsvRecord(): string[] {
  const note = [VALIDATION_EXPORT_SCOPE_NOTE, VALIDATION_EXPORT_HONESTY, "缺值保持 missing"].join("；");
  const row = Array.from({ length: VALIDATION_EXPORT_CSV_HEADER.length }, () => VALIDATION_EXPORT_MISSING);
  row[0] = "honesty";
  row[1] = "只读摘要";
  row[2] = note;
  row[VALIDATION_EXPORT_CSV_HEADER.length - 4] = "simulated";
  row[VALIDATION_EXPORT_CSV_HEADER.length - 3] = "unverified";
  row[VALIDATION_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[VALIDATION_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}
