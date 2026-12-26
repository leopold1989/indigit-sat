import { parseLaunchReports } from "../parse-launch.ts";
import { asArray, asRecord, publishedMissingText as publishedText } from "./summary-export-format.ts";
import { LAUNCH_REPORT_FIELDS } from "./launch-export-constants.ts";

export function publishedReports(published: unknown): Record<string, string>[] {
  if (typeof published === "string") return reportsFromText(published);
  const doc = asRecord(published);
  if (typeof doc?.text === "string") return reportsFromText(doc.text);
  const items = asArray(doc?.reports);
  if (items.length === 0 && Array.isArray(published)) {
    return published.map((item) => normalizeReport(item));
  }
  return items.map((item) => normalizeReport(item));
}

function reportsFromText(text: string): Record<string, string>[] {
  try {
    return parseLaunchReports(text).map((report) => normalizeReport(report));
  } catch {
    return [];
  }
}

function normalizeReport(value: unknown): Record<string, string> {
  const row = asRecord(value);
  const out: Record<string, string> = {};
  for (const [snake, camel] of LAUNCH_REPORT_FIELDS) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  return out;
}