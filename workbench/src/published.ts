/** 已发表格子保持原文。空串写成 missing，不填 0。 */
export function publishedCell(value: string): string {
  if (value.length === 0 || value === "missing") return "missing";
  return value;
}
