import type { CaseKey, FactorKey } from "./audit-keys.ts";

/** 已发表夹具文件名。蓄电池和散热面积沿用现有文件名，不另起一份。 */
export const FACTOR_EXPORT_FILES = {
  altitude: "compare-altitude.txt",
  ltan: "compare-ltan.txt",
  attitude: "compare-attitude.txt",
  array_pointing: "compare-array-pointing.txt",
  battery_capacity: "compare-battery.txt",
  battery_usable_fraction: "compare-battery-usable-fraction.txt",
  battery_charge_discharge_efficiency: "compare-battery-charge-discharge-efficiency.txt",
  radiator_area: "compare-radiator.txt",
  array_area: "compare-array-area.txt",
  array_cell_efficiency: "compare-array-cell-efficiency.txt",
  array_efficiency_temperature_coeff: "compare-array-efficiency-temperature-coeff.txt",
  array_packing_factor: "compare-array-packing-factor.txt",
  iam: "compare-iam.txt",
  eol: "compare-eol.txt",
  line_loss: "compare-line-loss.txt",
  design_margin: "compare-design-margin.txt",
  array_solar_absorptance: "compare-array-solar-absorptance.txt",
  array_substrate_solar_absorptance: "compare-array-substrate-solar-absorptance.txt",
  eclipse_load: "compare-eclipse-load.txt",
  radiator_emissivity: "compare-radiator-emissivity.txt",
  radiator_solar_absorptance: "compare-radiator-solar-absorptance.txt",
  albedo: "compare-albedo.txt",
  earth_ir: "compare-earth-ir.txt",
  sunlit_load: "compare-sunlit-load.txt",
  solar_declination: "compare-solar-declination.txt",
  array_ir_emissivity: "compare-array-ir-emissivity.txt",
  body_solar_absorptance: "compare-body-solar-absorptance.txt",
  body_ir_emissivity: "compare-body-ir-emissivity.txt",
  body_radiator_conductance: "compare-body-radiator-conductance.txt",
  array_body_conductance: "compare-array-body-conductance.txt",
} as const satisfies Record<FactorKey, string>;

export const CASE_EXPORT_FILES = {
  hottest: "case-hottest.txt",
  coldest: "case-coldest.txt",
  unpowered: "case-unpowered.txt",
} as const satisfies Record<CaseKey, string>;

export const COMPARE_EXPORT_FILE = "compare.txt";
export const ACCESS_EXPORT_FILE = "imaging-access.json";
export const REFERENCE_EXPORT_FILE = "reference-eclipse.txt";
export const LAUNCH_EXPORT_FILE = "launch-constraint.txt";
export const COVERAGE_EXPORT_FILE = "coverage.txt";
export const CONDUCTANCE_NETWORK_EXPORT_FILE = "compare-conductance-network.txt";
export const ISL_EXPORT_FILE = "isl.txt";
export const VALIDATION_EXPORT_FILE = "validation-record.txt";

/** 第一行任务卡片和五拍播放都导出同一份已加载的成像 JSON。 */
export const ACCESS_EXPORT_IDS = ["access", "access-region", "access-pass", "access-bus"] as const;