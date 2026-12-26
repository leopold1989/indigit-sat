import { asRecord, publishedMissingText as publishedText } from "./summary-export-format.ts";

export const CASES_EXPORT_MISSING = "missing";
export const CASES_EXPORT_DIFFERENCE_CLASS = "named_case";

/** 与 CASE_VIEWS 同一登记顺序。只作槽位，不编造未发表数值。 */
export const CASES_EXPORT_KEYS = ["hottest", "coldest", "unpowered"] as const;

const CASE_LABELS: Record<(typeof CASES_EXPORT_KEYS)[number], string> = {
  hottest: "最热",
  coldest: "最冷",
  unpowered: "整轨断电",
};

const SUMMARY_QUANTITIES = [
  "orbit_altitude_m",
  "nodal_local_time_h",
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "power_margin_w",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
] as const;

const AUXILIARY_QUANTITIES = [
  "generated_power_w",
  "bus_load_w",
  "sunlit_load_w",
  "eclipse_load_w",
] as const;

const ECLIPSE_QUANTITIES = [
  "eclipse_load_energy_j",
  "eclipse_generation_energy_j",
  "battery_usable_energy_j",
  "eclipse_energy_margin_j",
] as const;

export const CASES_EXPORT_CSV_QUANTITIES = [
  ...SUMMARY_QUANTITIES,
  ...AUXILIARY_QUANTITIES,
  ...ECLIPSE_QUANTITIES,
] as const;

export interface CaseFactorPublished {
  factor: string;
  path: string;
  value: string;
  unit: string;
  source: string;
}

export interface CaseQuantityPublished {
  name: string;
  unit: string;
  marking: string;
  base: string;
  named: string;
  difference: string;
}

export interface CaseExportSlot {
  key: string;
  present: boolean;
  label: string;
  analysisCase: string;
  labelPublished: string;
  caseBase: string;
  differenceClass: string;
  singleFactor: string;
  schemeAId: string;
  schemeBId: string;
  schemeAIdentity: string;
  schemeBIdentity: string;
  schemeASha: string;
  schemeBSha: string;
  changedInputs: string;
  outputMarking: string;
  scientificStatus: string;
  factors: CaseFactorPublished[];
  quantities: CaseQuantityPublished[];
  verdictA: string;
  verdictB: string;
}

export function caseSlots(published: unknown): CaseExportSlot[] {
  const doc = asRecord(published);
  return CASES_EXPORT_KEYS.map((key) => readCaseSlot(key, doc?.[key] ?? (Array.isArray(published) ? published[CASES_EXPORT_KEYS.indexOf(key)] : undefined)));
}

export function caseFactorText(factors: readonly CaseFactorPublished[]): string {
  if (factors.length === 0) return CASES_EXPORT_MISSING;
  return factors.map((factor) => `${factor.factor}=${factor.value} ${factor.unit}`).join("; ");
}

export function caseQuantityForSlot(slot: CaseExportSlot, name: string): CaseQuantityPublished {
  return slot.quantities.find((row) => row.name === name) ?? missingQuantity(name);
}

function readCaseSlot(key: (typeof CASES_EXPORT_KEYS)[number], value: unknown): CaseExportSlot {
  const record = asRecord(value);
  const compare = asRecord(record?.compare) ?? record;
  const present = compare !== undefined;
  const label = CASE_LABELS[key];
  const quantities = [
    ...SUMMARY_QUANTITIES.map((name) => readQuantity(compare, name)),
    ...AUXILIARY_QUANTITIES.map((name) => readQuantity(compare, name)),
    ...ECLIPSE_QUANTITIES.map((name) => readQuantity(compare, name)),
  ];
  return {
    key,
    present,
    label,
    analysisCase: publishedField(compare, "analysisCase", "analysis_case"),
    labelPublished: publishedField(compare, "analysisCaseLabel", "analysis_case_label"),
    caseBase: publishedField(compare, "caseBase", "case_base"),
    differenceClass: publishedField(compare, "differenceClass", "difference_class"),
    singleFactor: publishedField(compare, "singleFactor", "single_factor"),
    schemeAId: schemeField(compare, "schemeA", "scheme_a", "id"),
    schemeBId: schemeField(compare, "schemeB", "scheme_b", "id"),
    schemeAIdentity: schemeField(compare, "schemeA", "scheme_a", "frozenIdentity", "frozen_identity"),
    schemeBIdentity: schemeField(compare, "schemeB", "scheme_b", "frozenIdentity", "frozen_identity"),
    schemeASha: schemeField(compare, "schemeA", "scheme_a", "sourceSha256", "source_sha256"),
    schemeBSha: schemeField(compare, "schemeB", "scheme_b", "sourceSha256", "source_sha256"),
    changedInputs: changedInputsText(compare),
    outputMarking: publishedField(compare, "outputMarking", "output_marking"),
    scientificStatus: publishedField(compare, "scientificStatus", "scientific_status"),
    factors: readFactors(compare),
    quantities,
    verdictA: publishedField(compare, "eclipseVerdictA", "eclipse_verdict_a"),
    verdictB: publishedField(compare, "eclipseVerdictB", "eclipse_verdict_b"),
  };
}

function readFactors(compare: Record<string, unknown> | undefined): CaseFactorPublished[] {
  const raw = compare?.caseFactors ?? compare?.case_factors;
  if (!Array.isArray(raw)) return [];
  return raw.map((item) => {
    const factor = asRecord(item);
    return {
      factor: publishedText(factor?.factor),
      path: publishedText(factor?.path),
      value: publishedText(factor?.value),
      unit: publishedText(factor?.unit),
      source: publishedText(factor?.source),
    };
  });
}

function readQuantity(compare: Record<string, unknown> | undefined, name: string): CaseQuantityPublished {
  const row = findNamedRow(compare, name);
  if (row === undefined) return missingQuantity(name);
  return {
    name,
    unit: publishedText(row.unit),
    marking: publishedText(row.marking),
    base: publishedCell(row.schemeA ?? row.scheme_a ?? row.base),
    named: publishedCell(row.schemeB ?? row.scheme_b ?? row.named),
    difference: publishedCell(row.difference),
  };
}

function findNamedRow(compare: Record<string, unknown> | undefined, name: string): Record<string, unknown> | undefined {
  if (compare === undefined) return undefined;
  for (const key of ["rows", "auxiliary", "ledger", "eclipseEnergy", "eclipse_energy"] as const) {
    const list = compare[key];
    if (!Array.isArray(list)) continue;
    for (const item of list) {
      const row = asRecord(item);
      if (row !== undefined && row.name === name) return row;
    }
  }
  return undefined;
}

function missingQuantity(name: string): CaseQuantityPublished {
  return {
    name,
    unit: CASES_EXPORT_MISSING,
    marking: CASES_EXPORT_MISSING,
    base: CASES_EXPORT_MISSING,
    named: CASES_EXPORT_MISSING,
    difference: CASES_EXPORT_MISSING,
  };
}

function changedInputsText(compare: Record<string, unknown> | undefined): string {
  const raw = compare?.changedInputs ?? compare?.changed_inputs;
  if (typeof raw === "string") return publishedText(raw);
  if (!Array.isArray(raw)) return CASES_EXPORT_MISSING;
  if (raw.length === 0) return "none";
  return raw.map((item) => publishedText(item)).join(" ");
}

function schemeField(
  compare: Record<string, unknown> | undefined,
  camel: string,
  snake: string,
  camelKey: string,
  snakeKey = camelKey,
): string {
  const side = asRecord(compare?.[camel]) ?? asRecord(compare?.[snake]);
  return publishedText(side?.[camelKey] ?? side?.[snakeKey]);
}

function publishedField(compare: Record<string, unknown> | undefined, camel: string, snake: string): string {
  return publishedText(compare?.[camel] ?? compare?.[snake]);
}

function publishedCell(value: unknown): string {
  if (typeof value === "string") return publishedText(value);
  const record = asRecord(value);
  if (record !== undefined) return publishedText(record.raw);
  if (typeof value === "number") return Number.isFinite(value) ? String(value) : CASES_EXPORT_MISSING;
  return CASES_EXPORT_MISSING;
}