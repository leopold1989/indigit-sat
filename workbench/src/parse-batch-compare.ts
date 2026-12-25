import { isRecord, parseHonestyFields, parseJsonObject, parseStringNotes, requiredString } from "./json.ts";
import type { BatchCompareReport, BatchCompareRow } from "./types.ts";

const FIXTURE = "多方案权衡夹具";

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
  const parsed = parseJsonObject(text, `${FIXTURE}不是 JSON`, `${FIXTURE}不是对象`);
  const rowsRaw = parsed.rows;
  if (!Array.isArray(rowsRaw) || rowsRaw.length === 0) {
    throw new Error(`${FIXTURE}没有方案行`);
  }
  const rows = rowsRaw.map((row, index) => parseRow(row, index));
  const honesty = parseHonestyFields(parsed.honesty, FIXTURE);
  const notes = parseStringNotes(parsed.notes, FIXTURE);
  const schemeCount = parsed.scheme_count;
  if (typeof schemeCount !== "number" || !Number.isInteger(schemeCount) || schemeCount !== rows.length) {
    throw new Error(`${FIXTURE}的方案数与行数不一致`);
  }
  return {
    headline: requiredString(parsed, "headline", FIXTURE),
    model_id: requiredString(parsed, "model_id", FIXTURE),
    scientific_status: requiredString(parsed, "scientific_status", FIXTURE),
    output_marking: requiredString(parsed, "output_marking", FIXTURE),
    node_kind: requiredString(parsed, "node_kind", FIXTURE),
    scheme_count: schemeCount,
    rows,
    honesty,
    notes,
  };
}

function parseRow(value: unknown, fallbackIndex: number): BatchCompareRow {
  if (!isRecord(value)) throw new Error(`多方案权衡第 ${String(fallbackIndex)} 行不是对象`);
  const record = value;
  const index = record.index;
  if (typeof index !== "number" || !Number.isInteger(index)) {
    throw new Error(`多方案权衡第 ${String(fallbackIndex)} 行缺少 index`);
  }
  const strings = Object.fromEntries(ROW_STRING_KEYS.map((key) => [key, requiredString(record, key, FIXTURE)])) as Record<
    (typeof ROW_STRING_KEYS)[number],
    string
  >;
  return { index, ...strings };
}
