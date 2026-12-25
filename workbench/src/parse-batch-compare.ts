import { isRecord } from "./json.ts";
import type { BatchCompareHonesty, BatchCompareReport, BatchCompareRow } from "./types.ts";

const ROW_STRING_KEYS = [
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
] as const;

/**
 * 只拆 Go 已经写出的 batch-compare JSON。
 * 格子保持原文。missing 仍是 missing。这里不把字符串再解析成浮点结果。
 */
export function parseBatchCompare(text: string): BatchCompareReport {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text) as unknown;
  } catch {
    throw new Error("多方案权衡夹具不是 JSON");
  }
  if (!isRecord(parsed)) throw new Error("多方案权衡夹具不是对象");
  const rowsRaw = parsed.rows;
  if (!Array.isArray(rowsRaw) || rowsRaw.length === 0) {
    throw new Error("多方案权衡夹具没有方案行");
  }
  const rows = rowsRaw.map((row, index) => parseRow(row, index));
  const honesty = parseHonesty(parsed.honesty);
  const notes = parseNotes(parsed.notes);
  const schemeCount = parsed.scheme_count;
  if (typeof schemeCount !== "number" || !Number.isInteger(schemeCount) || schemeCount !== rows.length) {
    throw new Error("多方案权衡夹具的方案数与行数不一致");
  }
  return {
    headline: requiredString(parsed, "headline"),
    model_id: requiredString(parsed, "model_id"),
    scientific_status: requiredString(parsed, "scientific_status"),
    output_marking: requiredString(parsed, "output_marking"),
    node_kind: requiredString(parsed, "node_kind"),
    scheme_count: schemeCount,
    rows,
    honesty,
    notes,
  };
}

function parseRow(value: unknown, fallbackIndex: number): BatchCompareRow {
  if (!isRecord(value)) throw new Error(`多方案权衡第 ${String(fallbackIndex)} 行不是对象`);
  const index = value.index;
  if (typeof index !== "number" || !Number.isInteger(index)) {
    throw new Error(`多方案权衡第 ${String(fallbackIndex)} 行缺少 index`);
  }
  const strings = Object.fromEntries(ROW_STRING_KEYS.map((key) => [key, requiredString(value, key)])) as Record<
    (typeof ROW_STRING_KEYS)[number],
    string
  >;
  return { index, ...strings };
}

function parseHonesty(value: unknown): BatchCompareHonesty {
  if (!isRecord(value)) throw new Error("多方案权衡夹具缺少诚实字段");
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
    throw new Error("多方案权衡夹具的说明不是字符串列表");
  }
  return value;
}

function requiredString(record: Record<string, unknown>, key: string): string {
  const value = record[key];
  if (typeof value !== "string" || value.length === 0) {
    throw new Error(`多方案权衡夹具缺少 ${key}`);
  }
  return value;
}
