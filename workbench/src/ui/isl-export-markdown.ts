import {
  ISL_EXPORT_MISSING,
  publishedReport,
} from "./isl-export-parse.ts";
import {
  markdownMissingCell as markdownCell,
  publishedMarking,
  publishedMissingText as publishedText,
  publishedStatus,
} from "./summary-export-format.ts";

/** 星间视线摘要必须带上的诚实边界。仿真不得写成测量。 */
export const ISL_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 高度和 LTAN 仍是方案输入。视线不进入能量账，也不是授权因素。 */
export const ISL_EXPORT_SCOPE_NOTE =
  "高度和 LTAN 仍是方案输入；视线不进入能量账，也不是授权因素；这不是星座运行台，也不是路由或调度。浏览器不求解距离或地球遮挡。";

/**
 * 把已发表星间视线夹具写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不求解距离或地球遮挡。
 */
export function formatISLExportMarkdown(published: unknown): string {
  const report = publishedReport(published);
  const lines: string[] = [
    "# 星间视线只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(report.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(report.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${ISL_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的星间视线夹具：方案冻结身份、源 SHA-256、已发表高度、LTAN、半长轴、倾角，以及链路距离、地球遮挡与几何视线。浏览器不求解距离或地球遮挡。缺值保持 missing。",
    "",
    "## 同一假定样本",
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`place_name\` | ${markdownCell(report.place_name)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`epoch\` | ${markdownCell(report.epoch)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`sample\` | ${markdownCell(report.sample)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`psi_rad\` | ${markdownCell(report.psi_rad)} | ${markdownCell(report.psi_unit)} | ${markdownCell(report.psi_source)} |`,
    `| \`spacecraft_count\` | ${markdownCell(report.spacecraft_count)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`link_count\` | ${markdownCell(report.link_count)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`earth_radius_m\` | ${markdownCell(report.earth_radius_m)} | ${markdownCell(report.earth_radius_unit)} | ${markdownCell(report.earth_radius_source)} |`,
    `| \`solar_declination_rad\` | ${markdownCell(report.solar_declination_rad)} | ${markdownCell(report.solar_declination_unit)} | ${markdownCell(report.solar_declination_source)} |`,
    `| \`frame\` | ${markdownCell(report.frame)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`catalog\` | ${markdownCell(report.catalog)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`next_pass\` | ${markdownCell(report.next_pass)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`energy_ledger\` | ${markdownCell(report.energy_ledger)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`authorized_factors\` | ${markdownCell(report.authorized_factors)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`orbit_inputs\` | ${markdownCell(report.orbit_inputs)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`role\` | ${markdownCell(report.role)} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    "",
  ];
  if (report.craft.length === 0) {
    lines.push(...craftMarkdown(undefined));
  } else {
    for (const craft of report.craft) lines.push(...craftMarkdown(craft));
  }
  if (report.links.length === 0) {
    lines.push(...linkMarkdown(undefined));
  } else {
    for (const link of report.links) lines.push(...linkMarkdown(link));
  }
  lines.push(ISL_EXPORT_SCOPE_NOTE, ISL_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

function craftMarkdown(craft: Record<string, string> | undefined): string[] {
  const schemeId = markdownCell(publishedText(craft?.scheme_id));
  return [
    `## ${schemeId}`,
    "",
    `- scheme_id: ${schemeId}`,
    `- 冻结身份: ${markdownCell(publishedText(craft?.frozen_identity))}`,
    `- 源 SHA-256: ${markdownCell(publishedText(craft?.source_sha256))}`,
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`altitude_m\` | ${markdownCell(publishedText(craft?.altitude_m))} | ${markdownCell(publishedText(craft?.altitude_unit))} | ${markdownCell(publishedText(craft?.altitude_source))} |`,
    `| \`ltan_h\` | ${markdownCell(publishedText(craft?.ltan_h))} | ${markdownCell(publishedText(craft?.ltan_unit))} | ${markdownCell(publishedText(craft?.ltan_source))} |`,
    `| \`node_kind\` | ${markdownCell(publishedText(craft?.node_kind))} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`semi_major_axis_m\` | ${markdownCell(publishedText(craft?.semi_major_axis_m))} | ${markdownCell(publishedText(craft?.semi_major_axis_unit))} | ${markdownCell(publishedText(craft?.semi_major_axis_marking))} |`,
    `| \`inclination_rad\` | ${markdownCell(publishedText(craft?.inclination_rad))} | ${markdownCell(publishedText(craft?.inclination_unit))} | ${markdownCell(publishedText(craft?.inclination_marking))} |`,
    "",
  ];
}

function linkMarkdown(link: Record<string, string> | undefined): string[] {
  const fromId = markdownCell(publishedText(link?.from_scheme_id));
  const toId = markdownCell(publishedText(link?.to_scheme_id));
  return [
    `## ${fromId} → ${toId}`,
    "",
    `- from_scheme_id: ${fromId}`,
    `- to_scheme_id: ${toId}`,
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`range_m\` | ${markdownCell(publishedText(link?.range_m))} | ${markdownCell(publishedText(link?.range_unit))} | ${markdownCell(publishedText(link?.range_marking))} |`,
    `| \`earth_occulted\` | ${markdownCell(publishedText(link?.earth_occulted))} | ${ISL_EXPORT_MISSING} | ${ISL_EXPORT_MISSING} |`,
    `| \`geometric_los\` | ${markdownCell(publishedText(link?.geometric_los))} | ${ISL_EXPORT_MISSING} | ${markdownCell(publishedText(link?.geometric_los_marking))} |`,
    "",
  ];
}
