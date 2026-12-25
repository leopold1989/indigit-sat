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
