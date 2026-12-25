import { csvField } from "../csv.ts";
import { isRecord } from "../json.ts";

/** 方案几何摘要必须带上的诚实边界。仿真不得写成测量。 */
export const GEOMETRY_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 几何权威与显示副本边界。不是 CAD 或 FreeCAD 详细结构件。 */
export const GEOMETRY_EXPORT_AUTHORITY_NOTE =
  "geometry_authority: parametric_scheme。仅代表参数化几何预览，非 CAD/FreeCAD 详细结构件。glTF 只是显示副本。";

export const GEOMETRY_EXPORT_MARKDOWN_FILENAME = "indigit-sat-geometry.md";
export const GEOMETRY_EXPORT_CSV_FILENAME = "indigit-sat-geometry.csv";
export const GEOMETRY_EXPORT_MISSING = "missing";
export const GEOMETRY_EXPORT_AUTHORITY = "parametric_scheme";

export const GEOMETRY_EXPORT_CSV_HEADER = [
  "record_type",
  "scheme_side",
  "scheme_id",
  "frozen_identity",
  "source_sha256",
  "part_kind",
  "part_name",
  "field",
  "value",
  "unit",
  "source",
  "geometry_authority",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

const SIDES = [
  { key: "scheme_a", label: "方案 A" },
  { key: "scheme_b", label: "方案 B" },
] as const;

const BODY_SIZE_FIELDS = ["x", "y", "z"] as const;
const PLANE_FIELDS = ["width_m", "height_m", "thickness_m", "normal_body", "center_body_m"] as const;
const ENVELOPE_FIELDS = ["x", "y", "z"] as const;
const GLTF_EXTRA_FIELDS = [
  "geometry_authority",
  "scheme_id",
  "frozen_identity",
  "units",
  "body_frame",
  "gltf_axis_map",
  "model_id",
] as const;

export function geometryExportMarkdownFilename(): string {
  return GEOMETRY_EXPORT_MARKDOWN_FILENAME;
}

export function geometryExportCsvFilename(): string {
  return GEOMETRY_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表方案参数化几何、glTF 节点与包络写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算几何，不虚构尺寸。
 */
export function formatGeometryExportMarkdown(published: unknown): string {
  const doc = asRecord(published);
  const lines: string[] = [
    "# 方案几何只读摘要",
    "",
    `- 几何权威: \`${GEOMETRY_EXPORT_AUTHORITY}\``,
    "- 输出标记: `simulated`",
    "- 科学状态: `unverified`",
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${GEOMETRY_EXPORT_AUTHORITY_NOTE}`,
    "",
    "这些条目只抄已经发表的方案参数化几何、glTF 节点与包络字段。浏览器不重算几何，不把宽度乘高度，也不虚构尺寸。缺值保持 missing。",
    "",
  ];
  for (const side of SIDES) {
    lines.push(...schemeMarkdown(side.label, asRecord(doc?.[side.key])));
  }
  lines.push(GEOMETRY_EXPORT_AUTHORITY_NOTE, GEOMETRY_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

/**
 * 把已发表方案几何写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatGeometryExportCsv(published: unknown): string {
  const doc = asRecord(published);
  const records: string[][] = [GEOMETRY_EXPORT_CSV_HEADER.map((name) => name)];
  for (const side of SIDES) {
    records.push(...schemeCsvRecords(side.key, asRecord(doc?.[side.key])));
  }
  records.push(honestyCsvRecord());
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

function schemeMarkdown(label: string, side: Record<string, unknown> | undefined): string[] {
  const scheme = asRecord(side?.scheme);
  const gltf = asRecord(side?.gltf);
  const extras = gltfExtras(gltf);
  const body = asRecord(scheme?.body);
  const size = asRecord(body?.size_m);
  const faces = asArray(body?.faces);
  const arrays = asArray(scheme?.solar_arrays);
  const radiators = asArray(scheme?.radiators);
  const envelope = asRecord(asRecord(scheme?.launch)?.envelope_m);
  const nodes = asArray(gltf?.nodes);
  const meshes = asArray(gltf?.meshes);
  const lines: string[] = [
    `## ${label}`,
    "",
    `- scheme_id: ${publishedText(side?.id ?? scheme?.id ?? extras?.scheme_id)}`,
    `- 冻结身份: ${publishedText(side?.frozen_identity ?? extras?.frozen_identity)}`,
    `- 源 SHA-256: ${publishedText(side?.source_sha256)}`,
    `- 输出标记: \`${publishedText(scheme?.output_marking ?? extras?.output_marking)}\``,
    `- 科学状态: \`${publishedText(scheme?.scientific_status ?? extras?.scientific_status)}\``,
    "",
    "### 本体",
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
  ];
  for (const key of BODY_SIZE_FIELDS) {
    lines.push(
      `| \`size_m.${key}\` | ${markdownCell(publishedValue(size?.[key]))} | ${markdownCell(publishedText(size?.unit))} | ${markdownCell(publishedText(size?.source))} |`,
    );
  }
  lines.push(
    "",
    "### 本体面",
    "",
    "| 名称 | thermal_role | 来源 |",
    "|---|---|---|",
  );
  if (faces.length === 0) {
    lines.push(`| ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_EXPORT_MISSING} |`);
  } else {
    for (const item of faces) {
      const face = asRecord(item);
      lines.push(
        `| ${markdownCell(publishedText(face?.name))} | ${markdownCell(publishedText(face?.thermal_role))} | ${markdownCell(publishedText(face?.source))} |`,
      );
    }
  }
  lines.push(...planeMarkdown("帆板", arrays), ...planeMarkdown("散热面", radiators));
  lines.push(
    "",
    "### 包络",
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
  );
  for (const key of ENVELOPE_FIELDS) {
    lines.push(
      `| \`envelope_m.${key}\` | ${markdownCell(publishedValue(envelope?.[key]))} | ${markdownCell(publishedText(envelope?.unit))} | ${markdownCell(publishedText(envelope?.source))} |`,
    );
  }
  lines.push(
    "",
    "### glTF 元数据",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
  );
  for (const key of GLTF_EXTRA_FIELDS) {
    lines.push(`| \`${key}\` | ${markdownCell(publishedText(extras?.[key]))} |`);
  }
  lines.push(
    "",
    "### glTF 节点",
    "",
    "| 序号 | 名称 |",
    "|---|---|",
  );
  if (nodes.length === 0) {
    lines.push(`| ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_EXPORT_MISSING} |`);
  } else {
    nodes.forEach((item, index) => {
      const node = asRecord(item);
      lines.push(`| ${String(index + 1)} | ${markdownCell(publishedText(node?.name))} |`);
    });
  }
  lines.push(
    "",
    "### glTF 网格已发表字段",
    "",
    "| 名称 | role | area_m2 |",
    "|---|---|---|",
  );
  if (meshes.length === 0) {
    lines.push(`| ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_EXPORT_MISSING} |`);
  } else {
    for (const item of meshes) {
      const mesh = asRecord(item);
      const meshExtras = meshPrimitiveExtras(mesh);
      lines.push(
        `| ${markdownCell(publishedText(mesh?.name ?? meshExtras?.name))} | ${markdownCell(publishedText(meshExtras?.role))} | ${markdownCell(publishedValue(meshExtras?.area_m2))} |`,
      );
    }
  }
  lines.push("");
  return lines;
}

function planeMarkdown(title: string, items: unknown[]): string[] {
  const lines = [
    "",
    `### ${title}`,
    "",
    `| 名称 | ${PLANE_FIELDS.map((key) => `\`${key}\``).join(" | ")} | 单位 | 来源 |`,
    `|---|${PLANE_FIELDS.map(() => "---").join("|")}|---|---|`,
  ];
  if (items.length === 0) {
    lines.push(
      `| ${GEOMETRY_EXPORT_MISSING} | ${PLANE_FIELDS.map(() => GEOMETRY_EXPORT_MISSING).join(" | ")} | ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_EXPORT_MISSING} |`,
    );
    return lines;
  }
  for (const item of items) {
    const plane = asRecord(item);
    lines.push(
      `| ${markdownCell(publishedText(plane?.name))} | ${PLANE_FIELDS.map((key) => markdownCell(publishedValue(plane?.[key]))).join(" | ")} | ${markdownCell(publishedText(plane?.length_unit))} | ${markdownCell(publishedText(plane?.source))} |`,
    );
  }
  return lines;
}

function schemeCsvRecords(sideKey: string, side: Record<string, unknown> | undefined): string[][] {
  const identity = sideIdentity(side);
  const scheme = asRecord(side?.scheme);
  const gltf = asRecord(side?.gltf);
  const extras = gltfExtras(gltf);
  const body = asRecord(scheme?.body);
  const size = asRecord(body?.size_m);
  const faces = asArray(body?.faces);
  const arrays = asArray(scheme?.solar_arrays);
  const radiators = asArray(scheme?.radiators);
  const envelope = asRecord(asRecord(scheme?.launch)?.envelope_m);
  const nodes = asArray(gltf?.nodes);
  const meshes = asArray(gltf?.meshes);
  const records: string[][] = [
    csvRecord("scheme", sideKey, identity, "scheme", publishedText(side?.id ?? scheme?.id), "scheme_id", publishedText(side?.id ?? scheme?.id), GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING),
  ];
  for (const key of BODY_SIZE_FIELDS) {
    records.push(
      csvRecord("body", sideKey, identity, "body", "body", `size_m.${key}`, publishedValue(size?.[key]), publishedText(size?.unit), publishedText(size?.source)),
    );
  }
  if (faces.length === 0) {
    records.push(csvRecord("face", sideKey, identity, "face", GEOMETRY_EXPORT_MISSING, "name", GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING));
  } else {
    for (const item of faces) {
      const face = asRecord(item);
      records.push(
        csvRecord("face", sideKey, identity, "face", publishedText(face?.name), "thermal_role", publishedText(face?.thermal_role), GEOMETRY_EXPORT_MISSING, publishedText(face?.source)),
      );
    }
  }
  records.push(...planeCsvRecords("solar_array", sideKey, identity, arrays));
  records.push(...planeCsvRecords("radiator", sideKey, identity, radiators));
  for (const key of ENVELOPE_FIELDS) {
    records.push(
      csvRecord("envelope", sideKey, identity, "envelope", "launch.envelope_m", `envelope_m.${key}`, publishedValue(envelope?.[key]), publishedText(envelope?.unit), publishedText(envelope?.source)),
    );
  }
  for (const key of GLTF_EXTRA_FIELDS) {
    records.push(
      csvRecord("gltf_meta", sideKey, identity, "gltf", publishedText(extras?.scheme_id), key, publishedText(extras?.[key]), publishedText(extras?.units), GEOMETRY_EXPORT_MISSING),
    );
  }
  if (nodes.length === 0) {
    records.push(csvRecord("gltf_node", sideKey, identity, "node", GEOMETRY_EXPORT_MISSING, "name", GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING));
  } else {
    nodes.forEach((item, index) => {
      const node = asRecord(item);
      records.push(
        csvRecord("gltf_node", sideKey, identity, "node", publishedText(node?.name), "name", publishedText(node?.name), GEOMETRY_EXPORT_MISSING, String(index + 1)),
      );
    });
  }
  if (meshes.length === 0) {
    records.push(csvRecord("gltf_mesh", sideKey, identity, "mesh", GEOMETRY_EXPORT_MISSING, "area_m2", GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING));
  } else {
    for (const item of meshes) {
      const mesh = asRecord(item);
      const meshExtras = meshPrimitiveExtras(mesh);
      records.push(
        csvRecord(
          "gltf_mesh",
          sideKey,
          identity,
          "mesh",
          publishedText(mesh?.name ?? meshExtras?.name),
          "area_m2",
          publishedValue(meshExtras?.area_m2),
          publishedText(extras?.units),
          publishedText(meshExtras?.role),
        ),
      );
    }
  }
  return records;
}

function planeCsvRecords(
  kind: "solar_array" | "radiator",
  sideKey: string,
  identity: SideIdentity,
  items: unknown[],
): string[][] {
  if (items.length === 0) {
    return [csvRecord(kind, sideKey, identity, kind, GEOMETRY_EXPORT_MISSING, "name", GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_MISSING)];
  }
  const records: string[][] = [];
  for (const item of items) {
    const plane = asRecord(item);
    const name = publishedText(plane?.name);
    records.push(csvRecord(kind, sideKey, identity, kind, name, "name", name, publishedText(plane?.length_unit), publishedText(plane?.source)));
    for (const key of PLANE_FIELDS) {
      records.push(
        csvRecord(kind, sideKey, identity, kind, name, key, publishedValue(plane?.[key]), publishedText(plane?.length_unit), publishedText(plane?.source)),
      );
    }
  }
  return records;
}

interface SideIdentity {
  scheme_id: string;
  frozen_identity: string;
  source_sha256: string;
  geometry_authority: string;
  output_marking: string;
  scientific_status: string;
}

function sideIdentity(side: Record<string, unknown> | undefined): SideIdentity {
  const scheme = asRecord(side?.scheme);
  const extras = gltfExtras(asRecord(side?.gltf));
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

function csvRecord(
  recordType: string,
  sideKey: string,
  identity: SideIdentity,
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

function honestyCsvRecord(): string[] {
  const note = [
    GEOMETRY_EXPORT_AUTHORITY_NOTE,
    GEOMETRY_EXPORT_HONESTY,
    "缺值保持 missing",
  ].join("；");
  return [
    "honesty",
    "只读摘要",
    note,
    GEOMETRY_EXPORT_MISSING,
    GEOMETRY_EXPORT_MISSING,
    GEOMETRY_EXPORT_MISSING,
    GEOMETRY_EXPORT_MISSING,
    GEOMETRY_EXPORT_MISSING,
    GEOMETRY_EXPORT_MISSING,
    GEOMETRY_EXPORT_MISSING,
    GEOMETRY_EXPORT_MISSING,
    GEOMETRY_EXPORT_AUTHORITY,
    "simulated",
    "unverified",
    "not_satisfied",
    "not_met",
  ];
}

function gltfExtras(gltf: Record<string, unknown> | undefined): Record<string, unknown> | undefined {
  const asset = asRecord(gltf?.asset);
  return asRecord(asset?.extras);
}

function meshPrimitiveExtras(mesh: Record<string, unknown> | undefined): Record<string, unknown> | undefined {
  const primitives = asArray(mesh?.primitives);
  const first = asRecord(primitives[0]);
  return asRecord(first?.extras);
}

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return isRecord(value) ? value : undefined;
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function publishedText(value: unknown): string {
  if (typeof value !== "string") return GEOMETRY_EXPORT_MISSING;
  const trimmed = value.trim();
  return trimmed.length === 0 ? GEOMETRY_EXPORT_MISSING : trimmed;
}

function publishedValue(value: unknown): string {
  if (typeof value === "string") return publishedText(value);
  if (typeof value === "number") return Number.isFinite(value) ? JSON.stringify(value) : GEOMETRY_EXPORT_MISSING;
  if (typeof value === "boolean") return value ? "true" : "false";
  if (Array.isArray(value)) {
    if (value.length === 0) return GEOMETRY_EXPORT_MISSING;
    return value.map((item) => publishedValue(item)).join(" ");
  }
  return GEOMETRY_EXPORT_MISSING;
}

function markdownCell(value: string): string {
  return publishedText(value)
    .replaceAll("|", "\\|")
    .replaceAll("\r\n", " ")
    .replaceAll("\n", " ")
    .replaceAll("\r", " ");
}
