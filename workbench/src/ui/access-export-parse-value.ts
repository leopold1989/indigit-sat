import { publishedText } from "./summary-export-format.ts";
import { ACCESS_EXPORT_MISSING } from "./access-export-parse-constants.ts";

export interface AccessExportIdentity {
  geometry_reachable: string;
  lighting_poor: string;
  lighting_verdict: string;
  lighting_label: string;
  scheme_id: string;
  access_id: string;
  frozen_identity: string;
  source_sha256: string;
  node_kind: string;
  footprint_resolution: string;
  output_marking: string;
  scientific_status: string;
}

export function accessExportIdentityFieldsImpl(
  doc: Record<string, unknown> | undefined,
  lighting: Record<string, unknown> | undefined,
): AccessExportIdentity {
  return {
    geometry_reachable: publishedValue(lighting?.geometry_reachable),
    lighting_poor: publishedValue(lighting?.lighting_poor),
    lighting_verdict: publishedText(lighting?.verdict),
    lighting_label: publishedText(lighting?.label),
    scheme_id: publishedText(doc?.scheme_id),
    access_id: publishedText(doc?.access_id),
    frozen_identity: publishedText(doc?.frozen_identity),
    source_sha256: publishedText(doc?.source_sha256),
    node_kind: publishedText(doc?.node_kind),
    footprint_resolution: publishedText(doc?.footprint_resolution),
    output_marking: publishedText(doc?.output_marking),
    scientific_status: publishedText(doc?.scientific_status),
  };
}

export function accessExportPublishedValueImpl(value: unknown): string {
  if (typeof value === "string") return publishedText(value);
  if (typeof value === "number") return Number.isFinite(value) ? JSON.stringify(value) : ACCESS_EXPORT_MISSING;
  if (typeof value === "boolean") return value ? "true" : "false";
  if (Array.isArray(value)) {
    if (value.length === 0) return ACCESS_EXPORT_MISSING;
    return value.map((item) => accessExportPublishedValueImpl(item)).join(" ");
  }
  return ACCESS_EXPORT_MISSING;
}

function publishedValue(value: unknown): string {
  return accessExportPublishedValueImpl(value);
}
