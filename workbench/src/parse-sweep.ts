import { isRecord } from "./json.ts";
import type { SweepHonesty, SweepPoint, SweepReport } from "./types.ts";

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
  let parsed: unknown;
  try {
    parsed = JSON.parse(text) as unknown;
  } catch {
    throw new Error("扫频夹具不是 JSON");
  }
  if (!isRecord(parsed)) throw new Error("扫频夹具不是对象");
  const pointsRaw = parsed.points;
  if (!Array.isArray(pointsRaw) || pointsRaw.length === 0) {
    throw new Error("扫频夹具没有采样点");
  }
  const points = pointsRaw.map((point, index) => parsePoint(point, index));
  const honesty = parseHonesty(parsed.honesty);
  const notes = parseNotes(parsed.notes);
  const pointCount = parsed.point_count;
  if (typeof pointCount !== "number" || !Number.isInteger(pointCount) || pointCount !== points.length) {
    throw new Error("扫频夹具的点数与采样点不一致");
  }
  const param = requiredString(parsed, "param");
  if (!SWEEP_PARAMS.has(param)) {
    throw new Error("扫频夹具的参数不是 altitude_m 或 ltan_hours");
  }
  return {
    headline: requiredString(parsed, "headline"),
    model_id: requiredString(parsed, "model_id"),
    scientific_status: requiredString(parsed, "scientific_status"),
    output_marking: requiredString(parsed, "output_marking"),
    node_kind: requiredString(parsed, "node_kind"),
    baseline_name: requiredString(parsed, "baseline_name"),
    baseline_id: requiredString(parsed, "baseline_id"),
    baseline_frozen_identity: requiredString(parsed, "baseline_frozen_identity"),
    baseline_source_sha256: requiredString(parsed, "baseline_source_sha256"),
    param,
    from: requiredString(parsed, "from"),
    to: requiredString(parsed, "to"),
    step: requiredString(parsed, "step"),
    point_count: pointCount,
    points,
    honesty,
    notes,
  };
}

function parsePoint(value: unknown, fallbackIndex: number): SweepPoint {
  if (!isRecord(value)) throw new Error(`扫频第 ${String(fallbackIndex)} 点不是对象`);
  const index = value.index;
  if (typeof index !== "number" || !Number.isInteger(index)) {
    throw new Error(`扫频第 ${String(fallbackIndex)} 点缺少 index`);
  }
  const strings = Object.fromEntries(POINT_STRING_KEYS.map((key) => [key, requiredString(value, key)])) as Record<
    (typeof POINT_STRING_KEYS)[number],
    string
  >;
  return { index, ...strings };
}

function parseHonesty(value: unknown): SweepHonesty {
  if (!isRecord(value)) throw new Error("扫频夹具缺少诚实字段");
  return {
    output_marking: requiredString(value, "output_marking"),
    scientific_status: requiredString(value, "scientific_status"),
    sat_req_007: requiredString(value, "sat_req_007"),
    stage_f: requiredString(value, "stage_f"),
    note: requiredString(value, "note"),
  };
}

function parseNotes(value: unknown): string[] {
  if (!Array.isArray(value) || value.some((item) => typeof item !== "string")) {
    throw new Error("扫频夹具的说明不是字符串列表");
  }
  return value;
}

function requiredString(record: Record<string, unknown>, key: string): string {
  const value = record[key];
  if (typeof value !== "string" || value.length === 0) {
    throw new Error(`扫频夹具缺少 ${key}`);
  }
  return value;
}
