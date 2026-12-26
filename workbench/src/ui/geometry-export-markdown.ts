import { asArray, asRecord, markdownCell, publishedText } from "./summary-export-format.ts";
import {
  GEOMETRY_BODY_SIZE_FIELDS,
  GEOMETRY_ENVELOPE_FIELDS,
  GEOMETRY_EXPORT_MISSING,
  GEOMETRY_GLTF_EXTRA_FIELDS,
  GEOMETRY_PLANE_FIELDS,
  geometryExportPublishedValue,
  geometryGltfExtras,
  geometryMeshPrimitiveExtras,
} from "./geometry-export-parse.ts";

export function schemeMarkdownSections(label: string, side: Record<string, unknown> | undefined): string[] {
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
