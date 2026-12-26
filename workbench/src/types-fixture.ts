import type { ParsedCompare } from "./types-compare.ts";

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