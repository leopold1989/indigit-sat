import { isRecord, parseHonestyFields, parseJsonObject, parseStringNotes, requiredString } from "./json.ts";
import type { SweepGridPoint, SweepGridReport } from "./types.ts";

const FIXTURE = "二维网格夹具";

const POINT_STRING_KEYS = [
  "x_value",
  "y_value",
  "frozen_identity",
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "array_generation_w",
  "bus_load_w",
  "power_margin_w",
  "temp_min_c",
  "temp_max_c",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
  "eclipse_energy_verdict",
] as const;

const GRID_PARAMS = new Set(["altitude_m", "ltan_hours"]);

/**
 * 只拆 Go 已经写出的 sweep-grid JSON。
 * 格子保持原文。missing 仍是 missing。这里不把字符串再解析成浮点结果。
 */
export function parseSweepGrid(text: string): SweepGridReport {
  const parsed = parseJsonObject(text, `${FIXTURE}不是 JSON`, `${FIXTURE}不是对象`);
  return parseSweepGridObject(parsed, GRID_PARAMS);
}

export function parseSweepGridObject(parsed: Record<string, unknown>, params: ReadonlySet<string>): SweepGridReport {
  const pointsRaw = parsed.points;
  if (!Array.isArray(pointsRaw) || pointsRaw.length === 0) {
    throw new Error(`${FIXTURE}没有网格点`);
  }
  const points = pointsRaw.map((point, index) => parsePoint(point, index));
  const honesty = parseHonestyFields(parsed.honesty, FIXTURE);
  const notes = parseStringNotes(parsed.notes, FIXTURE);
  const pointCount = parsed.point_count;
  if (typeof pointCount !== "number" || !Number.isInteger(pointCount) || pointCount !== points.length) {
    throw new Error(`${FIXTURE}的点数与网格点不一致`);
  }
  const xSteps = requiredInt(parsed, "x_steps");
  const ySteps = requiredInt(parsed, "y_steps");
  if (xSteps * ySteps !== pointCount) {
    throw new Error(`${FIXTURE}的步数与点数不一致`);
  }
  const xParam = requiredString(parsed, "x_param", FIXTURE);
  const yParam = requiredString(parsed, "y_param", FIXTURE);
  if (!params.has(xParam) || !params.has(yParam) || xParam === yParam) {
    throw new Error(`${FIXTURE}的两轴参数无效或重复`);
  }
  const xValues = parseAxisValues(parsed.x_values, xSteps, "x");
  const yValues = parseAxisValues(parsed.y_values, ySteps, "y");
  for (const point of points) {
    if (point.x_index < 0 || point.x_index >= xSteps || point.y_index < 0 || point.y_index >= ySteps) {
      throw new Error(`${FIXTURE}第 ${String(point.index)} 点的轴序号越界`);
    }
    if (point.x_value !== xValues[point.x_index] || point.y_value !== yValues[point.y_index]) {
      throw new Error(`${FIXTURE}第 ${String(point.index)} 点的轴值与轴列表不一致`);
    }
  }
  return {
    headline: requiredString(parsed, "headline", FIXTURE),
    model_id: requiredString(parsed, "model_id", FIXTURE),
    scientific_status: requiredString(parsed, "scientific_status", FIXTURE),
    output_marking: requiredString(parsed, "output_marking", FIXTURE),
    node_kind: requiredString(parsed, "node_kind", FIXTURE),
    baseline_name: requiredString(parsed, "baseline_name", FIXTURE),
    baseline_id: requiredString(parsed, "baseline_id", FIXTURE),
    baseline_frozen_identity: requiredString(parsed, "baseline_frozen_identity", FIXTURE),
    baseline_source_sha256: requiredString(parsed, "baseline_source_sha256", FIXTURE),
    x_param: xParam,
    x_min: requiredString(parsed, "x_min", FIXTURE),
    x_max: requiredString(parsed, "x_max", FIXTURE),
    x_steps: xSteps,
    y_param: yParam,
    y_min: requiredString(parsed, "y_min", FIXTURE),
    y_max: requiredString(parsed, "y_max", FIXTURE),
    y_steps: ySteps,
    point_count: pointCount,
    x_values: xValues,
    y_values: yValues,
    points,
    honesty,
    notes,
  };
}

function parsePoint(value: unknown, fallbackIndex: number): SweepGridPoint {
  if (!isRecord(value)) throw new Error(`二维网格第 ${String(fallbackIndex)} 点不是对象`);
  const record = value;
  const index = record.index;
  const xIndex = record.x_index;
  const yIndex = record.y_index;
  if (typeof index !== "number" || !Number.isInteger(index)) {
    throw new Error(`二维网格第 ${String(fallbackIndex)} 点缺少 index`);
  }
  if (typeof xIndex !== "number" || !Number.isInteger(xIndex) || typeof yIndex !== "number" || !Number.isInteger(yIndex)) {
    throw new Error(`二维网格第 ${String(fallbackIndex)} 点缺少轴序号`);
  }
  const strings = Object.fromEntries(POINT_STRING_KEYS.map((key) => [key, requiredString(record, key, FIXTURE)])) as Record<
    (typeof POINT_STRING_KEYS)[number],
    string
  >;
  return { index, x_index: xIndex, y_index: yIndex, ...strings };
}

function requiredInt(record: Record<string, unknown>, key: string): number {
  const value = record[key];
  if (typeof value !== "number" || !Number.isInteger(value) || value < 2) {
    throw new Error(`${FIXTURE}缺少 ${key}`);
  }
  return value;
}

function parseAxisValues(value: unknown, steps: number, axis: string): string[] {
  if (!Array.isArray(value) || value.length !== steps || value.some((item) => typeof item !== "string" || item.length === 0)) {
    throw new Error(`${FIXTURE}的 ${axis} 轴取值不是 ${String(steps)} 个字符串`);
  }
  return value;
}
