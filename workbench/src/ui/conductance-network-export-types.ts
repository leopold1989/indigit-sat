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

export const COMPARE_ROW_FIELDS = [
  ["quantity", "name"],
  ["unit", "unit"],
  ["marking", "marking"],
  ["scheme_a", "schemeA"],
  ["scheme_b", "schemeB"],
  ["difference", "difference"],
] as const;

export const LEDGER_ROW_FIELDS = [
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

export const REFINEMENT_ROW_FIELDS = [
  ["quantity", "name"],
  ["unit", "unit"],
  ["scheme", "scheme"],
  ["base_samples", "baseSamples"],
  ["fine_samples", "fineSamples"],
  ["base", "base"],
  ["fine", "fine"],
  ["abs_delta", "absDelta"],
] as const;

export function emptyRecord(): ConductanceNetworkExportRecord {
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