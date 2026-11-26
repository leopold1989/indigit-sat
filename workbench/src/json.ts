export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

export function formatJsonNumber(value: number): string {
  if (!Number.isFinite(value)) return "缺失";
  return JSON.stringify(value);
}
