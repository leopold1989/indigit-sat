import { csvField } from "../csv.ts";
import { asRecord } from "./summary-export-format.ts";
import { schemeMarkdownSections } from "./geometry-export-markdown.ts";
import {
  GEOMETRY_EXPORT_AUTHORITY,
  GEOMETRY_EXPORT_MISSING,
  GEOMETRY_EXPORT_SIDES,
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
    lines.push(...schemeMarkdownSections(side.label, asRecord(doc?.[side.key])));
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
