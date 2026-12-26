import { csvField } from "../csv.ts";
import {
  VALIDATION_EXPORT_LEDGER_FIELDS,
  VALIDATION_EXPORT_MISSING,
  publishedRecord,
  type ValidationExportRecord,
  type ValidationExportRow,
  type ValidationExportScheme,
} from "./validation-export-parse.ts";
import {
  markdownMissingCell as markdownCell,
  publishedMarking,
  publishedMissingText as publishedText,
  publishedSatReq,
  publishedStageF,
  publishedStatus,
} from "./summary-export-format.ts";

export { VALIDATION_EXPORT_MISSING } from "./validation-export-parse.ts";

/** 验证清单摘要必须带上的诚实边界。仿真不得写成测量。 */
export const VALIDATION_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 这份台账不是科学验收。浏览器不计算误差、残差或验证。 */
export const VALIDATION_EXPORT_SCOPE_NOTE =
  "这份台账不是科学验收。浏览器不计算误差、残差或验证。参考测量、误差和不确定度保持 missing。不声称 SAT-REQ-007 或 Stage F 通过。";

export const VALIDATION_EXPORT_MARKDOWN_FILENAME = "indigit-sat-validation.md";
export const VALIDATION_EXPORT_CSV_FILENAME = "indigit-sat-validation.csv";

export const VALIDATION_EXPORT_CSV_HEADER = [
  "record_type",
  "role",
  "scientific_status",
  "output_marking",
  "sat_req_007",
  "stage_f_exit",
  "accuracy_gate",
  "calibration_source_role",
  "validation_source_role",
  "calibration_source",
  "validation_source",
  "calibration_set",
  "independent_validation_set",
  "literature_role",
  "registered_literature",
  "reference_measurement",
  "error",
  "uncertainty",
  "simulated_as_measurement",
  "simulated_as_validation_reference",
  "optional_eclipse_reference",
  "time_refinement",
  "authorized_factors",
  "energy_ledger",
  "orbit_inputs",
  "scheme_count",
  "quantity_count",
  "note",
  "scheme_id",
  "frozen_identity",
  "source_sha256",
  "node_kind",
  "group",
  "quantity",
  "unit",
  "model_output",
  "row_output_marking",
  "row_scientific_status",
  "row_reference_measurement",
  "row_error",
  "row_uncertainty",
  "row_calibration_source",
  "row_validation_source",
  "honesty_output_marking",
  "honesty_scientific_status",
  "honesty_sat_req_007",
  "honesty_stage_f",
] as const;

export function validationExportMarkdownFilename(): string {
  return VALIDATION_EXPORT_MARKDOWN_FILENAME;
}

export function validationExportCsvFilename(): string {
  return VALIDATION_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表验证清单写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算，不把原文再解析成浮点数。
 */
export function formatValidationExportMarkdown(published: unknown): string {
  const record = publishedRecord(published);
  const lines: string[] = [
    "# 验证清单只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(record.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(record.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${VALIDATION_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的验证清单夹具：台账头、方案冻结身份、源 SHA-256，以及每一行已发表量。同一已发表量若同时出现在对照表和能量账，两行都保留原文。浏览器不计算误差、残差或验证。缺值保持 missing。",
    "",
    "## 台账",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
    ...VALIDATION_EXPORT_LEDGER_FIELDS.map(([snake]) => `| \`${snake}\` | ${markdownCell(record[snake])} |`),
    "",
  ];
  if (record.schemes.length === 0) {
    lines.push(...schemeMarkdown(undefined));
  } else {
    for (const scheme of record.schemes) lines.push(...schemeMarkdown(scheme));
  }
  lines.push(VALIDATION_EXPORT_SCOPE_NOTE, VALIDATION_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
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

function schemeMarkdown(scheme: ValidationExportScheme | undefined): string[] {
  const schemeId = markdownCell(publishedText(scheme?.scheme_id));
  const lines = [
    `## ${schemeId}`,
    "",
    `- scheme_id: ${schemeId}`,
    `- 冻结身份: ${markdownCell(publishedText(scheme?.frozen_identity))}`,
    `- 源 SHA-256: ${markdownCell(publishedText(scheme?.source_sha256))}`,
    `- node_kind: ${markdownCell(publishedText(scheme?.node_kind))}`,
    `- 输出标记: \`${markdownCell(publishedText(scheme?.output_marking))}\``,
    `- 科学状态: \`${markdownCell(publishedText(scheme?.scientific_status))}\``,
    "",
    "| group | quantity | unit | model_output | output_marking | scientific_status | reference_measurement | error | uncertainty | calibration_source | validation_source |",
    "|---|---|---|---|---|---|---|---|---|---|---|",
  ];
  const rows = scheme?.rows ?? [];
  if (rows.length === 0) {
    lines.push(inventoryMarkdownRow(undefined));
  } else {
    for (const row of rows) lines.push(inventoryMarkdownRow(row));
  }
  lines.push("");
  return lines;
}

function inventoryMarkdownRow(row: ValidationExportRow | undefined): string {
  return `| ${markdownCell(publishedText(row?.group))} | ${markdownCell(publishedText(row?.quantity))} | ${markdownCell(publishedText(row?.unit))} | ${markdownCell(publishedText(row?.model_output))} | ${markdownCell(publishedText(row?.output_marking))} | ${markdownCell(publishedText(row?.scientific_status))} | ${markdownCell(publishedText(row?.reference_measurement))} | ${markdownCell(publishedText(row?.error))} | ${markdownCell(publishedText(row?.uncertainty))} | ${markdownCell(publishedText(row?.calibration_source))} | ${markdownCell(publishedText(row?.validation_source))} |`;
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