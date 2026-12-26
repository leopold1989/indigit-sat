import { formatJsonNumber, isRecord } from "./json.ts";
import {
  NO_REGISTRY,
  missingDraft,
  numberText,
  schemePath,
  vectorText,
  type Draft,
  type SideBundle,
} from "./provenance-parse.ts";

export function bodySizeItem(side: SideBundle): Draft {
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

export function faceDraft(side: SideBundle, value: unknown): Draft {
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

export function arrayDraft(side: SideBundle, value: unknown): Draft {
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

export function radiatorDraft(side: SideBundle, value: unknown): Draft {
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
