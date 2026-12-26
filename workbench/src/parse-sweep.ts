import { isRecord, parseHonestyFields, parseJsonObject, parseStringNotes, requiredString } from "./json.ts";
import type { SweepPoint, SweepReport } from "./types.ts";

const FIXTURE = "扫频夹具";

const POINT_STRING_KEYS = [
  "param_value",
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

const SWEEP_PARAMS = new Set(["altitude_m", "ltan_hours"]);

/**
 * 只拆 Go 已经写出的 sweep JSON。
 * 格子保持原文。missing 仍是 missing。这里不把字符串再解析成浮点结果。
 */
export function parseSweep(text: string): SweepReport {
  const parsed = parseJsonObject(text, `${FIXTURE}不是 JSON`, `${FIXTURE}不是对象`);
  return parseSweepObject(parsed, SWEEP_PARAMS);
}

export function parseSweepObject(parsed: Record<string, unknown>, params: ReadonlySet<string>): SweepReport {
  const pointsRaw = parsed.points;
  if (!Array.isArray(pointsRaw) || pointsRaw.length === 0) {
    throw new Error(`${FIXTURE}没有采样点`);
  }
  const points = pointsRaw.map((point, index) => parsePoint(point, index));
  const honesty = parseHonestyFields(parsed.honesty, FIXTURE);
  const notes = parseStringNotes(parsed.notes, FIXTURE);
  const pointCount = parsed.point_count;
  if (typeof pointCount !== "number" || !Number.isInteger(pointCount) || pointCount !== points.length) {
    throw new Error(`${FIXTURE}的点数与采样点不一致`);
  }
  const param = requiredString(parsed, "param", FIXTURE);
  if (!params.has(param)) {
    throw new Error(`${FIXTURE}的参数无效`);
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
    param,
    from: requiredString(parsed, "from", FIXTURE),
    to: requiredString(parsed, "to", FIXTURE),
    step: requiredString(parsed, "step", FIXTURE),
    point_count: pointCount,
    points,
    honesty,
    notes,
  };
}

function parsePoint(value: unknown, fallbackIndex: number): SweepPoint {
  if (!isRecord(value)) throw new Error(`扫频第 ${String(fallbackIndex)} 点不是对象`);
  const record = value;
  const index = record.index;
  if (typeof index !== "number" || !Number.isInteger(index)) {
    throw new Error(`扫频第 ${String(fallbackIndex)} 点缺少 index`);
  }
  const strings = Object.fromEntries(POINT_STRING_KEYS.map((key) => [key, requiredString(record, key, FIXTURE)])) as Record<
    (typeof POINT_STRING_KEYS)[number],
    string
  >;
  return { index, ...strings };
}
