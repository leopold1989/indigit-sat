import { parseCompare } from "../parse-compare.ts";
import type { ParsedCompare } from "../types.ts";
import { asRecord } from "./summary-export-format.ts";
import {
  emptyRecord,
  type ConductanceNetworkExportRecord,
} from "./conductance-network-export-types.ts";
import { normalizeRecord } from "./conductance-network-export-normalize.ts";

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
