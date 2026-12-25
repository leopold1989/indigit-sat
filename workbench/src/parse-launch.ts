/**
 * 只拆 `sat launch-constraint` 已经印出的键值。
 * 不比较高度，不重算入轨，也不把字符串再解析成浮点数。
 */
export interface LaunchReport {
  schemeId: string;
  frozenIdentity: string;
  sourceSha256: string;
  role: string;
  massKg: string;
  massUnit: string;
  massSource: string;
  envelopeXM: string;
  envelopeYM: string;
  envelopeZM: string;
  envelopeUnit: string;
  envelopeSource: string;
  injectionAltitudeM: string;
  injectionAltitudeUnit: string;
  injectionAltitudeSource: string;
  injectionLtanH: string;
  injectionLtanUnit: string;
  injectionNodeKind: string;
  injectionLtanSource: string;
  schemeAltitudeM: string;
  schemeAltitudeUnit: string;
  schemeLtanH: string;
  schemeLtanUnit: string;
  schemeNodeKind: string;
  altitudeAgreement: string;
  ltanAgreement: string;
  consistency: string;
  disagreement: string;
  orbitInputs: string;
  energyLedger: string;
  authorizedFactors: string;
  massProperties: string;
  scientificStatus: string;
  outputMarking: string;
}

const HEADER = "indigit-sat launch-constraint";

export function parseLaunchReports(text: string): LaunchReport[] {
  const parts = text.split(HEADER);
  const reports: LaunchReport[] = [];
  for (const part of parts.slice(1)) {
    reports.push(reportFromBlock(part));
  }
  if (reports.length === 0) {
    throw new Error("发射约束原文没有命令输出");
  }
  return reports;
}

function reportFromBlock(block: string): LaunchReport {
  const fields: Record<string, string> = {};
  for (const line of block.split("\n")) {
    const cut = line.indexOf(": ");
    if (cut <= 0) continue;
    const key = line.slice(0, cut);
    if (fields[key] === undefined) fields[key] = line.slice(cut + 2);
  }
  const read = (key: string): string => fields[key] ?? "";
  return {
    schemeId: read("scheme_id"),
    frozenIdentity: read("frozen_identity"),
    sourceSha256: read("source_sha256"),
    role: read("role"),
    massKg: read("mass_kg"),
    massUnit: read("mass_unit"),
    massSource: read("mass_source"),
    envelopeXM: read("envelope_x_m"),
    envelopeYM: read("envelope_y_m"),
    envelopeZM: read("envelope_z_m"),
    envelopeUnit: read("envelope_unit"),
    envelopeSource: read("envelope_source"),
    injectionAltitudeM: read("injection_altitude_m"),
    injectionAltitudeUnit: read("injection_altitude_unit"),
    injectionAltitudeSource: read("injection_altitude_source"),
    injectionLtanH: read("injection_ltan_h"),
    injectionLtanUnit: read("injection_ltan_unit"),
    injectionNodeKind: read("injection_node_kind"),
    injectionLtanSource: read("injection_ltan_source"),
    schemeAltitudeM: read("scheme_altitude_m"),
    schemeAltitudeUnit: read("scheme_altitude_unit"),
    schemeLtanH: read("scheme_ltan_h"),
    schemeLtanUnit: read("scheme_ltan_unit"),
    schemeNodeKind: read("scheme_node_kind"),
    altitudeAgreement: read("altitude_agreement"),
    ltanAgreement: read("ltan_agreement"),
    consistency: read("injection_consistency"),
    disagreement: read("disagreement"),
    orbitInputs: read("orbit_inputs"),
    energyLedger: read("energy_ledger"),
    authorizedFactors: read("authorized_factors"),
    massProperties: read("mass_properties"),
    scientificStatus: read("scientific_status"),
    outputMarking: read("output_marking"),
  };
}

/** 只翻译命令行已经印出的 consistent 或 inconsistent，不根据高度重判。 */
export function consistencyLabel(word: string): string {
  if (word === "consistent") return "一致 · consistent";
  if (word === "inconsistent") return "不一致 · inconsistent";
  if (word === "") return "缺失";
  return word;
}

/** 只翻译命令行已经印出的 match 或 differ。 */
export function agreementLabel(word: string): string {
  if (word === "match") return "相同 · match";
  if (word === "differ") return "不同 · differ";
  if (word === "") return "缺失";
  return word;
}

/** 只翻译命令行已经印出的不一致项，不从两个高度推导。 */
export function disagreementLabel(word: string): string {
  if (word === "none") return "无 · none";
  if (word === "altitude_m") return "高度 · altitude_m";
  if (word === "ltan") return "升交点地方时 LTAN · ltan";
  if (word === "altitude_m,ltan") return "高度与升交点地方时 LTAN · altitude_m,ltan";
  if (word === "") return "缺失";
  return word;
}

/** 只翻译命令行已经印出的标记词。 */
export function publishedMark(word: string): string {
  if (word === "") return "缺失";
  if (word === "missing") return "缺失 · missing";
  if (word === "not_entered") return "不进入能量账 · not_entered";
  if (word === "not_rewritten") return "不改写方案轨道 · not_rewritten";
  if (word === "not_added") return "不新增授权因素 · not_added";
  if (word === "assumed") return "假定 · assumed";
  if (word === "simulated") return "仿真 · simulated";
  if (word === "unverified") return "未验证 · unverified";
  if (word === "ltan") return "升交点地方时 LTAN";
  return word;
}
