import type { BatchCompareReport, BatchCompareRow } from "./types.ts";

export const BATCH_COMPARE_CSV_FILENAME = "indigit-sat-batch-compare.csv";

const CSV_HEADER = [
  "index",
  "label",
  "scheme_id",
  "scheme_name",
  "source_sha256",
  "frozen_identity",
  "altitude_m",
  "ltan_hours",
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "array_generation_w",
  "bus_load_w",
  "power_margin_w",
  "eclipse_verdict",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

/**
 * 把已经加载的多方案权衡 JSON 写成与 sat batch-compare 相同的中文 Markdown。
 * 格子只抄已发表原文。missing 仍是 missing。不排名，也不重算。
 */
export function formatBatchCompareMarkdown(report: BatchCompareReport): string {
  const lines: string[] = [];
  lines.push("# 多方案权衡汇总", "");
  lines.push(`- 命令: \`${report.headline}\``);
  lines.push(`- 模型: \`${report.model_id}\``);
  lines.push(`- 科学状态: \`${report.scientific_status}\``);
  lines.push(`- 输出标记: \`${report.output_marking}\``);
  lines.push(`- 节点地方时: \`${report.node_kind}\``);
  lines.push(`- 方案数: ${String(report.scheme_count)}`, "");

  lines.push("## 方案身份", "");
  lines.push("| # | 标签 | 方案编号 | 方案名称 | 冻结身份 | 源 SHA-256 |");
  lines.push("|---|---|---|---|---|---|");
  for (const row of report.rows) {
    lines.push(
      `| ${String(row.index)} | \`${row.label}\` | \`${row.scheme_id}\` | ${row.scheme_name} | \`${row.frozen_identity}\` | \`${row.source_sha256}\` |`,
    );
  }
  lines.push("");

  lines.push("## 权衡表", "");
  lines.push("| # | 方案编号 | 高度 m | LTAN h | 日照分数 | 地影时长 s | 发电 W | 母线负载 W | 功率裕度 W | 地影结论 | 本体低 K | 本体高 K | 帆板低 K | 帆板高 K |");
  lines.push("|---|---|---|---|---|---|---|---|---|---|---|---|---|---|");
  for (const row of report.rows) {
    lines.push(
      `| ${String(row.index)} | \`${row.scheme_id}\` | ${publishedCell(row.altitude_m)} | ${publishedCell(row.ltan_hours)} | ${publishedCell(row.illumination_sunlit_fraction)} | ${publishedCell(row.eclipse_duration_s)} | ${publishedCell(row.array_generation_w)} | ${publishedCell(row.bus_load_w)} | ${publishedCell(row.power_margin_w)} | ${publishedCell(row.eclipse_verdict)} | ${publishedCell(row.body_temperature_envelope_low_k)} | ${publishedCell(row.body_temperature_envelope_high_k)} | ${publishedCell(row.array_temperature_envelope_low_k)} | ${publishedCell(row.array_temperature_envelope_high_k)} |`,
    );
  }
  lines.push("");

  lines.push("## 诚实与边界", "");
  lines.push(`- output_marking: ${report.honesty.output_marking}`);
  lines.push(`- scientific_status: ${report.honesty.scientific_status}`);
  lines.push(`- SAT-REQ-007: ${report.honesty.sat_req_007}`);
  lines.push(`- Stage F: ${report.honesty.stage_f}`);
  lines.push(`- ${report.honesty.note}`);

  if (report.notes.length > 0) {
    lines.push("", "## 权衡说明", "");
    for (const note of report.notes) lines.push(`- ${note}`);
  }

  return `${lines.join("\n")}\n`;
}

/**
 * 写出与 sat batch-compare --format csv 相同的权衡表。
 * 每一行都带诚实列。缺值保持 missing。
 */
export function formatBatchCompareCsv(report: BatchCompareReport): string {
  const records = [CSV_HEADER.map((name) => name), ...report.rows.map((row) => csvRow(report, row))];
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

function csvRow(report: BatchCompareReport, row: BatchCompareRow): string[] {
  return [
    String(row.index),
    row.label,
    row.scheme_id,
    row.scheme_name,
    row.source_sha256,
    row.frozen_identity,
    publishedCell(row.altitude_m),
    publishedCell(row.ltan_hours),
    publishedCell(row.illumination_sunlit_fraction),
    publishedCell(row.eclipse_duration_s),
    publishedCell(row.array_generation_w),
    publishedCell(row.bus_load_w),
    publishedCell(row.power_margin_w),
    publishedCell(row.eclipse_verdict),
    publishedCell(row.body_temperature_envelope_low_k),
    publishedCell(row.body_temperature_envelope_high_k),
    publishedCell(row.array_temperature_envelope_low_k),
    publishedCell(row.array_temperature_envelope_high_k),
    report.honesty.output_marking,
    report.honesty.scientific_status,
    report.honesty.sat_req_007,
    report.honesty.stage_f,
  ];
}

/** 已发表格子保持原文。空串写成 missing，不填 0。 */
export function publishedCell(value: string): string {
  if (value.length === 0 || value === "missing") return "missing";
  return value;
}

function csvField(value: string): string {
  if (/[",\r\n]/.test(value)) return `"${value.replaceAll("\"", "\"\"")}"`;
  return value;
}
