import { parseCompare } from "../parse-compare.ts";
import type { ParsedCompare } from "../types.ts";
import {
  asArray,
  asRecord,
  publishedMissingText as publishedText,
} from "./summary-export-format.ts";

export const CONDUCTANCE_NETWORK_EXPORT_MISSING = "missing";

export interface CompareExportRow {
  quantity: string;
  unit: string;
  marking: string;
  scheme_a: string;
  scheme_b: string;
  difference: string;
}

export interface LedgerExportRow {
  quantity: string;
  unit: string;
  role: string;
  sign: string;
  owner: string;
  marking: string;
  scheme_a: string;
  scheme_b: string;
  difference: string;
}

export interface RefinementExportRow {
  quantity: string;
  unit: string;
  scheme: string;
  base_samples: string;
  fine_samples: string;
  base: string;
  fine: string;
  abs_delta: string;
}

export interface ConductanceNetworkExportRecord {
  model_id: string;
  scientific_status: string;
  output_marking: string;
  node_kind: string;
  beta_mapping: string;
  difference_class: string;
  single_factor: string;
  scheme_a_id: string;
  scheme_a_frozen_identity: string;
  scheme_a_source_sha256: string;
  scheme_b_id: string;
  scheme_b_frozen_identity: string;
  scheme_b_source_sha256: string;
  changed_inputs: string;
  samples_per_orbit: string;
  sample_span: string;
  shared_sample_times: string;
  sample_psi_formula: string;
  sample_times_sha256: string;
  sample_psi_first_rad: string;
  sample_psi_last_rad: string;
  refinement_samples: string;
  refinement_marking: string;
  eclipse_verdict_a: string;
  eclipse_verdict_b: string;
  rows: CompareExportRow[];
  auxiliary: CompareExportRow[];
  ledger: LedgerExportRow[];
  eclipse_energy: LedgerExportRow[];
  refinement: RefinementExportRow[];
}

export const CONDUCTANCE_NETWORK_EXPORT_HEADER_FIELDS = [
  ["model_id", "modelId"],
  ["scientific_status", "scientificStatus"],
  ["output_marking", "outputMarking"],
  ["node_kind", "nodeKind"],
  ["beta_mapping", "betaMapping"],
  ["difference_class", "differenceClass"],
  ["single_factor", "singleFactor"],
  ["scheme_a_id", "schemeAId"],
  ["scheme_a_frozen_identity", "schemeAFrozenIdentity"],
  ["scheme_a_source_sha256", "schemeASourceSha256"],
  ["scheme_b_id", "schemeBId"],
  ["scheme_b_frozen_identity", "schemeBFrozenIdentity"],
  ["scheme_b_source_sha256", "schemeBSourceSha256"],
  ["changed_inputs", "changedInputs"],
  ["samples_per_orbit", "samplesPerOrbit"],
  ["sample_span", "sampleSpan"],
  ["shared_sample_times", "sharedSampleTimes"],
  ["sample_psi_formula", "samplePsiFormula"],
  ["sample_times_sha256", "sampleTimesSha256"],
  ["sample_psi_first_rad", "samplePsiFirstRad"],
  ["sample_psi_last_rad", "samplePsiLastRad"],
  ["refinement_samples", "refinementSamples"],
  ["refinement_marking", "refinementMarking"],
  ["eclipse_verdict_a", "eclipseVerdictA"],
  ["eclipse_verdict_b", "eclipseVerdictB"],
] as const;

const COMPARE_ROW_FIELDS = [
  ["quantity", "name"],
  ["unit", "unit"],
  ["marking", "marking"],
  ["scheme_a", "schemeA"],
  ["scheme_b", "schemeB"],
  ["difference", "difference"],
] as const;

const LEDGER_ROW_FIELDS = [
  ["quantity", "name"],
  ["unit", "unit"],
  ["role", "role"],
  ["sign", "sign"],
  ["owner", "owner"],
  ["marking", "marking"],
  ["scheme_a", "schemeA"],
  ["scheme_b", "schemeB"],
  ["difference", "difference"],
] as const;

const REFINEMENT_ROW_FIELDS = [
  ["quantity", "name"],
  ["unit", "unit"],
  ["scheme", "scheme"],
  ["base_samples", "baseSamples"],
  ["fine_samples", "fineSamples"],
  ["base", "base"],
  ["fine", "fine"],
  ["abs_delta", "absDelta"],
] as const;

export function publishedRecord(published: unknown): ConductanceNetworkExportRecord {
  if (typeof published === "string") return recordFromText(published);
  const doc = asRecord(published);
  if (typeof doc?.text === "string") return recordFromText(doc.text);
  return normalizeRecord(doc);
}

function recordFromText(text: string): ConductanceNetworkExportRecord {
  try {
    return recordFromParsed(parseCompare(text));
  } catch {
    return emptyRecord();
  }
}

function recordFromParsed(parsed: ParsedCompare): ConductanceNetworkExportRecord {
  return normalizeRecord({
    model_id: parsed.modelId,
    scientific_status: parsed.scientificStatus,
    output_marking: parsed.outputMarking,
    node_kind: parsed.nodeKind,
    beta_mapping: parsed.betaMapping,
    difference_class: parsed.differenceClass,
    single_factor: parsed.singleFactor,
    scheme_a_id: parsed.schemeA.id,
    scheme_a_frozen_identity: parsed.schemeA.frozenIdentity,
    scheme_a_source_sha256: parsed.schemeA.sourceSha256,
    scheme_b_id: parsed.schemeB.id,
    scheme_b_frozen_identity: parsed.schemeB.frozenIdentity,
    scheme_b_source_sha256: parsed.schemeB.sourceSha256,
    changed_inputs: parsed.changedInputs.length === 0 ? "none" : parsed.changedInputs.join(" "),
    samples_per_orbit: parsed.samplesPerOrbit,
    sample_span: parsed.sampleSpan,
    shared_sample_times: parsed.sharedSampleTimes,
    sample_psi_formula: parsed.samplePsiFormula,
    sample_times_sha256: parsed.sampleTimesSha256,
    sample_psi_first_rad: parsed.samplePsiFirstRad,
    sample_psi_last_rad: parsed.samplePsiLastRad,
    refinement_samples: parsed.refinementSamples,
    refinement_marking: parsed.refinementMarking,
    eclipse_verdict_a: parsed.eclipseVerdictA,
    eclipse_verdict_b: parsed.eclipseVerdictB,
    rows: parsed.rows.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      marking: row.marking,
      scheme_a: row.schemeA.raw,
      scheme_b: row.schemeB.raw,
      difference: row.difference.raw,
    })),
    auxiliary: parsed.auxiliary.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      marking: row.marking,
      scheme_a: row.schemeA.raw,
      scheme_b: row.schemeB.raw,
      difference: row.difference.raw,
    })),
    ledger: parsed.ledger.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      role: row.role,
      sign: row.sign,
      owner: row.owner,
      marking: row.marking,
      scheme_a: row.schemeA.raw,
      scheme_b: row.schemeB.raw,
      difference: row.difference.raw,
    })),
    eclipse_energy: parsed.eclipseEnergy.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      role: row.role,
      sign: row.sign,
      owner: row.owner,
      marking: row.marking,
      scheme_a: row.schemeA.raw,
      scheme_b: row.schemeB.raw,
      difference: row.difference.raw,
    })),
    refinement: parsed.refinement.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      scheme: row.scheme,
      base_samples: row.baseSamples,
      fine_samples: row.fineSamples,
      base: row.base.raw,
      fine: row.fine.raw,
      abs_delta: row.absDelta.raw,
    })),
  });
}

function normalizeRecord(value: unknown): ConductanceNetworkExportRecord {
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

function emptyRecord(): ConductanceNetworkExportRecord {
  return {
    model_id: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scientific_status: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    output_marking: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    node_kind: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    beta_mapping: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    difference_class: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    single_factor: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a_id: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a_frozen_identity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a_source_sha256: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b_id: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b_frozen_identity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b_source_sha256: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    changed_inputs: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    samples_per_orbit: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_span: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    shared_sample_times: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_psi_formula: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_times_sha256: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_psi_first_rad: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_psi_last_rad: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    refinement_samples: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    refinement_marking: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    eclipse_verdict_a: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    eclipse_verdict_b: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    rows: [],
    auxiliary: [],
    ledger: [],
    eclipse_energy: [],
    refinement: [],
  };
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