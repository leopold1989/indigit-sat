import { csvField } from "../csv.ts";
import {
  CASES_EXPORT_CSV_QUANTITIES,
  CASES_EXPORT_DIFFERENCE_CLASS,
  CASES_EXPORT_KEYS,
  CASES_EXPORT_MISSING,
  caseFactorText,
  caseQuantityForSlot,
  caseSlots,
  type CaseExportSlot,
} from "./cases-export-parse.ts";
import { markdownCell } from "./summary-export-format.ts";

export {
  CASES_EXPORT_DIFFERENCE_CLASS,
  CASES_EXPORT_KEYS,
  CASES_EXPORT_MISSING,
} from "./cases-export-parse.ts";

/** 命名工况摘要必须带上的诚实边界。仿真不得写成测量。 */
export const CASES_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

export const CASES_EXPORT_CLASS_NOTE =
  "difference_class: named_case。这不是单因素结论，也不是方案差值。";

export const CASES_EXPORT_MARKDOWN_FILENAME = "indigit-sat-cases.md";
export const CASES_EXPORT_CSV_FILENAME = "indigit-sat-cases.csv";

export const CASES_EXPORT_CSV_HEADER = [
  "record_type",
  "analysis_case",
  "analysis_case_label",
  "case_base",
  "difference_class",
  "single_factor",
  "scheme_a_id",
  "scheme_b_id",
  "scheme_a_frozen_identity",
  "scheme_b_frozen_identity",
  "scheme_a_source_sha256",
  "scheme_b_source_sha256",
  "changed_inputs",
  "case_factors",
  ...CASES_EXPORT_CSV_QUANTITIES.flatMap((name) => [`${name}_base`, `${name}_case`, `${name}_difference`]),
  "eclipse_verdict_base",
  "eclipse_verdict_case",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

export function casesExportMarkdownFilename(): string {
  return CASES_EXPORT_MARKDOWN_FILENAME;
}

export function casesExportCsvFilename(): string {
  return CASES_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表命名工况写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不写时间戳或绝对路径。
 */
export function formatCasesExportMarkdown(published: unknown): string {
  const slots = caseSlots(published);
  const lines: string[] = [
    "# 命名工况只读摘要",
    "",
    `- difference_class: \`${CASES_EXPORT_DIFFERENCE_CLASS}\``,
    `- 说明: ${CASES_EXPORT_CLASS_NOTE}`,
    "- 输出标记: `simulated`",
    "- 科学状态: `unverified`",
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    "",
    "这些条目只抄已经发表的 apply-case 夹具字段。浏览器不套用因素，不重算温度包络、发电或地影焦耳。缺值保持 missing。",
    "",
  ];
  for (const slot of slots) {
    const heading = slot.labelPublished === CASES_EXPORT_MISSING ? slot.label : slot.labelPublished;
    lines.push(`## ${markdownCell(heading)}`, "");
    if (!slot.present) {
      lines.push("当前工况夹具未发表或尚未载入。缺值保持 missing。", "");
    }
    lines.push(
      `- analysis_case: ${markdownCell(slot.analysisCase)}`,
      `- analysis_case_label: ${markdownCell(slot.labelPublished)}`,
      `- case_base: ${markdownCell(slot.caseBase)}`,
      `- difference_class: ${markdownCell(slot.differenceClass)}`,
      `- single_factor: ${markdownCell(slot.singleFactor)}`,
      `- 初态方案: ${markdownCell(slot.schemeAId)}`,
      `- 工况方案: ${markdownCell(slot.schemeBId)}`,
      `- 初态冻结身份: ${markdownCell(slot.schemeAIdentity)}`,
      `- 工况冻结身份: ${markdownCell(slot.schemeBIdentity)}`,
      `- 初态源 SHA-256: ${markdownCell(slot.schemeASha)}`,
      `- 工况源 SHA-256: ${markdownCell(slot.schemeBSha)}`,
      `- changed_inputs: ${markdownCell(slot.changedInputs)}`,
      `- 输出标记: \`${markdownCell(slot.outputMarking)}\``,
      `- 科学状态: \`${markdownCell(slot.scientificStatus)}\``,
      "",
      "### 假定因素",
      "",
      "| 因素 | 路径 | 假定值 | 单位 | 来源 |",
      "|---|---|---|---|---|",
    );
    if (slot.factors.length === 0) {
      lines.push("| missing | missing | missing | missing | missing |");
    } else {
      for (const factor of slot.factors) {
        lines.push(
          `| ${markdownCell(factor.factor)} | \`${markdownCell(factor.path)}\` | ${markdownCell(factor.value)} | ${markdownCell(factor.unit)} | ${markdownCell(factor.source)} |`,
        );
      }
    }
    lines.push(
      "",
      "### 已发表对照量",
      "",
      "| 量 | 单位 | 标记 | 初态 | 工况 | 工况差值 |",
      "|---|---|---|---|---|---|",
    );
    for (const row of slot.quantities) {
      lines.push(
        `| \`${markdownCell(row.name)}\` | ${markdownCell(row.unit)} | ${markdownCell(row.marking)} | ${markdownCell(row.base)} | ${markdownCell(row.named)} | ${markdownCell(row.difference)} |`,
      );
    }
    lines.push(
      "",
      `- eclipse_verdict 初态: ${markdownCell(slot.verdictA)}`,
      `- eclipse_verdict 工况: ${markdownCell(slot.verdictB)}`,
      "",
    );
  }
  lines.push(CASES_EXPORT_CLASS_NOTE, CASES_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

/**
 * 把已发表命名工况写成 CSV。
 * 字段按 RFC 4180 转义。始终保留三行工况槽位，并另写一行与表头同列的诚实说明。
 */
export function formatCasesExportCsv(published: unknown): string {
  const slots = caseSlots(published);
  const records: string[][] = [CASES_EXPORT_CSV_HEADER.map((name) => name)];
  for (const slot of slots) records.push(caseCsvRecord(slot));
  records.push(honestyCsvRecord(slots));
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

function caseCsvRecord(slot: CaseExportSlot): string[] {
  const cells = [
    "case",
    slot.analysisCase,
    slot.labelPublished,
    slot.caseBase,
    slot.differenceClass,
    slot.singleFactor,
    slot.schemeAId,
    slot.schemeBId,
    slot.schemeAIdentity,
    slot.schemeBIdentity,
    slot.schemeASha,
    slot.schemeBSha,
    slot.changedInputs,
    caseFactorText(slot.factors),
  ];
  for (const name of CASES_EXPORT_CSV_QUANTITIES) {
    const row = caseQuantityForSlot(slot, name);
    cells.push(row.base, row.named, row.difference);
  }
  cells.push(
    slot.verdictA,
    slot.verdictB,
    slot.outputMarking === CASES_EXPORT_MISSING ? "simulated" : slot.outputMarking,
    slot.scientificStatus === CASES_EXPORT_MISSING ? "unverified" : slot.scientificStatus,
    "not_satisfied",
    "not_met",
  );
  return cells;
}

function honestyCsvRecord(slots: readonly CaseExportSlot[]): string[] {
  const loaded = slots.filter((slot) => slot.present).length;
  const note = [
    `已发表 ${String(loaded)} / ${String(CASES_EXPORT_KEYS.length)}`,
    CASES_EXPORT_CLASS_NOTE,
    CASES_EXPORT_HONESTY,
  ].join("；");
  const row = CASES_EXPORT_CSV_HEADER.map(() => CASES_EXPORT_MISSING);
  row[0] = "honesty";
  row[1] = "只读摘要";
  row[2] = note;
  row[4] = CASES_EXPORT_DIFFERENCE_CLASS;
  row[row.length - 4] = "simulated";
  row[row.length - 3] = "unverified";
  row[row.length - 2] = "not_satisfied";
  row[row.length - 1] = "not_met";
  return row;
}