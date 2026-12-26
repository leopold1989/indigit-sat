import {
  asArray,
  asRecord,
  publishedMissingText as publishedText,
} from "./summary-export-format.ts";

const REPORT_FIELDS = [
  "scheme_id",
  "frozen_identity",
  "source_sha256",
  "reference_fixture_sha256",
  "case_id",
  "role",
  "authority",
  "replaces_published_output",
  "tool",
  "tool_version",
  "detector",
  "detector_mode",
  "reference_shadow",
  "published_model",
  "published_eclipse_duration_s",
  "reference_eclipse_duration_s",
  "difference_reference_minus_published_s",
  "reference_events",
  "setup_check_cylindrical_detector_s",
  "setup_check_role",
  "unchanged_quantities",
  "illumination_sunlit_fraction",
  "orbit_altitude_m",
  "bus_load_w",
  "energy_ledger",
  "temperature",
  "note",
  "output_marking",
  "scientific_status",
] as const;

const HEADER = "indigit-sat reference-eclipse";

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
  const parts = text.split(HEADER);
  const reports: Record<string, string>[] = [];
  for (const part of parts.slice(1)) {
    reports.push(normalizeReport(fieldsFromBlock(part)));
  }
  return reports;
}

function fieldsFromBlock(block: string): Record<string, string> {
  const fields: Record<string, string> = {};
  for (const line of block.split("\n")) {
    const cut = line.indexOf(": ");
    if (cut <= 0) continue;
    const key = line.slice(0, cut);
    if (fields[key] === undefined) fields[key] = line.slice(cut + 2);
  }
  return fields;
}

function normalizeReport(value: unknown): Record<string, string> {
  const row = asRecord(value);
  const out: Record<string, string> = {};
  for (const field of REPORT_FIELDS) {
    out[field] = publishedText(row?.[field]);
  }
  return out;
}
