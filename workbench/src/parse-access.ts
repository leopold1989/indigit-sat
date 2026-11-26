import { isRecord } from "./json.ts";

export const FRAME_AXIS_MAP = "three_xyz = (frame_f_x, frame_f_z, -frame_f_y)";
export const GLTF_AXIS_MAP = "gltf_xyz = (body_x, -body_z, body_y)";

export type Triple = [number, number, number];

export interface AccessSample {
  time_s: number;
  psi_rad: number;
  phase: string;
  phase_label: string;
  satellite_in_eclipse: boolean;
  position_f_m: Triple;
  body_x_f: Triple;
  body_y_f: Triple;
  body_z_f: Triple;
  gimbal_along_rad: number;
  gimbal_cross_rad: number;
  gimbal_saturated: boolean;
  body_slew_rad: number;
  body_boresight_separation_rad: number;
  boresight_f: Triple;
  boresight_off_nadir_rad: number;
  intersection_present: boolean;
  intersection_f_m: Triple;
  footprint_present: boolean;
  footprint_f_m: Triple[];
  draw_boresight: boolean;
  draw_footprint: boolean;
  sample_generation_w: number;
  cruise_generation_w: number;
  generation_change_w: number;
  interval_load_name: string;
  interval_load_w: number;
  sample_power_margin_w: number;
  cruise_power_margin_w: number;
  power_margin_change_w: number;
  power_marking: string;
  not_orbit_average_ledger: boolean;
}

export interface AccessBeat {
  id: string;
  label: string;
  orbit_t0_s: number;
  orbit_t1_s: number;
  display_s: number;
  viewpoint: string;
  show_satellite: boolean;
  show_schematic: boolean;
}

export interface AssumedInput {
  name: string;
  value: number;
  unit: string;
  source: string;
  note: string;
}

export interface AccessDocument {
  schema: string;
  command: string;
  scientific_status: string;
  output_marking: string;
  scheme_id: string;
  access_id: string;
  frozen_identity: string;
  source_sha256: string;
  node_kind: string;
  applicability: string;
  frame_note: string;
  notes: string[];
  assumed: AssumedInput[];
  orbit: {
    semi_major_axis_m: number;
    earth_radius_m: number;
    period_s: number;
    beta_rad: number;
    eclipse_half_angle_rad: number;
    sun_direction_f: Triple;
    marking: string;
  };
  target: { position_f_m: Triple; source: string; marking: string };
  lighting: {
    sun_elevation_rad: number;
    verdict: string;
    label: string;
    geometry_reachable: boolean;
    lighting_poor: boolean;
  };
  summary: {
    off_nadir_rad: number;
    gimbal_along_rad: number;
    gimbal_cross_rad: number;
    body_slew_rad: number;
    body_boresight_separation_rad: number;
    sample_generation_w: number;
    cruise_generation_w: number;
    generation_change_w: number;
    sample_power_margin_w: number;
    cruise_power_margin_w: number;
    power_margin_change_w: number;
    marking: string;
    not_orbit_average_ledger: boolean;
  };
  display: {
    axis_map: string;
    gltf_axis_map: string;
    satellite_scale: number;
    satellite_scale_marking: string;
    body_axis_length_m: number;
    target_marker_radius_m: number;
    surface_line_lift_m: number;
    wide_camera_f_m: Triple;
    slew_camera_offset_f_m: Triple;
    sun_marker_f_m: Triple;
    note: string;
  };
  orbit_arc: { psi_rad: number; position_f_m: Triple; in_eclipse: boolean }[];
  samples: AccessSample[];
  beats: AccessBeat[];
  magnify: { camera_f_m: Triple[]; look_at_f_m: Triple; note: string; marking: string };
  schematic_map: { marking: string; note: string; lines: { points_f_m: Triple[] }[] };
  footprint_resolution: string;
  footprint_note: string;
}

const BEAT_IDS = ["wide", "slew", "settle", "magnify", "pullback"] as const;

export function parseAccessDocument(value: unknown): AccessDocument {
  if (!isRecord(value)) throw new Error("成像访问序列不是对象");
  const doc = value;
  expect(text(doc, "schema") === "indigit-sat.imaging-access-sequence/v0", "序列 schema 不对");
  expect(text(doc, "command") === "sat access", "序列不是 sat access");
  expect(text(doc, "scientific_status") === "unverified", "scientific_status 不是 unverified");
  expect(text(doc, "output_marking") === "simulated", "output_marking 不是 simulated");
  expect(text(doc, "node_kind") === "ltan", "node_kind 不是 ltan");
  expect(text(doc, "footprint_resolution") === "missing", "足迹分辨率不是 missing");
  const display = record(doc, "display");
  expect(text(display, "axis_map") === FRAME_AXIS_MAP, "帧 F 的显示置换不对");
  expect(text(display, "gltf_axis_map") === GLTF_AXIS_MAP, "glTF 轴置换不对");
  expect(text(display, "satellite_scale_marking") === "display_only", "卫星缩放没有标成 display_only");
  const lighting = record(doc, "lighting");
  expect(bool(lighting, "geometry_reachable") === true, "几何可达标记丢失");
  const schematic = record(doc, "schematic_map");
  expect(text(schematic, "marking") === "simulated", "示意格网不是 simulated");
  const summary = record(doc, "summary");
  expect(bool(summary, "not_orbit_average_ledger") === true, "样本功率被写成了轨道平均账本");
  expect(text(summary, "marking") === "simulated", "摘要不是 simulated");
  const assumed = array(doc, "assumed").map((item, index) => assumedInput(item, index));
  if (assumed.length === 0) throw new Error("缺少假定输入");
  const samples = array(doc, "samples").map((item, index) => sample(item, index));
  if (samples.length < 5) throw new Error("采样太少");
  for (let i = 1; i < samples.length; i += 1) {
    const prev = samples[i - 1];
    const next = samples[i];
    if (!prev || !next || next.time_s <= prev.time_s) throw new Error("采样时刻没有按时间排列");
  }
  const beats = array(doc, "beats").map((item, index) => beat(item, index));
  if (beats.length !== BEAT_IDS.length || beats.some((item, index) => item.id !== BEAT_IDS[index])) {
    throw new Error("播放不是远景、机动、稳住、放大、拉回这五拍");
  }
  const magnify = record(doc, "magnify");
  const magnifyPath = array(magnify, "camera_f_m").map((item, index) => vec3(item, `magnify ${String(index)}`));
  if (magnifyPath.length < 2) throw new Error("放大路径缺少相机点");
  const orbit = record(doc, "orbit");
  expect(text(orbit, "marking") === "simulated", "轨道几何不是 simulated");
  const arc = array(doc, "orbit_arc").map((item, index) => arcPoint(item, index));
  if (!arc.some((point) => point.in_eclipse) || !arc.some((point) => !point.in_eclipse)) {
    throw new Error("轨道弧应同时有日照和地影");
  }
  const target = record(doc, "target");
  expect(text(target, "source") === "assumed", "目标来源不是 assumed");
  expect(text(target, "marking") === "simulated", "目标几何不是 simulated");
  return {
    schema: text(doc, "schema"),
    command: text(doc, "command"),
    scientific_status: text(doc, "scientific_status"),
    output_marking: text(doc, "output_marking"),
    scheme_id: text(doc, "scheme_id"),
    access_id: text(doc, "access_id"),
    frozen_identity: text(doc, "frozen_identity"),
    source_sha256: text(doc, "source_sha256"),
    node_kind: text(doc, "node_kind"),
    applicability: text(doc, "applicability"),
    frame_note: text(doc, "frame_note"),
    notes: array(doc, "notes").map((item, index) => {
      if (typeof item !== "string" || item.length === 0) throw new Error(`注释 ${String(index)} 为空`);
      return item;
    }),
    assumed,
    orbit: {
      semi_major_axis_m: num(orbit, "semi_major_axis_m"),
      earth_radius_m: num(orbit, "earth_radius_m"),
      period_s: num(orbit, "period_s"),
      beta_rad: num(orbit, "beta_rad"),
      eclipse_half_angle_rad: num(orbit, "eclipse_half_angle_rad"),
      sun_direction_f: vec3(orbit.sun_direction_f, "sun_direction_f"),
      marking: text(orbit, "marking"),
    },
    target: {
      position_f_m: vec3(target.position_f_m, "target"),
      source: text(target, "source"),
      marking: text(target, "marking"),
    },
    lighting: {
      sun_elevation_rad: num(lighting, "sun_elevation_rad"),
      verdict: text(lighting, "verdict"),
      label: text(lighting, "label"),
      geometry_reachable: bool(lighting, "geometry_reachable"),
      lighting_poor: bool(lighting, "lighting_poor"),
    },
    summary: {
      off_nadir_rad: num(summary, "off_nadir_rad"),
      gimbal_along_rad: num(summary, "gimbal_along_rad"),
      gimbal_cross_rad: num(summary, "gimbal_cross_rad"),
      body_slew_rad: num(summary, "body_slew_rad"),
      body_boresight_separation_rad: num(summary, "body_boresight_separation_rad"),
      sample_generation_w: num(summary, "sample_generation_w"),
      cruise_generation_w: num(summary, "cruise_generation_w"),
      generation_change_w: num(summary, "generation_change_w"),
      sample_power_margin_w: num(summary, "sample_power_margin_w"),
      cruise_power_margin_w: num(summary, "cruise_power_margin_w"),
      power_margin_change_w: num(summary, "power_margin_change_w"),
      marking: text(summary, "marking"),
      not_orbit_average_ledger: bool(summary, "not_orbit_average_ledger"),
    },
    display: {
      axis_map: text(display, "axis_map"),
      gltf_axis_map: text(display, "gltf_axis_map"),
      satellite_scale: num(display, "satellite_scale"),
      satellite_scale_marking: text(display, "satellite_scale_marking"),
      body_axis_length_m: num(display, "body_axis_length_m"),
      target_marker_radius_m: num(display, "target_marker_radius_m"),
      surface_line_lift_m: num(display, "surface_line_lift_m"),
      wide_camera_f_m: vec3(display.wide_camera_f_m, "wide_camera"),
      slew_camera_offset_f_m: vec3(display.slew_camera_offset_f_m, "slew_camera"),
      sun_marker_f_m: vec3(display.sun_marker_f_m, "sun_marker"),
      note: text(display, "note"),
    },
    orbit_arc: arc,
    samples,
    beats,
    magnify: {
      camera_f_m: magnifyPath,
      look_at_f_m: vec3(magnify.look_at_f_m, "magnify look"),
      note: text(magnify, "note"),
      marking: text(magnify, "marking"),
    },
    schematic_map: {
      marking: text(schematic, "marking"),
      note: text(schematic, "note"),
      lines: array(schematic, "lines").map((item, index) => {
        if (!isRecord(item)) throw new Error(`格网 ${String(index)} 无效`);
        return { points_f_m: array(item, "points_f_m").map((point, pointIndex) => vec3(point, `grid ${String(pointIndex)}`)) };
      }),
    },
    footprint_resolution: text(doc, "footprint_resolution"),
    footprint_note: text(doc, "footprint_note"),
  };
}

function sample(value: unknown, index: number): AccessSample {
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

function beat(value: unknown, index: number): AccessBeat {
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

function assumedInput(value: unknown, index: number): AssumedInput {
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

function arcPoint(value: unknown, index: number): { psi_rad: number; position_f_m: Triple; in_eclipse: boolean } {
  if (!isRecord(value)) throw new Error(`弧点 ${String(index)} 无效`);
  return {
    psi_rad: num(value, "psi_rad"),
    position_f_m: vec3(value.position_f_m, "arc"),
    in_eclipse: bool(value, "in_eclipse"),
  };
}

function record(obj: Record<string, unknown>, key: string): Record<string, unknown> {
  const value = obj[key];
  if (!isRecord(value)) throw new Error(`缺少 ${key}`);
  return value;
}

function array(obj: Record<string, unknown>, key: string): unknown[] {
  const value = obj[key];
  if (!Array.isArray(value)) throw new Error(`缺少 ${key}`);
  return value;
}

function text(obj: Record<string, unknown>, key: string): string {
  const value = obj[key];
  if (typeof value !== "string" || value.length === 0) throw new Error(`缺少 ${key}`);
  return value;
}

function num(obj: Record<string, unknown>, key: string): number {
  const value = obj[key];
  if (typeof value !== "number" || !Number.isFinite(value)) throw new Error(`缺少 ${key}`);
  return value;
}

function bool(obj: Record<string, unknown>, key: string): boolean {
  const value = obj[key];
  if (typeof value !== "boolean") throw new Error(`缺少 ${key}`);
  return value;
}

function vec3(value: unknown, key: string): Triple {
  if (!Array.isArray(value) || value.length !== 3) throw new Error(`${key} 不是三维向量`);
  const x = value[0];
  const y = value[1];
  const z = value[2];
  if (typeof x !== "number" || typeof y !== "number" || typeof z !== "number") throw new Error(`${key} 不是三维向量`);
  if (!Number.isFinite(x) || !Number.isFinite(y) || !Number.isFinite(z)) throw new Error(`${key} 不是有限向量`);
  return [x, y, z];
}

function expect(condition: boolean, message: string): void {
  if (!condition) throw new Error(message);
}
