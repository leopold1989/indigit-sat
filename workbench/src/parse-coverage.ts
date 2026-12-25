/**
 * 只拆 `sat coverage` 已经印出的键值。
 * 不数方案份数，不比较角度，也不把字符串再解析成浮点数。
 */
export interface CoverageScheme {
  schemeId: string;
  accessId: string;
  frozenIdentity: string;
  sourceSha256: string;
  altitudeM: string;
  altitudeUnit: string;
  altitudeSource: string;
  ltanH: string;
  ltanUnit: string;
  nodeKind: string;
  geometryReachable: string;
  lightingVerdict: string;
  lightingLabel: string;
  lightingPoor: string;
  sunElevationRad: string;
  sunElevationUnit: string;
  sunElevationMarking: string;
  coverage: string;
  accessSource: string;
}

export interface CoverageReport {
  sameTarget: string;
  placeName: string;
  epoch: string;
  targetOrbitAngleRad: string;
  targetOrbitAngleUnit: string;
  targetOrbitAngleSource: string;
  targetCrossTrackRad: string;
  targetCrossTrackUnit: string;
  targetCrossTrackSource: string;
  publishedAccessCount: string;
  coverageCount: string;
  revisitIntervalS: string;
  revisitIntervalUnit: string;
  revisitIntervalSource: string;
  energyLedger: string;
  authorizedFactors: string;
  orbitInputs: string;
  scientificStatus: string;
  outputMarking: string;
  schemes: CoverageScheme[];
}

const HEADER = "indigit-sat coverage";
const SCHEME = "indigit-sat coverage-scheme";

export function parseCoverageReport(text: string): CoverageReport {
  const parts = text.split(SCHEME);
  const head = parts[0] ?? "";
  if (!head.includes(HEADER) || parts.length < 2) {
    throw new Error("覆盖报告原文没有命令输出");
  }
  const header = fieldsOf(head);
  const read = (key: string): string => header[key] ?? "";
  const schemes: CoverageScheme[] = [];
  for (const part of parts.slice(1)) {
    schemes.push(schemeFromFields(fieldsOf(part)));
  }
  return {
    sameTarget: read("same_target"),
    placeName: read("place_name"),
    epoch: read("epoch"),
    targetOrbitAngleRad: read("target_orbit_angle_rad"),
    targetOrbitAngleUnit: read("target_orbit_angle_unit"),
    targetOrbitAngleSource: read("target_orbit_angle_source"),
    targetCrossTrackRad: read("target_cross_track_rad"),
    targetCrossTrackUnit: read("target_cross_track_unit"),
    targetCrossTrackSource: read("target_cross_track_source"),
    publishedAccessCount: read("published_access_count"),
    coverageCount: read("coverage_count"),
    revisitIntervalS: read("revisit_interval_s"),
    revisitIntervalUnit: read("revisit_interval_unit"),
    revisitIntervalSource: read("revisit_interval_source"),
    energyLedger: read("energy_ledger"),
    authorizedFactors: read("authorized_factors"),
    orbitInputs: read("orbit_inputs"),
    scientificStatus: read("scientific_status"),
    outputMarking: read("output_marking"),
    schemes,
  };
}

function fieldsOf(block: string): Record<string, string> {
  const fields: Record<string, string> = {};
  for (const line of block.split("\n")) {
    const cut = line.indexOf(": ");
    if (cut <= 0) continue;
    const key = line.slice(0, cut);
    if (fields[key] === undefined) fields[key] = line.slice(cut + 2);
  }
  return fields;
}

function schemeFromFields(fields: Record<string, string>): CoverageScheme {
  const read = (key: string): string => fields[key] ?? "";
  return {
    schemeId: read("scheme_id"),
    accessId: read("access_id"),
    frozenIdentity: read("frozen_identity"),
    sourceSha256: read("source_sha256"),
    altitudeM: read("altitude_m"),
    altitudeUnit: read("altitude_unit"),
    altitudeSource: read("altitude_source"),
    ltanH: read("ltan_h"),
    ltanUnit: read("ltan_unit"),
    nodeKind: read("node_kind"),
    geometryReachable: read("geometry_reachable"),
    lightingVerdict: read("lighting_verdict"),
    lightingLabel: read("lighting_label"),
    lightingPoor: read("lighting_poor"),
    sunElevationRad: read("sun_elevation_rad"),
    sunElevationUnit: read("sun_elevation_unit"),
    sunElevationMarking: read("sun_elevation_marking"),
    coverage: read("coverage"),
    accessSource: read("access_source"),
  };
}

/** 只翻译命令行已经印出的 covered 或 not_covered。 */
export function coverageLabel(word: string): string {
  if (word === "covered") return "几何覆盖 · covered";
  if (word === "not_covered") return "几何未覆盖 · not_covered";
  if (word === "") return "缺失";
  return word;
}

/** 只翻译命令行已经印出的 true 或 false。 */
export function publishedBoolWord(word: string): string {
  if (word === "true") return "是 · true";
  if (word === "false") return "否 · false";
  if (word === "") return "缺失";
  return word;
}

/** 只接上已经印出的十进制文本。missing 保持缺失，不补一个间隔。 */
export function publishedInterval(value: string, unit: string): string {
  if (value === "" || value === "missing" || unit === "") return "缺失";
  return `${value} ${unit}`;
}
