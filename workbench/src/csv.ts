/** CSV 字段按 RFC 4180 转义。不改写格子原文。 */
export function csvField(value: string): string {
  if (/[",\r\n]/.test(value)) return `"${value.replaceAll("\"", "\"\"")}"`;
  return value;
}
