import { csvField } from "../csv.ts";
import {
  ISL_EXPORT_MISSING,
  publishedReport,
  type ISLExportReport,
} from "./isl-export-parse.ts";
import {
  publishedMarking,
  publishedMissingText as publishedText,
  publishedStatus,
} from "./summary-export-format.ts";
import {
  ISL_EXPORT_HONESTY,
  ISL_EXPORT_SCOPE_NOTE,
} from "./isl-export-markdown.ts";

export { ISL_EXPORT_MISSING } from "./isl-export-parse.ts";
export {
  ISL_EXPORT_HONESTY,
  ISL_EXPORT_SCOPE_NOTE,
  formatISLExportMarkdown,
} from "./isl-export-markdown.ts";

export const ISL_EXPORT_MARKDOWN_FILENAME = "indigit-sat-isl.md";
export const ISL_EXPORT_CSV_FILENAME = "indigit-sat-isl.csv";

export const ISL_EXPORT_CSV_HEADER = [
  "record_type",
  "scheme_id",
  "frozen_identity",
  "source_sha256",
  "from_scheme_id",
  "to_scheme_id",
  "place_name",
  "epoch",
  "sample",
  "psi_rad",
  "psi_unit",
  "psi_source",
  "spacecraft_count",
  "link_count",
  "earth_radius_m",
  "earth_radius_unit",
  "earth_radius_source",
  "solar_declination_rad",
  "solar_declination_unit",
  "solar_declination_source",
  "frame",
  "catalog",
  "next_pass",
  "altitude_m",
  "altitude_unit",
  "altitude_source",
  "ltan_h",
  "ltan_unit",
  "node_kind",
  "ltan_source",
  "semi_major_axis_m",
  "semi_major_axis_unit",
  "semi_major_axis_marking",
  "inclination_rad",
  "inclination_unit",
  "inclination_marking",
  "range_m",
  "range_unit",
  "range_marking",
  "earth_occulted",
  "geometric_los",
  "geometric_los_marking",
  "energy_ledger",
  "authorized_factors",
  "orbit_inputs",
  "role",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

const ISL_CRAFT_ORBIT_GAP = [
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
] as const;

const ISL_LINK_GAP = [
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_MISSING,
] as const;

const ISL_REPORT_ORBIT_GAP = [...ISL_CRAFT_ORBIT_GAP, ...ISL_LINK_GAP, ISL_EXPORT_MISSING] as const;

export function islExportMarkdownFilename(): string {
  return ISL_EXPORT_MARKDOWN_FILENAME;
}

export function islExportCsvFilename(): string {
  return ISL_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表星间视线写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatISLExportCsv(published: unknown): string {
  const report = publishedReport(published);
  const records: string[][] = [ISL_EXPORT_CSV_HEADER.map((name) => name)];
  records.push(reportCsvRecord(report));
  if (report.craft.length === 0) {
    records.push(craftCsvRecord(report, undefined));
  } else {
    for (const craft of report.craft) records.push(craftCsvRecord(report, craft));
  }
  if (report.links.length === 0) {
    records.push(linkCsvRecord(report, undefined));
  } else {
    for (const link of report.links) records.push(linkCsvRecord(report, link));
  }
  records.push(honestyCsvRecord());
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

function islSampleContextCsv(report: ISLExportReport): string[] {
  return [
    report.place_name,
    report.epoch,
    report.sample,
    report.psi_rad,
    report.psi_unit,
    report.psi_source,
    report.spacecraft_count,
    report.link_count,
    report.earth_radius_m,
    report.earth_radius_unit,
    report.earth_radius_source,
    report.solar_declination_rad,
    report.solar_declination_unit,
    report.solar_declination_source,
    report.frame,
    report.catalog,
    report.next_pass,
  ];
}

function islHonestyTailCsv(report: ISLExportReport): string[] {
  return [
    report.energy_ledger,
    report.authorized_factors,
    report.orbit_inputs,
    report.role,
    publishedMarking(report.output_marking),
    publishedStatus(report.scientific_status),
    "not_satisfied",
    "not_met",
  ];
}

function reportCsvRecord(report: ISLExportReport): string[] {
  return [
    "report",
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ...islSampleContextCsv(report),
    ...ISL_REPORT_ORBIT_GAP,
    ...islHonestyTailCsv(report),
  ];
}

function craftCsvRecord(report: ISLExportReport, craft: Record<string, string> | undefined): string[] {
  return [
    "spacecraft",
    publishedText(craft?.scheme_id),
    publishedText(craft?.frozen_identity),
    publishedText(craft?.source_sha256),
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ...islSampleContextCsv(report),
    publishedText(craft?.altitude_m),
    publishedText(craft?.altitude_unit),
    publishedText(craft?.altitude_source),
    publishedText(craft?.ltan_h),
    publishedText(craft?.ltan_unit),
    publishedText(craft?.node_kind),
    publishedText(craft?.ltan_source),
    publishedText(craft?.semi_major_axis_m),
    publishedText(craft?.semi_major_axis_unit),
    publishedText(craft?.semi_major_axis_marking),
    publishedText(craft?.inclination_rad),
    publishedText(craft?.inclination_unit),
    publishedText(craft?.inclination_marking),
    ...ISL_LINK_GAP,
    ...islHonestyTailCsv(report),
  ];
}

function linkCsvRecord(report: ISLExportReport, link: Record<string, string> | undefined): string[] {
  return [
    "link",
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    publishedText(link?.from_scheme_id),
    publishedText(link?.to_scheme_id),
    ...islSampleContextCsv(report),
    ...ISL_CRAFT_ORBIT_GAP,
    ISL_EXPORT_MISSING,
    publishedText(link?.range_m),
    publishedText(link?.range_unit),
    publishedText(link?.range_marking),
    publishedText(link?.earth_occulted),
    publishedText(link?.geometric_los),
    publishedText(link?.geometric_los_marking),
    ...islHonestyTailCsv(report),
  ];
}

function honestyCsvRecord(): string[] {
  const note = [ISL_EXPORT_SCOPE_NOTE, ISL_EXPORT_HONESTY, "缺值保持 missing"].join("；");
  const row = Array.from({ length: ISL_EXPORT_CSV_HEADER.length }, () => ISL_EXPORT_MISSING);
  row[0] = "honesty";
  row[1] = "只读摘要";
  row[2] = note;
  row[ISL_EXPORT_CSV_HEADER.length - 4] = "simulated";
  row[ISL_EXPORT_CSV_HEADER.length - 3] = "unverified";
  row[ISL_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[ISL_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}
