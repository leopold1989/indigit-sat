import { csvField } from "../csv.ts";
import {
  COVERAGE_EXPORT_MISSING,
  publishedReport,
  type CoverageExportReport,
} from "./coverage-export-parse.ts";
import {
  publishedMarking,
  publishedMissingText as publishedText,
  publishedStatus,
} from "./summary-export-format.ts";
import {
  COVERAGE_EXPORT_CSV_FILENAME,
  COVERAGE_EXPORT_HONESTY,
  COVERAGE_EXPORT_SCOPE_NOTE,
} from "./coverage-export-constants.ts";

export const COVERAGE_EXPORT_CSV_HEADER = [
  "record_type",
  "scheme_id",
  "access_id",
  "frozen_identity",
  "source_sha256",
  "same_target",
  "place_name",
  "epoch",
  "target_orbit_angle_rad",
  "target_orbit_angle_unit",
  "target_orbit_angle_source",
  "target_cross_track_rad",
  "target_cross_track_unit",
  "target_cross_track_source",
  "published_access_count",
  "coverage_count",
  "revisit_interval_s",
  "revisit_interval_unit",
  "revisit_interval_source",
  "altitude_m",
  "altitude_unit",
  "altitude_source",
  "ltan_h",
  "ltan_unit",
  "node_kind",
  "geometry_reachable",
  "lighting_verdict",
  "lighting_label",
  "lighting_poor",
  "sun_elevation_rad",
  "sun_elevation_unit",
  "sun_elevation_marking",
  "coverage",
  "access_source",
  "energy_ledger",
  "authorized_factors",
  "orbit_inputs",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

function regionCsvRecord(report: CoverageExportReport): string[] {
  return [
    "region",
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    report.same_target,
    report.place_name,
    report.epoch,
    report.target_orbit_angle_rad,
    report.target_orbit_angle_unit,
    report.target_orbit_angle_source,
    report.target_cross_track_rad,
    report.target_cross_track_unit,
    report.target_cross_track_source,
    report.published_access_count,
    report.coverage_count,
    report.revisit_interval_s,
    report.revisit_interval_unit,
    report.revisit_interval_source,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    COVERAGE_EXPORT_MISSING,
    report.energy_ledger,
    report.authorized_factors,
    report.orbit_inputs,
    publishedMarking(report.output_marking),
    publishedStatus(report.scientific_status),
    "not_satisfied",
    "not_met",
  ];
}

function schemeCsvRecord(report: CoverageExportReport, scheme: Record<string, string> | undefined): string[] {
  return [
    "scheme",
    publishedText(scheme?.scheme_id),
    publishedText(scheme?.access_id),
    publishedText(scheme?.frozen_identity),
    publishedText(scheme?.source_sha256),
    report.same_target,
    report.place_name,
    report.epoch,
    report.target_orbit_angle_rad,
    report.target_orbit_angle_unit,
    report.target_orbit_angle_source,
    report.target_cross_track_rad,
    report.target_cross_track_unit,
    report.target_cross_track_source,
    report.published_access_count,
    report.coverage_count,
    report.revisit_interval_s,
    report.revisit_interval_unit,
    report.revisit_interval_source,
    publishedText(scheme?.altitude_m),
    publishedText(scheme?.altitude_unit),
    publishedText(scheme?.altitude_source),
    publishedText(scheme?.ltan_h),
    publishedText(scheme?.ltan_unit),
    publishedText(scheme?.node_kind),
    publishedText(scheme?.geometry_reachable),
    publishedText(scheme?.lighting_verdict),
    publishedText(scheme?.lighting_label),
    publishedText(scheme?.lighting_poor),
    publishedText(scheme?.sun_elevation_rad),
    publishedText(scheme?.sun_elevation_unit),
    publishedText(scheme?.sun_elevation_marking),
    publishedText(scheme?.coverage),
    publishedText(scheme?.access_source),
    report.energy_ledger,
    report.authorized_factors,
    report.orbit_inputs,
    publishedMarking(report.output_marking),
    publishedStatus(report.scientific_status),
    "not_satisfied",
    "not_met",
  ];
}

function honestyCsvRecord(): string[] {
  const note = [COVERAGE_EXPORT_SCOPE_NOTE, COVERAGE_EXPORT_HONESTY, "缺值保持 missing"].join("；");
  const row = Array.from({ length: COVERAGE_EXPORT_CSV_HEADER.length }, () => COVERAGE_EXPORT_MISSING);
  row[0] = "honesty";
  row[1] = "只读摘要";
  row[2] = note;
  row[COVERAGE_EXPORT_CSV_HEADER.length - 4] = "simulated";
  row[COVERAGE_EXPORT_CSV_HEADER.length - 3] = "unverified";
  row[COVERAGE_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[COVERAGE_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}

/**
 * 把已发表覆盖与重访写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatCoverageExportCsv(published: unknown): string {
  const report = publishedReport(published);
  const records: string[][] = [COVERAGE_EXPORT_CSV_HEADER.map((name) => name)];
  records.push(regionCsvRecord(report));
  if (report.schemes.length === 0) {
    records.push(schemeCsvRecord(report, undefined));
  } else {
    for (const scheme of report.schemes) records.push(schemeCsvRecord(report, scheme));
  }
  records.push(honestyCsvRecord());
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

export function coverageExportCsvFilename(): string {
  return COVERAGE_EXPORT_CSV_FILENAME;
}