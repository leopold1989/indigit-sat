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