import { parseCoverageReport } from "../parse-coverage.ts";
import { asArray, asRecord, publishedMissingText as publishedText } from "./summary-export-format.ts";

export const COVERAGE_EXPORT_MISSING = "missing";

export const COVERAGE_EXPORT_REGION_FIELDS = [
  ["same_target", "sameTarget"],
  ["place_name", "placeName"],
  ["epoch", "epoch"],
  ["target_orbit_angle_rad", "targetOrbitAngleRad"],
  ["target_orbit_angle_unit", "targetOrbitAngleUnit"],
  ["target_orbit_angle_source", "targetOrbitAngleSource"],
  ["target_cross_track_rad", "targetCrossTrackRad"],
  ["target_cross_track_unit", "targetCrossTrackUnit"],
  ["target_cross_track_source", "targetCrossTrackSource"],
  ["published_access_count", "publishedAccessCount"],
  ["coverage_count", "coverageCount"],
  ["revisit_interval_s", "revisitIntervalS"],
  ["revisit_interval_unit", "revisitIntervalUnit"],
  ["revisit_interval_source", "revisitIntervalSource"],
  ["energy_ledger", "energyLedger"],
  ["authorized_factors", "authorizedFactors"],
  ["orbit_inputs", "orbitInputs"],
  ["output_marking", "outputMarking"],
  ["scientific_status", "scientificStatus"],
] as const;

export const COVERAGE_EXPORT_SCHEME_FIELDS = [
  ["scheme_id", "schemeId"],
  ["access_id", "accessId"],
  ["frozen_identity", "frozenIdentity"],
  ["source_sha256", "sourceSha256"],
  ["altitude_m", "altitudeM"],
  ["altitude_unit", "altitudeUnit"],
  ["altitude_source", "altitudeSource"],
  ["ltan_h", "ltanH"],
  ["ltan_unit", "ltanUnit"],
  ["node_kind", "nodeKind"],
  ["geometry_reachable", "geometryReachable"],
  ["lighting_verdict", "lightingVerdict"],
  ["lighting_label", "lightingLabel"],
  ["lighting_poor", "lightingPoor"],
  ["sun_elevation_rad", "sunElevationRad"],
  ["sun_elevation_unit", "sunElevationUnit"],
  ["sun_elevation_marking", "sunElevationMarking"],
  ["coverage", "coverage"],
  ["access_source", "accessSource"],
] as const;

export interface CoverageExportReport {
  same_target: string;
  place_name: string;
  epoch: string;
  target_orbit_angle_rad: string;
  target_orbit_angle_unit: string;
  target_orbit_angle_source: string;
  target_cross_track_rad: string;
  target_cross_track_unit: string;
  target_cross_track_source: string;
  published_access_count: string;
  coverage_count: string;
  revisit_interval_s: string;
  revisit_interval_unit: string;
  revisit_interval_source: string;
  energy_ledger: string;
  authorized_factors: string;
  orbit_inputs: string;
  output_marking: string;
  scientific_status: string;
  schemes: Record<string, string>[];
}

export function publishedReport(published: unknown): CoverageExportReport {
  if (typeof published === "string") return reportFromText(published);
  const doc = asRecord(published);
  if (typeof doc?.text === "string") return reportFromText(doc.text);
  return normalizeReport(doc);
}

function reportFromText(text: string): CoverageExportReport {
  try {
    return normalizeReport(parseCoverageReport(text));
  } catch {
    return emptyReport();
  }
}

function normalizeReport(value: unknown): CoverageExportReport {
  const row = asRecord(value);
  const out = emptyReport();
  for (const [snake, camel] of COVERAGE_EXPORT_REGION_FIELDS) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  const items = asArray(row?.schemes);
  out.schemes = items.map((item) => normalizeScheme(item));
  return out;
}

function normalizeScheme(value: unknown): Record<string, string> {
  const row = asRecord(value);
  const out: Record<string, string> = {};
  for (const [snake, camel] of COVERAGE_EXPORT_SCHEME_FIELDS) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function emptyReport(): CoverageExportReport {
  return {
    same_target: COVERAGE_EXPORT_MISSING,
    place_name: COVERAGE_EXPORT_MISSING,
    epoch: COVERAGE_EXPORT_MISSING,
    target_orbit_angle_rad: COVERAGE_EXPORT_MISSING,
    target_orbit_angle_unit: COVERAGE_EXPORT_MISSING,
    target_orbit_angle_source: COVERAGE_EXPORT_MISSING,
    target_cross_track_rad: COVERAGE_EXPORT_MISSING,
    target_cross_track_unit: COVERAGE_EXPORT_MISSING,
    target_cross_track_source: COVERAGE_EXPORT_MISSING,
    published_access_count: COVERAGE_EXPORT_MISSING,
    coverage_count: COVERAGE_EXPORT_MISSING,
    revisit_interval_s: COVERAGE_EXPORT_MISSING,
    revisit_interval_unit: COVERAGE_EXPORT_MISSING,
    revisit_interval_source: COVERAGE_EXPORT_MISSING,
    energy_ledger: COVERAGE_EXPORT_MISSING,
    authorized_factors: COVERAGE_EXPORT_MISSING,
    orbit_inputs: COVERAGE_EXPORT_MISSING,
    output_marking: COVERAGE_EXPORT_MISSING,
    scientific_status: COVERAGE_EXPORT_MISSING,
    schemes: [],
  };
}