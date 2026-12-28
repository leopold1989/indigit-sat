import { isRecord, parseJsonObject } from "./json.ts";
import { parseSweepObject } from "./parse-sweep.ts";
import { parseSweepGridObject } from "./parse-sweep-grid.ts";
import type { SweepReport, SweepGridReport, SweepPoint, SweepGridPoint } from "./types.ts";

const params = new Set(["altitude_m", "ltan_hours", "battery_capacity_j", "array_cell_efficiency", "sunlit_load_w", "eclipse_load_w"]);
export const metrics = {
  power_margin_w: { name: "功率裕度", operator: ">=", unit: "W" },
  temp_min_c: { name: "最低温度", operator: ">=", unit: "°C" },
  temp_max_c: { name: "最高温度", operator: "<=", unit: "°C" },
} as const;
export type Metric = keyof typeof metrics;
export const statuses = { all: "全部", pass: "通过", fail: "未通过", unknown: "数据不足" } as const;
export type View = keyof typeof statuses;
type Status = Exclude<View, "all">;
type Constraint = { metric: Metric; threshold: number; operator: string; unit: string };
export type ScreenedPoint = {
  point: SweepPoint | SweepGridPoint;
  status: Status;
  checks: { metric: Metric; status: Status }[];
};
export interface Screening {
  report: SweepReport | SweepGridReport;
  counts: Record<View, number>;
  constraints: Constraint[];
  rows: ScreenedPoint[];
}

function status(value: unknown): Status {
  if (value === "pass" || value === "fail" || value === "unknown") return value;
  throw new Error("报告含有未知判定");
}

function constraint(value: unknown): Constraint {
  if (!isRecord(value)) throw new Error("缺少筛选条件");
  const { metric, operator, threshold, unit } = value;
  if (metric !== "power_margin_w" && metric !== "temp_min_c" && metric !== "temp_max_c") throw new Error("未知筛选指标");
  if (typeof operator !== "string" || typeof unit !== "string" || operator !== metrics[metric].operator || unit !== metrics[metric].unit ||
      typeof threshold !== "number" || !Number.isFinite(threshold)) throw new Error("条件的单位、方向或阈值无效");
  return { metric, operator, threshold, unit };
}

const hash = /^sha256:[0-9a-f]{64}$/;
const decimal = /^-?\d+\.\d{6}$/;

function readPoint(point: SweepPoint | SweepGridPoint, raw: unknown, limits: Constraint[]): ScreenedPoint {
  if (!isRecord(raw) || !isRecord(raw.screening)) throw new Error("缺少逐点判定");
  const coords = "param_value" in point ? [point.param_value] : [point.x_value, point.y_value];
  if (!coords.every((v) => decimal.test(v)) || !hash.test(point.frozen_identity)) throw new Error("采样点坐标或冻结身份无效");
  for (const cell of [point.power_margin_w, point.temp_min_c, point.temp_max_c]) {
    if (cell !== "missing" && !decimal.test(cell)) throw new Error("筛选指标格式无效");
  }
  const { checks, status: verdict } = raw.screening;
  if (!Array.isArray(checks) || checks.length !== limits.length) throw new Error("判定项数与约束不一致");
  const results = limits.map(({ metric }, i) => {
    const item: unknown = checks[i];
    if (!isRecord(item) || item.metric !== metric) throw new Error("判定指标与约束不一致");
    const result = status(item.status);
    if ((point[metric] === "missing") !== (result === "unknown")) throw new Error("缺失量与判定不一致");
    return { metric, status: result };
  });
  const published = status(verdict);
  if (results.some((r) => r.status === "fail") ? published !== "fail" :
    results.some((r) => r.status === "unknown") ? published !== "unknown" : published !== "pass") {
    throw new Error("逐项判定与采样点状态不一致");
  }
  return { point, status: published, checks: results };
}

/** 仅读取 Go 的判定，校验结构、坐标与计数。不使用阈值比较指标。 */
export function parseScreening(text: string): Screening {
  const raw = parseJsonObject(text, "请选择 JSON 文件", "报告必须是 JSON 对象");
  const { screening, points } = raw;
  if (!isRecord(screening) || !Array.isArray(screening.constraints) || !screening.constraints.length) {
    throw new Error("报告没有筛选条件。请在 sweep 或 sweep-grid 中指定至少一个阈值并使用 --format json。");
  }
  const grid = raw.headline === "indigit-sat sweep-grid";
  if (!grid && raw.headline !== "indigit-sat sweep") throw new Error("仅支持扫频与网格报告");
  if (!Array.isArray(points) || points.length > (grid ? 64 : 50)) throw new Error("采样点数量无效");
  const report = grid ? parseSweepGridObject(raw, params) : parseSweepObject(raw, params);
  const { honesty } = report;
  if (report.scientific_status !== "unverified" || report.output_marking !== "simulated" ||
    honesty.output_marking !== "simulated" || honesty.scientific_status !== "unverified" ||
    honesty.stage_f !== "not_met" || honesty.sat_req_007 !== "not_satisfied") throw new Error("报告的科学状态不符合约定");
  if (!hash.test(report.baseline_source_sha256) || !hash.test(report.baseline_frozen_identity)) throw new Error("源方案身份无效");
  const constraints = screening.constraints.map(constraint);
  if (new Set(constraints.map((c) => c.metric)).size !== constraints.length) throw new Error("重复的筛选条件");
  const min = constraints.find((c) => c.metric === "temp_min_c");
  const max = constraints.find((c) => c.metric === "temp_max_c");
  if (min && max && min.threshold > max.threshold) throw new Error("温度上下限倒置");
  const counts = { all: report.point_count, pass: 0, fail: 0, unknown: 0 };
  const rows = report.points.map((point, i) => {
    if (point.index !== i || ("x_index" in point && "x_steps" in report && point.y_index * report.x_steps + point.x_index !== i)) {
      throw new Error("采样点顺序不一致");
    }
    const row = readPoint(point, points[i], constraints);
    counts[row.status]++;
    return row;
  });
  if (counts.pass !== screening.pass || counts.fail !== screening.fail || counts.unknown !== screening.unknown) {
    throw new Error("筛选计数与点集不一致");
  }
  return { report, counts, constraints, rows };
}

export function visibleRows(data: Screening, view: View): ScreenedPoint[] {
  return view === "all" ? data.rows : data.rows.filter((row) => row.status === view);
}

export function ruleText(data: Screening): string {
  return data.constraints.map(({ metric, threshold, operator, unit }) =>
    `${metrics[metric].name} ${operator === ">=" ? "≥" : "≤"} ${threshold} ${unit}`).join(" · ");
}

export function reason(row: ScreenedPoint): string {
  return row.checks.filter((c) => c.status !== "pass").map(({ metric, status }) =>
    metrics[metric].name + (status === "unknown" ? "缺失" : metric === "temp_max_c" ? "高于上限" : "低于下限")
  ).join("，") || "均满足";
}

export function axes({ report }: Screening): string[] {
  return "param" in report ? [report.param] : [report.x_param, report.y_param];
}

export function coordinates({ point }: ScreenedPoint): string[] {
  return "param_value" in point ? [point.param_value] : [point.x_value, point.y_value];
}
