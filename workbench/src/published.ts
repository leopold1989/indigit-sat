/** 已发表格子保持原文。空串写成 missing，不填 0。 */
export function publishedCell(value: string): string {
  if (value.length === 0 || value === "missing") return "missing";
  return value;
}

const PUBLISHED_NUMBER = /^-?(?:0|[1-9]\d*)(?:\.\d+)?$/;

/** 已发表数字保持有限值。missing、空串或非有限值返回 null，不改写成 0。 */
export function parsePublishedFinite(raw: string): number | null {
  if (raw.length === 0 || raw === "missing") return null;
  if (!PUBLISHED_NUMBER.test(raw)) return null;
  const value = Number(raw);
  if (!Number.isFinite(value)) return null;
  return value;
}
