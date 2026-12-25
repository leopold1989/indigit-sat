import { csvField } from "../csv.ts";
import { isRecord } from "../json.ts";
import { parseCompare } from "../parse-compare.ts";
import type { ParsedCompare } from "../types.ts";

/** 导热网络摘要必须带上的诚实边界。仿真不得写成测量。 */
export const CONDUCTANCE_NETWORK_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

/** 这份对照不是科学验收。浏览器不解这个网络。 */
export const CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE =
  "这不是科学验收。浏览器不解这个网络。这份已发表的线性导热网络对照不是第三十一个授权因素，也不是一般 N 节点热网络。不声称 SAT-REQ-007 或 Stage F 通过。";

export const CONDUCTANCE_NETWORK_EXPORT_MARKDOWN_FILENAME = "indigit-sat-conductance-network.md";
export const CONDUCTANCE_NETWORK_EXPORT_CSV_FILENAME = "indigit-sat-conductance-network.csv";
export const CONDUCTANCE_NETWORK_EXPORT_MISSING = "missing";

export const CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER = [
  "record_type",
  "model_id",
  "scientific_status",
  "output_marking",
  "node_kind",
  "beta_mapping",
  "difference_class",
  "single_factor",
  "scheme_a_id",
  "scheme_a_frozen_identity",
  "scheme_a_source_sha256",
  "scheme_b_id",
  "scheme_b_frozen_identity",
  "scheme_b_source_sha256",
  "changed_inputs",
  "samples_per_orbit",
  "sample_span",
  "shared_sample_times",
  "sample_psi_formula",
  "sample_times_sha256",
  "sample_psi_first_rad",
  "sample_psi_last_rad",
  "refinement_samples",
  "refinement_marking",
  "eclipse_verdict_a",
  "eclipse_verdict_b",
  "section",
  "quantity",
  "unit",
  "marking",
  "scheme",
  "role",
  "sign",
  "owner",
  "scheme_a",
  "scheme_b",
  "difference",
  "base_samples",
  "fine_samples",
  "base",
  "fine",
  "abs_delta",
  "sat_req_007",
  "stage_f",
] as const;

const HEADER_FIELDS = [
  ["model_id", "modelId"],
  ["scientific_status", "scientificStatus"],
  ["output_marking", "outputMarking"],
  ["node_kind", "nodeKind"],
  ["beta_mapping", "betaMapping"],
  ["difference_class", "differenceClass"],
  ["single_factor", "singleFactor"],
  ["scheme_a_id", "schemeAId"],
  ["scheme_a_frozen_identity", "schemeAFrozenIdentity"],
  ["scheme_a_source_sha256", "schemeASourceSha256"],
  ["scheme_b_id", "schemeBId"],
  ["scheme_b_frozen_identity", "schemeBFrozenIdentity"],
  ["scheme_b_source_sha256", "schemeBSourceSha256"],
  ["changed_inputs", "changedInputs"],
  ["samples_per_orbit", "samplesPerOrbit"],
  ["sample_span", "sampleSpan"],
  ["shared_sample_times", "sharedSampleTimes"],
  ["sample_psi_formula", "samplePsiFormula"],
  ["sample_times_sha256", "sampleTimesSha256"],
  ["sample_psi_first_rad", "samplePsiFirstRad"],
  ["sample_psi_last_rad", "samplePsiLastRad"],
  ["refinement_samples", "refinementSamples"],
  ["refinement_marking", "refinementMarking"],
  ["eclipse_verdict_a", "eclipseVerdictA"],
  ["eclipse_verdict_b", "eclipseVerdictB"],
] as const;

const COMPARE_ROW_FIELDS = [
  ["quantity", "name"],
  ["unit", "unit"],
  ["marking", "marking"],
  ["scheme_a", "schemeA"],
  ["scheme_b", "schemeB"],
  ["difference", "difference"],
] as const;

const LEDGER_ROW_FIELDS = [
  ["quantity", "name"],
  ["unit", "unit"],
  ["role", "role"],
  ["sign", "sign"],
  ["owner", "owner"],
  ["marking", "marking"],
  ["scheme_a", "schemeA"],
  ["scheme_b", "schemeB"],
  ["difference", "difference"],
] as const;

const REFINEMENT_ROW_FIELDS = [
  ["quantity", "name"],
  ["unit", "unit"],
  ["scheme", "scheme"],
  ["base_samples", "baseSamples"],
  ["fine_samples", "fineSamples"],
  ["base", "base"],
  ["fine", "fine"],
  ["abs_delta", "absDelta"],
] as const;

export function conductanceNetworkExportMarkdownFilename(): string {
  return CONDUCTANCE_NETWORK_EXPORT_MARKDOWN_FILENAME;
}

export function conductanceNetworkExportCsvFilename(): string {
  return CONDUCTANCE_NETWORK_EXPORT_CSV_FILENAME;
}

/**
 * 把已发表导热网络对照写成中文 Markdown 只读摘要。
 * 只抄真实存在的字段。缺值保持 missing。不重算，不把原文再解析成浮点数。
 */
export function formatConductanceNetworkExportMarkdown(published: unknown): string {
  const record = publishedRecord(published);
  const lines: string[] = [
    "# 导热网络只读摘要",
    "",
    `- 输出标记: \`${publishedMarking(record.output_marking)}\``,
    `- 科学状态: \`${publishedStatus(record.scientific_status)}\``,
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    `- 说明: ${CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE}`,
    "",
    "这些条目只抄工作台已经发表的导热网络对照夹具：对照头、两侧方案冻结身份、源 SHA-256、changed_inputs、样本网格身份，以及对照表、辅助量、账本、地影焦耳与时间细化里的已发表行。浏览器不解这个网络。缺值保持 missing。",
    "",
    "## 对照头",
    "",
    "| 字段 | 已发表值 |",
    "|---|---|",
    ...HEADER_FIELDS.map(([snake]) => `| \`${snake}\` | ${markdownCell(record[snake])} |`),
    "",
    ...schemeMarkdown("scheme_a", record.scheme_a_id, record.scheme_a_frozen_identity, record.scheme_a_source_sha256),
    ...schemeMarkdown("scheme_b", record.scheme_b_id, record.scheme_b_frozen_identity, record.scheme_b_source_sha256),
    "## 对照表",
    "",
    "| quantity | unit | marking | scheme_a | scheme_b | difference |",
    "|---|---|---|---|---|---|",
    ...compareMarkdownRows(record.rows),
    "",
    "## 辅助量",
    "",
    "| quantity | unit | marking | scheme_a | scheme_b | difference |",
    "|---|---|---|---|---|---|",
    ...compareMarkdownRows(record.auxiliary),
    "",
    "## 账本",
    "",
    "| quantity | unit | role | sign | owner | marking | scheme_a | scheme_b | difference |",
    "|---|---|---|---|---|---|---|---|---|",
    ...ledgerMarkdownRows(record.ledger),
    "",
    "## 地影能量",
    "",
    "| quantity | unit | role | sign | owner | marking | scheme_a | scheme_b | difference |",
    "|---|---|---|---|---|---|---|---|---|",
    ...ledgerMarkdownRows(record.eclipse_energy),
    "",
    `- eclipse_verdict scheme_a: ${markdownCell(record.eclipse_verdict_a)}`,
    `- eclipse_verdict scheme_b: ${markdownCell(record.eclipse_verdict_b)}`,
    "",
    "## 时间细化",
    "",
    "| quantity | unit | scheme | base_samples | fine_samples | base | fine | abs_delta |",
    "|---|---|---|---|---|---|---|---|",
    ...refinementMarkdownRows(record.refinement),
    "",
    CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE,
    CONDUCTANCE_NETWORK_EXPORT_HONESTY,
  ];
  return `${lines.join("\n")}\n`;
}

/**
 * 把已发表导热网络对照写成 CSV。
 * 对照头只写一次。对照行不重复适用域或注释。字段按 RFC 4180 转义。
 */
export function formatConductanceNetworkExportCsv(published: unknown): string {
  const record = publishedRecord(published);
  const records: string[][] = [CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.map((name) => name)];
  records.push(headerCsvRecord(record));
  records.push(schemeCsvRecord(record, "scheme_a"));
  records.push(schemeCsvRecord(record, "scheme_b"));
  if (record.rows.length === 0) {
    records.push(compareCsvRecord("value", undefined));
  } else {
    for (const row of record.rows) records.push(compareCsvRecord("value", row));
  }
  if (record.auxiliary.length === 0) {
    records.push(compareCsvRecord("auxiliary", undefined));
  } else {
    for (const row of record.auxiliary) records.push(compareCsvRecord("auxiliary", row));
  }
  if (record.ledger.length === 0) {
    records.push(ledgerCsvRecord("ledger", undefined));
  } else {
    for (const row of record.ledger) records.push(ledgerCsvRecord("ledger", row));
  }
  if (record.eclipse_energy.length === 0) {
    records.push(ledgerCsvRecord("eclipse_energy", undefined));
  } else {
    for (const row of record.eclipse_energy) records.push(ledgerCsvRecord("eclipse_energy", row));
  }
  if (record.refinement.length === 0) {
    records.push(refinementCsvRecord(undefined));
  } else {
    for (const row of record.refinement) records.push(refinementCsvRecord(row));
  }
  records.push(honestyCsvRecord());
  return `${records.map((row) => row.map(csvField).join(",")).join("\n")}\n`;
}

interface CompareExportRow {
  quantity: string;
  unit: string;
  marking: string;
  scheme_a: string;
  scheme_b: string;
  difference: string;
}

interface LedgerExportRow {
  quantity: string;
  unit: string;
  role: string;
  sign: string;
  owner: string;
  marking: string;
  scheme_a: string;
  scheme_b: string;
  difference: string;
}

interface RefinementExportRow {
  quantity: string;
  unit: string;
  scheme: string;
  base_samples: string;
  fine_samples: string;
  base: string;
  fine: string;
  abs_delta: string;
}

interface ConductanceNetworkExportRecord {
  model_id: string;
  scientific_status: string;
  output_marking: string;
  node_kind: string;
  beta_mapping: string;
  difference_class: string;
  single_factor: string;
  scheme_a_id: string;
  scheme_a_frozen_identity: string;
  scheme_a_source_sha256: string;
  scheme_b_id: string;
  scheme_b_frozen_identity: string;
  scheme_b_source_sha256: string;
  changed_inputs: string;
  samples_per_orbit: string;
  sample_span: string;
  shared_sample_times: string;
  sample_psi_formula: string;
  sample_times_sha256: string;
  sample_psi_first_rad: string;
  sample_psi_last_rad: string;
  refinement_samples: string;
  refinement_marking: string;
  eclipse_verdict_a: string;
  eclipse_verdict_b: string;
  rows: CompareExportRow[];
  auxiliary: CompareExportRow[];
  ledger: LedgerExportRow[];
  eclipse_energy: LedgerExportRow[];
  refinement: RefinementExportRow[];
}

function schemeMarkdown(side: string, id: string, frozen: string, source: string): string[] {
  return [
    `## ${markdownCell(id)}`,
    "",
    `- side: ${side}`,
    `- scheme_id: ${markdownCell(id)}`,
    `- 冻结身份: ${markdownCell(frozen)}`,
    `- 源 SHA-256: ${markdownCell(source)}`,
    "",
  ];
}

function compareMarkdownRows(rows: CompareExportRow[]): string[] {
  if (rows.length === 0) return [compareMarkdownRow(undefined)];
  return rows.map((row) => compareMarkdownRow(row));
}

function compareMarkdownRow(row: CompareExportRow | undefined): string {
  return `| ${markdownCell(publishedText(row?.quantity))} | ${markdownCell(publishedText(row?.unit))} | ${markdownCell(publishedText(row?.marking))} | ${markdownCell(publishedText(row?.scheme_a))} | ${markdownCell(publishedText(row?.scheme_b))} | ${markdownCell(publishedText(row?.difference))} |`;
}

function ledgerMarkdownRows(rows: LedgerExportRow[]): string[] {
  if (rows.length === 0) return [ledgerMarkdownRow(undefined)];
  return rows.map((row) => ledgerMarkdownRow(row));
}

function ledgerMarkdownRow(row: LedgerExportRow | undefined): string {
  return `| ${markdownCell(publishedText(row?.quantity))} | ${markdownCell(publishedText(row?.unit))} | ${markdownCell(publishedText(row?.role))} | ${markdownCell(publishedText(row?.sign))} | ${markdownCell(publishedText(row?.owner))} | ${markdownCell(publishedText(row?.marking))} | ${markdownCell(publishedText(row?.scheme_a))} | ${markdownCell(publishedText(row?.scheme_b))} | ${markdownCell(publishedText(row?.difference))} |`;
}

function refinementMarkdownRows(rows: RefinementExportRow[]): string[] {
  if (rows.length === 0) return [refinementMarkdownRow(undefined)];
  return rows.map((row) => refinementMarkdownRow(row));
}

function refinementMarkdownRow(row: RefinementExportRow | undefined): string {
  return `| ${markdownCell(publishedText(row?.quantity))} | ${markdownCell(publishedText(row?.unit))} | ${markdownCell(publishedText(row?.scheme))} | ${markdownCell(publishedText(row?.base_samples))} | ${markdownCell(publishedText(row?.fine_samples))} | ${markdownCell(publishedText(row?.base))} | ${markdownCell(publishedText(row?.fine))} | ${markdownCell(publishedText(row?.abs_delta))} |`;
}

function csvColumn(name: (typeof CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER)[number]): number {
  return CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.indexOf(name);
}

function blankCsvRecord(): string[] {
  return Array.from({ length: CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length }, () => CONDUCTANCE_NETWORK_EXPORT_MISSING);
}

function headerCsvRecord(record: ConductanceNetworkExportRecord): string[] {
  const row = blankCsvRecord();
  row[0] = "header";
  HEADER_FIELDS.forEach(([snake], index) => {
    row[index + 1] = record[snake];
  });
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}

function schemeCsvRecord(record: ConductanceNetworkExportRecord, side: "scheme_a" | "scheme_b"): string[] {
  const row = blankCsvRecord();
  row[0] = "scheme";
  row[2] = publishedStatus(record.scientific_status);
  row[3] = publishedMarking(record.output_marking);
  if (side === "scheme_a") {
    row[csvColumn("scheme_a_id")] = record.scheme_a_id;
    row[csvColumn("scheme_a_frozen_identity")] = record.scheme_a_frozen_identity;
    row[csvColumn("scheme_a_source_sha256")] = record.scheme_a_source_sha256;
  } else {
    row[csvColumn("scheme_b_id")] = record.scheme_b_id;
    row[csvColumn("scheme_b_frozen_identity")] = record.scheme_b_frozen_identity;
    row[csvColumn("scheme_b_source_sha256")] = record.scheme_b_source_sha256;
  }
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}

function compareCsvRecord(section: string, row: CompareExportRow | undefined): string[] {
  const out = blankCsvRecord();
  out[0] = section;
  out[26] = section;
  out[27] = publishedText(row?.quantity);
  out[28] = publishedText(row?.unit);
  out[29] = publishedText(row?.marking);
  out[34] = publishedText(row?.scheme_a);
  out[35] = publishedText(row?.scheme_b);
  out[36] = publishedText(row?.difference);
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return out;
}

function ledgerCsvRecord(section: string, row: LedgerExportRow | undefined): string[] {
  const out = blankCsvRecord();
  out[0] = section;
  out[26] = section;
  out[27] = publishedText(row?.quantity);
  out[28] = publishedText(row?.unit);
  out[29] = publishedText(row?.marking);
  out[31] = publishedText(row?.role);
  out[32] = publishedText(row?.sign);
  out[33] = publishedText(row?.owner);
  out[34] = publishedText(row?.scheme_a);
  out[35] = publishedText(row?.scheme_b);
  out[36] = publishedText(row?.difference);
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return out;
}

function refinementCsvRecord(row: RefinementExportRow | undefined): string[] {
  const out = blankCsvRecord();
  out[0] = "refinement";
  out[26] = "refinement";
  out[27] = publishedText(row?.quantity);
  out[28] = publishedText(row?.unit);
  out[30] = publishedText(row?.scheme);
  out[37] = publishedText(row?.base_samples);
  out[38] = publishedText(row?.fine_samples);
  out[39] = publishedText(row?.base);
  out[40] = publishedText(row?.fine);
  out[41] = publishedText(row?.abs_delta);
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  out[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return out;
}

function honestyCsvRecord(): string[] {
  const note = [CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE, CONDUCTANCE_NETWORK_EXPORT_HONESTY, "缺值保持 missing"].join("；");
  const row = blankCsvRecord();
  row[0] = "honesty";
  row[1] = "只读摘要";
  row[2] = note;
  row[3] = "simulated";
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 2] = "not_satisfied";
  row[CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length - 1] = "not_met";
  return row;
}

function publishedRecord(published: unknown): ConductanceNetworkExportRecord {
  if (typeof published === "string") return recordFromText(published);
  const doc = asRecord(published);
  if (typeof doc?.text === "string") return recordFromText(doc.text);
  return normalizeRecord(doc);
}

function recordFromText(text: string): ConductanceNetworkExportRecord {
  try {
    return recordFromParsed(parseCompare(text));
  } catch {
    return emptyRecord();
  }
}

function recordFromParsed(parsed: ParsedCompare): ConductanceNetworkExportRecord {
  return normalizeRecord({
    model_id: parsed.modelId,
    scientific_status: parsed.scientificStatus,
    output_marking: parsed.outputMarking,
    node_kind: parsed.nodeKind,
    beta_mapping: parsed.betaMapping,
    difference_class: parsed.differenceClass,
    single_factor: parsed.singleFactor,
    scheme_a_id: parsed.schemeA.id,
    scheme_a_frozen_identity: parsed.schemeA.frozenIdentity,
    scheme_a_source_sha256: parsed.schemeA.sourceSha256,
    scheme_b_id: parsed.schemeB.id,
    scheme_b_frozen_identity: parsed.schemeB.frozenIdentity,
    scheme_b_source_sha256: parsed.schemeB.sourceSha256,
    changed_inputs: parsed.changedInputs.length === 0 ? "none" : parsed.changedInputs.join(" "),
    samples_per_orbit: parsed.samplesPerOrbit,
    sample_span: parsed.sampleSpan,
    shared_sample_times: parsed.sharedSampleTimes,
    sample_psi_formula: parsed.samplePsiFormula,
    sample_times_sha256: parsed.sampleTimesSha256,
    sample_psi_first_rad: parsed.samplePsiFirstRad,
    sample_psi_last_rad: parsed.samplePsiLastRad,
    refinement_samples: parsed.refinementSamples,
    refinement_marking: parsed.refinementMarking,
    eclipse_verdict_a: parsed.eclipseVerdictA,
    eclipse_verdict_b: parsed.eclipseVerdictB,
    rows: parsed.rows.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      marking: row.marking,
      scheme_a: row.schemeA.raw,
      scheme_b: row.schemeB.raw,
      difference: row.difference.raw,
    })),
    auxiliary: parsed.auxiliary.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      marking: row.marking,
      scheme_a: row.schemeA.raw,
      scheme_b: row.schemeB.raw,
      difference: row.difference.raw,
    })),
    ledger: parsed.ledger.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      role: row.role,
      sign: row.sign,
      owner: row.owner,
      marking: row.marking,
      scheme_a: row.schemeA.raw,
      scheme_b: row.schemeB.raw,
      difference: row.difference.raw,
    })),
    eclipse_energy: parsed.eclipseEnergy.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      role: row.role,
      sign: row.sign,
      owner: row.owner,
      marking: row.marking,
      scheme_a: row.schemeA.raw,
      scheme_b: row.schemeB.raw,
      difference: row.difference.raw,
    })),
    refinement: parsed.refinement.map((row) => ({
      quantity: row.name,
      unit: row.unit,
      scheme: row.scheme,
      base_samples: row.baseSamples,
      fine_samples: row.fineSamples,
      base: row.base.raw,
      fine: row.fine.raw,
      abs_delta: row.absDelta.raw,
    })),
  });
}

function normalizeRecord(value: unknown): ConductanceNetworkExportRecord {
  const row = asRecord(value);
  const out = emptyRecord();
  const schemeA = asRecord(row?.schemeA) ?? asRecord(row?.scheme_a);
  const schemeB = asRecord(row?.schemeB) ?? asRecord(row?.scheme_b);
  for (const [snake, camel] of HEADER_FIELDS) {
    out[snake] = publishedField(row?.[snake] ?? row?.[camel]);
  }
  if (out.scheme_a_id === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_a_id = publishedField(schemeA?.id ?? schemeA?.scheme_id);
  }
  if (out.scheme_a_frozen_identity === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_a_frozen_identity = publishedField(schemeA?.frozenIdentity ?? schemeA?.frozen_identity);
  }
  if (out.scheme_a_source_sha256 === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_a_source_sha256 = publishedField(schemeA?.sourceSha256 ?? schemeA?.source_sha256);
  }
  if (out.scheme_b_id === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_b_id = publishedField(schemeB?.id ?? schemeB?.scheme_id);
  }
  if (out.scheme_b_frozen_identity === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_b_frozen_identity = publishedField(schemeB?.frozenIdentity ?? schemeB?.frozen_identity);
  }
  if (out.scheme_b_source_sha256 === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    out.scheme_b_source_sha256 = publishedField(schemeB?.sourceSha256 ?? schemeB?.source_sha256);
  }
  if (Array.isArray(row?.changedInputs) && out.changed_inputs === CONDUCTANCE_NETWORK_EXPORT_MISSING) {
    const items = row.changedInputs.filter((item): item is string => typeof item === "string" && item.trim().length > 0);
    out.changed_inputs = items.length === 0 ? "none" : items.join(" ");
  }
  out.rows = asArray(row?.rows).map((item) => normalizeCompareRow(item));
  out.auxiliary = asArray(row?.auxiliary).map((item) => normalizeCompareRow(item));
  out.ledger = asArray(row?.ledger).map((item) => normalizeLedgerRow(item));
  out.eclipse_energy = asArray(row?.eclipseEnergy ?? row?.eclipse_energy).map((item) => normalizeLedgerRow(item));
  out.refinement = asArray(row?.refinement).map((item) => normalizeRefinementRow(item));
  return out;
}

function normalizeCompareRow(value: unknown): CompareExportRow {
  const row = asRecord(value);
  const out: CompareExportRow = {
    quantity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    unit: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    marking: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    difference: CONDUCTANCE_NETWORK_EXPORT_MISSING,
  };
  for (const [snake, camel] of COMPARE_ROW_FIELDS) {
    out[snake] = publishedCell(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function normalizeLedgerRow(value: unknown): LedgerExportRow {
  const row = asRecord(value);
  const out: LedgerExportRow = {
    quantity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    unit: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    role: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sign: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    owner: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    marking: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    difference: CONDUCTANCE_NETWORK_EXPORT_MISSING,
  };
  for (const [snake, camel] of LEDGER_ROW_FIELDS) {
    out[snake] = publishedCell(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function normalizeRefinementRow(value: unknown): RefinementExportRow {
  const row = asRecord(value);
  const out: RefinementExportRow = {
    quantity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    unit: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    base_samples: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    fine_samples: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    base: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    fine: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    abs_delta: CONDUCTANCE_NETWORK_EXPORT_MISSING,
  };
  for (const [snake, camel] of REFINEMENT_ROW_FIELDS) {
    out[snake] = publishedCell(row?.[snake] ?? row?.[camel]);
  }
  return out;
}

function emptyRecord(): ConductanceNetworkExportRecord {
  return {
    model_id: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scientific_status: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    output_marking: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    node_kind: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    beta_mapping: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    difference_class: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    single_factor: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a_id: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a_frozen_identity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_a_source_sha256: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b_id: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b_frozen_identity: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    scheme_b_source_sha256: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    changed_inputs: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    samples_per_orbit: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_span: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    shared_sample_times: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_psi_formula: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_times_sha256: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_psi_first_rad: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    sample_psi_last_rad: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    refinement_samples: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    refinement_marking: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    eclipse_verdict_a: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    eclipse_verdict_b: CONDUCTANCE_NETWORK_EXPORT_MISSING,
    rows: [],
    auxiliary: [],
    ledger: [],
    eclipse_energy: [],
    refinement: [],
  };
}

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return isRecord(value) ? value : undefined;
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function publishedField(value: unknown): string {
  if (Array.isArray(value)) {
    const items = value.filter((item): item is string => typeof item === "string" && item.trim().length > 0);
    return items.length === 0 ? "none" : items.join(" ");
  }
  return publishedText(value);
}

function publishedCell(value: unknown): string {
  if (typeof value === "string") return publishedText(value);
  const row = asRecord(value);
  if (typeof row?.raw === "string") return publishedText(row.raw);
  return CONDUCTANCE_NETWORK_EXPORT_MISSING;
}

function publishedText(value: unknown): string {
  if (typeof value !== "string") return CONDUCTANCE_NETWORK_EXPORT_MISSING;
  const trimmed = value.trim();
  if (trimmed.length === 0 || trimmed === "缺失") return CONDUCTANCE_NETWORK_EXPORT_MISSING;
  return trimmed;
}

function publishedMarking(value: unknown): string {
  const text = publishedText(value);
  return text === CONDUCTANCE_NETWORK_EXPORT_MISSING ? "simulated" : text;
}

function publishedStatus(value: unknown): string {
  const text = publishedText(value);
  return text === CONDUCTANCE_NETWORK_EXPORT_MISSING ? "unverified" : text;
}

function markdownCell(value: string): string {
  return publishedText(value)
    .replaceAll("|", "\\|")
    .replaceAll("\r\n", " ")
    .replaceAll("\n", " ")
    .replaceAll("\r", " ");
}
