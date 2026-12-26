import { parseValidationRecord } from "../parse-validation.ts";
import { asArray, asRecord, publishedMissingText as publishedText } from "./summary-export-format.ts";

export const VALIDATION_EXPORT_MISSING = "missing";

export interface ValidationExportRow {
  group: string;
  quantity: string;
  unit: string;
  model_output: string;
  output_marking: string;
  scientific_status: string;
  reference_measurement: string;
  error: string;
  uncertainty: string;
  calibration_source: string;
  validation_source: string;
}

export interface ValidationExportScheme {
  scheme_id: string;
  frozen_identity: string;
  source_sha256: string;
  scientific_status: string;
  output_marking: string;
  node_kind: string;
  rows: ValidationExportRow[];
}

export interface ValidationExportRecord {
  role: string;
  scientific_status: string;
  output_marking: string;
  sat_req_007: string;
  stage_f_exit: string;
  accuracy_gate: string;
  calibration_source_role: string;
  validation_source_role: string;
  calibration_source: string;
  validation_source: string;
  calibration_set: string;
  independent_validation_set: string;
  literature_role: string;
  registered_literature: string;
  reference_measurement: string;
  error: string;
  uncertainty: string;
  simulated_as_measurement: string;
  simulated_as_validation_reference: string;
  optional_eclipse_reference: string;
  time_refinement: string;
  authorized_factors: string;
  energy_ledger: string;
  orbit_inputs: string;
  scheme_count: string;
  quantity_count: string;
  note: string;
  schemes: ValidationExportScheme[];
}

export const VALIDATION_EXPORT_LEDGER_FIELDS = [
  ["role", "role"],
  ["scientific_status", "scientificStatus"],
  ["output_marking", "outputMarking"],
  ["sat_req_007", "satReq007"],
  ["stage_f_exit", "stageFExit"],
  ["accuracy_gate", "accuracyGate"],
  ["calibration_source_role", "calibrationSourceRole"],
  ["validation_source_role", "validationSourceRole"],
  ["calibration_source", "calibrationSource"],
  ["validation_source", "validationSource"],
  ["calibration_set", "calibrationSet"],
  ["independent_validation_set", "independentValidationSet"],
  ["literature_role", "literatureRole"],
  ["registered_literature", "registeredLiterature"],
  ["reference_measurement", "referenceMeasurement"],
  ["error", "error"],
  ["uncertainty", "uncertainty"],
  ["simulated_as_measurement", "simulatedAsMeasurement"],
  ["simulated_as_validation_reference", "simulatedAsValidationReference"],
  ["optional_eclipse_reference", "optionalEclipseReference"],
  ["time_refinement", "timeRefinement"],
  ["authorized_factors", "authorizedFactors"],
  ["energy_ledger", "energyLedger"],
  ["orbit_inputs", "orbitInputs"],
  ["scheme_count", "schemeCount"],
  ["quantity_count", "quantityCount"],
  ["note", "note"],
] as const;

const SCHEME_FIELDS = [
  ["scheme_id", "schemeId"],
  ["frozen_identity", "frozenIdentity"],
  ["source_sha256", "sourceSha256"],
  ["scientific_status", "scientificStatus"],
  ["output_marking", "outputMarking"],
  ["node_kind", "nodeKind"],
] as const;

const ROW_FIELDS = [
  ["group", "group"],
  ["quantity", "quantity"],
  ["unit", "unit"],
  ["model_output", "modelOutput"],
  ["output_marking", "outputMarking"],
  ["scientific_status", "scientificStatus"],
  ["reference_measurement", "referenceMeasurement"],
  ["error", "error"],
  ["uncertainty", "uncertainty"],
  ["calibration_source", "calibrationSource"],
  ["validation_source", "validationSource"],
] as const;

export function publishedRecord(published: unknown): ValidationExportRecord {
  if (typeof published === "string") return recordFromText(published);
  const doc = asRecord(published);
  if (typeof doc?.text === "string") return recordFromText(doc.text);
  return normalizeRecord(doc);
}

function recordFromText(text: string): ValidationExportRecord {
  try {
    return normalizeRecord(parseValidationRecord(text));
  } catch {
    return emptyRecord();
  }
}

function normalizeRecord(value: unknown): ValidationExportRecord {
  const row = asRecord(value);
  const out = emptyRecord();
  for (const [snake, camel] of VALIDATION_EXPORT_LEDGER_FIELDS) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  out.schemes = asArray(row?.schemes).map((item) => normalizeScheme(item));
  return out;
}

function normalizeScheme(value: unknown): ValidationExportScheme {
  const row = asRecord(value);
  const out: ValidationExportScheme = {
    scheme_id: VALIDATION_EXPORT_MISSING,
    frozen_identity: VALIDATION_EXPORT_MISSING,
    source_sha256: VALIDATION_EXPORT_MISSING,
    scientific_status: VALIDATION_EXPORT_MISSING,
    output_marking: VALIDATION_EXPORT_MISSING,
    node_kind: VALIDATION_EXPORT_MISSING,
    rows: [],
  };
  for (const [snake, camel] of SCHEME_FIELDS) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  out.rows = asArray(row?.rows).map((item) => normalizeRow(item));
  return out;
}

function normalizeRow(value: unknown): ValidationExportRow {
  const row = asRecord(value);
  const out: ValidationExportRow = {
    group: VALIDATION_EXPORT_MISSING,
    quantity: VALIDATION_EXPORT_MISSING,
    unit: VALIDATION_EXPORT_MISSING,
    model_output: VALIDATION_EXPORT_MISSING,
    output_marking: VALIDATION_EXPORT_MISSING,
    scientific_status: VALIDATION_EXPORT_MISSING,
    reference_measurement: VALIDATION_EXPORT_MISSING,
    error: VALIDATION_EXPORT_MISSING,
    uncertainty: VALIDATION_EXPORT_MISSING,
    calibration_source: VALIDATION_EXPORT_MISSING,
    validation_source: VALIDATION_EXPORT_MISSING,
  };
  for (const [snake, camel] of ROW_FIELDS) {
    out[snake] = publishedText(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function emptyRecord(): ValidationExportRecord {
  return {
    role: VALIDATION_EXPORT_MISSING,
    scientific_status: VALIDATION_EXPORT_MISSING,
    output_marking: VALIDATION_EXPORT_MISSING,
    sat_req_007: VALIDATION_EXPORT_MISSING,
    stage_f_exit: VALIDATION_EXPORT_MISSING,
    accuracy_gate: VALIDATION_EXPORT_MISSING,
    calibration_source_role: VALIDATION_EXPORT_MISSING,
    validation_source_role: VALIDATION_EXPORT_MISSING,
    calibration_source: VALIDATION_EXPORT_MISSING,
    validation_source: VALIDATION_EXPORT_MISSING,
    calibration_set: VALIDATION_EXPORT_MISSING,
    independent_validation_set: VALIDATION_EXPORT_MISSING,
    literature_role: VALIDATION_EXPORT_MISSING,
    registered_literature: VALIDATION_EXPORT_MISSING,
    reference_measurement: VALIDATION_EXPORT_MISSING,
    error: VALIDATION_EXPORT_MISSING,
    uncertainty: VALIDATION_EXPORT_MISSING,
    simulated_as_measurement: VALIDATION_EXPORT_MISSING,
    simulated_as_validation_reference: VALIDATION_EXPORT_MISSING,
    optional_eclipse_reference: VALIDATION_EXPORT_MISSING,
    time_refinement: VALIDATION_EXPORT_MISSING,
    authorized_factors: VALIDATION_EXPORT_MISSING,
    energy_ledger: VALIDATION_EXPORT_MISSING,
    orbit_inputs: VALIDATION_EXPORT_MISSING,
    scheme_count: VALIDATION_EXPORT_MISSING,
    quantity_count: VALIDATION_EXPORT_MISSING,
    note: VALIDATION_EXPORT_MISSING,
    schemes: [],
  };
}