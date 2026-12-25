export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

export function parseJsonObject(text: string, notJson: string, notObject: string): Record<string, unknown> {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text) as unknown;
  } catch {
    throw new Error(notJson);
  }
  if (!isRecord(parsed)) throw new Error(notObject);
  return parsed;
}

export function requiredString(record: Record<string, unknown>, key: string, fixtureName: string): string {
  const value = record[key];
  if (typeof value !== "string" || value.length === 0) {
    throw new Error(`${fixtureName}缺少 ${key}`);
  }
  return value;
}

export function parseHonestyFields(
  value: unknown,
  fixtureName: string,
): {
  output_marking: string;
  scientific_status: string;
  sat_req_007: string;
  stage_f: string;
  note: string;
} {
  if (!isRecord(value)) throw new Error(`${fixtureName}缺少诚实字段`);
  return {
    output_marking: requiredString(value, "output_marking", fixtureName),
    scientific_status: requiredString(value, "scientific_status", fixtureName),
    sat_req_007: requiredString(value, "sat_req_007", fixtureName),
    stage_f: requiredString(value, "stage_f", fixtureName),
    note: requiredString(value, "note", fixtureName),
  };
}

export function parseStringNotes(value: unknown, fixtureName: string): string[] {
  if (!Array.isArray(value) || value.some((item) => typeof item !== "string")) {
    throw new Error(`${fixtureName}的说明不是字符串列表`);
  }
  return value;
}

export function formatJsonNumber(value: number): string {
  if (!Number.isFinite(value)) return "缺失";
  return JSON.stringify(value);
}
