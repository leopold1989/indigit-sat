import { parseISLReport } from "../parse-isl.ts";
import { asArray, asRecord, publishedMissingText as publishedText } from "./summary-export-format.ts";

export const ISL_EXPORT_MISSING = "missing";

export interface ISLExportReport {
  role: string;
  place_name: string;
  epoch: string;
  sample: string;
  psi_rad: string;
  psi_unit: string;
  psi_source: string;
  spacecraft_count: string;
  link_count: string;
  earth_radius_m: string;
  earth_radius_unit: string;
  earth_radius_source: string;
  solar_declination_rad: string;
  solar_declination_unit: string;
  solar_declination_source: string;
  frame: string;
  catalog: string;
  next_pass: string;
  energy_ledger: string;
  authorized_factors: string;
  orbit_inputs: string;
  output_marking: string;
  scientific_status: string;
  craft: Record<string, string>[];
  links: Record<string, string>[];
}

const REPORT_FIELDS = [
  ["role", "role"],
  ["place_name", "placeName"],
  ["epoch", "epoch"],
  ["sample", "sample"],
  ["psi_rad", "psiRad"],
  ["psi_unit", "psiUnit"],
  ["psi_source", "psiSource"],
  ["spacecraft_count", "spacecraftCount"],
  ["link_count", "linkCount"],
  ["earth_radius_m", "earthRadiusM"],
  ["earth_radius_unit", "earthRadiusUnit"],
  ["earth_radius_source", "earthRadiusSource"],
  ["solar_declination_rad", "solarDeclinationRad"],
  ["solar_declination_unit", "solarDeclinationUnit"],
  ["solar_declination_source", "solarDeclinationSource"],
  ["frame", "frame"],
  ["catalog", "catalog"],
  ["next_pass", "nextPass"],
  ["energy_ledger", "energyLedger"],
  ["authorized_factors", "authorizedFactors"],
  ["orbit_inputs", "orbitInputs"],
  ["output_marking", "outputMarking"],
  ["scientific_status", "scientificStatus"],
] as const;

export const ISL_EXPORT_CRAFT_FIELDS = [
  ["scheme_id", "schemeId"],
  ["frozen_identity", "frozenIdentity"],
  ["source_sha256", "sourceSha256"],
  ["altitude_m", "altitudeM"],
  ["altitude_unit", "altitudeUnit"],
  ["altitude_source", "altitudeSource"],
  ["ltan_h", "ltanH"],
  ["ltan_unit", "ltanUnit"],
  ["node_kind", "nodeKind"],
  ["ltan_source", "ltanSource"],
  ["semi_major_axis_m", "semiMajorAxisM"],
  ["semi_major_axis_unit", "semiMajorAxisUnit"],
  ["semi_major_axis_marking", "semiMajorAxisMarking"],
  ["inclination_rad", "inclinationRad"],
  ["inclination_unit", "inclinationUnit"],
  ["inclination_marking", "inclinationMarking"],
] as const;

export const ISL_EXPORT_LINK_FIELDS = [
  ["from_scheme_id", "fromSchemeId"],
  ["to_scheme_id", "toSchemeId"],
  ["range_m", "rangeM"],
  ["range_unit", "rangeUnit"],
  ["range_marking", "rangeMarking"],
  ["earth_occulted", "earthOcculted"],
  ["geometric_los", "geometricLos"],
  ["geometric_los_marking", "geometricLosMarking"],
] as const;

export function publishedReport(published: unknown): ISLExportReport {
  if (typeof published === "string") return reportFromText(published);
  const doc = asRecord(published);
  if (typeof doc?.text === "string") return reportFromText(doc.text);
  return normalizeReport(doc);
}

function reportFromText(text: string): ISLExportReport {
  try {
    return normalizeReport(parseISLReport(text));
  } catch {
    return emptyReport();
  }
}

function normalizeReport(value: unknown): ISLExportReport {
  const row = asRecord(value);
  const out = emptyReport();
  for (const [snake, camel] of REPORT_FIELDS) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  out.craft = asArray(row?.craft).map((item) => normalizeFields(item, ISL_EXPORT_CRAFT_FIELDS));
  out.links = asArray(row?.links).map((item) => normalizeFields(item, ISL_EXPORT_LINK_FIELDS));
  return out;
}

function normalizeFields(
  value: unknown,
  fields: readonly (readonly [string, string])[],
): Record<string, string> {
  const row = asRecord(value);
  const out: Record<string, string> = {};
  for (const [snake, camel] of fields) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function emptyReport(): ISLExportReport {
  return {
    role: ISL_EXPORT_MISSING,
    place_name: ISL_EXPORT_MISSING,
    epoch: ISL_EXPORT_MISSING,
    sample: ISL_EXPORT_MISSING,
    psi_rad: ISL_EXPORT_MISSING,
    psi_unit: ISL_EXPORT_MISSING,
    psi_source: ISL_EXPORT_MISSING,
    spacecraft_count: ISL_EXPORT_MISSING,
    link_count: ISL_EXPORT_MISSING,
    earth_radius_m: ISL_EXPORT_MISSING,
    earth_radius_unit: ISL_EXPORT_MISSING,
    earth_radius_source: ISL_EXPORT_MISSING,
    solar_declination_rad: ISL_EXPORT_MISSING,
    solar_declination_unit: ISL_EXPORT_MISSING,
    solar_declination_source: ISL_EXPORT_MISSING,
    frame: ISL_EXPORT_MISSING,
    catalog: ISL_EXPORT_MISSING,
    next_pass: ISL_EXPORT_MISSING,
    energy_ledger: ISL_EXPORT_MISSING,
    authorized_factors: ISL_EXPORT_MISSING,
    orbit_inputs: ISL_EXPORT_MISSING,
    output_marking: ISL_EXPORT_MISSING,
    scientific_status: ISL_EXPORT_MISSING,
    craft: [],
    links: [],
  };
}