import { csvField } from "../csv.ts";
import { isRecord } from "../json.ts";

/** 地影参考摘要必须带上的诚实边界。仿真不得写成测量。 */
export const REFERENCE_ECLIPSE_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 权威仍是已发表圆柱本影。参考圆锥本影不写回光照、地影或能量账。 */
export const REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE =
  "权威地影时长仍是已发表的圆柱本影；参考圆锥本影单独标记，不写回光照、地影或能量账。这不是阶段 F，也不是飞行预测。浏览器不重算。";

export const REFERENCE_ECLIPSE_EXPORT_MARKDOWN_FILENAME = "indigit-sat-reference-eclipse.md";
export const REFERENCE_ECLIPSE_EXPORT_CSV_FILENAME = "indigit-sat-reference-eclipse.csv";
export const REFERENCE_ECLIPSE_EXPORT_MISSING = "missing";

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

const REPORT_FIELDS = [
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
] as const;

const HEADER = "indigit-sat reference-eclipse";

export function referenceEclipseExportMarkdownFilename(): string {
  return REFERENCE_ECLIPSE_EXPORT_MARKDOWN_FILENAME;
}

export function referenceEclipseExportCsvFilename(): string {
  return REFERENCE_ECLIPSE_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表地影参考夹具写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算时长或差值。
 */
export function formatReferenceEclipseExportMarkdown(published: unknown): string {
  const reports = publishedReports(published);
  const first = reports[0];
  const lines: string[] = [
    "# 地影参考只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(first?.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(first?.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的地影参考夹具：方案冻结身份、源 SHA-256、已发表圆柱本影时长、参考圆锥本影时长与已发表差值。浏览器不重算时长或差值。缺值保持 missing。",
    "",
  ];
  if (reports.length === 0) {
    lines.push(...reportMarkdown(undefined));
  } else {
    for (const report of reports) lines.push(...reportMarkdown(report));
  }
  lines.push(REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE, REFERENCE_ECLIPSE_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

/**
 * 把已发表地影参考写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatReferenceEclipseExportCsv(published: unknown): string {
  const reports = publishedReports(published);
  const records: string[][] = [REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.map((name) => name)];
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
    `- 参考夹具 SHA-256: ${markdownCell(publishedText(report?.reference_fixture_sha256))}`,
    `- case_id: ${markdownCell(publishedText(report?.case_id))}`,
    `- 角色: ${markdownCell(publishedText(report?.role))}`,
    `- 权威: ${markdownCell(publishedText(report?.authority))}`,
    `- 输出标记: \`${markdownCell(publishedText(report?.output_marking))}\``,
    `- 科学状态: \`${markdownCell(publishedText(report?.scientific_status))}\``,
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
    `| \`replaces_published_output\` | ${markdownCell(publishedText(report?.replaces_published_output))} |`,
    `| \`tool\` | ${markdownCell(publishedText(report?.tool))} |`,
    `| \`tool_version\` | ${markdownCell(publishedText(report?.tool_version))} |`,
    `| \`detector\` | ${markdownCell(publishedText(report?.detector))} |`,
    `| \`detector_mode\` | ${markdownCell(publishedText(report?.detector_mode))} |`,
    `| \`reference_shadow\` | ${markdownCell(publishedText(report?.reference_shadow))} |`,
    `| \`published_model\` | ${markdownCell(publishedText(report?.published_model))} |`,
    `| \`published_eclipse_duration_s\` | ${markdownCell(publishedText(report?.published_eclipse_duration_s))} |`,
    `| \`reference_eclipse_duration_s\` | ${markdownCell(publishedText(report?.reference_eclipse_duration_s))} |`,
    `| \`difference_reference_minus_published_s\` | ${markdownCell(publishedText(report?.difference_reference_minus_published_s))} |`,
    `| \`reference_events\` | ${markdownCell(publishedText(report?.reference_events))} |`,
    `| \`setup_check_cylindrical_detector_s\` | ${markdownCell(publishedText(report?.setup_check_cylindrical_detector_s))} |`,
    `| \`setup_check_role\` | ${markdownCell(publishedText(report?.setup_check_role))} |`,
    `| \`unchanged_quantities\` | ${markdownCell(publishedText(report?.unchanged_quantities))} |`,
    `| \`illumination_sunlit_fraction\` | ${markdownCell(publishedText(report?.illumination_sunlit_fraction))} |`,
    `| \`orbit_altitude_m\` | ${markdownCell(publishedText(report?.orbit_altitude_m))} |`,
    `| \`bus_load_w\` | ${markdownCell(publishedText(report?.bus_load_w))} |`,
    `| \`energy_ledger\` | ${markdownCell(publishedText(report?.energy_ledger))} |`,
    `| \`temperature\` | ${markdownCell(publishedText(report?.temperature))} |`,
    `| \`note\` | ${markdownCell(publishedText(report?.note))} |`,
    "",
  ];
}

function reportCsvRecord(report: Record<string, string> | undefined): string[] {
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

function honestyCsvRecord(): string[] {
  const note = [REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE, REFERENCE_ECLIPSE_EXPORT_HONESTY, "缺值保持 missing"].join("；");
  const row = Array.from({ length: REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.length }, () => REFERENCE_ECLIPSE_EXPORT_MISSING);
  row[0] = "honesty";
  row[1] = "只读摘要";
  row[2] = note;
  row[REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.length - 4] = "simulated";
  row[REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.length - 3] = "unverified";
  row[REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.length - 1] = "not_met";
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
  const parts = text.split(HEADER);
  const reports: Record<string, string>[] = [];
  for (const part of parts.slice(1)) {
    reports.push(normalizeReport(fieldsFromBlock(part)));
  }
  return reports;
}

function fieldsFromBlock(block: string): Record<string, string> {
  const fields: Record<string, string> = {};
  for (const line of block.split("\n")) {
    const cut = line.indexOf(": ");
    if (cut <= 0) continue;
    const key = line.slice(0, cut);
    if (fields[key] === undefined) fields[key] = line.slice(cut + 2);
  }
  return fields;
}

function normalizeReport(value: unknown): Record<string, string> {
  const row = asRecord(value);
  const out: Record<string, string> = {};
  for (const field of REPORT_FIELDS) {
    out[field] = publishedText(row?.[field]);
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
  if (typeof value !== "string") return REFERENCE_ECLIPSE_EXPORT_MISSING;
  const trimmed = value.trim();
  if (trimmed.length === 0 || trimmed === "缺失") return REFERENCE_ECLIPSE_EXPORT_MISSING;
  return trimmed;
}

function publishedMarking(value: unknown): string {
  const text = publishedText(value);
  return text === REFERENCE_ECLIPSE_EXPORT_MISSING ? "simulated" : text;
}

function publishedStatus(value: unknown): string {
  const text = publishedText(value);
  return text === REFERENCE_ECLIPSE_EXPORT_MISSING ? "unverified" : text;
}

function markdownCell(value: string): string {
  return publishedText(value)
    .replaceAll("|", "\\|")
    .replaceAll("\r\n", " ")
    .replaceAll("\n", " ")
    .replaceAll("\r", " ");
}
