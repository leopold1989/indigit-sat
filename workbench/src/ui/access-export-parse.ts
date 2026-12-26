import { publishedText } from "./summary-export-format.ts";
import { ACCESS_EXPORT_MISSING } from "./access-export-parse-constants.ts";

export { ACCESS_EXPORT_MISSING } from "./access-export-parse-constants.ts";

export {
  ACCESS_EXPORT_FIELD_ORBIT,
  ACCESS_EXPORT_FIELD_LIGHTING,
  ACCESS_EXPORT_FIELD_SUMMARY,
  ACCESS_EXPORT_FIELD_SAMPLE,
  ACCESS_EXPORT_FIELD_BEAT,
} from "./access-export-parse-fields.ts";

export { accessExportIdentityCsvTail } from "./access-export-parse-csv.ts";

export type { AccessExportIdentity } from "./access-export-parse-value.ts";
import type { AccessExportIdentity } from "./access-export-parse-value.ts";
import {
  accessExportIdentityFieldsImpl,
  accessExportPublishedValueImpl,
} from "./access-export-parse-value.ts";
import {
  accessExportBeatCsvRecordImpl,
  accessExportEmptyDetailCsvRecordImpl,
  accessExportHonestyCsvRecordImpl,
  accessExportSampleCsvRecordImpl,
  accessExportSummaryCsvRecordImpl,
} from "./access-export-parse-csv.ts";

export function accessExportIdentityFields(
  doc: Record<string, unknown> | undefined,
  lighting: Record<string, unknown> | undefined,
): AccessExportIdentity {
  return accessExportIdentityFieldsImpl(doc, lighting);
}

export function accessExportPublishedValue(value: unknown): string {
  return accessExportPublishedValueImpl(value);
}

export function accessExportPublishedNote(value: unknown, frameNote: string): string {
  const text = publishedText(value);
  return text === ACCESS_EXPORT_MISSING ? frameNote : `${text} ${frameNote}`;
}

export function accessExportSummaryCsvRecord(
  summary: Record<string, unknown> | undefined,
  identity: AccessExportIdentity,
): string[] {
  return accessExportSummaryCsvRecordImpl(summary, identity);
}

export function accessExportBeatCsvRecord(
  beat: Record<string, unknown> | undefined,
  identity: AccessExportIdentity,
): string[] {
  return accessExportBeatCsvRecordImpl(beat, identity);
}

export function accessExportSampleCsvRecord(
  sample: Record<string, unknown> | undefined,
  index: number,
  identity: AccessExportIdentity,
): string[] {
  return accessExportSampleCsvRecordImpl(sample, index, identity);
}

export function accessExportEmptyDetailCsvRecord(kind: "beat" | "sample", identity: AccessExportIdentity): string[] {
  return accessExportEmptyDetailCsvRecordImpl(kind, identity);
}

export function accessExportHonestyCsvRecord(
  identity: AccessExportIdentity,
  beatCount: number,
  sampleCount: number,
  frameNote: string,
  honesty: string,
): string[] {
  return accessExportHonestyCsvRecordImpl(identity, beatCount, sampleCount, frameNote, honesty);
}
