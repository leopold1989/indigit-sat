import {
  markdownMissingCell as markdownCell,
  publishedMissingText as publishedText,
} from "./summary-export-format.ts";
import { LAUNCH_EXPORT_MISSING } from "./launch-export-constants.ts";

export function reportMarkdown(report: Record<string, string> | undefined): string[] {
  const schemeId = markdownCell(publishedText(report?.scheme_id));
  return [
    `## ${schemeId}`,
    "",
    `- scheme_id: ${schemeId}`,
    `- 冻结身份: ${markdownCell(publishedText(report?.frozen_identity))}`,
    `- 源 SHA-256: ${markdownCell(publishedText(report?.source_sha256))}`,
    `- 角色: ${markdownCell(publishedText(report?.role))}`,
    `- 输出标记: \`${markdownCell(publishedText(report?.output_marking))}\``,
    `- 科学状态: \`${markdownCell(publishedText(report?.scientific_status))}\``,
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`mass_kg\` | ${markdownCell(publishedText(report?.mass_kg))} | ${markdownCell(publishedText(report?.mass_unit))} | ${markdownCell(publishedText(report?.mass_source))} |`,
    `| \`envelope_x_m\` | ${markdownCell(publishedText(report?.envelope_x_m))} | ${markdownCell(publishedText(report?.envelope_unit))} | ${markdownCell(publishedText(report?.envelope_source))} |`,
    `| \`envelope_y_m\` | ${markdownCell(publishedText(report?.envelope_y_m))} | ${markdownCell(publishedText(report?.envelope_unit))} | ${markdownCell(publishedText(report?.envelope_source))} |`,
    `| \`envelope_z_m\` | ${markdownCell(publishedText(report?.envelope_z_m))} | ${markdownCell(publishedText(report?.envelope_unit))} | ${markdownCell(publishedText(report?.envelope_source))} |`,
    `| \`injection_altitude_m\` | ${markdownCell(publishedText(report?.injection_altitude_m))} | ${markdownCell(publishedText(report?.injection_altitude_unit))} | ${markdownCell(publishedText(report?.injection_altitude_source))} |`,
    `| \`injection_ltan_h\` | ${markdownCell(publishedText(report?.injection_ltan_h))} | ${markdownCell(publishedText(report?.injection_ltan_unit))} | ${markdownCell(publishedText(report?.injection_ltan_source))} |`,
    `| \`injection_node_kind\` | ${markdownCell(publishedText(report?.injection_node_kind))} | ${LAUNCH_EXPORT_MISSING} | ${markdownCell(publishedText(report?.injection_ltan_source))} |`,
    `| \`scheme_altitude_m\` | ${markdownCell(publishedText(report?.scheme_altitude_m))} | ${markdownCell(publishedText(report?.scheme_altitude_unit))} | ${LAUNCH_EXPORT_MISSING} |`,
    `| \`scheme_ltan_h\` | ${markdownCell(publishedText(report?.scheme_ltan_h))} | ${markdownCell(publishedText(report?.scheme_ltan_unit))} | ${LAUNCH_EXPORT_MISSING} |`,
    `| \`scheme_node_kind\` | ${markdownCell(publishedText(report?.scheme_node_kind))} | ${LAUNCH_EXPORT_MISSING} | ${LAUNCH_EXPORT_MISSING} |`,
    "",
    "| 字段 | 已发表结论 |",
    "|---|---|",
    `| \`altitude_agreement\` | ${markdownCell(publishedText(report?.altitude_agreement))} |`,
    `| \`ltan_agreement\` | ${markdownCell(publishedText(report?.ltan_agreement))} |`,
    `| \`injection_consistency\` | ${markdownCell(publishedText(report?.injection_consistency))} |`,
    `| \`disagreement\` | ${markdownCell(publishedText(report?.disagreement))} |`,
    `| \`orbit_inputs\` | ${markdownCell(publishedText(report?.orbit_inputs))} |`,
    `| \`energy_ledger\` | ${markdownCell(publishedText(report?.energy_ledger))} |`,
    `| \`authorized_factors\` | ${markdownCell(publishedText(report?.authorized_factors))} |`,
    `| \`mass_properties\` | ${markdownCell(publishedText(report?.mass_properties))} |`,
    "",
  ];
}