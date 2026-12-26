import { formatBatchCompareCsv, formatBatchCompareMarkdown } from "./batch-compare-export.ts";
import { expect, fixtures } from "./check-fixtures-shared.ts";
import { parseBatchCompare } from "./parse-batch-compare.ts";
import { parseSweepGrid } from "./parse-sweep-grid.ts";
import { parseSweep } from "./parse-sweep.ts";
import { FACTOR_VIEWS } from "./partition.ts";
import { SWEEP_ALTITUDE_CSV_FILENAME, SWEEP_LTAN_CSV_FILENAME, formatSweepCsv } from "./sweep-export.ts";
import { SWEEP_GRID_CSV_FILENAME, SWEEP_GRID_CSV_HEADER, formatSweepGridCsv } from "./sweep-grid-export.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";

function runCheckFixturesBatchCompare(): void {
  const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
  const SCHEME_B_ID = "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f";
  const text = readFileSync(join(fixtures, "batch-compare.json"), "utf8");
  const report = parseBatchCompare(text);
  expect(report.headline === "indigit-sat batch-compare", "多方案权衡夹具命令名不对");
  expect(report.scientific_status === "unverified" && report.output_marking === "simulated", "多方案权衡夹具丢掉了 unverified 或 simulated");
  expect(report.node_kind === "ltan", "多方案权衡夹具的节点地方时不是 ltan");
  expect(report.scheme_count === 4 && report.rows.length === 4, "多方案权衡夹具不是四套预设");
  expect(report.rows.map((row) => row.scheme_id).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "多方案权衡夹具没有按固定顺序保留四套预设");
  expect(report.rows[0]?.frozen_identity === SCHEME_A_ID, "多方案权衡夹具的方案 A 冻结身份变了");
  expect(report.rows[1]?.frozen_identity === SCHEME_B_ID, "多方案权衡夹具的方案 B 冻结身份变了");
  expect(report.rows[0]?.array_generation_w === "43.728951" && report.rows[0]?.power_margin_w === "13.728951", "多方案权衡夹具没有保留方案 A 已发表发电或功率裕度");
  expect(report.rows[1]?.eclipse_duration_s === "2062.580341" && report.rows[1]?.array_temperature_envelope_low_k === "missing", "多方案权衡夹具没有保留方案 B 已发表地影时长或 missing 帆板低值");
  expect(report.honesty.output_marking === "simulated" && report.honesty.scientific_status === "unverified", "多方案权衡诚实标记不对");
  expect(report.honesty.sat_req_007 === "not_satisfied" && report.honesty.stage_f === "not_met", "多方案权衡夹具改写了 SAT-REQ-007 或 Stage F");
  expect(report.honesty.note.includes("不排名") && report.honesty.note.includes("SAT-REQ-007: not_satisfied") && report.honesty.note.includes("Stage F: not_met"), "多方案权衡诚实说明不完整");
  expect(!text.includes("measured") && !text.includes("calibrated"), "多方案权衡夹具把仿真写成了测量或校准");
  const markdown = formatBatchCompareMarkdown(report);
  const csv = formatBatchCompareCsv(report);
  expect(markdown.includes("SAT-REQ-007: not_satisfied") && markdown.includes("Stage F: not_met") && markdown.includes("missing"), "多方案权衡 Markdown 丢掉了诚实边界或 missing");
  expect(csv.includes("sat_req_007,stage_f") && csv.includes(",missing,239.983356,simulated,unverified,not_satisfied,not_met"), "多方案权衡 CSV 与命令行诚实列或 missing 不一致");
  expect(FACTOR_VIEWS.length === 30, "多方案权衡不能变成第三十一个因素");
}

function runCheckFixturesSweep(): void {
  const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
  const altitudeText = readFileSync(join(fixtures, "sweep-altitude.json"), "utf8");
  const ltanText = readFileSync(join(fixtures, "sweep-ltan.json"), "utf8");
  const altitude = parseSweep(altitudeText);
  const ltan = parseSweep(ltanText);
  expect(altitude.headline === "indigit-sat sweep" && ltan.headline === "indigit-sat sweep", "扫频夹具命令名不对");
  expect(altitude.scientific_status === "unverified" && altitude.output_marking === "simulated", "高度扫频夹具丢掉了 unverified 或 simulated");
  expect(ltan.scientific_status === "unverified" && ltan.output_marking === "simulated", "LTAN 扫频夹具丢掉了 unverified 或 simulated");
  expect(altitude.node_kind === "ltan" && ltan.node_kind === "ltan", "扫频夹具的节点地方时不是 ltan");
  expect(altitude.baseline_id === "scheme-a" && ltan.baseline_id === "scheme-a", "扫频夹具的基线不是方案 A");
  expect(altitude.baseline_frozen_identity === SCHEME_A_ID && ltan.baseline_frozen_identity === SCHEME_A_ID, "扫频夹具的方案 A 冻结身份变了");
  expect(altitude.param === "altitude_m" && altitude.from === "450000.000000" && altitude.to === "650000.000000" && altitude.step === "25000.000000", "高度扫频夹具的范围不对");
  expect(ltan.param === "ltan_hours" && ltan.from === "6.000000" && ltan.to === "12.000000" && ltan.step === "1.000000", "LTAN 扫频夹具的范围不对");
  expect(altitude.point_count === 9 && altitude.points.length === 9, "高度扫频夹具不是 9 点");
  expect(ltan.point_count === 7 && ltan.points.length === 7, "LTAN 扫频夹具不是 7 点");
  expect(altitude.points[0]?.param_value === "450000.000000" && altitude.points[8]?.param_value === "650000.000000", "高度扫频夹具的端点不对");
  expect(ltan.points[0]?.param_value === "6.000000" && ltan.points[6]?.param_value === "12.000000", "LTAN 扫频夹具的端点不对");
  expect(altitude.points[2]?.frozen_identity === SCHEME_A_ID && altitude.points[2]?.array_generation_w === "43.728951" && altitude.points[2]?.power_margin_w === "13.728951", "高度扫频夹具没有保留方案 A 已发表发电或功率裕度");
  expect(ltan.points[0]?.frozen_identity === SCHEME_A_ID && ltan.points[0]?.array_generation_w === "43.728951", "LTAN 扫频夹具没有保留方案 A 已发表发电");
  expect(ltan.points[2]?.array_temperature_envelope_low_k === "missing" && ltan.points[6]?.array_temperature_envelope_high_k === "missing", "LTAN 扫频夹具没有把缺失帆板温度保持为 missing");
  expect(altitude.honesty.output_marking === "simulated" && altitude.honesty.scientific_status === "unverified", "高度扫频诚实标记不对");
  expect(ltan.honesty.output_marking === "simulated" && ltan.honesty.scientific_status === "unverified", "LTAN 扫频诚实标记不对");
  expect(altitude.honesty.sat_req_007 === "not_satisfied" && altitude.honesty.stage_f === "not_met", "高度扫频夹具改写了 SAT-REQ-007 或 Stage F");
  expect(ltan.honesty.sat_req_007 === "not_satisfied" && ltan.honesty.stage_f === "not_met", "LTAN 扫频夹具改写了 SAT-REQ-007 或 Stage F");
  expect(altitude.honesty.note.includes("SAT-REQ-007: not_satisfied") && altitude.honesty.note.includes("Stage F: not_met") && altitude.honesty.note.includes("缺失保持缺失"), "高度扫频诚实说明不完整");
  expect(ltan.honesty.note.includes("SAT-REQ-007: not_satisfied") && ltan.honesty.note.includes("Stage F: not_met") && ltan.honesty.note.includes("缺失保持缺失"), "LTAN 扫频诚实说明不完整");
  expect(!altitudeText.includes("measured") && !altitudeText.includes("calibrated") && !ltanText.includes("measured") && !ltanText.includes("calibrated"), "扫频夹具把仿真写成了测量或校准");
  const altitudeCsv = formatSweepCsv(altitude);
  const ltanCsv = formatSweepCsv(ltan);
  expect(SWEEP_ALTITUDE_CSV_FILENAME === "indigit-sat-sweep-altitude.csv" && SWEEP_LTAN_CSV_FILENAME === "indigit-sat-sweep-ltan.csv", "扫频 CSV 文件名不对");
  expect(altitudeCsv.startsWith("param_name,param_value,frozen_identity,illumination_sunlit_fraction,eclipse_duration_s,array_generation_w,bus_load_w,power_margin_w,eclipse_verdict,body_temperature_envelope_low_k,body_temperature_envelope_high_k,array_temperature_envelope_low_k,array_temperature_envelope_high_k,output_marking,scientific_status,sat_req_007,stage_f\n"), "高度扫频 CSV 表头与 sat sweep --format csv 不一致");
  expect(ltanCsv.includes(",missing,") && ltanCsv.split("\n").slice(1, -1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "LTAN 扫频 CSV 没有保持 missing 或每行诚实列");
  expect(altitudeCsv.split("\n").slice(1, -1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "高度扫频 CSV 没有在每一行写下诚实列");
  expect(FACTOR_VIEWS.length === 30, "扫频预览不能变成第三十一个因素");
}

function runCheckFixturesSweepGrid(): void {
  const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
  const SCHEME_A_SOURCE = "sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47";
  const text = readFileSync(join(fixtures, "sweep-grid-altitude-ltan.json"), "utf8");
  const report = parseSweepGrid(text);
  expect(report.headline === "indigit-sat sweep-grid", "二维网格夹具命令名不对");
  expect(report.scientific_status === "unverified" && report.output_marking === "simulated", "二维网格夹具丢掉了 unverified 或 simulated");
  expect(report.node_kind === "ltan", "二维网格夹具的节点地方时不是 ltan");
  expect(report.baseline_id === "scheme-a" && report.baseline_frozen_identity === SCHEME_A_ID, "二维网格夹具的方案 A 冻结身份变了");
  expect(report.baseline_source_sha256 === SCHEME_A_SOURCE, "二维网格夹具的方案 A 源 SHA-256 变了");
  expect(report.x_param === "altitude_m" && report.x_min === "500000.000000" && report.x_max === "600000.000000" && report.x_steps === 5, "二维网格夹具的高度轴不对");
  expect(report.y_param === "ltan_hours" && report.y_min === "6.000000" && report.y_max === "12.000000" && report.y_steps === 5, "二维网格夹具的 LTAN 轴不对");
  expect(report.point_count === 25 && report.points.length === 25, "二维网格夹具不是 25 点");
  expect(report.x_values.join(",") === "500000.000000,525000.000000,550000.000000,575000.000000,600000.000000", "二维网格夹具的高度轴取值不对");
  expect(report.y_values.join(",") === "6.000000,7.500000,9.000000,10.500000,12.000000", "二维网格夹具的 LTAN 轴取值不对");
  expect(report.points[0]?.frozen_identity === SCHEME_A_ID && report.points[0]?.array_generation_w === "43.728951" && report.points[0]?.power_margin_w === "13.728951", "二维网格夹具没有保留方案 A 已发表发电或功率裕度");
  expect(report.points[5]?.array_temperature_envelope_low_k === "missing" && report.points[24]?.array_temperature_envelope_high_k === "missing", "二维网格夹具没有把缺失帆板温度保持为 missing");
  expect(report.honesty.output_marking === "simulated" && report.honesty.scientific_status === "unverified", "二维网格诚实标记不对");
  expect(report.honesty.sat_req_007 === "not_satisfied" && report.honesty.stage_f === "not_met", "二维网格夹具改写了 SAT-REQ-007 或 Stage F");
  expect(report.honesty.note.includes("SAT-REQ-007: not_satisfied") && report.honesty.note.includes("Stage F: not_met") && report.honesty.note.includes("缺失保持缺失"), "二维网格诚实说明不完整");
  expect(!text.includes("measured") && !text.includes("calibrated"), "二维网格夹具把仿真写成了测量或校准");
  const csv = formatSweepGridCsv(report);
  expect(SWEEP_GRID_CSV_FILENAME === "indigit-sat-sweep-grid-altitude-ltan.csv", "二维网格 CSV 文件名不对");
  expect(csv.startsWith(`${SWEEP_GRID_CSV_HEADER.join(",")}\n`), "二维网格 CSV 表头与 sat sweep-grid --format csv 不一致");
  expect(csv.split("\n").slice(1, -1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "二维网格 CSV 没有在每一行写下诚实列");
  expect(csv.includes(",missing,"), "二维网格 CSV 没有保持 missing");
  expect(FACTOR_VIEWS.length === 30, "二维权衡矩阵不能变成第三十一个因素");
}

export function runCheckFixturesBatchSweep(): void {
  runCheckFixturesBatchCompare();
  runCheckFixturesSweep();
  runCheckFixturesSweepGrid();
}