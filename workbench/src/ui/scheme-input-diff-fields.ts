import { isRecord } from "../json.ts";

export interface FieldSpec {
  key: string;
  name: string;
  path: readonly (string | number)[];
  unitPath?: readonly (string | number)[];
}

export const STATIC_FIELDS: readonly FieldSpec[] = [
  { key: "orbit.altitude_m", name: "轨道高度", path: ["orbit", "altitude_m", "value"], unitPath: ["orbit", "altitude_m", "unit"] },
  { key: "orbit.nodal_local_time_h", name: "升交点地方时 LTAN", path: ["orbit", "nodal_local_time_h", "value"], unitPath: ["orbit", "nodal_local_time_h", "unit"] },
  { key: "orbit.nodal_local_time_h.node_kind", name: "节点地方时种类", path: ["orbit", "nodal_local_time_h", "node_kind"] },
  { key: "assumptions.attitude", name: "本体坐标", path: ["assumptions", "attitude"] },
  { key: "assumptions.attitude_mode.mode", name: "姿态模式", path: ["assumptions", "attitude_mode", "mode"] },
  { key: "assumptions.array_pointing.mode", name: "帆板指向", path: ["assumptions", "array_pointing", "mode"] },
  { key: "assumptions.earth_radius_m", name: "地球半径", path: ["assumptions", "earth_radius_m", "value"], unitPath: ["assumptions", "earth_radius_m", "unit"] },
  { key: "assumptions.mu_m3_s2", name: "引力参数", path: ["assumptions", "mu_m3_s2", "value"], unitPath: ["assumptions", "mu_m3_s2", "unit"] },
  { key: "assumptions.j2", name: "J2", path: ["assumptions", "j2", "value"], unitPath: ["assumptions", "j2", "unit"] },
  { key: "assumptions.sun_sync_period_s", name: "太阳同步周期", path: ["assumptions", "sun_sync_period_s", "value"], unitPath: ["assumptions", "sun_sync_period_s", "unit"] },
  { key: "assumptions.solar_constant_w_m2", name: "太阳常数", path: ["assumptions", "solar_constant_w_m2", "value"], unitPath: ["assumptions", "solar_constant_w_m2", "unit"] },
  { key: "assumptions.solar_declination_rad", name: "太阳赤纬", path: ["assumptions", "solar_declination_rad", "value"], unitPath: ["assumptions", "solar_declination_rad", "unit"] },
  { key: "assumptions.albedo", name: "地球反照率", path: ["assumptions", "albedo", "value"], unitPath: ["assumptions", "albedo", "unit"] },
  { key: "assumptions.earth_ir_w_m2", name: "地球红外", path: ["assumptions", "earth_ir_w_m2", "value"], unitPath: ["assumptions", "earth_ir_w_m2", "unit"] },
  { key: "assumptions.sunlit_load_w", name: "日照负载", path: ["assumptions", "sunlit_load_w", "value"], unitPath: ["assumptions", "sunlit_load_w", "unit"] },
  { key: "assumptions.eclipse_load_w", name: "地影负载", path: ["assumptions", "eclipse_load_w", "value"], unitPath: ["assumptions", "eclipse_load_w", "unit"] },
  { key: "assumptions.battery.energy_capacity_j", name: "蓄电池容量", path: ["assumptions", "battery", "energy_capacity_j", "value"], unitPath: ["assumptions", "battery", "energy_capacity_j", "unit"] },
  { key: "assumptions.battery.usable_fraction", name: "蓄电池可用比例", path: ["assumptions", "battery", "usable_fraction", "value"], unitPath: ["assumptions", "battery", "usable_fraction", "unit"] },
  { key: "assumptions.battery.charge_discharge_efficiency", name: "蓄电池充放电效率", path: ["assumptions", "battery", "charge_discharge_efficiency", "value"], unitPath: ["assumptions", "battery", "charge_discharge_efficiency", "unit"] },
  { key: "assumptions.iam_b0", name: "入射角修正系数", path: ["assumptions", "iam_b0"] },
  { key: "assumptions.eol_degradation", name: "寿命末期退化分数", path: ["assumptions", "eol_degradation"] },
  { key: "assumptions.line_loss_fraction", name: "线损分数", path: ["assumptions", "line_loss_fraction"] },
  { key: "assumptions.design_margin_fraction", name: "设计裕度分数", path: ["assumptions", "design_margin_fraction"] },
  { key: "assumptions.body_radiator_conductance_w_per_k", name: "本体到散热面导热", path: ["assumptions", "body_radiator_conductance_w_per_k"] },
  { key: "assumptions.array_body_conductance_w_per_k", name: "帆板到本体导热", path: ["assumptions", "array_body_conductance_w_per_k"] },
  { key: "body.size_m.x", name: "本体尺寸 X", path: ["body", "size_m", "x"], unitPath: ["body", "size_m", "unit"] },
  { key: "body.size_m.y", name: "本体尺寸 Y", path: ["body", "size_m", "y"], unitPath: ["body", "size_m", "unit"] },
  { key: "body.size_m.z", name: "本体尺寸 Z", path: ["body", "size_m", "z"], unitPath: ["body", "size_m", "unit"] },
];

export function arrayFields(schemeA: unknown, schemeB: unknown): FieldSpec[] {
  const fields: FieldSpec[] = [];
  const faceCount = Math.max(arrayLength(schemeA, ["body", "faces"]), arrayLength(schemeB, ["body", "faces"]));
  for (let i = 0; i < faceCount; i += 1) {
    const prefix = `body.faces[${String(i)}]`;
    fields.push(
      { key: `${prefix}.name`, name: `本体面 ${String(i)} 名称`, path: ["body", "faces", i, "name"] },
      { key: `${prefix}.solar_absorptance`, name: `本体面 ${String(i)} 太阳吸收率`, path: ["body", "faces", i, "solar_absorptance"] },
      { key: `${prefix}.ir_emissivity`, name: `本体面 ${String(i)} 红外发射率`, path: ["body", "faces", i, "ir_emissivity"] },
      { key: `${prefix}.thermal_role`, name: `本体面 ${String(i)} 热角色`, path: ["body", "faces", i, "thermal_role"] },
    );
  }
  const arrayCount = Math.max(arrayLength(schemeA, ["solar_arrays"]), arrayLength(schemeB, ["solar_arrays"]));
  for (let i = 0; i < arrayCount; i += 1) {
    const prefix = `solar_arrays[${String(i)}]`;
    const unitPath = ["solar_arrays", i, "length_unit"] as const;
    fields.push(
      { key: `${prefix}.name`, name: `帆板 ${String(i)} 名称`, path: ["solar_arrays", i, "name"] },
      { key: `${prefix}.width_m`, name: `帆板 ${String(i)} 宽度`, path: ["solar_arrays", i, "width_m"], unitPath },
      { key: `${prefix}.height_m`, name: `帆板 ${String(i)} 高度`, path: ["solar_arrays", i, "height_m"], unitPath },
      { key: `${prefix}.thickness_m`, name: `帆板 ${String(i)} 厚度`, path: ["solar_arrays", i, "thickness_m"], unitPath },
      { key: `${prefix}.cell_efficiency`, name: `帆板 ${String(i)} 电池效率`, path: ["solar_arrays", i, "cell_efficiency"] },
      { key: `${prefix}.packing_factor`, name: `帆板 ${String(i)} 装填因子`, path: ["solar_arrays", i, "packing_factor"] },
      { key: `${prefix}.solar_absorptance`, name: `帆板 ${String(i)} 太阳吸收率`, path: ["solar_arrays", i, "solar_absorptance"] },
      { key: `${prefix}.ir_emissivity`, name: `帆板 ${String(i)} 红外发射率`, path: ["solar_arrays", i, "ir_emissivity"] },
      { key: `${prefix}.substrate_solar_absorptance`, name: `帆板 ${String(i)} 基板太阳吸收率`, path: ["solar_arrays", i, "substrate_solar_absorptance"] },
      { key: `${prefix}.efficiency_temperature_coeff_per_k`, name: `帆板 ${String(i)} 效率温度系数`, path: ["solar_arrays", i, "efficiency_temperature_coeff_per_k"] },
    );
  }
  const radiatorCount = Math.max(arrayLength(schemeA, ["radiators"]), arrayLength(schemeB, ["radiators"]));
  for (let i = 0; i < radiatorCount; i += 1) {
    const prefix = `radiators[${String(i)}]`;
    const unitPath = ["radiators", i, "length_unit"] as const;
    fields.push(
      { key: `${prefix}.name`, name: `散热面 ${String(i)} 名称`, path: ["radiators", i, "name"] },
      { key: `${prefix}.width_m`, name: `散热面 ${String(i)} 宽度`, path: ["radiators", i, "width_m"], unitPath },
      { key: `${prefix}.height_m`, name: `散热面 ${String(i)} 高度`, path: ["radiators", i, "height_m"], unitPath },
      { key: `${prefix}.thickness_m`, name: `散热面 ${String(i)} 厚度`, path: ["radiators", i, "thickness_m"], unitPath },
      { key: `${prefix}.solar_absorptance`, name: `散热面 ${String(i)} 太阳吸收率`, path: ["radiators", i, "solar_absorptance"] },
      { key: `${prefix}.ir_emissivity`, name: `散热面 ${String(i)} 红外发射率`, path: ["radiators", i, "ir_emissivity"] },
    );
  }
  return fields;
}

export function readPath(root: unknown, path: readonly (string | number)[]): unknown {
  let current: unknown = root;
  for (const step of path) {
    if (typeof step === "number") {
      if (!Array.isArray(current) || step < 0 || step >= current.length) return undefined;
      current = current[step];
      continue;
    }
    if (!isRecord(current) || !(step in current)) return undefined;
    current = current[step];
  }
  return current;
}

export function arrayLength(scheme: unknown, path: readonly string[]): number {
  const value = readPath(scheme, path);
  return Array.isArray(value) ? value.length : 0;
}

