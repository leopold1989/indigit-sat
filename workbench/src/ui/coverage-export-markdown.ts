import { COVERAGE_EXPORT_MISSING, publishedReport } from "./coverage-export-parse.ts";
import {
  markdownMissingCell as markdownCell,
  publishedMarking,
  publishedMissingText as publishedText,
  publishedStatus,
} from "./summary-export-format.ts";
import { COVERAGE_EXPORT_HONESTY, COVERAGE_EXPORT_SCOPE_NOTE } from "./coverage-export-constants.ts";

function schemeMarkdown(scheme: Record<string, string> | undefined): string[] {
  const schemeId = markdownCell(publishedText(scheme?.scheme_id));
  return [
    `## ${schemeId}`,
    "",
    `- scheme_id: ${schemeId}`,
    `- access_id: ${markdownCell(publishedText(scheme?.access_id))}`,
    `- 冻结身份: ${markdownCell(publishedText(scheme?.frozen_identity))}`,
    `- 源 SHA-256: ${markdownCell(publishedText(scheme?.source_sha256))}`,
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`altitude_m\` | ${markdownCell(publishedText(scheme?.altitude_m))} | ${markdownCell(publishedText(scheme?.altitude_unit))} | ${markdownCell(publishedText(scheme?.altitude_source))} |`,
    `| \`ltan_h\` | ${markdownCell(publishedText(scheme?.ltan_h))} | ${markdownCell(publishedText(scheme?.ltan_unit))} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`node_kind\` | ${markdownCell(publishedText(scheme?.node_kind))} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`sun_elevation_rad\` | ${markdownCell(publishedText(scheme?.sun_elevation_rad))} | ${markdownCell(publishedText(scheme?.sun_elevation_unit))} | ${markdownCell(publishedText(scheme?.sun_elevation_marking))} |`,
    "",
    "| 字段 | 已发表结论 |",
    "|---|---|",
    `| \`geometry_reachable\` | ${markdownCell(publishedText(scheme?.geometry_reachable))} |`,
    `| \`lighting_verdict\` | ${markdownCell(publishedText(scheme?.lighting_verdict))} |`,
    `| \`lighting_label\` | ${markdownCell(publishedText(scheme?.lighting_label))} |`,
    `| \`lighting_poor\` | ${markdownCell(publishedText(scheme?.lighting_poor))} |`,
    `| \`coverage\` | ${markdownCell(publishedText(scheme?.coverage))} |`,
    `| \`access_source\` | ${markdownCell(publishedText(scheme?.access_source))} |`,
    "",
  ];
}

/**
 * 把已发表覆盖与重访夹具写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不从轨道周期或 TLE 推算重访。
 */
export function formatCoverageExportMarkdown(published: unknown): string {
  const report = publishedReport(published);
  const schemes = report.schemes;
  const lines: string[] = [
    "# 覆盖与重访只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(report.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(report.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${COVERAGE_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的覆盖与重访夹具：方案冻结身份、区域几何可达与光照结论、目标太阳高度，以及重访间隔。浏览器不求解覆盖，不重算重访，也不从轨道周期或 TLE 推算间隔。缺值保持 missing。",
    "",
    "## 同一假定区域",
    "",
    "| 字段 | 已发表值 | 单位 | 来源 |",
    "|---|---|---|---|",
    `| \`same_target\` | ${markdownCell(report.same_target)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`place_name\` | ${markdownCell(report.place_name)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`epoch\` | ${markdownCell(report.epoch)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`target_orbit_angle_rad\` | ${markdownCell(report.target_orbit_angle_rad)} | ${markdownCell(report.target_orbit_angle_unit)} | ${markdownCell(report.target_orbit_angle_source)} |`,
    `| \`target_cross_track_rad\` | ${markdownCell(report.target_cross_track_rad)} | ${markdownCell(report.target_cross_track_unit)} | ${markdownCell(report.target_cross_track_source)} |`,
    `| \`published_access_count\` | ${markdownCell(report.published_access_count)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`coverage_count\` | ${markdownCell(report.coverage_count)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`revisit_interval_s\` | ${markdownCell(report.revisit_interval_s)} | ${markdownCell(report.revisit_interval_unit)} | ${markdownCell(report.revisit_interval_source)} |`,
    `| \`energy_ledger\` | ${markdownCell(report.energy_ledger)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`authorized_factors\` | ${markdownCell(report.authorized_factors)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    `| \`orbit_inputs\` | ${markdownCell(report.orbit_inputs)} | ${COVERAGE_EXPORT_MISSING} | ${COVERAGE_EXPORT_MISSING} |`,
    "",
  ];
  if (schemes.length === 0) {
    lines.push(...schemeMarkdown(undefined));
  } else {
    for (const scheme of schemes) lines.push(...schemeMarkdown(scheme));
  }
  lines.push(COVERAGE_EXPORT_SCOPE_NOTE, COVERAGE_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}