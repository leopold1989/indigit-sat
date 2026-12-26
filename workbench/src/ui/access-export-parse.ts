import { publishedText } from "./summary-export-format.ts";

export const ACCESS_EXPORT_MISSING = "missing";

export {
  ACCESS_EXPORT_FIELD_ORBIT,
  ACCESS_EXPORT_FIELD_LIGHTING,
  ACCESS_EXPORT_FIELD_SUMMARY,
  ACCESS_EXPORT_FIELD_SAMPLE,
  ACCESS_EXPORT_FIELD_BEAT,
} from "./access-export-parse-fields.ts";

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

export function accessExportIdentityFields(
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

export function accessExportPublishedValue(value: unknown): string {
  if (typeof value === "string") return publishedText(value);
  if (typeof value === "number") return Number.isFinite(value) ? JSON.stringify(value) : ACCESS_EXPORT_MISSING;
  if (typeof value === "boolean") return value ? "true" : "false";
  if (Array.isArray(value)) {
    if (value.length === 0) return ACCESS_EXPORT_MISSING;
    return value.map((item) => accessExportPublishedValue(item)).join(" ");
  }
  return ACCESS_EXPORT_MISSING;
}

export function accessExportPublishedNote(value: unknown, frameNote: string): string {
  const text = publishedText(value);
  return text === ACCESS_EXPORT_MISSING ? frameNote : `${text} ${frameNote}`;
}

export function accessExportIdentityCsvTail(identity: AccessExportIdentity): string[] {
  return [
    identity.geometry_reachable,
    identity.lighting_poor,
    identity.lighting_verdict,
    identity.lighting_label,
    identity.scheme_id,
    identity.access_id,
    identity.frozen_identity,
    identity.source_sha256,
    identity.node_kind,
    identity.footprint_resolution,
    identity.output_marking === ACCESS_EXPORT_MISSING ? "simulated" : identity.output_marking,
    identity.scientific_status === ACCESS_EXPORT_MISSING ? "unverified" : identity.scientific_status,
    "not_satisfied",
    "not_met",
  ];
}

export function accessExportSummaryCsvRecord(summary: Record<string, unknown> | undefined, identity: AccessExportIdentity): string[] {
  return [
    "summary",
    "settle",
    "稳住中点摘要",
    accessExportPublishedValue(summary?.settle_time_s),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValue(summary?.settle_psi_rad),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValue(summary?.off_nadir_rad),
    accessExportPublishedValue(summary?.gimbal_along_rad),
    accessExportPublishedValue(summary?.gimbal_cross_rad),
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValue(summary?.body_slew_rad),
    accessExportPublishedValue(summary?.body_boresight_separation_rad),
    accessExportPublishedValue(summary?.sample_generation_w),
    accessExportPublishedValue(summary?.cruise_generation_w),
    accessExportPublishedValue(summary?.generation_change_w),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValue(summary?.sample_power_margin_w),
    accessExportPublishedValue(summary?.cruise_power_margin_w),
    accessExportPublishedValue(summary?.power_margin_change_w),
    ...accessExportIdentityCsvTail(identity),
  ];
}

export function accessExportBeatCsvRecord(beat: Record<string, unknown> | undefined, identity: AccessExportIdentity): string[] {
  return [
    "beat",
    publishedText(beat?.id),
    publishedText(beat?.label),
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValue(beat?.orbit_t0_s),
    accessExportPublishedValue(beat?.orbit_t1_s),
    accessExportPublishedValue(beat?.display_s),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ...accessExportIdentityCsvTail(identity),
  ];
}

export function accessExportSampleCsvRecord(
  sample: Record<string, unknown> | undefined,
  index: number,
  identity: AccessExportIdentity,
): string[] {
  return [
    "sample",
    String(index + 1),
    publishedText(sample?.phase_label),
    accessExportPublishedValue(sample?.time_s),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValue(sample?.psi_rad),
    publishedText(sample?.phase),
    publishedText(sample?.phase_label),
    accessExportPublishedValue(sample?.satellite_in_eclipse),
    accessExportPublishedValue(sample?.boresight_off_nadir_rad),
    accessExportPublishedValue(sample?.gimbal_along_rad),
    accessExportPublishedValue(sample?.gimbal_cross_rad),
    accessExportPublishedValue(sample?.gimbal_saturated),
    accessExportPublishedValue(sample?.body_slew_rad),
    accessExportPublishedValue(sample?.body_boresight_separation_rad),
    accessExportPublishedValue(sample?.sample_generation_w),
    accessExportPublishedValue(sample?.cruise_generation_w),
    accessExportPublishedValue(sample?.generation_change_w),
    publishedText(sample?.interval_load_name),
    accessExportPublishedValue(sample?.interval_load_w),
    accessExportPublishedValue(sample?.sample_power_margin_w),
    accessExportPublishedValue(sample?.cruise_power_margin_w),
    accessExportPublishedValue(sample?.power_margin_change_w),
    ...accessExportIdentityCsvTail(identity),
  ];
}

export function accessExportEmptyDetailCsvRecord(kind: "beat" | "sample", identity: AccessExportIdentity): string[] {
  return [
    kind,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ...accessExportIdentityCsvTail(identity),
  ];
}

export function accessExportHonestyCsvRecord(identity: AccessExportIdentity, beatCount: number, sampleCount: number, frameNote: string, honesty: string): string[] {
  const note = [
    `窗口 ${String(beatCount)}`,
    `采样 ${String(sampleCount)}`,
    "历元 missing",
    frameNote,
    honesty,
  ].join("；");
  return [
    "honesty",
    "只读摘要",
    note,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ...accessExportIdentityCsvTail(identity),
  ];
}

function publishedValue(value: unknown): string {
  return accessExportPublishedValue(value);
}