import { csvField } from "../csv.ts";
import { isRecord } from "../json.ts";

/** 来源账本摘要必须带上的诚实边界。仿真不得写成测量。 */
export const PROVENANCE_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 只转写已发表离线夹具。不是科学验收，也不是实测认证。 */
export const PROVENANCE_EXPORT_SCOPE_NOTE =
  "仅转写已发表离线夹具，不构成科学验收或实测认证。";

export const PROVENANCE_EXPORT_MARKDOWN_FILENAME = "indigit-sat-provenance.md";
export const PROVENANCE_EXPORT_CSV_FILENAME = "indigit-sat-provenance.csv";
export const PROVENANCE_EXPORT_MISSING = "missing";
export const PROVENANCE_EXPORT_ITEM_COUNT = 30;

export const PROVENANCE_EXPORT_CSV_HEADER = [
  "record_type",
  "item_index",
  "label",
  "scheme",
  "value",
  "unit",
  "source",
  "frame",
  "domain",
  "uncertainty",
  "origin",
  "frozen_identity",
  "frozen_state",
  "scheme_id",
  "source_sha256",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

const SIDES = [
  { key: "scheme_a", label: "方案 A" },
  { key: "scheme_b", label: "方案 B" },
] as const;

export function provenanceExportMarkdownFilename(): string {
  return PROVENANCE_EXPORT_MARKDOWN_FILENAME;
}

export function provenanceExportCsvFilename(): string {
  return PROVENANCE_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表来源账本、方案 A/B 冻结身份与科学状态写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算，不补造。
 */
export function formatProvenanceExportMarkdown(published: unknown): string {
  const doc = asRecord(published);
  const items = asArray(doc?.items);
  const lines: string[] = [
    "# 来源账本只读摘要",
    "",
    "- 输出标记: `simulated`",
    "- 科学状态: `unverified`",
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${PROVENANCE_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的来源账本、方案 A / B 冻结身份与科学状态。浏览器不重算，不补造。缺值保持 missing。",
    "",
  ];
  for (const side of SIDES) {
    lines.push(...schemeMarkdown(side.label, asRecord(doc?.[side.key]), doc));
  }
  lines.push(
    "## 来源条目",
    "",
    "| 序号 | 标签 | 方案 | 已发表值 | 单位 | 来源 | 参考系或作用点 | 适用域 | 不确定度 | 原始来源 | 冻结身份 | 冻结状态 |",
    "|---|---|---|---|---|---|---|---|---|---|---|---|",
  );
  if (items.length === 0) {
    lines.push(
      `| ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} |`,
    );
  } else {
    items.forEach((item, index) => {
      const row = asRecord(item);
      lines.push(
        `| ${String(index + 1)} | ${markdownCell(publishedText(row?.label))} | ${markdownCell(publishedText(row?.scheme))} | ${markdownCell(publishedText(row?.valueText ?? row?.value_text ?? row?.value))} | ${markdownCell(publishedText(row?.unit))} | ${markdownCell(publishedText(row?.source))} | ${markdownCell(publishedText(row?.frame))} | ${markdownCell(publishedText(row?.domain))} | ${markdownCell(publishedText(row?.uncertainty))} | ${markdownCell(publishedText(row?.origin))} | ${markdownCell(publishedText(row?.frozenIdentity ?? row?.frozen_identity))} | ${markdownCell(publishedText(row?.frozenState ?? row?.frozen_state))} |`,
      );
    });
  }
  lines.push("", PROVENANCE_EXPORT_SCOPE_NOTE, PROVENANCE_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

/**
 * 把已发表来源账本写成 CSV。
 * 字段按 RFC 4180 转义。空夹具仍保留表头，并另写一行与表头同列的诚实说明。
 */
export function formatProvenanceExportCsv(published: unknown): string {
  const doc = asRecord(published);
  const records: string[][] = [PROVENANCE_EXPORT_CSV_HEADER.map((name) => name)];
  for (const side of SIDES) {
    records.push(schemeCsvRecord(side.key, asRecord(doc?.[side.key]), doc));
  }
  const items = asArray(doc?.items);
  if (items.length === 0) {
    records.push(itemCsvRecord(PROVENANCE_EXPORT_MISSING, undefined, doc));
  } else {
    items.forEach((item, index) => {
      records.push(itemCsvRecord(String(index + 1), asRecord(item), doc));
    });
  }
  records.push(honestyCsvRecord());
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

function schemeMarkdown(
  label: string,
  side: Record<string, unknown> | undefined,
  doc: Record<string, unknown> | undefined,
): string[] {
  return [
    `## ${label}`,
    "",
    `- scheme_id: ${publishedText(side?.id)}`,
    `- 冻结身份: ${publishedText(side?.frozen_identity ?? side?.frozenIdentity)}`,
    `- 源 SHA-256: ${publishedText(side?.source_sha256 ?? side?.sourceSha256)}`,
    `- 输出标记: \`${publishedText(side?.output_marking ?? doc?.output_marking)}\``,
    `- 科学状态: \`${publishedText(side?.scientific_status ?? doc?.scientific_status)}\``,
    "",
  ];
}

function schemeCsvRecord(
  sideKey: string,
  side: Record<string, unknown> | undefined,
  doc: Record<string, unknown> | undefined,
): string[] {
  return [
    "scheme",
    PROVENANCE_EXPORT_MISSING,
    sideKey === "scheme_a" ? "方案 A" : "方案 B",
    publishedText(side?.id),
    publishedText(side?.frozen_identity ?? side?.frozenIdentity),
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    publishedText(side?.frozen_identity ?? side?.frozenIdentity),
    PROVENANCE_EXPORT_MISSING,
    publishedText(side?.id),
    publishedText(side?.source_sha256 ?? side?.sourceSha256),
    publishedMarking(side?.output_marking ?? doc?.output_marking),
    publishedStatus(side?.scientific_status ?? doc?.scientific_status),
    "not_satisfied",
    "not_met",
  ];
}

function itemCsvRecord(
  index: string,
  item: Record<string, unknown> | undefined,
  doc: Record<string, unknown> | undefined,
): string[] {
  return [
    "item",
    index,
    publishedText(item?.label),
    publishedText(item?.scheme),
    publishedText(item?.valueText ?? item?.value_text ?? item?.value),
    publishedText(item?.unit),
    publishedText(item?.source),
    publishedText(item?.frame),
    publishedText(item?.domain),
    publishedText(item?.uncertainty),
    publishedText(item?.origin),
    publishedText(item?.frozenIdentity ?? item?.frozen_identity),
    publishedText(item?.frozenState ?? item?.frozen_state),
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    publishedMarking(doc?.output_marking),
    publishedStatus(doc?.scientific_status),
    "not_satisfied",
    "not_met",
  ];
}

function honestyCsvRecord(): string[] {
  const note = [PROVENANCE_EXPORT_SCOPE_NOTE, PROVENANCE_EXPORT_HONESTY, "缺值保持 missing"].join("；");
  return [
    "honesty",
    "只读摘要",
    note,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    PROVENANCE_EXPORT_MISSING,
    "simulated",
    "unverified",
    "not_satisfied",
    "not_met",
  ];
}

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return isRecord(value) ? value : undefined;
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function publishedText(value: unknown): string {
  if (typeof value !== "string") return PROVENANCE_EXPORT_MISSING;
  const trimmed = value.trim();
  if (trimmed.length === 0 || trimmed === "缺失") return PROVENANCE_EXPORT_MISSING;
  return trimmed;
}

function publishedMarking(value: unknown): string {
  const text = publishedText(value);
  return text === PROVENANCE_EXPORT_MISSING ? "simulated" : text;
}

function publishedStatus(value: unknown): string {
  const text = publishedText(value);
  return text === PROVENANCE_EXPORT_MISSING ? "unverified" : text;
}

function markdownCell(value: string): string {
  return publishedText(value)
    .replaceAll("|", "\\|")
    .replaceAll("\r\n", " ")
    .replaceAll("\n", " ")
    .replaceAll("\r", " ");
}
