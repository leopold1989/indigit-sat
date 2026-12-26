import { asArray, asRecord, publishedMissingText as publishedText } from "./summary-export-format.ts";
import {
  COMPARE_ROW_FIELDS,
  CONDUCTANCE_NETWORK_EXPORT_HEADER_FIELDS,
  CONDUCTANCE_NETWORK_EXPORT_MISSING,
  LEDGER_ROW_FIELDS,
  REFINEMENT_ROW_FIELDS,
  type CompareExportRow,
  type ConductanceNetworkExportRecord,
  type LedgerExportRow,
  type RefinementExportRow,
  emptyRecord,
} from "./conductance-network-export-types.ts";

export function normalizeRecord(value: unknown): ConductanceNetworkExportRecord {
  const row = asRecord(value);
  const out = emptyRecord();
  const schemeA = asRecord(row?.schemeA) ?? asRecord(row?.scheme_a);
  const schemeB = asRecord(row?.schemeB) ?? asRecord(row?.scheme_b);
  for (const [snake, camel] of CONDUCTANCE_NETWORK_EXPORT_HEADER_FIELDS) {
    out[snake] = publishedField(row?.[snake] ?? row?.[camel]);
  }
  if (out.scheme_a_id === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_a_id = publishedField(schemeA?.id ?? schemeA?.scheme_id);
  }
  if (out.scheme_a_frozen_identity === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_a_frozen_identity = publishedField(schemeA?.frozenIdentity ?? schemeA?.frozen_identity);
  }
  if (out.scheme_a_source_sha256 === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_a_source_sha256 = publishedField(schemeA?.sourceSha256 ?? schemeA?.source_sha256);
  }
  if (out.scheme_b_id === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_b_id = publishedField(schemeB?.id ?? schemeB?.scheme_id);
  }
  if (out.scheme_b_frozen_identity === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_b_frozen_identity = publishedField(schemeB?.frozenIdentity ?? schemeB?.frozen_identity);
  }
  if (out.scheme_b_source_sha256 === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_b_source_sha256 = publishedField(schemeB?.sourceSha256 ?? schemeB?.source_sha256);
  }
  if (Array.isArray(row?.changedInputs) && out.changed_inputs === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    const items = row.changedInputs.filter((item): item is string => typeof item === "string" && item.trim().length > 0);
    out.changed_inputs = items.length === 0 ? "none" : items.join(" ");
  }
  out.rows = asArray(row?.rows).map((item) => normalizeCompareRow(item));
  out.auxiliary = asArray(row?.auxiliary).map((item) => normalizeCompareRow(item));
  out.ledger = asArray(row?.ledger).map((item) => normalizeLedgerRow(item));
  out.eclipse_energy = asArray(row?.eclipseEnergy ?? row?.eclipse_energy).map((item) => normalizeLedgerRow(item));
  out.refinement = asArray(row?.refinement).map((item) => normalizeRefinementRow(item));
  return out;
}

function normalizeCompareRow(value: unknown): CompareExportRow {
  const row = asRecord(value);
  const out: CompareExportRow = {
    quantity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    unit: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    marking: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    difference: CONDUCTANCE_NETWORK_EXPORT_MISSING,
  };
  for (const [snake, camel] of COMPARE_ROW_FIELDS) {
    out[snake] = publishedCell(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function normalizeLedgerRow(value: unknown): LedgerExportRow {
  const row = asRecord(value);
  const out: LedgerExportRow = {
    quantity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    unit: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    role: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sign: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    owner: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    marking: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    difference: CONDUCTANCE_NETWORK_EXPORT_MISSING,
  };
  for (const [snake, camel] of LEDGER_ROW_FIELDS) {
    out[snake] = publishedCell(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function normalizeRefinementRow(value: unknown): RefinementExportRow {
  const row = asRecord(value);
  const out: RefinementExportRow = {
    quantity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    unit: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    base_samples: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    fine_samples: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    base: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    fine: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    abs_delta: CONDUCTANCE_NETWORK_EXPORT_MISSING,
  };
  for (const [snake, camel] of REFINEMENT_ROW_FIELDS) {
    out[snake] = publishedCell(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function publishedField(value: unknown): string {
  if (Array.isArray(value)) {
    const items = value.filter((item): item is string => typeof item === "string" && item.trim().length > 0);
    return items.length === 0 ? "none" : items.join(" ");
  }
  return publishedText(value);
}

function publishedCell(value: unknown): string {
  if (typeof value === "string") return publishedText(value);
  const row = asRecord(value);
  if (typeof row?.raw === "string") return publishedText(row.raw);
  return CONDUCTANCE_NETWORK_EXPORT_MISSING;
}