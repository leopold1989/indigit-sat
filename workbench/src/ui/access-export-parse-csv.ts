import { publishedText } from "./summary-export-format.ts";
import { ACCESS_EXPORT_MISSING } from "./access-export-parse-constants.ts";
import type { AccessExportIdentity } from "./access-export-parse-value.ts";
import { accessExportPublishedValueImpl } from "./access-export-parse-value.ts";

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

export function accessExportSummaryCsvRecordImpl(
  summary: Record<string, unknown> | undefined,
  identity: AccessExportIdentity,
): string[] {
  return [
    "summary",
    "settle",
    "稳住中点摘要",
    accessExportPublishedValueImpl(summary?.settle_time_s),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValueImpl(summary?.settle_psi_rad),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValueImpl(summary?.off_nadir_rad),
    accessExportPublishedValueImpl(summary?.gimbal_along_rad),
    accessExportPublishedValueImpl(summary?.gimbal_cross_rad),
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValueImpl(summary?.body_slew_rad),
    accessExportPublishedValueImpl(summary?.body_boresight_separation_rad),
    accessExportPublishedValueImpl(summary?.sample_generation_w),
    accessExportPublishedValueImpl(summary?.cruise_generation_w),
    accessExportPublishedValueImpl(summary?.generation_change_w),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValueImpl(summary?.sample_power_margin_w),
    accessExportPublishedValueImpl(summary?.cruise_power_margin_w),
    accessExportPublishedValueImpl(summary?.power_margin_change_w),
    ...accessExportIdentityCsvTail(identity),
  ];
}

export function accessExportBeatCsvRecordImpl(
  beat: Record<string, unknown> | undefined,
  identity: AccessExportIdentity,
): string[] {
  return [
    "beat",
    publishedText(beat?.id),
    publishedText(beat?.label),
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValueImpl(beat?.orbit_t0_s),
    accessExportPublishedValueImpl(beat?.orbit_t1_s),
    accessExportPublishedValueImpl(beat?.display_s),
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

export function accessExportSampleCsvRecordImpl(
  sample: Record<string, unknown> | undefined,
  index: number,
  identity: AccessExportIdentity,
): string[] {
  return [
    "sample",
    String(index + 1),
    publishedText(sample?.phase_label),
    accessExportPublishedValueImpl(sample?.time_s),
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    ACCESS_EXPORT_MISSING,
    accessExportPublishedValueImpl(sample?.psi_rad),
    publishedText(sample?.phase),
    publishedText(sample?.phase_label),
    accessExportPublishedValueImpl(sample?.satellite_in_eclipse),
    accessExportPublishedValueImpl(sample?.boresight_off_nadir_rad),
    accessExportPublishedValueImpl(sample?.gimbal_along_rad),
    accessExportPublishedValueImpl(sample?.gimbal_cross_rad),
    accessExportPublishedValueImpl(sample?.gimbal_saturated),
    accessExportPublishedValueImpl(sample?.body_slew_rad),
    accessExportPublishedValueImpl(sample?.body_boresight_separation_rad),
    accessExportPublishedValueImpl(sample?.sample_generation_w),
    accessExportPublishedValueImpl(sample?.cruise_generation_w),
    accessExportPublishedValueImpl(sample?.generation_change_w),
    publishedText(sample?.interval_load_name),
    accessExportPublishedValueImpl(sample?.interval_load_w),
    accessExportPublishedValueImpl(sample?.sample_power_margin_w),
    accessExportPublishedValueImpl(sample?.cruise_power_margin_w),
    accessExportPublishedValueImpl(sample?.power_margin_change_w),
    ...accessExportIdentityCsvTail(identity),
  ];
}

export function accessExportEmptyDetailCsvRecordImpl(kind: "beat" | "sample", identity: AccessExportIdentity): string[] {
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

export function accessExportHonestyCsvRecordImpl(
  identity: AccessExportIdentity,
  beatCount: number,
  sampleCount: number,
  frameNote: string,
  honesty: string,
): string[] {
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
