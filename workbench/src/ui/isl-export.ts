import { csvField } from "../csv.ts";
import { isRecord } from "../json.ts";
import { parseISLReport } from "../parse-isl.ts";

/** 星间视线摘要必须带上的诚实边界。仿真不得写成测量。 */
export const ISL_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 高度和 LTAN 仍是方案输入。视线不进入能量账，也不是授权因素。 */
export const ISL_EXPORT_SCOPE_NOTE =
  "高度和 LTAN 仍是方案输入；视线不进入能量账，也不是授权因素；这不是星座运行台，也不是路由或调度。浏览器不求解距离或地球遮挡。";

export const ISL_EXPORT_MARKDOWN_FILENAME = "indigit-sat-isl.md";
export const ISL_EXPORT_CSV_FILENAME = "indigit-sat-isl.csv";
export const ISL_EXPORT_MISSING = "missing";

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

const CRAFT_FIELDS = [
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

const LINK_FIELDS = [
  ["from_scheme_id", "fromSchemeId"],
  ["to_scheme_id", "toSchemeId"],
  ["range_m", "rangeM"],
  ["range_unit", "rangeUnit"],
  ["range_marking", "rangeMarking"],
  ["earth_occulted", "earthOcculted"],
  ["geometric_los", "geometricLos"],
  ["geometric_los_marking", "geometricLosMarking"],
] as const;

export function islExportMarkdownFilename(): string {
  return ISL_EXPORT_MARKDOWN_FILENAME;
}

export function islExportCsvFilename(): string {
  return ISL_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表星间视线夹具写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不求解距离或地球遮挡。
 */
export function formatISLExportMarkdown(published: unknown): string {
  const report = publishedReport(published);
  const lines: string[] = [
    "# 星间视线只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(report.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(report.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${ISL_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的星间视线夹具：方案冻结身份、源 SHA-256、已发表高度、LTAN、半长轴、倾角，以及链路距离、地球遮挡与几何视线。浏览器不求解距离或地球遮挡。缺值保持 missing。",
    "",
    "## 同一假定样本",
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`place_name\` | ${markdownCell(report.place_name)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`epoch\` | ${markdownCell(report.epoch)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`sample\` | ${markdownCell(report.sample)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`psi_rad\` | ${markdownCell(report.psi_rad)} | ${markdownCell(report.psi_unit)} | ${markdownCell(report.psi_source)} |`,
    `| \`spacecraft_count\` | ${markdownCell(report.spacecraft_count)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`link_count\` | ${markdownCell(report.link_count)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`earth_radius_m\` | ${markdownCell(report.earth_radius_m)} | ${markdownCell(report.earth_radius_unit)} | ${markdownCell(report.earth_radius_source)} |`,
    `| \`solar_declination_rad\` | ${markdownCell(report.solar_declination_rad)} | ${markdownCell(report.solar_declination_unit)} | ${markdownCell(report.solar_declination_source)} |`,
    `| \`frame\` | ${markdownCell(report.frame)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`catalog\` | ${markdownCell(report.catalog)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`next_pass\` | ${markdownCell(report.next_pass)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`energy_ledger\` | ${markdownCell(report.energy_ledger)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`authorized_factors\` | ${markdownCell(report.authorized_factors)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`orbit_inputs\` | ${markdownCell(report.orbit_inputs)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`role\` | ${markdownCell(report.role)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    "",
  ];
  if (report.craft.length === 0) {
    lines.push(...craftMarkdown(undefined));
  } else {
    for (const craft of report.craft) lines.push(...craftMarkdown(craft));
  }
  if (report.links.length === 0) {
    lines.push(...linkMarkdown(undefined));
  } else {
    for (const link of report.links) lines.push(...linkMarkdown(link));
  }
  lines.push(ISL_EXPORT_SCOPE_NOTE, ISL_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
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

interface ISLExportReport {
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

function craftMarkdown(craft: Record<string, string> | undefined): string[] {
  const schemeId = markdownCell(publishedText(craft?.scheme_id));
  return [
    `## ${schemeId}`,
    "",
    `- scheme_id: ${schemeId}`,
    `- 冻结身份: ${markdownCell(publishedText(craft?.frozen_identity))}`,
    `- 源 SHA-256: ${markdownCell(publishedText(craft?.source_sha256))}`,
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`altitude_m\` | ${markdownCell(publishedText(craft?.altitude_m))} | ${markdownCell(publishedText(craft?.altitude_unit))} | ${markdownCell(publishedText(craft?.altitude_source))} |`,
    `| \`ltan_h\` | ${markdownCell(publishedText(craft?.ltan_h))} | ${markdownCell(publishedText(craft?.ltan_unit))} | ${markdownCell(publishedText(craft?.ltan_source))} |`,
    `| \`node_kind\` | ${markdownCell(publishedText(craft?.node_kind))} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`semi_major_axis_m\` | ${markdownCell(publishedText(craft?.semi_major_axis_m))} | ${markdownCell(publishedText(craft?.semi_major_axis_unit))} | ${markdownCell(publishedText(craft?.semi_major_axis_marking))} |`,
    `| \`inclination_rad\` | ${markdownCell(publishedText(craft?.inclination_rad))} | ${markdownCell(publishedText(craft?.inclination_unit))} | ${markdownCell(publishedText(craft?.inclination_marking))} |`,
    "",
  ];
}

function linkMarkdown(link: Record<string, string> | undefined): string[] {
  const fromId = markdownCell(publishedText(link?.from_scheme_id));
  const toId = markdownCell(publishedText(link?.to_scheme_id));
  return [
    `## ${fromId} → ${toId}`,
    "",
    `- from_scheme_id: ${fromId}`,
    `- to_scheme_id: ${toId}`,
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`range_m\` | ${markdownCell(publishedText(link?.range_m))} | ${markdownCell(publishedText(link?.range_unit))} | ${markdownCell(publishedText(link?.range_marking))} |`,
    `| \`earth_occulted\` | ${markdownCell(publishedText(link?.earth_occulted))} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`geometric_los\` | ${markdownCell(publishedText(link?.geometric_los))} | ${ISL_EXPORT_MISSING} | ${markdownCell(publishedText(link?.geometric_los_marking))} |`,
    "",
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
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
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

function craftCsvRecord(report: ISLExportReport, craft: Record<string, string> | undefined): string[] {
  return [
    "spacecraft",
    publishedText(craft?.scheme_id),
    publishedText(craft?.frozen_identity),
    publishedText(craft?.source_sha256),
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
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
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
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

function linkCsvRecord(report: ISLExportReport, link: Record<string, string> | undefined): string[] {
  return [
    "link",
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    ISL_EXPORT_MISSING,
    publishedText(link?.from_scheme_id),
    publishedText(link?.to_scheme_id),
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
    ISL_EXPORT_MISSING,
    publishedText(link?.range_m),
    publishedText(link?.range_unit),
    publishedText(link?.range_marking),
    publishedText(link?.earth_occulted),
    publishedText(link?.geometric_los),
    publishedText(link?.geometric_los_marking),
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

function publishedReport(published: unknown): ISLExportReport {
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
  out.craft = asArray(row?.craft).map((item) => normalizeFields(item, CRAFT_FIELDS));
  out.links = asArray(row?.links).map((item) => normalizeFields(item, LINK_FIELDS));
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

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return isRecord(value) ? value : undefined;
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function publishedText(value: unknown): string {
  if (typeof value !== "string") return ISL_EXPORT_MISSING;
  const trimmed = value.trim();
  if (trimmed.length === 0 || trimmed === "缺失") return ISL_EXPORT_MISSING;
  return trimmed;
}

function publishedMarking(value: unknown): string {
  const text = publishedText(value);
  return text === ISL_EXPORT_MISSING ? "simulated" : text;
}

function publishedStatus(value: unknown): string {
  const text = publishedText(value);
  return text === ISL_EXPORT_MISSING ? "unverified" : text;
}

function markdownCell(value: string): string {
  return publishedText(value)
    .replaceAll("|", "\\|")
    .replaceAll("\r\n", " ")
    .replaceAll("\n", " ")
    .replaceAll("\r", " ");
}
