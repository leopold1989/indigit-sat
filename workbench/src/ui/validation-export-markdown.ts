import {
  VALIDATION_EXPORT_LEDGER_FIELDS,
  publishedRecord,
  type ValidationExportRow,
  type ValidationExportScheme,
} from "./validation-export-parse.ts";
import {
  markdownMissingCell as markdownCell,
  publishedMarking,
  publishedMissingText as publishedText,
  publishedStatus,
} from "./summary-export-format.ts";

/** 验证清单摘要必须带上的诚实边界。仿真不得写成测量。 */
export const VALIDATION_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 这份台账不是科学验收。浏览器不计算误差、残差或验证。 */
export const VALIDATION_EXPORT_SCOPE_NOTE =
  "这份台账不是科学验收。浏览器不计算误差、残差或验证。参考测量、误差和不确定度保持 missing。不声称 SAT-REQ-007 或 Stage F 通过。";

/**
 * 把已发表验证清单写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算，不把原文再解析成浮点数。
 */
export function formatValidationExportMarkdown(published: unknown): string {
  const record = publishedRecord(published);
  const lines: string[] = [
    "# 验证清单只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(record.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(record.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${VALIDATION_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的验证清单夹具：台账头、方案冻结身份、源 SHA-256，以及每一行已发表量。同一已发表量若同时出现在对照表和能量账，两行都保留原文。浏览器不计算误差、残差或验证。缺值保持 missing。",
    "",
    "## 台账",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
    ...VALIDATION_EXPORT_LEDGER_FIELDS.map(([snake]) => `| \`${snake}\` | ${markdownCell(record[snake])} |`),
    "",
  ];
  if (record.schemes.length === 0) {
    lines.push(...schemeMarkdown(undefined));
  } else {
    for (const scheme of record.schemes) lines.push(...schemeMarkdown(scheme));
  }
  lines.push(VALIDATION_EXPORT_SCOPE_NOTE, VALIDATION_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

function schemeMarkdown(scheme: ValidationExportScheme | undefined): string[] {
  const schemeId = markdownCell(publishedText(scheme?.scheme_id));
  const lines = [
    `## ${schemeId}`,
    "",
    `- scheme_id: ${schemeId}`,
    `- 冻结身份: ${markdownCell(publishedText(scheme?.frozen_identity))}`,
    `- 源 SHA-256: ${markdownCell(publishedText(scheme?.source_sha256))}`,
    `- node_kind: ${markdownCell(publishedText(scheme?.node_kind))}`,
    `- 输出标记: \`${markdownCell(publishedText(scheme?.output_marking))}\``,
    `- 科学状态: \`${markdownCell(publishedText(scheme?.scientific_status))}\``,
    "",
    "| group | quantity | unit | model_output | output_marking | scientific_status | reference_measurement | error | uncertainty | calibration_source | validation_source |",
    "|---|---|---|---|---|---|---|---|---|---|---|",
  ];
  const rows = scheme?.rows ?? [];
  if (rows.length === 0) {
    lines.push(inventoryMarkdownRow(undefined));
  } else {
    for (const row of rows) lines.push(inventoryMarkdownRow(row));
  }
  lines.push("");
  return lines;
}

function inventoryMarkdownRow(row: ValidationExportRow | undefined): string {
  return `| ${markdownCell(publishedText(row?.group))} | ${markdownCell(publishedText(row?.quantity))} | ${markdownCell(publishedText(row?.unit))} | ${markdownCell(publishedText(row?.model_output))} | ${markdownCell(publishedText(row?.output_marking))} | ${markdownCell(publishedText(row?.scientific_status))} | ${markdownCell(publishedText(row?.reference_measurement))} | ${markdownCell(publishedText(row?.error))} | ${markdownCell(publishedText(row?.uncertainty))} | ${markdownCell(publishedText(row?.calibration_source))} | ${markdownCell(publishedText(row?.validation_source))} |`;
}
