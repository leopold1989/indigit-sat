import { isRecord } from "./json.ts";
import type { AccessBeat, AccessSample, AssumedInput, Triple } from "./parse-access-types.ts";

export function record(obj: Record<string, unknown>, key: string): Record<string, unknown> {
  const value = obj[key];
  if (!isRecord(value)) throw new Error(`缺少 ${key}`);
  return value;
}

export function array(obj: Record<string, unknown>, key: string): unknown[] {
  const value = obj[key];
  if (!Array.isArray(value)) throw new Error(`缺少 ${key}`);
  return value;
}

export function text(obj: Record<string, unknown>, key: string): string {
  const value = obj[key];
  if (typeof value !== "string" || value.length === 0) throw new Error(`缺少 ${key}`);
  return value;
}

export function num(obj: Record<string, unknown>, key: string): number {
  const value = obj[key];
  if (typeof value !== "number" || !Number.isFinite(value)) throw new Error(`缺少 ${key}`);
  return value;
}

export function bool(obj: Record<string, unknown>, key: string): boolean {
  const value = obj[key];
  if (typeof value !== "boolean") throw new Error(`缺少 ${key}`);
  return value;
}

export function vec3(value: unknown, key: string): Triple {
  if (!Array.isArray(value) || value.length !== 3) throw new Error(`${key} 不是三维向量`);
  const x = value[0];
  const y = value[1];
  const z = value[2];
  if (typeof x !== "number" || typeof y !== "number" || typeof z !== "number") throw new Error(`${key} 不是三维向量`);
  if (!Number.isFinite(x) || !Number.isFinite(y) || !Number.isFinite(z)) throw new Error(`${key} 不是有限向量`);
  return [x, y, z];
}

export function expect(condition: boolean, message: string): void {
  if (!condition) throw new Error(message);
}

export function sample(value: unknown, index: number): AccessSample {
  if (!isRecord(value)) throw new Error(`样本 ${String(index)} 无效`);
  expect(text(value, "power_marking") === "simulated", `样本 ${String(index)} 的功率不是 simulated`);
  expect(bool(value, "not_orbit_average_ledger") === true, `样本 ${String(index)} 被写成了轨道平均账本`);
  const footprint = array(value, "footprint_f_m").map((point, pointIndex) => vec3(point, `footprint ${String(pointIndex)}`));
  return {
    time_s: num(value, "time_s"),
    psi_rad: num(value, "psi_rad"),
    phase: text(value, "phase"),
    phase_label: text(value, "phase_label"),
    satellite_in_eclipse: bool(value, "satellite_in_eclipse"),
    position_f_m: vec3(value.position_f_m, "position"),
    body_x_f: vec3(value.body_x_f, "body_x"),
    body_y_f: vec3(value.body_y_f, "body_y"),
    body_z_f: vec3(value.body_z_f, "body_z"),
    gimbal_along_rad: num(value, "gimbal_along_rad"),
    gimbal_cross_rad: num(value, "gimbal_cross_rad"),
    gimbal_saturated: bool(value, "gimbal_saturated"),
    body_slew_rad: num(value, "body_slew_rad"),
    body_boresight_separation_rad: num(value, "body_boresight_separation_rad"),
    boresight_f: vec3(value.boresight_f, "boresight"),
    boresight_off_nadir_rad: num(value, "boresight_off_nadir_rad"),
    intersection_present: bool(value, "intersection_present"),
    intersection_f_m: vec3(value.intersection_f_m, "intersection"),
    footprint_present: bool(value, "footprint_present"),
    footprint_f_m: footprint,
    draw_boresight: bool(value, "draw_boresight"),
    draw_footprint: bool(value, "draw_footprint"),
    sample_generation_w: num(value, "sample_generation_w"),
    cruise_generation_w: num(value, "cruise_generation_w"),
    generation_change_w: num(value, "generation_change_w"),
    interval_load_name: text(value, "interval_load_name"),
    interval_load_w: num(value, "interval_load_w"),
    sample_power_margin_w: num(value, "sample_power_margin_w"),
    cruise_power_margin_w: num(value, "cruise_power_margin_w"),
    power_margin_change_w: num(value, "power_margin_change_w"),
    power_marking: text(value, "power_marking"),
    not_orbit_average_ledger: true,
  };
}

export function beat(value: unknown, index: number): AccessBeat {
  if (!isRecord(value)) throw new Error(`拍 ${String(index)} 无效`);
  return {
    id: text(value, "id"),
    label: text(value, "label"),
    orbit_t0_s: num(value, "orbit_t0_s"),
    orbit_t1_s: num(value, "orbit_t1_s"),
    display_s: num(value, "display_s"),
    viewpoint: text(value, "viewpoint"),
    show_satellite: bool(value, "show_satellite"),
    show_schematic: bool(value, "show_schematic"),
  };
}

export function assumedInput(value: unknown, index: number): AssumedInput {
  if (!isRecord(value)) throw new Error(`假定输入 ${String(index)} 无效`);
  expect(text(value, "source") === "assumed", `${text(value, "name")} 的来源不是 assumed`);
  return {
    name: text(value, "name"),
    value: num(value, "value"),
    unit: text(value, "unit"),
    source: text(value, "source"),
    note: text(value, "note"),
  };
}

export function arcPoint(value: unknown, index: number): { psi_rad: number; position_f_m: Triple; in_eclipse: boolean } {
  if (!isRecord(value)) throw new Error(`弧点 ${String(index)} 无效`);
  return {
    psi_rad: num(value, "psi_rad"),
    position_f_m: vec3(value.position_f_m, "arc"),
    in_eclipse: bool(value, "in_eclipse"),
  };
}