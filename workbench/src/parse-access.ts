import { isRecord } from "./json.ts";
import { array, bool, expect, num, record, text, vec3 } from "./parse-access-nodes.ts";
import { arcPoint, assumedInput, beat, sample } from "./parse-access-nodes.ts";
import {
  FRAME_AXIS_MAP,
  GLTF_AXIS_MAP,
  type AccessDocument,
} from "./parse-access-types.ts";

export {
  FRAME_AXIS_MAP,
  GLTF_AXIS_MAP,
  type AccessBeat,
  type AccessDocument,
  type AccessSample,
  type AssumedInput,
  type Triple,
} from "./parse-access-types.ts";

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