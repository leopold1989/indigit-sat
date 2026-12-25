import { csvField } from "../csv.ts";
import { isRecord } from "../json.ts";
import { parseCoverageReport } from "../parse-coverage.ts";

/** 覆盖与重访摘要必须带上的诚实边界。仿真不得写成测量。 */
export const COVERAGE_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 高度和 LTAN 仍是方案输入。覆盖不进入能量账，也不是授权因素。 */
export const COVERAGE_EXPORT_SCOPE_NOTE =
  "高度和 LTAN 仍是方案输入；覆盖不进入能量账，也不是授权因素；这不是星座运行台，也不是星历预报，也不是星间链路。";

export const COVERAGE_EXPORT_MARKDOWN_FILENAME = "indigit-sat-coverage.md";
export const COVERAGE_EXPORT_CSV_FILENAME = "indigit-sat-coverage.csv";
export const COVERAGE_EXPORT_MISSING = "missing";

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

const REGION_FIELDS = [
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

const SCHEME_FIELDS = [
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

export function coverageExportMarkdownFilename(): string {
  return COVERAGE_EXPORT_MARKDOWN_FILENAME;
}

export function coverageExportCsvFilename(): string {
  return COVERAGE_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表覆盖与重访夹具写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不从轨道周期或 TLE 推算重访。
 */
export function formatCoverageExportMarkdown(published: unknown): string {
  const report = publishedReport(published);
  const schemes = report.schemes;
  const lines: string[] = [
    "# 覆盖与重访只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(report.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(report.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${COVERAGE_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的覆盖与重访夹具：方案冻结身份、区域几何可达与光照结论、目标太阳高度，以及重访间隔。浏览器不求解覆盖，不重算重访，也不从轨道周期或 TLE 推算间隔。缺值保持 missing。",
    "",
    "## 同一假定区域",
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`same_target\` | ${markdownCell(report.same_target)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`place_name\` | ${markdownCell(report.place_name)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`epoch\` | ${markdownCell(report.epoch)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`target_orbit_angle_rad\` | ${markdownCell(report.target_orbit_angle_rad)} | ${markdownCell(report.target_orbit_angle_unit)} | ${markdownCell(report.target_orbit_angle_source)} |`,
    `| \`target_cross_track_rad\` | ${markdownCell(report.target_cross_track_rad)} | ${markdownCell(report.target_cross_track_unit)} | ${markdownCell(report.target_cross_track_source)} |`,
    `| \`published_access_count\` | ${markdownCell(report.published_access_count)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`coverage_count\` | ${markdownCell(report.coverage_count)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`revisit_interval_s\` | ${markdownCell(report.revisit_interval_s)} | ${markdownCell(report.revisit_interval_unit)} | ${markdownCell(report.revisit_interval_source)} |`,
    `| \`energy_ledger\` | ${markdownCell(report.energy_ledger)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`authorized_factors\` | ${markdownCell(report.authorized_factors)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`orbit_inputs\` | ${markdownCell(report.orbit_inputs)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    "",
  ];
  if (schemes.length === 0) {
    lines.push(...schemeMarkdown(undefined));
  } else {
    for (const scheme of schemes) lines.push(...schemeMarkdown(scheme));
  }
  lines.push(COVERAGE_EXPORT_SCOPE_NOTE, COVERAGE_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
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

interface CoverageExportReport {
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

function schemeMarkdown(scheme: Record<string, string> | undefined): string[] {
  const schemeId = markdownCell(publishedText(scheme?.scheme_id));
  return [
    `## ${schemeId}`,
    "",
    `- scheme_id: ${schemeId}`,
    `- access_id: ${markdownCell(publishedText(scheme?.access_id))}`,
    `- 冻结身份: ${markdownCell(publishedText(scheme?.frozen_identity))}`,
    `- 源 SHA-256: ${markdownCell(publishedText(scheme?.source_sha256))}`,
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`altitude_m\` | ${markdownCell(publishedText(scheme?.altitude_m))} | ${markdownCell(publishedText(scheme?.altitude_unit))} | ${markdownCell(publishedText(scheme?.altitude_source))} |`,
    `| \`ltan_h\` | ${markdownCell(publishedText(scheme?.ltan_h))} | ${markdownCell(publishedText(scheme?.ltan_unit))} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`node_kind\` | ${markdownCell(publishedText(scheme?.node_kind))} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`sun_elevation_rad\` | ${markdownCell(publishedText(scheme?.sun_elevation_rad))} | ${markdownCell(publishedText(scheme?.sun_elevation_unit))} | ${markdownCell(publishedText(scheme?.sun_elevation_marking))} |`,
    "",
    "| 字段 | 已发表结论 |",
    "|---|---|",
    `| \`geometry_reachable\` | ${markdownCell(publishedText(scheme?.geometry_reachable))} |`,
    `| \`lighting_verdict\` | ${markdownCell(publishedText(scheme?.lighting_verdict))} |`,
    `| \`lighting_label\` | ${markdownCell(publishedText(scheme?.lighting_label))} |`,
    `| \`lighting_poor\` | ${markdownCell(publishedText(scheme?.lighting_poor))} |`,
    `| \`coverage\` | ${markdownCell(publishedText(scheme?.coverage))} |`,
    `| \`access_source\` | ${markdownCell(publishedText(scheme?.access_source))} |`,
    "",
  ];
}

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

function publishedReport(published: unknown): CoverageExportReport {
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
  for (const [snake, camel] of REGION_FIELDS) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  const items = asArray(row?.schemes);
  out.schemes = items.map((item) => normalizeScheme(item));
  return out;
}

function normalizeScheme(value: unknown): Record<string, string> {
  const row = asRecord(value);
  const out: Record<string, string> = {};
  for (const [snake, camel] of SCHEME_FIELDS) {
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

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return isRecord(value) ? value : undefined;
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function publishedText(value: unknown): string {
  if (typeof value !== "string") return COVERAGE_EXPORT_MISSING;
  const trimmed = value.trim();
  if (trimmed.length === 0 || trimmed === "缺失") return COVERAGE_EXPORT_MISSING;
  return trimmed;
}

function publishedMarking(value: unknown): string {
  const text = publishedText(value);
  return text === COVERAGE_EXPORT_MISSING ? "simulated" : text;
}

function publishedStatus(value: unknown): string {
  const text = publishedText(value);
  return text === COVERAGE_EXPORT_MISSING ? "unverified" : text;
}

function markdownCell(value: string): string {
  return publishedText(value)
    .replaceAll("|", "\\|")
    .replaceAll("\r\n", " ")
    .replaceAll("\n", " ")
    .replaceAll("\r", " ");
}
