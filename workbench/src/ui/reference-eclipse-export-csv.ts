import {
  publishedMarking,
  publishedMissingText as publishedText,
  publishedStatus,
} from "./summary-export-format.ts";

export const REFERENCE_ECLIPSE_EXPORT_CSV_HEADER = [
  "record_type",
  "scheme_id",
  "frozen_identity",
  "source_sha256",
  "reference_fixture_sha256",
  "case_id",
  "role",
  "authority",
  "replaces_published_output",
  "tool",
  "tool_version",
  "detector",
  "detector_mode",
  "reference_shadow",
  "published_model",
  "published_eclipse_duration_s",
  "reference_eclipse_duration_s",
  "difference_reference_minus_published_s",
  "reference_events",
  "setup_check_cylindrical_detector_s",
  "setup_check_role",
  "unchanged_quantities",
  "illumination_sunlit_fraction",
  "orbit_altitude_m",
  "bus_load_w",
  "energy_ledger",
  "temperature",
  "note",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

export function reportCsvRecord(report: Record<string, string> | undefined): string[] {
  return [
    "scheme",
    publishedText(report?.scheme_id),
    publishedText(report?.frozen_identity),
    publishedText(report?.source_sha256),
    publishedText(report?.reference_fixture_sha256),
    publishedText(report?.case_id),
    publishedText(report?.role),
    publishedText(report?.authority),
    publishedText(report?.replaces_published_output),
    publishedText(report?.tool),
    publishedText(report?.tool_version),
    publishedText(report?.detector),
    publishedText(report?.detector_mode),
    publishedText(report?.reference_shadow),
    publishedText(report?.published_model),
    publishedText(report?.published_eclipse_duration_s),
    publishedText(report?.reference_eclipse_duration_s),
    publishedText(report?.difference_reference_minus_published_s),
    publishedText(report?.reference_events),
    publishedText(report?.setup_check_cylindrical_detector_s),
    publishedText(report?.setup_check_role),
    publishedText(report?.unchanged_quantities),
    publishedText(report?.illumination_sunlit_fraction),
    publishedText(report?.orbit_altitude_m),
    publishedText(report?.bus_load_w),
    publishedText(report?.energy_ledger),
    publishedText(report?.temperature),
    publishedText(report?.note),
    publishedMarking(report?.output_marking),
    publishedStatus(report?.scientific_status),
    "not_satisfied",
    "not_met",
  ];
}

export function honestyCsvRecord(
  headerLength: number,
  missing: string,
  scopeNote: string,
  honesty: string,
): string[] {
  const note = [scopeNote, honesty, "缺值保持 missing"].join("；");
  const row = Array.from({ length: headerLength }, () => missing);
  row[0] = "honesty";
  row[1] = "只读摘要";
  row[2] = note;
  row[headerLength - 4] = "simulated";
  row[headerLength - 3] = "unverified";
  row[headerLength - 2] = "not_satisfied";
  row[headerLength - 1] = "not_met";
  return row;
}
