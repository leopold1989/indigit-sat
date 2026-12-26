/** 发射约束摘要必须带上的诚实边界。仿真不得写成测量。 */
export const LAUNCH_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 质量、包络与入轨假定的范围。不是火箭飞行，也不是运载选型。 */
export const LAUNCH_EXPORT_SCOPE_NOTE =
  "质量、包络与入轨假定不进入能量账，也不是授权单因素。这不是火箭飞行，也不是运载选型。";

export const LAUNCH_EXPORT_MARKDOWN_FILENAME = "indigit-sat-launch-constraint.md";
export const LAUNCH_EXPORT_CSV_FILENAME = "indigit-sat-launch-constraint.csv";
export const LAUNCH_EXPORT_MISSING = "missing";

export const LAUNCH_EXPORT_CSV_HEADER = [
  "record_type",
  "scheme_id",
  "frozen_identity",
  "source_sha256",
  "mass_kg",
  "mass_unit",
  "mass_source",
  "envelope_x_m",
  "envelope_y_m",
  "envelope_z_m",
  "envelope_unit",
  "envelope_source",
  "injection_altitude_m",
  "injection_altitude_unit",
  "injection_altitude_source",
  "injection_ltan_h",
  "injection_ltan_unit",
  "injection_node_kind",
  "injection_ltan_source",
  "scheme_altitude_m",
  "scheme_altitude_unit",
  "scheme_ltan_h",
  "scheme_ltan_unit",
  "scheme_node_kind",
  "altitude_agreement",
  "ltan_agreement",
  "injection_consistency",
  "disagreement",
  "orbit_inputs",
  "energy_ledger",
  "authorized_factors",
  "mass_properties",
  "role",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

export const LAUNCH_REPORT_FIELDS = [
  ["scheme_id", "schemeId"],
  ["frozen_identity", "frozenIdentity"],
  ["source_sha256", "sourceSha256"],
  ["mass_kg", "massKg"],
  ["mass_unit", "massUnit"],
  ["mass_source", "massSource"],
  ["envelope_x_m", "envelopeXM"],
  ["envelope_y_m", "envelopeYM"],
  ["envelope_z_m", "envelopeZM"],
  ["envelope_unit", "envelopeUnit"],
  ["envelope_source", "envelopeSource"],
  ["injection_altitude_m", "injectionAltitudeM"],
  ["injection_altitude_unit", "injectionAltitudeUnit"],
  ["injection_altitude_source", "injectionAltitudeSource"],
  ["injection_ltan_h", "injectionLtanH"],
  ["injection_ltan_unit", "injectionLtanUnit"],
  ["injection_node_kind", "injectionNodeKind"],
  ["injection_ltan_source", "injectionLtanSource"],
  ["scheme_altitude_m", "schemeAltitudeM"],
  ["scheme_altitude_unit", "schemeAltitudeUnit"],
  ["scheme_ltan_h", "schemeLtanH"],
  ["scheme_ltan_unit", "schemeLtanUnit"],
  ["scheme_node_kind", "schemeNodeKind"],
  ["altitude_agreement", "altitudeAgreement"],
  ["ltan_agreement", "ltanAgreement"],
  ["injection_consistency", "consistency"],
  ["disagreement", "disagreement"],
  ["orbit_inputs", "orbitInputs"],
  ["energy_ledger", "energyLedger"],
  ["authorized_factors", "authorizedFactors"],
  ["mass_properties", "massProperties"],
  ["role", "role"],
  ["output_marking", "outputMarking"],
  ["scientific_status", "scientificStatus"],
] as const;