import { csvField } from "../csv.ts";
import {
  ACCESS_EXPORT_FIELD_BEAT,
  ACCESS_EXPORT_FIELD_LIGHTING,
  ACCESS_EXPORT_FIELD_ORBIT,
  ACCESS_EXPORT_FIELD_SAMPLE,
  ACCESS_EXPORT_FIELD_SUMMARY,
  ACCESS_EXPORT_MISSING,
  accessExportBeatCsvRecord,
  accessExportEmptyDetailCsvRecord,
  accessExportHonestyCsvRecord,
  accessExportIdentityFields,
  accessExportPublishedNote,
  accessExportPublishedValue,
  accessExportSampleCsvRecord,
  accessExportSummaryCsvRecord,
} from "./access-export-parse.ts";
import { asArray, asRecord, markdownCell, publishedText } from "./summary-export-format.ts";

export { ACCESS_EXPORT_MISSING } from "./access-export-parse.ts";

/** 过境摘要必须带上的诚实边界。仿真不得写成测量。 */
export const ACCESS_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 轨道参考系诚实说明。当前是轨道系几何示意，不冒充 ECEF，也不虚构历元。 */
export const ACCESS_EXPORT_FRAME_NOTE =
  "当前为轨道系几何示意，不冒充 ECEF，也不虚构历元。";

export const ACCESS_EXPORT_MARKDOWN_FILENAME = "indigit-sat-access.md";
export const ACCESS_EXPORT_CSV_FILENAME = "indigit-sat-access.csv";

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
    accessExportPublishedNote(doc?.frame_note, ACCESS_EXPORT_FRAME_NOTE),
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
  ];
  for (const key of ACCESS_EXPORT_FIELD_ORBIT) {
    lines.push(`| \`${key}\` | ${markdownCell(accessExportPublishedValue(orbit?.[key]))} |`);
  }
  lines.push(
    "",
    "## 目标",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
    `| \`position_f_m\` | ${markdownCell(accessExportPublishedValue(target?.position_f_m))} |`,
    `| \`source\` | ${markdownCell(publishedText(target?.source))} |`,
    `| \`marking\` | ${markdownCell(publishedText(target?.marking))} |`,
    "",
    "## 光照与可见性",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
  );
  for (const key of ACCESS_EXPORT_FIELD_LIGHTING) {
    lines.push(`| \`${key}\` | ${markdownCell(accessExportPublishedValue(lighting?.[key]))} |`);
  }
  lines.push(
    "",
    "## 稳住中点摘要",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
  );
  for (const key of ACCESS_EXPORT_FIELD_SUMMARY) {
    lines.push(`| \`${key}\` | ${markdownCell(accessExportPublishedValue(summary?.[key]))} |`);
  }
  lines.push(
    "",
    "## 播放窗口",
    "",
    `| ${ACCESS_EXPORT_FIELD_BEAT.map((key) => `\`${key}\``).join(" | ")} |`,
    `|${ACCESS_EXPORT_FIELD_BEAT.map(() => "---").join("|")}|`,
  );
  if (beats.length === 0) {
    lines.push(`| ${ACCESS_EXPORT_FIELD_BEAT.map(() => ACCESS_EXPORT_MISSING).join(" | ")} |`);
  } else {
    for (const item of beats) {
      const beat = asRecord(item);
      lines.push(`| ${ACCESS_EXPORT_FIELD_BEAT.map((key) => markdownCell(accessExportPublishedValue(beat?.[key]))).join(" | ")} |`);
    }
  }
  lines.push(
    "",
    "## 采样明细",
    "",
    `| 序号 | ${ACCESS_EXPORT_FIELD_SAMPLE.map((key) => `\`${key}\``).join(" | ")} |`,
    `|---|${ACCESS_EXPORT_FIELD_SAMPLE.map(() => "---").join("|")}|`,
  );
  if (samples.length === 0) {
    lines.push(`| ${ACCESS_EXPORT_MISSING} | ${ACCESS_EXPORT_FIELD_SAMPLE.map(() => ACCESS_EXPORT_MISSING).join(" | ")} |`);
  } else {
    samples.forEach((item, index) => {
      const sample = asRecord(item);
      lines.push(
        `| ${String(index + 1)} | ${ACCESS_EXPORT_FIELD_SAMPLE.map((key) => markdownCell(accessExportPublishedValue(sample?.[key]))).join(" | ")} |`,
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
  const identity = accessExportIdentityFields(doc, lighting);
  const records: string[][] = [ACCESS_EXPORT_CSV_HEADER.map((name) => name)];
  records.push(accessExportSummaryCsvRecord(summary, identity));
  if (beats.length === 0) {
    records.push(accessExportEmptyDetailCsvRecord("beat", identity));
  } else {
    for (const item of beats) records.push(accessExportBeatCsvRecord(asRecord(item), identity));
  }
  if (samples.length === 0) {
    records.push(accessExportEmptyDetailCsvRecord("sample", identity));
  } else {
    samples.forEach((item, index) => {
      records.push(accessExportSampleCsvRecord(asRecord(item), index, identity));
    });
  }
  records.push(accessExportHonestyCsvRecord(identity, beats.length, samples.length, ACCESS_EXPORT_FRAME_NOTE, ACCESS_EXPORT_HONESTY));
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}