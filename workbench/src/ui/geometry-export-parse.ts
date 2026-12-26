import { asArray, asRecord, publishedMissingText as publishedText } from "./summary-export-format.ts";

export const GEOMETRY_EXPORT_MISSING = "missing";
export const GEOMETRY_EXPORT_AUTHORITY = "parametric_scheme";

export const GEOMETRY_EXPORT_SIDES = [
  { key: "scheme_a", label: "方案 A" },
  { key: "scheme_b", label: "方案 B" },
] as const;

export const GEOMETRY_BODY_SIZE_FIELDS = ["x", "y", "z"] as const;
export const GEOMETRY_PLANE_FIELDS = ["width_m", "height_m", "thickness_m", "normal_body", "center_body_m"] as const;
export const GEOMETRY_ENVELOPE_FIELDS = ["x", "y", "z"] as const;
export const GEOMETRY_GLTF_EXTRA_FIELDS = [
  "geometry_authority",
  "scheme_id",
  "frozen_identity",
  "units",
  "body_frame",
  "gltf_axis_map",
  "model_id",
] as const;

export interface GeometryExportSideIdentity {
  scheme_id: string;
  frozen_identity: string;
  source_sha256: string;
  geometry_authority: string;
  output_marking: string;
  scientific_status: string;
}

export function geometryExportSideIdentity(side: Record<string, unknown> | undefined): GeometryExportSideIdentity {
  const scheme = asRecord(side?.scheme);
  const extras = geometryGltfExtras(asRecord(side?.gltf));
  return {
    scheme_id: publishedText(side?.id ?? scheme?.id ?? extras?.scheme_id),
    frozen_identity: publishedText(side?.frozen_identity ?? extras?.frozen_identity),
    source_sha256: publishedText(side?.source_sha256),
    geometry_authority: publishedText(extras?.geometry_authority) === GEOMETRY_EXPORT_MISSING
      ? GEOMETRY_EXPORT_AUTHORITY
      : publishedText(extras?.geometry_authority),
    output_marking: publishedText(scheme?.output_marking ?? extras?.output_marking) === GEOMETRY_EXPORT_MISSING
      ? "simulated"
      : publishedText(scheme?.output_marking ?? extras?.output_marking),
    scientific_status: publishedText(scheme?.scientific_status ?? extras?.scientific_status) === GEOMETRY_EXPORT_MISSING
      ? "unverified"
      : publishedText(scheme?.scientific_status ?? extras?.scientific_status),
  };
}

export function geometryGltfExtras(gltf: Record<string, unknown> | undefined): Record<string, unknown> | undefined {
  const asset = asRecord(gltf?.asset);
  return asRecord(asset?.extras);
}

export function geometryMeshPrimitiveExtras(mesh: Record<string, unknown> | undefined): Record<string, unknown> | undefined {
  const primitives = asArray(mesh?.primitives);
  const first = asRecord(primitives[0]);
  return asRecord(first?.extras);
}

export function geometryExportPublishedValue(value: unknown): string {
  if (typeof value === "string") return publishedText(value);
  if (typeof value === "number") return Number.isFinite(value) ? JSON.stringify(value) : GEOMETRY_EXPORT_MISSING;
  if (typeof value === "boolean") return value ? "true" : "false";
  if (Array.isArray(value)) {
    if (value.length === 0) return GEOMETRY_EXPORT_MISSING;
    return value.map((item) => geometryExportPublishedValue(item)).join(" ");
  }
  return GEOMETRY_EXPORT_MISSING;
}

export function geometrySchemeCsvRecords(sideKey: string, side: Record<string, unknown> | undefined): string[][] {
  const identity = geometryExportSideIdentity(side);
  const scheme = asRecord(side?.scheme);
  const gltf = asRecord(side?.gltf);
  const extras = geometryGltfExtras(gltf);
  const body = asRecord(scheme?.body);
  const size = asRecord(body?.size_m);
  const faces = asArray(body?.faces);
  const arrays = asArray(scheme?.solar_arrays);
  const radiators = asArray(scheme?.radiators);
  const envelope = asRecord(asRecord(scheme?.launch)?.envelope_m);
  const nodes = asArray(gltf?.nodes);
  const meshes = asArray(gltf?.meshes);
  const records: string[][] = [
    geometryCsvRecord("scheme", sideKey, identity, "scheme", publishedText(side?.id ?? scheme?.id), "scheme_id", publishedText(side?.id ?? scheme?.id), GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING),
  ];
  for (const key of GEOMETRY_BODY_SIZE_FIELDS) {
    records.push(
      geometryCsvRecord("body", sideKey, identity, "body", "body", `size_m.${key}`, geometryExportPublishedValue(size?.[key]), publishedText(size?.unit), publishedText(size?.source)),
    );
  }
  if (faces.length === 0) {
    records.push(geometryCsvRecord("face", sideKey, identity, "face", GEOMETRY_EXPORT_MISSING, "name", GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING));
  } else {
    for (const item of faces) {
      const face = asRecord(item);
      records.push(
        geometryCsvRecord("face", sideKey, identity, "face", publishedText(face?.name), "thermal_role", publishedText(face?.thermal_role), GEOMETRY_EXPORT_MISSING, publishedText(face?.source)),
      );
    }
  }
  records.push(...geometryPlaneCsvRecords("solar_array", sideKey, identity, arrays));
  records.push(...geometryPlaneCsvRecords("radiator", sideKey, identity, radiators));
  for (const key of GEOMETRY_ENVELOPE_FIELDS) {
    records.push(
      geometryCsvRecord("envelope", sideKey, identity, "envelope", "launch.envelope_m", `envelope_m.${key}`, geometryExportPublishedValue(envelope?.[key]), publishedText(envelope?.unit), publishedText(envelope?.source)),
    );
  }
  for (const key of GEOMETRY_GLTF_EXTRA_FIELDS) {
    records.push(
      geometryCsvRecord("gltf_meta", sideKey, identity, "gltf", publishedText(extras?.scheme_id), key, publishedText(extras?.[key]), publishedText(extras?.units), GEOMETRY_EXPORT_MISSING),
    );
  }
  if (nodes.length === 0) {
    records.push(geometryCsvRecord("gltf_node", sideKey, identity, "node", GEOMETRY_EXPORT_MISSING, "name", GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING));
  } else {
    nodes.forEach((item, index) => {
      const node = asRecord(item);
      records.push(
        geometryCsvRecord("gltf_node", sideKey, identity, "node", publishedText(node?.name), "name", publishedText(node?.name), GEOMETRY_EXPORT_MISSING, String(index + 1)),
      );
    });
  }
  if (meshes.length === 0) {
    records.push(geometryCsvRecord("gltf_mesh", sideKey, identity, "mesh", GEOMETRY_EXPORT_MISSING, "area_m2", GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING));
  } else {
    for (const item of meshes) {
      const mesh = asRecord(item);
      const meshExtras = geometryMeshPrimitiveExtras(mesh);
      records.push(
        geometryCsvRecord(
          "gltf_mesh",
          sideKey,
          identity,
          "mesh",
          publishedText(mesh?.name ?? meshExtras?.name),
          "area_m2",
          geometryExportPublishedValue(meshExtras?.area_m2),
          publishedText(extras?.units),
          publishedText(meshExtras?.role),
        ),
      );
    }
  }
  return records;
}

function geometryPlaneCsvRecords(
  kind: "solar_array" | "radiator",
  sideKey: string,
  identity: GeometryExportSideIdentity,
  items: unknown[],
): string[][] {
  if (items.length === 0) {
    return [geometryCsvRecord(kind, sideKey, identity, kind, GEOMETRY_EXPORT_MISSING, "name", GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING)];
  }
  const records: string[][] = [];
  for (const item of items) {
    const plane = asRecord(item);
    const name = publishedText(plane?.name);
    records.push(geometryCsvRecord(kind, sideKey, identity, kind, name, "name", name, publishedText(plane?.length_unit), publishedText(plane?.source)));
    for (const key of GEOMETRY_PLANE_FIELDS) {
      records.push(
        geometryCsvRecord(kind, sideKey, identity, kind, name, key, geometryExportPublishedValue(plane?.[key]), publishedText(plane?.length_unit), publishedText(plane?.source)),
      );
    }
  }
  return records;
}

function geometryCsvRecord(
  recordType: string,
  sideKey: string,
  identity: GeometryExportSideIdentity,
  partKind: string,
  partName: string,
  field: string,
  value: string,
  unit: string,
  source: string,
): string[] {
  return [
    recordType,
    sideKey,
    identity.scheme_id,
    identity.frozen_identity,
    identity.source_sha256,
    partKind,
    partName,
    field,
    value,
    unit,
    source,
    identity.geometry_authority,
    identity.output_marking,
    identity.scientific_status,
    "not_satisfied",
    "not_met",
  ];
}