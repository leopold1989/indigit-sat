import { isRecord } from "./json.ts";
import type { GltfMeta } from "./types.ts";

/** 只读 glTF 的名称和 asset.extras。不读顶点，也不把场景图当成几何权威。 */
export function readGltfMeta(doc: unknown): GltfMeta {
  const asset = isRecord(doc) && isRecord(doc.asset) ? doc.asset : {};
  const extras = isRecord(asset.extras) ? asset.extras : {};
  return {
    scientificStatus: textField(extras, "scientific_status"),
    outputMarking: textField(extras, "output_marking"),
    geometryAuthority: textField(extras, "geometry_authority"),
    schemeId: textField(extras, "scheme_id"),
    frozenIdentity: textField(extras, "frozen_identity"),
    units: textField(extras, "units"),
    bodyFrame: textField(extras, "body_frame"),
    axisMap: textField(extras, "gltf_axis_map"),
    colorNote: textField(extras, "display_color_note"),
    modelId: textField(extras, "model_id"),
    nodeNames: namesOf(isRecord(doc) ? doc.nodes : undefined),
    materialNames: namesOf(isRecord(doc) ? doc.materials : undefined),
  };
}

function textField(source: Record<string, unknown>, key: string): string {
  const value = source[key];
  return typeof value === "string" && value.length > 0 ? value : "缺失";
}

function namesOf(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  const names: string[] = [];
  for (const item of value) {
    if (isRecord(item) && typeof item.name === "string" && item.name.length > 0) {
      names.push(item.name);
    }
  }
  return names;
}
