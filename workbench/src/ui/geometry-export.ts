import { csvField } from "../csv.ts";
import { asArray, asRecord, markdownCell, publishedText } from "./summary-export-format.ts";
import {
  GEOMETRY_BODY_SIZE_FIELDS,
  GEOMETRY_ENVELOPE_FIELDS,
  GEOMETRY_EXPORT_AUTHORITY,
  GEOMETRY_EXPORT_MISSING,
  GEOMETRY_EXPORT_SIDES,
  GEOMETRY_GLTF_EXTRA_FIELDS,
  GEOMETRY_PLANE_FIELDS,
  geometryExportPublishedValue,
  geometryGltfExtras,
  geometryMeshPrimitiveExtras,
  geometrySchemeCsvRecords,
} from "./geometry-export-parse.ts";

export { GEOMETRY_EXPORT_MISSING, GEOMETRY_EXPORT_AUTHORITY } from "./geometry-export-parse.ts";

/** 方案几何摘要必须带上的诚实边界。仿真不得写成测量。 */
export const GEOMETRY_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 几何权威与显示副本边界。不是 CAD 或 FreeCAD 详细结构件。 */
export const GEOMETRY_EXPORT_AUTHORITY_NOTE =
  "geometry_authority: parametric_scheme。仅代表参数化几何预览，非 CAD/FreeCAD 详细结构件。glTF 只是显示副本。";

export const GEOMETRY_EXPORT_MARKDOWN_FILENAME = "indigit-sat-geometry.md";
export const GEOMETRY_EXPORT_CSV_FILENAME = "indigit-sat-geometry.csv";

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
  for (const side of GEOMETRY_EXPORT_SIDES) {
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
  for (const side of GEOMETRY_EXPORT_SIDES) {
    records.push(...geometrySchemeCsvRecords(side.key, asRecord(doc?.[side.key])));
  }
  records.push(honestyCsvRecord());
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

function schemeMarkdown(label: string, side: Record<string, unknown> | undefined): string[] {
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
  for (const key of GEOMETRY_BODY_SIZE_FIELDS) {
    lines.push(
      `| \`size_m.${key}\` | ${markdownCell(geometryExportPublishedValue(size?.[key]))} | ${markdownCell(publishedText(size?.unit))} | ${markdownCell(publishedText(size?.source))} |`,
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
  for (const key of GEOMETRY_ENVELOPE_FIELDS) {
    lines.push(
      `| \`envelope_m.${key}\` | ${markdownCell(geometryExportPublishedValue(envelope?.[key]))} | ${markdownCell(publishedText(envelope?.unit))} | ${markdownCell(publishedText(envelope?.source))} |`,
    );
  }
  lines.push(
    "",
    "### glTF 元数据",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
  );
  for (const key of GEOMETRY_GLTF_EXTRA_FIELDS) {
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
      const meshExtras = geometryMeshPrimitiveExtras(mesh);
      lines.push(
        `| ${markdownCell(publishedText(mesh?.name ?? meshExtras?.name))} | ${markdownCell(publishedText(meshExtras?.role))} | ${markdownCell(geometryExportPublishedValue(meshExtras?.area_m2))} |`,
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
    `| 名称 | ${GEOMETRY_PLANE_FIELDS.map((key) => `\`${key}\``).join(" | ")} | 单位 | 来源 |`,
    `|---|${GEOMETRY_PLANE_FIELDS.map(() => "---").join("|")}|---|---|`,
  ];
  if (items.length === 0) {
    lines.push(
      `| ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_PLANE_FIELDS.map(() => GEOMETRY_EXPORT_MISSING).join(" | ")} | ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_EXPORT_MISSING} |`,
    );
    return lines;
  }
  for (const item of items) {
    const plane = asRecord(item);
    lines.push(
      `| ${markdownCell(publishedText(plane?.name))} | ${GEOMETRY_PLANE_FIELDS.map((key) => markdownCell(geometryExportPublishedValue(plane?.[key]))).join(" | ")} | ${markdownCell(publishedText(plane?.length_unit))} | ${markdownCell(publishedText(plane?.source))} |`,
    );
  }
  return lines;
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