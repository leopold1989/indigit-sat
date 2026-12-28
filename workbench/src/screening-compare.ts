import { coordinates, type Metric, type ScreenedPoint, type Screening } from "./screening.ts";

export const pairViews = {
  all: "全部", different: "判定不同", both: "均通过", missing: "约束值缺失",
  detail: "总判定相同，原因不同", power_margin_w: "功率裕度", temp_min_c: "最低温度", temp_max_c: "最高温度",
} as const;
export type PairView = keyof typeof pairViews;
export type PointPair = { a: ScreenedPoint; b: ScreenedPoint; changes: Metric[] };
export interface ScreeningPair {
  a: Screening;
  b: Screening;
  groups: Record<PairView, PointPair[]>;
}

function sameAxes(a: Screening["report"], b: Screening["report"]): boolean {
  if ("param" in a || "param" in b) {
    return "param" in a && "param" in b && a.param === b.param && a.from === b.from && a.to === b.to && a.step === b.step;
  }
  return a.x_param === b.x_param && a.y_param === b.y_param &&
    a.x_min === b.x_min && a.x_max === b.x_max && a.x_steps === b.x_steps &&
    a.y_min === b.y_min && a.y_max === b.y_max && a.y_steps === b.y_steps;
}

/** 两份报告已经各自校验顺序与轴索引。逐行核对发表的坐标，不插值、排序或重判。 */
export function alignScreening(a: Screening, b: Screening): ScreeningPair {
  if (a.report.model_id !== b.report.model_id || a.report.node_kind !== b.report.node_kind) {
    throw new Error("模型标识或节点类型不同，请选择同一模型和节点类型的报告。");
  }
  if (a.constraints.length !== b.constraints.length || a.constraints.some((left) =>
    !b.constraints.some((right) => right.metric === left.metric && right.threshold === left.threshold &&
      right.unit === left.unit && right.operator === left.operator))) {
    throw new Error("筛选条件不同，请用相同的指标和阈值生成两份报告。");
  }
  if (!sameAxes(a.report, b.report) || a.rows.length !== b.rows.length) {
    throw new Error("采样轴或点数不同，请核对维度、轴顺序、范围和步长。");
  }
  const all = a.rows.map((left, index) => {
    const right = b.rows[index];
    if (!right || coordinates(left).some((value, i) => value !== coordinates(right)[i])) {
      throw new Error("序号 " + index + " 的采样坐标不同，请选择相同点集的报告。");
    }
    const changes = left.checks.filter(({ metric, status }) =>
      right.checks.find((check) => check.metric === metric)?.status !== status).map((check) => check.metric);
    return { a: left, b: right, changes };
  });
  const missing = (row: ScreenedPoint) => row.checks.some((check) => check.status === "unknown");
  return { a, b, groups: {
    all,
    different: all.filter((row) => row.a.status !== row.b.status),
    detail: all.filter((row) => row.a.status === row.b.status && row.changes.length > 0),
    power_margin_w: all.filter((row) => row.changes.includes("power_margin_w")),
    temp_min_c: all.filter((row) => row.changes.includes("temp_min_c")),
    temp_max_c: all.filter((row) => row.changes.includes("temp_max_c")),
    both: all.filter((row) => row.a.status === "pass" && row.b.status === "pass"),
    missing: all.filter((row) => missing(row.a) || missing(row.b)),
  } };
}

export function availableViews(pair: ScreeningPair): [PairView, ...PairView[]] {
  return ["all", "different", "both", "missing", "detail", ...pair.a.constraints.map((c) => c.metric)];
}
