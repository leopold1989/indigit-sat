import { publishedMissingText as publishedText } from "./summary-export-format.ts";
import {
  LAUNCH_EXPORT_CSV_HEADER,
  LAUNCH_EXPORT_HONESTY,
  LAUNCH_EXPORT_MISSING,
  LAUNCH_EXPORT_SCOPE_NOTE,
} from "./launch-export-constants.ts";

export function reportCsvRecord(report: Record<string, string> | undefined): string[] {
  return [
    "scheme",
    publishedText(report?.scheme_id),
    publishedText(report?.frozen_identity),
    publishedText(report?.source_sha256),
    publishedText(report?.mass_kg),
    publishedText(report?.mass_unit),
    publishedText(report?.mass_source),
    publishedText(report?.envelope_x_m),
    publishedText(report?.envelope_y_m),
    publishedText(report?.envelope_z_m),
    publishedText(report?.envelope_unit),
    publishedText(report?.envelope_source),
    publishedText(report?.injection_altitude_m),
    publishedText(report?.injection_altitude_unit),
    publishedText(report?.injection_altitude_source),
    publishedText(report?.injection_ltan_h),
    publishedText(report?.injection_ltan_unit),
    publishedText(report?.injection_node_kind),
    publishedText(report?.injection_ltan_source),
    publishedText(report?.scheme_altitude_m),
    publishedText(report?.scheme_altitude_unit),
    publishedText(report?.scheme_ltan_h),
    publishedText(report?.scheme_ltan_unit),
    publishedText(report?.scheme_node_kind),
    publishedText(report?.altitude_agreement),
    publishedText(report?.ltan_agreement),
    publishedText(report?.injection_consistency),
    publishedText(report?.disagreement),
    publishedText(report?.orbit_inputs),
    publishedText(report?.energy_ledger),
    publishedText(report?.authorized_factors),
    publishedText(report?.mass_properties),
    publishedText(report?.role),
    publishedText(report?.output_marking),
    publishedText(report?.scientific_status),
    "not_satisfied",
    "not_met",
  ];
}

export function honestyCsvRecord(): string[] {
  const note = [LAUNCH_EXPORT_SCOPE_NOTE, LAUNCH_EXPORT_HONESTY, "缺值保持 missing"].join("；");
  const row = Array.from({ length: LAUNCH_EXPORT_CSV_HEADER.length }, () => LAUNCH_EXPORT_MISSING);
  row[0] = "honesty";
  row[1] = "只读摘要";
  row[2] = note;
  row[LAUNCH_EXPORT_CSV_HEADER.length - 4] = "simulated";
  row[LAUNCH_EXPORT_CSV_HEADER.length - 3] = "unverified";
  row[LAUNCH_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[LAUNCH_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}