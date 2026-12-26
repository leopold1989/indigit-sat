import type { FactorKey } from "../partition.ts";

/**
 * 已发表单因素夹具里的 `single_factor` 路径。
 * 只抄对照原文已经写下的字段，不另造参数名。
 */
export const PUBLISHED_FACTOR_PATHS = {
  altitude: "orbit.altitude_m.value",
  ltan: "orbit.nodal_local_time_h.value",
  attitude: "assumptions.attitude_mode.mode",
  array_pointing: "assumptions.array_pointing.mode",
  battery_capacity: "assumptions.battery.energy_capacity_j.value",
  battery_usable_fraction: "assumptions.battery.usable_fraction.value",
  battery_charge_discharge_efficiency: "assumptions.battery.charge_discharge_efficiency.value",
  radiator_area: "radiators[0].width_m",
  array_area: "solar_arrays.width_m",
  array_cell_efficiency: "solar_arrays.cell_efficiency",
  array_efficiency_temperature_coeff: "solar_arrays.efficiency_temperature_coeff_per_k",
  array_packing_factor: "solar_arrays.packing_factor",
  iam: "assumptions.iam_b0",
  eol: "assumptions.eol_degradation",
  line_loss: "assumptions.line_loss_fraction",
  design_margin: "assumptions.design_margin_fraction",
  array_solar_absorptance: "solar_arrays.solar_absorptance",
  array_substrate_solar_absorptance: "solar_arrays.substrate_solar_absorptance",
  eclipse_load: "assumptions.eclipse_load_w.value",
  radiator_emissivity: "radiators[0].ir_emissivity",
  radiator_solar_absorptance: "radiators[0].solar_absorptance",
  albedo: "assumptions.albedo.value",
  earth_ir: "assumptions.earth_ir_w_m2.value",
  sunlit_load: "assumptions.sunlit_load_w.value",
  solar_declination: "assumptions.solar_declination_rad.value",
  array_ir_emissivity: "solar_arrays.ir_emissivity",
  body_solar_absorptance: "body.faces.solar_absorptance",
  body_ir_emissivity: "body.faces.ir_emissivity",
  body_radiator_conductance: "assumptions.body_radiator_conductance_w_per_k",
  array_body_conductance: "assumptions.array_body_conductance_w_per_k",
} as const satisfies Record<FactorKey, string>;

/**
 * 夹具对照表已经发表该改动参数单位时才写下单位。
 * 对照表没有单独列出该参数时保持 missing，不从合同另补单位。
 */
export const PUBLISHED_FACTOR_UNITS: Partial<Record<FactorKey, string>> = {
  altitude: "m",
  ltan: "h",
  battery_capacity: "J",
  battery_usable_fraction: "1",
  battery_charge_discharge_efficiency: "1",
  eclipse_load: "W",
  sunlit_load: "W",
};

export function publishedFactorPath(key: FactorKey): string {
  return PUBLISHED_FACTOR_PATHS[key];
}

export function publishedFactorUnit(key: FactorKey): string {
  return PUBLISHED_FACTOR_UNITS[key] ?? "missing";
}