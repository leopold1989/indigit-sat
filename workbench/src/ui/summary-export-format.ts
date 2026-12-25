import { isRecord } from "../json.ts";

/** 只读摘要导出缺值占位。各分区仍导出自己的 *_EXPORT_MISSING。 */
export const SUMMARY_EXPORT_MISSING = "missing";

/** 中文界面把未发表值写成「缺失」。部分导出模块把它收成 missing。 */
export const SUMMARY_EXPORT_QUE_SHI = "缺失";

export function asRecord(value: unknown): Record<string, unknown> | undefined {
  return isRecord(value) ? value : undefined;
}

export function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function publishedTrimmed(value: unknown): string | undefined {
  if (typeof value !== "string") return undefined;
  const trimmed = value.trim();
  return trimmed.length === 0 ? undefined : trimmed;
}

/**
 * 空串、空白与非字符串收成 missing。
 * 不把「缺失」收成 missing。过境、工况、几何与因素工程表沿用这一条。
 */
export function publishedText(value: unknown, missing: string = SUMMARY_EXPORT_MISSING): string {
  const trimmed = publishedTrimmed(value);
  return trimmed === undefined ? missing : trimmed;
}

/**
 * 空串、空白、非字符串与「缺失」都收成 missing。
 * 覆盖、星间视线、发射约束、来源、地影参考、验证清单与导热网络沿用这一条。
 */
export function publishedMissingText(value: unknown, missing: string = SUMMARY_EXPORT_MISSING): string {
  const trimmed = publishedTrimmed(value);
  if (trimmed === undefined || trimmed === SUMMARY_EXPORT_QUE_SHI) return missing;
  return trimmed;
}

export function publishedMarking(value: unknown, missing: string = SUMMARY_EXPORT_MISSING): string {
  const text = publishedMissingText(value, missing);
  return text === missing ? "simulated" : text;
}

export function publishedStatus(value: unknown, missing: string = SUMMARY_EXPORT_MISSING): string {
  const text = publishedMissingText(value, missing);
  return text === missing ? "unverified" : text;
}

export function publishedSatReq(value: unknown, missing: string = SUMMARY_EXPORT_MISSING): string {
  const text = publishedMissingText(value, missing);
  return text === missing ? "not_satisfied" : text;
}

export function publishedStageF(value: unknown, missing: string = SUMMARY_EXPORT_MISSING): string {
  const text = publishedMissingText(value, missing);
  return text === missing ? "not_met" : text;
}

function escapeMarkdownCell(text: string): string {
  return text.replaceAll("|", "\\|").replaceAll("\r\n", " ").replaceAll("\n", " ").replaceAll("\r", " ");
}

/** Markdown 单元格。不把「缺失」收成 missing。 */
export function markdownCell(value: string, missing: string = SUMMARY_EXPORT_MISSING): string {
  return escapeMarkdownCell(publishedText(value, missing));
}

/** Markdown 单元格。把「缺失」收成 missing。 */
export function markdownMissingCell(value: string, missing: string = SUMMARY_EXPORT_MISSING): string {
  return escapeMarkdownCell(publishedMissingText(value, missing));
}
