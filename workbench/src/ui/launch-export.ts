import { csvField } from "../csv.ts";
import { isRecord } from "../json.ts";
import { parseLaunchReports } from "../parse-launch.ts";

/** 发射约束摘要必须带上的诚实边界。仿真不得写成测量。 */
export const LAUNCH_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 质量、包络与入轨假定的范围。不是火箭飞行，也不是运载选型。 */
export const LAUNCH_EXPORT_SCOPE_NOTE =
  "质量、包络与入轨假定不进入能量账，也不是授权单因素。这不是火箭飞行，也不是运载选型。";

export const LAUNCH_EXPORT_MARKDOWN_FILENAME = "indigit-sat-launch-constraint.md";
export const LAUNCH_EXPORT_CSV_FILENAME = "indigit-sat-launch-constraint.csv";
export const LAUNCH_EXPORT_MISSING = "missing";

export const LAUNCH_EXPORT_CSV_HEADER = [
  "record_type",
  "scheme_id",
  "frozen_identity",
  "source_sha256",
  "mass_kg",
  "mass_unit",
  "mass_source",
  "envelope_x_m",
  "envelope_y_m",
  "envelope_z_m",
  "envelope_unit",
  "envelope_source",
  "injection_altitude_m",
  "injection_altitude_unit",
  "injection_altitude_source",
  "injection_ltan_h",
  "injection_ltan_unit",
  "injection_node_kind",
  "injection_ltan_source",
  "scheme_altitude_m",
  "scheme_altitude_unit",
  "scheme_ltan_h",
  "scheme_ltan_unit",
  "scheme_node_kind",
  "altitude_agreement",
  "ltan_agreement",
  "injection_consistency",
  "disagreement",
  "orbit_inputs",
  "energy_ledger",
  "authorized_factors",
  "mass_properties",
  "role",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

const REPORT_FIELDS = [
  ["scheme_id", "schemeId"],
  ["frozen_identity", "frozenIdentity"],
  ["source_sha256", "sourceSha256"],
  ["mass_kg", "massKg"],
  ["mass_unit", "massUnit"],
  ["mass_source", "massSource"],
  ["envelope_x_m", "envelopeXM"],
  ["envelope_y_m", "envelopeYM"],
  ["envelope_z_m", "envelopeZM"],
  ["envelope_unit", "envelopeUnit"],
  ["envelope_source", "envelopeSource"],
  ["injection_altitude_m", "injectionAltitudeM"],
  ["injection_altitude_unit", "injectionAltitudeUnit"],
  ["injection_altitude_source", "injectionAltitudeSource"],
  ["injection_ltan_h", "injectionLtanH"],
  ["injection_ltan_unit", "injectionLtanUnit"],
  ["injection_node_kind", "injectionNodeKind"],
  ["injection_ltan_source", "injectionLtanSource"],
  ["scheme_altitude_m", "schemeAltitudeM"],
  ["scheme_altitude_unit", "schemeAltitudeUnit"],
  ["scheme_ltan_h", "schemeLtanH"],
  ["scheme_ltan_unit", "schemeLtanUnit"],
  ["scheme_node_kind", "schemeNodeKind"],
  ["altitude_agreement", "altitudeAgreement"],
  ["ltan_agreement", "ltanAgreement"],
  ["injection_consistency", "consistency"],
  ["disagreement", "disagreement"],
  ["orbit_inputs", "orbitInputs"],
  ["energy_ledger", "energyLedger"],
  ["authorized_factors", "authorizedFactors"],
  ["mass_properties", "massProperties"],
  ["role", "role"],
  ["output_marking", "outputMarking"],
  ["scientific_status", "scientificStatus"],
] as const;

export function launchExportMarkdownFilename(): string {
  return LAUNCH_EXPORT_MARKDOWN_FILENAME;
}

export function launchExportCsvFilename(): string {
  return LAUNCH_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表发射约束夹具写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算一致性，不补造。
 */
export function formatLaunchExportMarkdown(published: unknown): string {
  const reports = publishedReports(published);
  const first = reports[0];
  const lines: string[] = [
    "# 发射约束只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(first?.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(first?.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${LAUNCH_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的质量、包络、入轨假定、一致性结论与方案冻结身份。浏览器不求解运载，不重算入轨，也不改写轨道高度或升交点地方时 LTAN。缺值保持 missing。",
    "",
  ];
  if (reports.length === 0) {
    lines.push(...reportMarkdown(undefined));
  } else {
    for (const report of reports) lines.push(...reportMarkdown(report));
  }
  lines.push(LAUNCH_EXPORT_SCOPE_NOTE, LAUNCH_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

/**
 * 把已发表发射约束写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatLaunchExportCsv(published: unknown): string {
  const reports = publishedReports(published);
  const records: string[][] = [LAUNCH_EXPORT_CSV_HEADER.map((name) => name)];
  if (reports.length === 0) {
    records.push(reportCsvRecord(undefined));
  } else {
    for (const report of reports) records.push(reportCsvRecord(report));
  }
  records.push(honestyCsvRecord());
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

function reportMarkdown(report: Record<string, string> | undefined): string[] {
  const schemeId = markdownCell(publishedText(report?.scheme_id));
  return [
    `## ${schemeId}`,
    "",
    `- scheme_id: ${schemeId}`,
    `- 冻结身份: ${markdownCell(publishedText(report?.frozen_identity))}`,
    `- 源 SHA-256: ${markdownCell(publishedText(report?.source_sha256))}`,
    `- 角色: ${markdownCell(publishedText(report?.role))}`,
    `- 输出标记: \`${markdownCell(publishedText(report?.output_marking))}\``,
    `- 科学状态: \`${markdownCell(publishedText(report?.scientific_status))}\``,
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`mass_kg\` | ${markdownCell(publishedText(report?.mass_kg))} | ${markdownCell(publishedText(report?.mass_unit))} | ${markdownCell(publishedText(report?.mass_source))} |`,
    `| \`envelope_x_m\` | ${markdownCell(publishedText(report?.envelope_x_m))} | ${markdownCell(publishedText(report?.envelope_unit))} | ${markdownCell(publishedText(report?.envelope_source))} |`,
    `| \`envelope_y_m\` | ${markdownCell(publishedText(report?.envelope_y_m))} | ${markdownCell(publishedText(report?.envelope_unit))} | ${markdownCell(publishedText(report?.envelope_source))} |`,
    `| \`envelope_z_m\` | ${markdownCell(publishedText(report?.envelope_z_m))} | ${markdownCell(publishedText(report?.envelope_unit))} | ${markdownCell(publishedText(report?.envelope_source))} |`,
    `| \`injection_altitude_m\` | ${markdownCell(publishedText(report?.injection_altitude_m))} | ${markdownCell(publishedText(report?.injection_altitude_unit))} | ${markdownCell(publishedText(report?.injection_altitude_source))} |`,
    `| \`injection_ltan_h\` | ${markdownCell(publishedText(report?.injection_ltan_h))} | ${markdownCell(publishedText(report?.injection_ltan_unit))} | ${markdownCell(publishedText(report?.injection_ltan_source))} |`,
    `| \`injection_node_kind\` | ${markdownCell(publishedText(report?.injection_node_kind))} | ${LAUNCH_EXPORT_MISSING} | ${markdownCell(publishedText(report?.injection_ltan_source))} |`,
    `| \`scheme_altitude_m\` | ${markdownCell(publishedText(report?.scheme_altitude_m))} | ${markdownCell(publishedText(report?.scheme_altitude_unit))} | ${LAUNCH_EXPORT_MISSING} |`,
    `| \`scheme_ltan_h\` | ${markdownCell(publishedText(report?.scheme_ltan_h))} | ${markdownCell(publishedText(report?.scheme_ltan_unit))} | ${LAUNCH_EXPORT_MISSING} |`,
    `| \`scheme_node_kind\` | ${markdownCell(publishedText(report?.scheme_node_kind))} | ${LAUNCH_EXPORT_MISSING} | ${LAUNCH_EXPORT_MISSING} |`,
    "",
    "| 字段 | 已发表结论 |",
    "|---|---|",
    `| \`altitude_agreement\` | ${markdownCell(publishedText(report?.altitude_agreement))} |`,
    `| \`ltan_agreement\` | ${markdownCell(publishedText(report?.ltan_agreement))} |`,
    `| \`injection_consistency\` | ${markdownCell(publishedText(report?.injection_consistency))} |`,
    `| \`disagreement\` | ${markdownCell(publishedText(report?.disagreement))} |`,
    `| \`orbit_inputs\` | ${markdownCell(publishedText(report?.orbit_inputs))} |`,
    `| \`energy_ledger\` | ${markdownCell(publishedText(report?.energy_ledger))} |`,
    `| \`authorized_factors\` | ${markdownCell(publishedText(report?.authorized_factors))} |`,
    `| \`mass_properties\` | ${markdownCell(publishedText(report?.mass_properties))} |`,
    "",
  ];
}

function reportCsvRecord(report: Record<string, string> | undefined): string[] {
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

function honestyCsvRecord(): string[] {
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

function publishedReports(published: unknown): Record<string, string>[] {
  if (typeof published === "string") return reportsFromText(published);
  const doc = asRecord(published);
  if (typeof doc?.text === "string") return reportsFromText(doc.text);
  const items = asArray(doc?.reports);
  if (items.length === 0 && Array.isArray(published)) {
    return published.map((item) => normalizeReport(item));
  }
  return items.map((item) => normalizeReport(item));
}

function reportsFromText(text: string): Record<string, string>[] {
  try {
    return parseLaunchReports(text).map((report) => normalizeReport(report));
  } catch {
    return [];
  }
}

function normalizeReport(value: unknown): Record<string, string> {
  const row = asRecord(value);
  const out: Record<string, string> = {};
  for (const [snake, camel] of REPORT_FIELDS) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return isRecord(value) ? value : undefined;
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function publishedText(value: unknown): string {
  if (typeof value !== "string") return LAUNCH_EXPORT_MISSING;
  const trimmed = value.trim();
  if (trimmed.length === 0 || trimmed === "缺失") return LAUNCH_EXPORT_MISSING;
  return trimmed;
}

function publishedMarking(value: unknown): string {
  const text = publishedText(value);
  return text === LAUNCH_EXPORT_MISSING ? "simulated" : text;
}

function publishedStatus(value: unknown): string {
  const text = publishedText(value);
  return text === LAUNCH_EXPORT_MISSING ? "unverified" : text;
}

function markdownCell(value: string): string {
  return publishedText(value)
    .replaceAll("|", "\\|")
    .replaceAll("\r\n", " ")
    .replaceAll("\n", " ")
    .replaceAll("\r", " ");
}
