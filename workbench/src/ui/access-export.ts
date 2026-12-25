import { csvField } from "../csv.ts";
import { isRecord } from "../json.ts";

/** 过境摘要必须带上的诚实边界。仿真不得写成测量。 */
export const ACCESS_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 轨道参考系诚实说明。当前是轨道系几何示意，不冒充 ECEF，也不虚构历元。 */
export const ACCESS_EXPORT_FRAME_NOTE =
  "当前为轨道系几何示意，不冒充 ECEF，也不虚构历元。";

export const ACCESS_EXPORT_MARKDOWN_FILENAME = "indigit-sat-access.md";
export const ACCESS_EXPORT_CSV_FILENAME = "indigit-sat-access.csv";
export const ACCESS_EXPORT_MISSING = "missing";

export const ACCESS_EXPORT_CSV_HEADER = [
  "record_type",
  "id",
  "label",
  "time_s",
  "orbit_t0_s",
  "orbit_t1_s",
  "display_s",
  "psi_rad",
  "phase",
  "phase_label",
  "satellite_in_eclipse",
  "off_nadir_rad",
  "gimbal_along_rad",
  "gimbal_cross_rad",
  "gimbal_saturated",
  "body_slew_rad",
  "body_boresight_separation_rad",
  "sample_generation_w",
  "cruise_generation_w",
  "generation_change_w",
  "interval_load_name",
  "interval_load_w",
  "sample_power_margin_w",
  "cruise_power_margin_w",
  "power_margin_change_w",
  "geometry_reachable",
  "lighting_poor",
  "lighting_verdict",
  "lighting_label",
  "scheme_id",
  "access_id",
  "frozen_identity",
  "source_sha256",
  "node_kind",
  "footprint_resolution",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

const SUMMARY_FIELDS = [
  "settle_time_s",
  "settle_psi_rad",
  "off_nadir_rad",
  "gimbal_along_rad",
  "gimbal_cross_rad",
  "body_slew_rad",
  "body_boresight_separation_rad",
  "sample_generation_w",
  "cruise_generation_w",
  "generation_change_w",
  "sample_power_margin_w",
  "cruise_power_margin_w",
  "power_margin_change_w",
  "marking",
  "not_orbit_average_ledger",
] as const;

const ORBIT_FIELDS = [
  "semi_major_axis_m",
  "earth_radius_m",
  "period_s",
  "beta_rad",
  "eclipse_half_angle_rad",
  "sun_direction_f",
  "marking",
] as const;

const LIGHTING_FIELDS = [
  "sun_elevation_rad",
  "sun_elevation_marking",
  "poor_threshold_rad",
  "poor_threshold_source",
  "verdict",
  "label",
  "geometry_reachable",
  "lighting_poor",
] as const;

const SAMPLE_FIELDS = [
  "time_s",
  "psi_rad",
  "phase",
  "phase_label",
  "satellite_in_eclipse",
  "boresight_off_nadir_rad",
  "gimbal_along_rad",
  "gimbal_cross_rad",
  "gimbal_saturated",
  "body_slew_rad",
  "body_boresight_separation_rad",
  "sample_generation_w",
  "cruise_generation_w",
  "generation_change_w",
  "interval_load_name",
  "interval_load_w",
  "sample_power_margin_w",
  "cruise_power_margin_w",
  "power_margin_change_w",
  "power_marking",
  "not_orbit_average_ledger",
] as const;

const BEAT_FIELDS = [
  "id",
  "label",
  "orbit_t0_s",
  "orbit_t1_s",
  "display_s",
  "viewpoint",
  "show_satellite",
  "show_schematic",
] as const;

export function accessExportMarkdownFilename(): string {
  return ACCESS_EXPORT_MARKDOWN_FILENAME;
}

export function accessExportCsvFilename(): string {
  return ACCESS_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表成像访问夹具写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不写时间戳或绝对路径。
 */
export function formatAccessExportMarkdown(published: unknown): string {
  const doc = asRecord(published);
  const lighting = asRecord(doc?.lighting);
  const summary = asRecord(doc?.summary);
  const orbit = asRecord(doc?.orbit);
  const target = asRecord(doc?.target);
  const beats = asArray(doc?.beats);
  const samples = asArray(doc?.samples);
  const lines: string[] = [
    "# 成像过境只读摘要",
    "",
    `- 方案: ${publishedText(doc?.scheme_id)}`,
    `- 访问: ${publishedText(doc?.access_id)}`,
    `- 冻结身份: ${publishedText(doc?.frozen_identity)}`,
    `- 源 SHA-256: ${publishedText(doc?.source_sha256)}`,
    `- node_kind: ${publishedText(doc?.node_kind)}`,
    `- 历元: ${ACCESS_EXPORT_MISSING}`,
    `- 足迹分辨率: ${publishedText(doc?.footprint_resolution)}`,
    `- 输出标记: \`${publishedText(doc?.output_marking)}\``,
    `- 科学状态: \`${publishedText(doc?.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 轨道参考系: ${ACCESS_EXPORT_FRAME_NOTE}`,
    "",
    "这些条目只抄已经发表的成像访问夹具字段。浏览器不求解过境、可见性、光照或功率。缺值保持 missing。样本瓦特不是轨道平均账本。",
    "",
    "## 轨道几何",
    "",
    publishedNote(doc?.frame_note),
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
  ];
  for (const key of ORBIT_FIELDS) {
    lines.push(`| \`${key}\` | ${markdownCell(publishedValue(orbit?.[key]))} |`);
  }
  lines.push(
    "",
    "## 目标",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
    `| \`position_f_m\` | ${markdownCell(publishedValue(target?.position_f_m))} |`,
    `| \`source\` | ${markdownCell(publishedText(target?.source))} |`,
    `| \`marking\` | ${markdownCell(publishedText(target?.marking))} |`,
    "",
    "## 光照与可见性",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
  );
  for (const key of LIGHTING_FIELDS) {
    lines.push(`| \`${key}\` | ${markdownCell(publishedValue(lighting?.[key]))} |`);
  }
  lines.push(
    "",
    "## 稳住中点摘要",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
  );
  for (const key of SUMMARY_FIELDS) {
    lines.push(`| \`${key}\` | ${markdownCell(publishedValue(summary?.[key]))} |`);
  }
  lines.push(
    "",
    "## 播放窗口",
    "",
    `| ${BEAT_FIELDS.map((key) => `\`${key}\``).join(" | ")} |`,
    `|${BEAT_FIELDS.map(() => "---").join("|")}|`,
  );
  if (beats.length === 0) {
    lines.push(`| ${BEAT_FIELDS.map(() => ACCESS_EXPORT_MISSING).join(" | ")} |`);
  } else {
    for (const item of beats) {
      const beat = asRecord(item);
      lines.push(`| ${BEAT_FIELDS.map((key) => markdownCell(publishedValue(beat?.[key]))).join(" | ")} |`);
    }
  }
  lines.push(
    "",
    "## 采样明细",
    "",
    `| 序号 | ${SAMPLE_FIELDS.map((key) => `\`${key}\``).join(" | ")} |`,
    `|---|${SAMPLE_FIELDS.map(() => "---").join("|")}|`,
  );
  if (samples.length === 0) {
    lines.push(`| ${ACCESS_EXPORT_MISSING} | ${SAMPLE_FIELDS.map(() => ACCESS_EXPORT_MISSING).join(" | ")} |`);
  } else {
    samples.forEach((item, index) => {
      const sample = asRecord(item);
      lines.push(
        `| ${String(index + 1)} | ${SAMPLE_FIELDS.map((key) => markdownCell(publishedValue(sample?.[key]))).join(" | ")} |`,
      );
    });
  }
  lines.push("", ACCESS_EXPORT_FRAME_NOTE, ACCESS_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

/**
 * 把已发表成像访问夹具写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatAccessExportCsv(published: unknown): string {
  const doc = asRecord(published);
  const lighting = asRecord(doc?.lighting);
  const summary = asRecord(doc?.summary);
  const beats = asArray(doc?.beats);
  const samples = asArray(doc?.samples);
  const identity = identityFields(doc, lighting);
  const records: string[][] = [ACCESS_EXPORT_CSV_HEADER.map((name) => name)];
  records.push(summaryCsvRecord(summary, identity));
  if (beats.length === 0) {
    records.push(emptyDetailRecord("beat", identity));
  } else {
    for (const item of beats) records.push(beatCsvRecord(asRecord(item), identity));
  }
  if (samples.length === 0) {
    records.push(emptyDetailRecord("sample", identity));
  } else {
    samples.forEach((item, index) => {
      records.push(sampleCsvRecord(asRecord(item), index, identity));
    });
  }
  records.push(honestyCsvRecord(identity, beats.length, samples.length));
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

interface AccessIdentity {
  geometry_reachable: string;
  lighting_poor: string;
  lighting_verdict: string;
  lighting_label: string;
  scheme_id: string;
  access_id: string;
  frozen_identity: string;
  source_sha256: string;
  node_kind: string;
  footprint_resolution: string;
  output_marking: string;
  scientific_status: string;
}

function identityFields(
  doc: Record<string, unknown> | undefined,
  lighting: Record<string, unknown> | undefined,
): AccessIdentity {
  return {
    geometry_reachable: publishedValue(lighting?.geometry_reachable),
    lighting_poor: publishedValue(lighting?.lighting_poor),
    lighting_verdict: publishedText(lighting?.verdict),
    lighting_label: publishedText(lighting?.label),
    scheme_id: publishedText(doc?.scheme_id),
    access_id: publishedText(doc?.access_id),
    frozen_identity: publishedText(doc?.frozen_identity),
    source_sha256: publishedText(doc?.source_sha256),
    node_kind: publishedText(doc?.node_kind),
    footprint_resolution: publishedText(doc?.footprint_resolution),
    output_marking: publishedText(doc?.output_marking),
    scientific_status: publishedText(doc?.scientific_status),
  };
}

function identityTail(identity: AccessIdentity): string[] {
  return [
    identity.geometry_reachable,
    identity.lighting_poor,
    identity.lighting_verdict,
    identity.lighting_label,
    identity.scheme_id,
    identity.access_id,
    identity.frozen_identity,
    identity.source_sha256,
    identity.node_kind,
    identity.footprint_resolution,
    identity.output_marking === ACCESS_EXPORT_MISSING ? "simulated" : identity.output_marking,
    identity.scientific_status === ACCESS_EXPORT_MISSING ? "unverified" : identity.scientific_status,
    "not_satisfied",
    "not_met",
  ];
}

function summaryCsvRecord(summary: Record<string, unknown> | undefined, identity: AccessIdentity): string[] {
  return [
    "summary",
    "settle",
    "稳住中点摘要",
    publishedValue(summary?.settle_time_s),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    publishedValue(summary?.settle_psi_rad),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    publishedValue(summary?.off_nadir_rad),
    publishedValue(summary?.gimbal_along_rad),
    publishedValue(summary?.gimbal_cross_rad),
    ACCESS_EXPORT_MISSING,
    publishedValue(summary?.body_slew_rad),
    publishedValue(summary?.body_boresight_separation_rad),
    publishedValue(summary?.sample_generation_w),
    publishedValue(summary?.cruise_generation_w),
    publishedValue(summary?.generation_change_w),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    publishedValue(summary?.sample_power_margin_w),
    publishedValue(summary?.cruise_power_margin_w),
    publishedValue(summary?.power_margin_change_w),
    ...identityTail(identity),
  ];
}

function beatCsvRecord(beat: Record<string, unknown> | undefined, identity: AccessIdentity): string[] {
  return [
    "beat",
    publishedText(beat?.id),
    publishedText(beat?.label),
    ACCESS_EXPORT_MISSING,
    publishedValue(beat?.orbit_t0_s),
    publishedValue(beat?.orbit_t1_s),
    publishedValue(beat?.display_s),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ...identityTail(identity),
  ];
}

function sampleCsvRecord(
  sample: Record<string, unknown> | undefined,
  index: number,
  identity: AccessIdentity,
): string[] {
  return [
    "sample",
    String(index + 1),
    publishedText(sample?.phase_label),
    publishedValue(sample?.time_s),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    publishedValue(sample?.psi_rad),
    publishedText(sample?.phase),
    publishedText(sample?.phase_label),
    publishedValue(sample?.satellite_in_eclipse),
    publishedValue(sample?.boresight_off_nadir_rad),
    publishedValue(sample?.gimbal_along_rad),
    publishedValue(sample?.gimbal_cross_rad),
    publishedValue(sample?.gimbal_saturated),
    publishedValue(sample?.body_slew_rad),
    publishedValue(sample?.body_boresight_separation_rad),
    publishedValue(sample?.sample_generation_w),
    publishedValue(sample?.cruise_generation_w),
    publishedValue(sample?.generation_change_w),
    publishedText(sample?.interval_load_name),
    publishedValue(sample?.interval_load_w),
    publishedValue(sample?.sample_power_margin_w),
    publishedValue(sample?.cruise_power_margin_w),
    publishedValue(sample?.power_margin_change_w),
    ...identityTail(identity),
  ];
}

function emptyDetailRecord(kind: "beat" | "sample", identity: AccessIdentity): string[] {
  return [
    kind,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ...identityTail(identity),
  ];
}

function honestyCsvRecord(identity: AccessIdentity, beatCount: number, sampleCount: number): string[] {
  const note = [
    `窗口 ${String(beatCount)}`,
    `采样 ${String(sampleCount)}`,
    "历元 missing",
    ACCESS_EXPORT_FRAME_NOTE,
    ACCESS_EXPORT_HONESTY,
  ].join("；");
  return [
    "honesty",
    "只读摘要",
    note,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ...identityTail(identity),
  ];
}

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return isRecord(value) ? value : undefined;
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function publishedText(value: unknown): string {
  if (typeof value !== "string") return ACCESS_EXPORT_MISSING;
  const trimmed = value.trim();
  return trimmed.length === 0 ? ACCESS_EXPORT_MISSING : trimmed;
}

function publishedValue(value: unknown): string {
  if (typeof value === "string") return publishedText(value);
  if (typeof value === "number") return Number.isFinite(value) ? JSON.stringify(value) : ACCESS_EXPORT_MISSING;
  if (typeof value === "boolean") return value ? "true" : "false";
  if (Array.isArray(value)) {
    if (value.length === 0) return ACCESS_EXPORT_MISSING;
    return value.map((item) => publishedValue(item)).join(" ");
  }
  return ACCESS_EXPORT_MISSING;
}

function publishedNote(value: unknown): string {
  const text = publishedText(value);
  return text === ACCESS_EXPORT_MISSING ? ACCESS_EXPORT_FRAME_NOTE : `${text} ${ACCESS_EXPORT_FRAME_NOTE}`;
}

function markdownCell(value: string): string {
  return publishedText(value)
    .replaceAll("|", "\\|")
    .replaceAll("\r\n", " ")
    .replaceAll("\n", " ")
    .replaceAll("\r", " ");
}
