export const ACCESS_EXPORT_FIELD_ORBIT = [
  "semi_major_axis_m",
  "earth_radius_m",
  "period_s",
  "beta_rad",
  "eclipse_half_angle_rad",
  "sun_direction_f",
  "marking",
] as const;

export const ACCESS_EXPORT_FIELD_LIGHTING = [
  "sun_elevation_rad",
  "sun_elevation_marking",
  "poor_threshold_rad",
  "poor_threshold_source",
  "verdict",
  "label",
  "geometry_reachable",
  "lighting_poor",
] as const;

export const ACCESS_EXPORT_FIELD_SUMMARY = [
  "settle_time_s",
  "settle_psi_rad",
  "off_nadir_rad",
  "gimbal_along_rad",
  "gimbal_cross_rad",
  "body_slew_rad",
  "body_boresight_separation_rad",
  "sample_generation_w",
  "cruise_generation_w",
  "generation_change_w",
  "sample_power_margin_w",
  "cruise_power_margin_w",
  "power_margin_change_w",
  "marking",
  "not_orbit_average_ledger",
] as const;

export const ACCESS_EXPORT_FIELD_SAMPLE = [
  "time_s",
  "psi_rad",
  "phase",
  "phase_label",
  "satellite_in_eclipse",
  "boresight_off_nadir_rad",
  "gimbal_along_rad",
  "gimbal_cross_rad",
  "gimbal_saturated",
  "body_slew_rad",
  "body_boresight_separation_rad",
  "sample_generation_w",
  "cruise_generation_w",
  "generation_change_w",
  "interval_load_name",
  "interval_load_w",
  "sample_power_margin_w",
  "cruise_power_margin_w",
  "power_margin_change_w",
  "power_marking",
  "not_orbit_average_ledger",
] as const;

export const ACCESS_EXPORT_FIELD_BEAT = [
  "id",
  "label",
  "orbit_t0_s",
  "orbit_t1_s",
  "display_s",
  "viewpoint",
  "show_satellite",
  "show_schematic",
] as const;

