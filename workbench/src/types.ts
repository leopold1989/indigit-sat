export interface CompareCell {
  raw: string;
  present: boolean;
}

export interface CompareRow {
  kind: "value" | "auxiliary";
  name: string;
  unit: string;
  marking: string;
  schemeA: CompareCell;
  schemeB: CompareCell;
  difference: CompareCell;
}

export interface DomainLine {
  model: string;
  text: string;
}

export interface LedgerRow {
  name: string;
  unit: string;
  role: string;
  sign: string;
  owner: string;
  marking: string;
  schemeA: CompareCell;
  schemeB: CompareCell;
  difference: CompareCell;
}

/** 账本旁的地影焦耳行。单元格是命令行原文，这里不换算，也不加入功率裕度。 */
export interface EclipseEnergyRow {
  name: string;
  unit: string;
  role: string;
  sign: string;
  owner: string;
  marking: string;
  schemeA: CompareCell;
  schemeB: CompareCell;
  difference: CompareCell;
}

export interface RefinementRow {
  name: string;
  unit: string;
  scheme: string;
  baseSamples: string;
  fineSamples: string;
  base: CompareCell;
  fine: CompareCell;
  absDelta: CompareCell;
}

export interface SchemeSide {
  id: string;
  frozenIdentity: string;
  sourceSha256: string;
}

/** 命令行文本的结构化副本。单元格保留原文，这里不计算差值。 */
export interface ParsedCompare {
  modelId: string;
  scientificStatus: string;
  outputMarking: string;
  nodeKind: string;
  betaMapping: string;
  differenceClass: string;
  singleFactor: string;
  schemeA: SchemeSide;
  schemeB: SchemeSide;
  changedInputs: string[];
  derivedFactor: string;
  derivedBase: string;
  derivedOther: string;
  derivedSource: string;
  samplesPerOrbit: string;
  sampleSpan: string;
  sharedSampleTimes: string;
  samplePsiFormula: string;
  sampleTimesSha256: string;
  samplePsiFirstRad: string;
  samplePsiLastRad: string;
  refinementSamples: string;
  refinementMarking: string;
  rows: CompareRow[];
  auxiliary: CompareRow[];
  domains: DomainLine[];
  ledger: LedgerRow[];
  eclipseEnergy: EclipseEnergyRow[];
  eclipseVerdictA: string;
  eclipseVerdictB: string;
  refinement: RefinementRow[];
  notes: string[];
  /** 命令行 unchanged_quantities 的原文。空字符串表示这一对照没有该行。 */
  unchangedQuantities: string;
  /** 命名工况才有。空字符串表示这一对照不是工况。 */
  analysisCase: string;
  analysisCaseLabel: string;
  caseBase: string;
  caseFactors: CaseFactorLine[];
}

/** 命令行 case_factor 行。数值保留原文，这里不换算。 */
export interface CaseFactorLine {
  factor: string;
  path: string;
  value: string;
  unit: string;
  source: string;
}

/** 首屏夹具。因素和工况不在这里，打开对应锚点时再读原文。 */
export type ScreenFixture = Omit<DisplayFixture, "factors" | "cases">;

export interface DisplayFixture {
  fixture: {
    role: "display_fixture";
    label: string;
    not_measured_data: true;
    not_validation_reference: true;
    scientific_status: "unverified";
    notice: string;
  };
  commands: string[];
  cli_text: string;
  export_gltf: {
    scheme_a: string;
    scheme_b: string;
  };
  gltf: {
    scheme_a: string;
    scheme_b: string;
  };
  compare: ParsedCompare;
  scheme_a: unknown;
  scheme_b: unknown;
  scheme_a_text: string;
  scheme_b_text: string;
  factors: {
    altitude: FactorFixture;
    ltan: FactorFixture;
    attitude: FactorFixture;
    array_pointing: FactorFixture;
    battery_capacity: FactorFixture;
    battery_usable_fraction: FactorFixture;
    battery_charge_discharge_efficiency: FactorFixture;
    radiator_area: FactorFixture;
    array_area: FactorFixture;
    array_cell_efficiency: FactorFixture;
    array_efficiency_temperature_coeff: FactorFixture;
    array_packing_factor: FactorFixture;
    iam: FactorFixture;
    eol: FactorFixture;
    line_loss: FactorFixture;
    design_margin: FactorFixture;
    array_solar_absorptance: FactorFixture;
    array_substrate_solar_absorptance: FactorFixture;
    eclipse_load: FactorFixture;
    radiator_emissivity: FactorFixture;
    radiator_solar_absorptance: FactorFixture;
    albedo: FactorFixture;
    earth_ir: FactorFixture;
    sunlit_load: FactorFixture;
    solar_declination: FactorFixture;
    array_ir_emissivity: FactorFixture;
    body_solar_absorptance: FactorFixture;
    body_ir_emissivity: FactorFixture;
    body_radiator_conductance: FactorFixture;
    array_body_conductance: FactorFixture;
  };
  cases: {
    hottest: CaseFixture;
    coldest: CaseFixture;
    unpowered: CaseFixture;
  };
}

export interface CaseFixture {
  cli_text: string;
  compare: ParsedCompare;
}

export interface FactorFixture {
  cli_text: string;
  compare: ParsedCompare;
}

export interface ProvenanceItem {
  label: string;
  scheme: string;
  source: string;
  unit: string;
  frame: string;
  domain: string;
  uncertainty: string;
  origin: string;
  frozenIdentity: string;
  frozenState: "已冻结" | "未冻结";
  valueText: string;
}

export interface EvidenceRow {
  item: string;
  source: string;
  mark: "公开登记" | "assumed" | "simulated" | "缺失";
  status: string;
}

/** Go `sat batch-compare --format json` 的一行。格子是已发表原文或 missing。 */
export interface BatchCompareRow {
  index: number;
  label: string;
  scheme_id: string;
  scheme_name: string;
  source_sha256: string;
  frozen_identity: string;
  altitude_m: string;
  ltan_hours: string;
  illumination_sunlit_fraction: string;
  eclipse_duration_s: string;
  array_generation_w: string;
  bus_load_w: string;
  power_margin_w: string;
  eclipse_verdict: string;
  body_temperature_envelope_low_k: string;
  body_temperature_envelope_high_k: string;
  array_temperature_envelope_low_k: string;
  array_temperature_envelope_high_k: string;
}

export interface BatchCompareHonesty {
  output_marking: string;
  scientific_status: string;
  sat_req_007: string;
  stage_f: string;
  note: string;
}

/** 预计算的多方案权衡汇总。浏览器只呈现，不重算。 */
export interface BatchCompareReport {
  headline: string;
  model_id: string;
  scientific_status: string;
  output_marking: string;
  node_kind: string;
  scheme_count: number;
  rows: BatchCompareRow[];
  honesty: BatchCompareHonesty;
  notes: string[];
}

/** Go `sat sweep --format json` 的一个采样点。格子是已发表原文或 missing。 */
export interface SweepPoint {
  index: number;
  param_value: string;
  frozen_identity: string;
  illumination_sunlit_fraction: string;
  eclipse_duration_s: string;
  array_generation_w: string;
  bus_load_w: string;
  power_margin_w: string;
  temp_min_c: string;
  temp_max_c: string;
  body_temperature_envelope_low_k: string;
  body_temperature_envelope_high_k: string;
  array_temperature_envelope_low_k: string;
  array_temperature_envelope_high_k: string;
  eclipse_energy_verdict: string;
}

export interface SweepHonesty {
  output_marking: string;
  scientific_status: string;
  sat_req_007: string;
  stage_f: string;
  note: string;
}

/** Go `sat sweep-grid --format json` 的一个网格点。格子是已发表原文或 missing。 */
export interface SweepGridPoint {
  index: number;
  x_index: number;
  y_index: number;
  x_value: string;
  y_value: string;
  frozen_identity: string;
  illumination_sunlit_fraction: string;
  eclipse_duration_s: string;
  array_generation_w: string;
  bus_load_w: string;
  power_margin_w: string;
  temp_min_c: string;
  temp_max_c: string;
  body_temperature_envelope_low_k: string;
  body_temperature_envelope_high_k: string;
  array_temperature_envelope_low_k: string;
  array_temperature_envelope_high_k: string;
  eclipse_energy_verdict: string;
}

/** 预计算的二维权衡网格。浏览器只呈现，不重算。 */
export interface SweepGridReport {
  headline: string;
  model_id: string;
  scientific_status: string;
  output_marking: string;
  node_kind: string;
  baseline_name: string;
  baseline_id: string;
  baseline_frozen_identity: string;
  baseline_source_sha256: string;
  x_param: string;
  x_min: string;
  x_max: string;
  x_steps: number;
  y_param: string;
  y_min: string;
  y_max: string;
  y_steps: number;
  point_count: number;
  x_values: string[];
  y_values: string[];
  points: SweepGridPoint[];
  honesty: SweepHonesty;
  notes: string[];
}

/** 预计算的一维扫频报告。浏览器只呈现，不重算。 */
export interface SweepReport {
  headline: string;
  model_id: string;
  scientific_status: string;
  output_marking: string;
  node_kind: string;
  baseline_name: string;
  baseline_id: string;
  baseline_frozen_identity: string;
  baseline_source_sha256: string;
  param: string;
  from: string;
  to: string;
  step: string;
  point_count: number;
  points: SweepPoint[];
  honesty: SweepHonesty;
  notes: string[];
}

export interface GltfMeta {
  scientificStatus: string;
  outputMarking: string;
  geometryAuthority: string;
  schemeId: string;
  frozenIdentity: string;
  units: string;
  bodyFrame: string;
  axisMap: string;
  colorNote: string;
  modelId: string;
  nodeNames: string[];
  materialNames: string[];
}
