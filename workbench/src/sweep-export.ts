import type { SweepPoint, SweepReport } from "./types.ts";

export const SWEEP_ALTITUDE_CSV_FILENAME = "indigit-sat-sweep-altitude.csv";
export const SWEEP_LTAN_CSV_FILENAME = "indigit-sat-sweep-ltan.csv";

export const SWEEP_CSV_HEADER = [
  "param_name",
  "param_value",
  "frozen_identity",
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

/** 当前扫频参数对应的离线 CSV 文件名。未知参数拒绝。 */
export function sweepCsvFilename(param: string): string {
  if (param === "altitude_m") return SWEEP_ALTITUDE_CSV_FILENAME;
  if (param === "ltan_hours") return SWEEP_LTAN_CSV_FILENAME;
  throw new Error("扫频 CSV 文件名只对应 altitude_m 或 ltan_hours");
}

/**
 * 把已经加载的扫频 JSON 写成中文 Markdown 工程表。
 * 格子只抄已发表原文。missing 仍是 missing。不排名，也不重算。
 */
export function formatSweepMarkdown(report: SweepReport): string {
  const lines: string[] = [];
  lines.push("# 参数扫频报告", "");
  lines.push(`- 命令: \`${report.headline}\``);
  lines.push(`- 模型: \`${report.model_id}\``);
  lines.push(`- 科学状态: \`${report.scientific_status}\``);
  lines.push(`- 输出标记: \`${report.output_marking}\``);
  lines.push(`- 节点地方时: \`${report.node_kind}\``);
  lines.push(`- 基线方案: \`${report.baseline_name}\`（\`${report.baseline_id}\`）`);
  lines.push(`- 基线冻结身份: \`${report.baseline_frozen_identity}\``);
  lines.push(`- 基线源 SHA-256: \`${report.baseline_source_sha256}\``);
  lines.push(`- 扫频参数: \`${report.param}\``);
  lines.push(`- 范围: ${report.from} 到 ${report.to}，步长 ${report.step}`);
  lines.push(`- 采样点数: ${String(report.point_count)}`);
  lines.push("- 这是中立工程扫频表，不排名，不写推荐点，也不另作判定。", "");

  lines.push("## 扫频表", "");
  lines.push(`| # | \`${report.param}\` | 日照分数 | 地影时长 s | 发电 W | 母线负载 W | 功率裕度 W | 地影结论 | 本体低 K | 本体高 K | 帆板低 K | 帆板高 K |`);
  lines.push("|---|---|---|---|---|---|---|---|---|---|---|---|");
  for (const point of report.points) {
    lines.push(
      `| ${String(point.index)} | ${publishedCell(point.param_value)} | ${publishedCell(point.illumination_sunlit_fraction)} | ${publishedCell(point.eclipse_duration_s)} | ${publishedCell(point.array_generation_w)} | ${publishedCell(point.bus_load_w)} | ${publishedCell(point.power_margin_w)} | ${publishedCell(point.eclipse_energy_verdict)} | ${publishedCell(point.body_temperature_envelope_low_k)} | ${publishedCell(point.body_temperature_envelope_high_k)} | ${publishedCell(point.array_temperature_envelope_low_k)} | ${publishedCell(point.array_temperature_envelope_high_k)} |`,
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
    lines.push("", "## 扫频说明", "");
    for (const note of report.notes) lines.push(`- ${note}`);
  }

  return `${lines.join("\n")}\n`;
}

/**
 * 写出与 sat sweep --format csv 相同的扫频表。
 * 每一行都带诚实列。缺值保持 missing。
 */
export function formatSweepCsv(report: SweepReport): string {
  const records = [SWEEP_CSV_HEADER.map((name) => name), ...report.points.map((point) => csvRow(report, point))];
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

function csvRow(report: SweepReport, point: SweepPoint): string[] {
  return [
    report.param,
    publishedCell(point.param_value),
    point.frozen_identity,
    publishedCell(point.illumination_sunlit_fraction),
    publishedCell(point.eclipse_duration_s),
    publishedCell(point.array_generation_w),
    publishedCell(point.bus_load_w),
    publishedCell(point.power_margin_w),
    publishedCell(point.eclipse_energy_verdict),
    publishedCell(point.body_temperature_envelope_low_k),
    publishedCell(point.body_temperature_envelope_high_k),
    publishedCell(point.array_temperature_envelope_low_k),
    publishedCell(point.array_temperature_envelope_high_k),
    report.honesty.output_marking,
    report.honesty.scientific_status,
    report.honesty.sat_req_007,
    report.honesty.stage_f,
  ];
}

/** 已发表格子保持原文。空串写成 missing，不填 0。 */
export function publishedSweepCell(value: string): string {
  if (value.length === 0 || value === "missing") return "missing";
  return value;
}

function publishedCell(value: string): string {
  return publishedSweepCell(value);
}

function csvField(value: string): string {
  if (/[",\r\n]/.test(value)) return `"${value.replaceAll("\"", "\"\"")}"`;
  return value;
}
