import { formatJsonNumber, isRecord } from "./json.ts";
import type { DisplayFixture, ProvenanceItem, SchemeSide } from "./types.ts";

const DOMAIN = "第一切片：太阳同步轨道能量–轨道–热权衡。适用域未经领域评审。";
const NO_REGISTRY = "无公开登记编号。";

const ASSUMPTIONS: { key: string; label: string; frame: string }[] = [
  { key: "earth_radius_m", label: "地球半径", frame: "方案中的球地球半径。无星历参考系。" },
  { key: "mu_m3_s2", label: "引力参数", frame: "方案中的引力参数。无星历参考系。" },
  { key: "j2", label: "J2", frame: "方案中的 J2。无星历参考系。" },
  { key: "sun_sync_period_s", label: "太阳同步周期", frame: "方案中的太阳同步周期。本切片没有历元。" },
  { key: "solar_constant_w_m2", label: "太阳常数", frame: "方案中的太阳常数。不由日期算出。" },
  { key: "solar_declination_rad", label: "太阳赤纬", frame: "方案中的赤纬。不由日期算出。" },
  { key: "albedo", label: "反照率", frame: "方案中的反照率。无星历参考系。" },
  { key: "earth_ir_w_m2", label: "地球红外", frame: "方案中的地球红外通量。" },
];

interface SideBundle {
  id: string;
  scheme: Record<string, unknown>;
  identity: SchemeSide;
}

interface Draft {
  label: string;
  valueText: string;
  source: string;
  unit: string;
  frame: string;
  origin: string;
}

export function buildProvenance(fixture: DisplayFixture): ProvenanceItem[] {
  const schemeA = bundle(fixture.scheme_a, fixture.compare.schemeA);
  const schemeB = bundle(fixture.scheme_b, fixture.compare.schemeB);
  const items: ProvenanceItem[] = [];
  items.push(altitudeItem(schemeA));
  items.push(altitudeItem(schemeB));
  items.push(ltanItem(schemeA));
  items.push(ltanItem(schemeB));
  pushPaired(items, schemeA, attitudeItem(schemeA), schemeB, attitudeItem(schemeB));
  pushPaired(items, schemeA, attitudeModeItem(schemeA), schemeB, attitudeModeItem(schemeB));
  pushPaired(items, schemeA, arrayPointingItem(schemeA), schemeB, arrayPointingItem(schemeB));
  pushPaired(items, schemeA, batteryCapacityItem(schemeA), schemeB, batteryCapacityItem(schemeB));
  pushPaired(items, schemeA, batteryFractionItem(schemeA), schemeB, batteryFractionItem(schemeB));
  pushPaired(items, schemeA, batteryEfficiencyItem(schemeA), schemeB, batteryEfficiencyItem(schemeB));
  for (const field of ASSUMPTIONS) {
    pushPaired(items, schemeA, assumptionItem(schemeA, field), schemeB, assumptionItem(schemeB, field));
  }
  pushPaired(items, schemeA, sunlitLoadItem(schemeA), schemeB, sunlitLoadItem(schemeB));
  pushPaired(items, schemeA, eclipseLoadItem(schemeA), schemeB, eclipseLoadItem(schemeB));
  pushPaired(items, schemeA, bodySizeItem(schemeA), schemeB, bodySizeItem(schemeB));
  pushNamedList(items, schemeA, schemeB, "faces", "本体面", faceDraft);
  pushNamedList(items, schemeA, schemeB, "solar_arrays", "帆板", arrayDraft);
  pushNamedList(items, schemeA, schemeB, "radiators", "散热面", radiatorDraft);
  return items;
}

export function geometryRelation(schemeA: unknown, schemeB: unknown): string {
  if (!isRecord(schemeA) || !isRecord(schemeB)) return "几何参数缺失。";
  const keys = ["body", "solar_arrays", "radiators"] as const;
  const same = keys.every((key) => JSON.stringify(schemeA[key]) === JSON.stringify(schemeB[key]));
  if (same) {
    return "这两份方案的本体、帆板和散热面参数相同。轨道高度和升交点地方时的差别在对照表里。";
  }
  return "两份方案的几何参数不完全相同。每个视口只加载该方案自己的 glTF。";
}

function bundle(value: unknown, identity: SchemeSide): SideBundle {
  if (!isRecord(value)) throw new Error(`方案 ${identity.id} 不是对象`);
  return { id: identity.id, scheme: value, identity };
}

function altitudeItem(side: SideBundle): ProvenanceItem {
  const quantity = readQuantity(orbit(side).altitude_m);
  return finish(side, {
    label: "轨道高度",
    valueText: quantity === null ? "缺失" : `${quantity.value} ${quantity.unit}`,
    source: quantity?.source ?? "缺失",
    unit: quantity?.unit ?? "缺失",
    frame: "从方案里的球地球半径量到圆轨道半径。",
    origin: `${schemePath(side)}#orbit.altitude_m。${NO_REGISTRY}`,
  });
}

function ltanItem(side: SideBundle): ProvenanceItem {
  const node = orbit(side).nodal_local_time_h;
  const quantity = readQuantity(node);
  const kind = isRecord(node) && typeof node.node_kind === "string" ? node.node_kind : "缺失";
  const note = isRecord(node) && typeof node.note === "string" ? node.note : "";
  const value = quantity === null ? "缺失" : `${quantity.value} ${quantity.unit}`;
  return finish(side, {
    label: "升交点地方时 LTAN",
    valueText: note.length > 0 ? `${value} · node_kind ${kind}。${note}` : `${value} · node_kind ${kind}`,
    source: quantity?.source ?? "缺失",
    unit: quantity?.unit ?? "缺失",
    frame: "升交点地方时。不是降交点地方时，也不是星上时钟。",
    origin: `${schemePath(side)}#orbit.nodal_local_time_h。${NO_REGISTRY}`,
  });
}

function attitudeItem(side: SideBundle): Draft {
  const assumptions = assumptionRecord(side);
  const attitude = typeof assumptions.attitude === "string" ? assumptions.attitude : "缺失";
  return {
    label: "对地本体轴",
    valueText: attitude,
    source: "assumed",
    unit: "缺失",
    frame: "nadir_body_axes：假定 +X 沿迹，+Y 轨道法向，+Z 天底。原点在本体几何中心。方案字段没有单独的 source 词，数据合同写明这套轴是假定。",
    origin: `${schemePath(side)}#assumptions.attitude。${NO_REGISTRY}`,
  };
}

function attitudeModeItem(side: SideBundle): Draft {
  const raw = assumptionRecord(side).attitude_mode;
  if (!isRecord(raw) || typeof raw.mode !== "string") {
    return {
      label: "姿态模式",
      valueText: "缺失",
      source: "缺失",
      unit: "缺失",
      frame: "缺失",
      origin: `${schemePath(side)}#assumptions.attitude_mode。${NO_REGISTRY}`,
    };
  }
  const source = typeof raw.source === "string" ? raw.source : "缺失";
  const note = typeof raw.note === "string" ? raw.note : "";
  return {
    label: "姿态模式",
    valueText: note.length > 0 ? `${raw.mode}。${note}` : raw.mode,
    source,
    unit: "缺失",
    frame: "模式词写在假定的 nadir_body_axes 里。nadir_pointing 不旋转法向。velocity_roll_to_zenith 把本体 (x, y, z) 写成 (x, z, -y)。不是姿态控制，也不是六自由度。",
    origin: `${schemePath(side)}#assumptions.attitude_mode。${NO_REGISTRY}`,
  };
}

function arrayPointingItem(side: SideBundle): Draft {
  const raw = assumptionRecord(side).array_pointing;
  if (!isRecord(raw) || typeof raw.mode !== "string") {
    return {
      label: "帆板指向",
      valueText: "缺失",
      source: "缺失",
      unit: "缺失",
      frame: "缺失",
      origin: `${schemePath(side)}#assumptions.array_pointing。${NO_REGISTRY}`,
    };
  }
  const source = typeof raw.source === "string" ? raw.source : "缺失";
  const note = typeof raw.note === "string" ? raw.note : "";
  return {
    label: "帆板指向",
    valueText: note.length > 0 ? `${raw.mode}。${note}` : raw.mode,
    source,
    unit: "缺失",
    frame: "作用在姿态模式已经写进假定 nadir_body_axes 的法向之后。body_fixed 保持存储法向。sun_facing 在每个 ψ 把发电法向换成该坐标里的太阳方向。不是帆板驱动，也不是六自由度。",
    origin: `${schemePath(side)}#assumptions.array_pointing。${NO_REGISTRY}`,
  };
}

function intervalLoadItem(side: SideBundle, key: string, label: string, frame: string): Draft {
  const quantity = readQuantity(assumptionRecord(side)[key]);
  const raw = assumptionRecord(side)[key];
  const note = isRecord(raw) && typeof raw.note === "string" ? raw.note : "";
  const value = quantity === null ? "缺失" : `${quantity.value} ${quantity.unit}`;
  return {
    label,
    valueText: note.length > 0 && quantity !== null ? `${value}。${note}` : value,
    source: quantity?.source ?? "缺失",
    unit: quantity?.unit ?? "缺失",
    frame,
    origin: `${schemePath(side)}#assumptions.${key}。${NO_REGISTRY}`,
  };
}

function sunlitLoadItem(side: SideBundle): Draft {
  return intervalLoadItem(
    side,
    "sunlit_load_w",
    "日照负载",
    "日照区间负载，所有者是 assumptions.sunlit_load_w。来源 assumed。它与地影负载按已发表的 illumination_sunlit_fraction 合成轨道平均 bus_load_w。合成结果是 simulated，不是第三个假定输入。不是工作模式库，也不是负载调度器。",
  );
}

function eclipseLoadItem(side: SideBundle): Draft {
  return intervalLoadItem(
    side,
    "eclipse_load_w",
    "地影负载",
    "地影区间负载，所有者是 assumptions.eclipse_load_w。地影焦耳只使用它，不使用日照负载。它不是瓦特端口；它只通过合成后的 bus_load_w 影响瓦特账和温度包络。不是充电控制器，也不是多圈荷电状态。",
  );
}

function batteryCapacityItem(side: SideBundle): Draft {
  const battery = assumptionRecord(side).battery;
  const quantity = isRecord(battery) ? readQuantity(battery.energy_capacity_j) : null;
  const note = isRecord(battery) && typeof battery.note === "string" ? battery.note : "";
  const value = quantity === null ? "缺失" : `${quantity.value} ${quantity.unit}`;
  return {
    label: "蓄电池能量容量",
    valueText: note.length > 0 && quantity !== null ? `${value}。${note}` : value,
    source: quantity?.source ?? "缺失",
    unit: quantity?.unit ?? "缺失",
    frame: "方案里的储能，作用在一次地影区间。可用能量由命令行用容量乘可用比例再乘充放电效率写出。不是充电控制器。",
    origin: `${schemePath(side)}#assumptions.battery.energy_capacity_j。${NO_REGISTRY}`,
  };
}

function batteryFractionItem(side: SideBundle): Draft {
  const battery = assumptionRecord(side).battery;
  const quantity = isRecord(battery) ? readQuantity(battery.usable_fraction) : null;
  return {
    label: "蓄电池可用比例",
    valueText: quantity === null ? "缺失" : `${quantity.value} ${quantity.unit}`,
    source: quantity?.source ?? "缺失",
    unit: quantity?.unit ?? "缺失",
    frame: "一次地影允许取出的假定份额。不是充放电效率，不是温度降额，不是佩克特定律，也不是健康状态。",
    origin: `${schemePath(side)}#assumptions.battery.usable_fraction。${NO_REGISTRY}`,
  };
}

function batteryEfficiencyItem(side: SideBundle): Draft {
  const battery = assumptionRecord(side).battery;
  const quantity = isRecord(battery) ? readQuantity(battery.charge_discharge_efficiency) : null;
  return {
    label: "蓄电池充放电效率",
    valueText: quantity === null ? "缺失" : `${quantity.value} ${quantity.unit}`,
    source: quantity?.source ?? "缺失",
    unit: quantity?.unit ?? "缺失",
    frame: "假定的单圈充放电效率，范围 (0, 1]，默认 1。现有账只把它乘进可用能量。不是电池 I-V 库，也不是多圈荷电状态。",
    origin: `${schemePath(side)}#assumptions.battery.charge_discharge_efficiency。${NO_REGISTRY}`,
  };
}

function assumptionItem(side: SideBundle, field: { key: string; label: string; frame: string }): Draft {
  const quantity = readQuantity(assumptionRecord(side)[field.key]);
  return {
    label: field.label,
    valueText: quantity === null ? "缺失" : `${quantity.value} ${quantity.unit}`,
    source: quantity?.source ?? "缺失",
    unit: quantity?.unit ?? "缺失",
    frame: field.frame,
    origin: `${schemePath(side)}#assumptions.${field.key}。${NO_REGISTRY}示例常数保持方案所写的来源类别。`,
  };
}

function bodySizeItem(side: SideBundle): Draft {
  const size = isRecord(side.scheme.body) ? side.scheme.body.size_m : undefined;
  if (!isRecord(size) || typeof size.x !== "number" || typeof size.y !== "number" || typeof size.z !== "number") {
    return {
      label: "本体尺寸",
      valueText: "缺失",
      source: "缺失",
      unit: "缺失",
      frame: "本体坐标。",
      origin: `${schemePath(side)}#body.size_m。${NO_REGISTRY}`,
    };
  }
  const unit = typeof size.unit === "string" ? size.unit : "缺失";
  const source = typeof size.source === "string" ? size.source : "缺失";
  return {
    label: "本体尺寸",
    valueText: `x ${formatJsonNumber(size.x)}，y ${formatJsonNumber(size.y)}，z ${formatJsonNumber(size.z)} ${unit}`,
    source,
    unit,
    frame: "本体坐标。面名 +X、−X、+Y、−Y、+Z、−Z 是该长方体的外法向。",
    origin: `${schemePath(side)}#body.size_m。${NO_REGISTRY}`,
  };
}

function faceDraft(side: SideBundle, value: unknown): Draft {
  if (!isRecord(value) || typeof value.name !== "string") {
    return missingDraft(side, "本体面", "body.faces");
  }
  const source = typeof value.source === "string" ? value.source : "缺失";
  return {
    label: `本体面 ${value.name}`,
    valueText: `solar_absorptance ${numberText(value.solar_absorptance)}，ir_emissivity ${numberText(value.ir_emissivity)}，thermal_role ${typeof value.thermal_role === "string" ? value.thermal_role : "缺失"}`,
    source,
    unit: "1",
    frame: "面名是长方体外法向。参考系是假定的 nadir_body_axes。",
    origin: `${schemePath(side)}#body.faces。${NO_REGISTRY}`,
  };
}

function arrayDraft(side: SideBundle, value: unknown): Draft {
  if (!isRecord(value) || typeof value.name !== "string") {
    return missingDraft(side, "帆板", "solar_arrays");
  }
  return {
    label: `帆板 ${value.name}`,
    valueText: panelText(value, true),
    source: typeof value.source === "string" ? value.source : "缺失",
    unit: typeof value.length_unit === "string" ? value.length_unit : "缺失",
    frame: "normal_body 与 center_body_m 在本体坐标。发电只取法向朝向太阳的一侧。所有者是这块帆板。",
    origin: `${schemePath(side)}#solar_arrays。${NO_REGISTRY}`,
  };
}

function radiatorDraft(side: SideBundle, value: unknown): Draft {
  if (!isRecord(value) || typeof value.name !== "string") {
    return missingDraft(side, "散热面", "radiators");
  }
  return {
    label: `散热面 ${value.name}`,
    valueText: panelText(value, false),
    source: typeof value.source === "string" ? value.source : "缺失",
    unit: typeof value.length_unit === "string" ? value.length_unit : "缺失",
    frame: "normal_body 与 center_body_m 在本体坐标。温度包络使用这些面的发射率面积，不是有限元。",
    origin: `${schemePath(side)}#radiators。${NO_REGISTRY}`,
  };
}

function panelText(value: Record<string, unknown>, solar: boolean): string {
  const parts = [
    `width_m ${numberText(value.width_m)}`,
    `height_m ${numberText(value.height_m)}`,
    `thickness_m ${numberText(value.thickness_m)}`,
    `normal_body ${vectorText(value.normal_body)}`,
    `center_body_m ${vectorText(value.center_body_m)}`,
    `solar_absorptance ${numberText(value.solar_absorptance)}`,
    `ir_emissivity ${numberText(value.ir_emissivity)}`,
  ];
  if (solar) {
    parts.push(`cell_efficiency ${numberText(value.cell_efficiency)}`);
    parts.push(`packing_factor ${numberText(value.packing_factor)}`);
    parts.push(`substrate_solar_absorptance ${numberText(value.substrate_solar_absorptance)}`);
  }
  return parts.join("，");
}

function pushNamedList(
  items: ProvenanceItem[],
  schemeA: SideBundle,
  schemeB: SideBundle,
  key: "faces" | "solar_arrays" | "radiators",
  label: string,
  toDraft: (side: SideBundle, value: unknown) => Draft,
): void {
  const left = namedValues(schemeA, key);
  const right = namedValues(schemeB, key);
  const names = [...left.keys()];
  for (const name of right.keys()) {
    if (!left.has(name)) names.push(name);
  }
  if (names.length === 0) {
    pushPaired(items, schemeA, missingDraft(schemeA, label, key), schemeB, missingDraft(schemeB, label, key));
    return;
  }
  for (const name of names) {
    const a = toDraft(schemeA, left.get(name));
    const b = toDraft(schemeB, right.get(name));
    pushPaired(items, schemeA, a, schemeB, b);
  }
}

function namedValues(side: SideBundle, key: "faces" | "solar_arrays" | "radiators"): Map<string, unknown> {
  const out = new Map<string, unknown>();
  const raw = key === "faces" ? (isRecord(side.scheme.body) ? side.scheme.body.faces : undefined) : side.scheme[key];
  if (!Array.isArray(raw)) return out;
  for (const item of raw) {
    if (isRecord(item) && typeof item.name === "string") out.set(item.name, item);
  }
  return out;
}

function missingDraft(side: SideBundle, label: string, path: string): Draft {
  return {
    label,
    valueText: "缺失",
    source: "缺失",
    unit: "缺失",
    frame: "缺失",
    origin: `${schemePath(side)}#${path}。${NO_REGISTRY}`,
  };
}

function pushPaired(items: ProvenanceItem[], leftSide: SideBundle, left: Draft, rightSide: SideBundle, right: Draft): void {
  const same =
    left.label === right.label &&
    left.valueText === right.valueText &&
    left.source === right.source &&
    left.unit === right.unit &&
    left.frame === right.frame;
  if (!same) {
    items.push(finish(leftSide, left));
    items.push(finish(rightSide, right));
    return;
  }
  const bothFrozen = frozenState(leftSide.identity.frozenIdentity) === "已冻结" && frozenState(rightSide.identity.frozenIdentity) === "已冻结";
  items.push({
    label: left.label,
    scheme: `${leftSide.identity.id}、${rightSide.identity.id}`,
    source: left.source,
    unit: left.unit,
    frame: left.frame,
    domain: DOMAIN,
    uncertainty: "缺失",
    origin: `${left.origin} ${right.origin}`,
    frozenIdentity: `${leftSide.identity.id} ${leftSide.identity.frozenIdentity}；${rightSide.identity.id} ${rightSide.identity.frozenIdentity}`,
    frozenState: bothFrozen ? "已冻结" : "未冻结",
    valueText: left.valueText,
  });
}

function finish(side: SideBundle, draft: Draft): ProvenanceItem {
  return {
    label: draft.label,
    scheme: side.identity.id,
    source: draft.source,
    unit: draft.unit,
    frame: draft.frame,
    domain: DOMAIN,
    uncertainty: "缺失",
    origin: draft.origin,
    frozenIdentity: side.identity.frozenIdentity,
    frozenState: frozenState(side.identity.frozenIdentity),
    valueText: draft.valueText,
  };
}

function frozenState(identity: string): "已冻结" | "未冻结" {
  return identity.startsWith("sha256:") && identity.length > "sha256:".length ? "已冻结" : "未冻结";
}

function schemePath(side: SideBundle): string {
  return `configs/schemes/${side.id}.json`;
}

function orbit(side: SideBundle): Record<string, unknown> {
  return isRecord(side.scheme.orbit) ? side.scheme.orbit : {};
}

function assumptionRecord(side: SideBundle): Record<string, unknown> {
  return isRecord(side.scheme.assumptions) ? side.scheme.assumptions : {};
}

function readQuantity(value: unknown): { value: string; unit: string; source: string } | null {
  if (!isRecord(value) || typeof value.value !== "number" || typeof value.unit !== "string" || typeof value.source !== "string") {
    return null;
  }
  return { value: formatJsonNumber(value.value), unit: value.unit, source: value.source };
}

function numberText(value: unknown): string {
  return typeof value === "number" ? formatJsonNumber(value) : "缺失";
}

function vectorText(value: unknown): string {
  if (!Array.isArray(value)) return "缺失";
  const numbers: number[] = [];
  for (const item of value) {
    if (typeof item !== "number") return "缺失";
    numbers.push(item);
  }
  return `[${numbers.map((item) => formatJsonNumber(item)).join(", ")}]`;
}
