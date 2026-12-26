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