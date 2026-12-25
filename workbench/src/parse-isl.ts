/**
 * 只拆 `sat isl` 已经印出的键值。
 * 不重算距离，不判断地球遮挡，也不把字符串再解析成浮点数。
 */
export interface ISLCraft {
  schemeId: string;
  frozenIdentity: string;
  sourceSha256: string;
  altitudeM: string;
  altitudeUnit: string;
  altitudeSource: string;
  ltanH: string;
  ltanUnit: string;
  nodeKind: string;
  ltanSource: string;
  semiMajorAxisM: string;
  semiMajorAxisUnit: string;
  semiMajorAxisMarking: string;
  inclinationRad: string;
  inclinationUnit: string;
  inclinationMarking: string;
}

export interface ISLLink {
  fromSchemeId: string;
  toSchemeId: string;
  rangeM: string;
  rangeUnit: string;
  rangeMarking: string;
  earthOcculted: string;
  geometricLos: string;
  geometricLosMarking: string;
}

export interface ISLReport {
  role: string;
  scientificStatus: string;
  outputMarking: string;
  placeName: string;
  epoch: string;
  sample: string;
  psiRad: string;
  psiUnit: string;
  psiSource: string;
  spacecraftCount: string;
  linkCount: string;
  earthRadiusM: string;
  earthRadiusUnit: string;
  earthRadiusSource: string;
  solarDeclinationRad: string;
  solarDeclinationUnit: string;
  solarDeclinationSource: string;
  frame: string;
  catalog: string;
  nextPass: string;
  energyLedger: string;
  authorizedFactors: string;
  orbitInputs: string;
  craft: ISLCraft[];
  links: ISLLink[];
}

const CRAFT = "indigit-sat isl-spacecraft\n";
const LINK = "indigit-sat isl-link\n";

export function parseISLReport(text: string): ISLReport {
  if (!text.startsWith("indigit-sat isl\n")) {
    throw new Error("星间视线原文没有命令输出");
  }
  const linkParts = text.split(LINK);
  const headAndCraft = linkParts[0] ?? "";
  if (linkParts.length < 2) {
    throw new Error("星间视线原文没有链路");
  }
  const craftParts = headAndCraft.split(CRAFT);
  if (craftParts.length < 2) {
    throw new Error("星间视线原文没有方案轨道");
  }
  const header = fieldsOf(craftParts[0] ?? "");
  const read = (key: string): string => header[key] ?? "";
  return {
    role: read("role"),
    scientificStatus: read("scientific_status"),
    outputMarking: read("output_marking"),
    placeName: read("place_name"),
    epoch: read("epoch"),
    sample: read("sample"),
    psiRad: read("psi_rad"),
    psiUnit: read("psi_unit"),
    psiSource: read("psi_source"),
    spacecraftCount: read("spacecraft_count"),
    linkCount: read("link_count"),
    earthRadiusM: read("earth_radius_m"),
    earthRadiusUnit: read("earth_radius_unit"),
    earthRadiusSource: read("earth_radius_source"),
    solarDeclinationRad: read("solar_declination_rad"),
    solarDeclinationUnit: read("solar_declination_unit"),
    solarDeclinationSource: read("solar_declination_source"),
    frame: read("frame"),
    catalog: read("catalog"),
    nextPass: read("next_pass"),
    energyLedger: read("energy_ledger"),
    authorizedFactors: read("authorized_factors"),
    orbitInputs: read("orbit_inputs"),
    craft: craftParts.slice(1).map((part) => craftFromFields(fieldsOf(part))),
    links: linkParts.slice(1).map((part) => linkFromFields(fieldsOf(part))),
  };
}

function fieldsOf(block: string): Record<string, string> {
  const fields: Record<string, string> = {};
  for (const line of block.split("\n")) {
    const cut = line.indexOf(": ");
    if (cut <= 0) continue;
    const key = line.slice(0, cut);
    if (fields[key] === undefined) fields[key] = line.slice(cut + 2);
  }
  return fields;
}

function craftFromFields(fields: Record<string, string>): ISLCraft {
  const read = (key: string): string => fields[key] ?? "";
  return {
    schemeId: read("scheme_id"),
    frozenIdentity: read("frozen_identity"),
    sourceSha256: read("source_sha256"),
    altitudeM: read("altitude_m"),
    altitudeUnit: read("altitude_unit"),
    altitudeSource: read("altitude_source"),
    ltanH: read("ltan_h"),
    ltanUnit: read("ltan_unit"),
    nodeKind: read("node_kind"),
    ltanSource: read("ltan_source"),
    semiMajorAxisM: read("semi_major_axis_m"),
    semiMajorAxisUnit: read("semi_major_axis_unit"),
    semiMajorAxisMarking: read("semi_major_axis_marking"),
    inclinationRad: read("inclination_rad"),
    inclinationUnit: read("inclination_unit"),
    inclinationMarking: read("inclination_marking"),
  };
}

function linkFromFields(fields: Record<string, string>): ISLLink {
  const read = (key: string): string => fields[key] ?? "";
  return {
    fromSchemeId: read("from_scheme_id"),
    toSchemeId: read("to_scheme_id"),
    rangeM: read("range_m"),
    rangeUnit: read("range_unit"),
    rangeMarking: read("range_marking"),
    earthOcculted: read("earth_occulted"),
    geometricLos: read("geometric_los"),
    geometricLosMarking: read("geometric_los_marking"),
  };
}

/** 只翻译命令行已经印出的 clear 或 occulted。 */
export function losLabel(word: string): string {
  if (word === "clear") return "几何视线通 · clear";
  if (word === "occulted") return "地球遮挡 · occulted";
  if (word === "") return "缺失";
  return word;
}

/** 只翻译命令行已经印出的样本词。 */
export function islSampleLabel(word: string): string {
  if (word === "orbit_noon") return "轨道正午 · orbit_noon";
  if (word === "") return "缺失";
  return word;
}

/** 只翻译命令行已经印出的目录与预报词。 */
export function islLimitLabel(word: string): string {
  if (word === "not_ingested") return "不读取星历目录 · not_ingested";
  if (word === "not_predicted") return "不预报下一次建链 · not_predicted";
  if (word === "") return "缺失";
  return word;
}
