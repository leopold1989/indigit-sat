import { csvField } from "../csv.ts";
import { isRecord } from "../json.ts";

/** 命名工况摘要必须带上的诚实边界。仿真不得写成测量。 */
export const CASES_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

export const CASES_EXPORT_CLASS_NOTE =
  "difference_class: named_case。这不是单因素结论，也不是方案差值。";

export const CASES_EXPORT_MARKDOWN_FILENAME = "indigit-sat-cases.md";
export const CASES_EXPORT_CSV_FILENAME = "indigit-sat-cases.csv";
export const CASES_EXPORT_MISSING = "missing";
export const CASES_EXPORT_DIFFERENCE_CLASS = "named_case";

/** 与 CASE_VIEWS 同一登记顺序。只作槽位，不编造未发表数值。 */
export const CASES_EXPORT_KEYS = ["hottest", "coldest", "unpowered"] as const;

const CASE_LABELS: Record<(typeof CASES_EXPORT_KEYS)[number], string> = {
  hottest: "最热",
  coldest: "最冷",
  unpowered: "整轨断电",
};

/** 只抄 apply-case 对照表已经写下的量。 */
const SUMMARY_QUANTITIES = [
  "orbit_altitude_m",
  "nodal_local_time_h",
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "power_margin_w",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
] as const;

const AUXILIARY_QUANTITIES = [
  "generated_power_w",
  "bus_load_w",
  "sunlit_load_w",
  "eclipse_load_w",
] as const;

const ECLIPSE_QUANTITIES = [
  "eclipse_load_energy_j",
  "eclipse_generation_energy_j",
  "battery_usable_energy_j",
  "eclipse_energy_margin_j",
] as const;

const CSV_QUANTITIES = [...SUMMARY_QUANTITIES, ...AUXILIARY_QUANTITIES, ...ECLIPSE_QUANTITIES] as const;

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
  ...CSV_QUANTITIES.flatMap((name) => [`${name}_base`, `${name}_case`, `${name}_difference`]),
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

interface CaseFactorPublished {
  factor: string;
  path: string;
  value: string;
  unit: string;
  source: string;
}

interface CaseQuantityPublished {
  name: string;
  unit: string;
  marking: string;
  base: string;
  named: string;
  difference: string;
}

interface CaseSlot {
  key: string;
  present: boolean;
  label: string;
  analysisCase: string;
  labelPublished: string;
  caseBase: string;
  differenceClass: string;
  singleFactor: string;
  schemeAId: string;
  schemeBId: string;
  schemeAIdentity: string;
  schemeBIdentity: string;
  schemeASha: string;
  schemeBSha: string;
  changedInputs: string;
  outputMarking: string;
  scientificStatus: string;
  factors: CaseFactorPublished[];
  quantities: CaseQuantityPublished[];
  verdictA: string;
  verdictB: string;
}

function caseSlots(published: unknown): CaseSlot[] {
  const doc = asRecord(published);
  return CASES_EXPORT_KEYS.map((key) => readCaseSlot(key, doc?.[key] ?? (Array.isArray(published) ? published[CASES_EXPORT_KEYS.indexOf(key)] : undefined)));
}

function readCaseSlot(key: (typeof CASES_EXPORT_KEYS)[number], value: unknown): CaseSlot {
  const record = asRecord(value);
  const compare = asRecord(record?.compare) ?? record;
  const present = compare !== undefined;
  const label = CASE_LABELS[key];
  const quantities = [
    ...SUMMARY_QUANTITIES.map((name) => readQuantity(compare, name)),
    ...AUXILIARY_QUANTITIES.map((name) => readQuantity(compare, name)),
    ...ECLIPSE_QUANTITIES.map((name) => readQuantity(compare, name)),
  ];
  return {
    key,
    present,
    label,
    analysisCase: publishedField(compare, "analysisCase", "analysis_case"),
    labelPublished: publishedField(compare, "analysisCaseLabel", "analysis_case_label"),
    caseBase: publishedField(compare, "caseBase", "case_base"),
    differenceClass: publishedField(compare, "differenceClass", "difference_class"),
    singleFactor: publishedField(compare, "singleFactor", "single_factor"),
    schemeAId: schemeField(compare, "schemeA", "scheme_a", "id"),
    schemeBId: schemeField(compare, "schemeB", "scheme_b", "id"),
    schemeAIdentity: schemeField(compare, "schemeA", "scheme_a", "frozenIdentity", "frozen_identity"),
    schemeBIdentity: schemeField(compare, "schemeB", "scheme_b", "frozenIdentity", "frozen_identity"),
    schemeASha: schemeField(compare, "schemeA", "scheme_a", "sourceSha256", "source_sha256"),
    schemeBSha: schemeField(compare, "schemeB", "scheme_b", "sourceSha256", "source_sha256"),
    changedInputs: changedInputsText(compare),
    outputMarking: publishedField(compare, "outputMarking", "output_marking"),
    scientificStatus: publishedField(compare, "scientificStatus", "scientific_status"),
    factors: readFactors(compare),
    quantities,
    verdictA: publishedField(compare, "eclipseVerdictA", "eclipse_verdict_a"),
    verdictB: publishedField(compare, "eclipseVerdictB", "eclipse_verdict_b"),
  };
}

function caseCsvRecord(slot: CaseSlot): string[] {
  const quantity = (name: string): CaseQuantityPublished =>
    slot.quantities.find((row) => row.name === name) ?? missingQuantity(name);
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
    factorsText(slot.factors),
  ];
  for (const name of CSV_QUANTITIES) {
    const row = quantity(name);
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

function honestyCsvRecord(slots: readonly CaseSlot[]): string[] {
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

function readFactors(compare: Record<string, unknown> | undefined): CaseFactorPublished[] {
  const raw = compare?.caseFactors ?? compare?.case_factors;
  if (!Array.isArray(raw)) return [];
  return raw.map((item) => {
    const factor = asRecord(item);
    return {
      factor: publishedText(factor?.factor),
      path: publishedText(factor?.path),
      value: publishedText(factor?.value),
      unit: publishedText(factor?.unit),
      source: publishedText(factor?.source),
    };
  });
}

function readQuantity(compare: Record<string, unknown> | undefined, name: string): CaseQuantityPublished {
  const row = findNamedRow(compare, name);
  if (row === undefined) return missingQuantity(name);
  return {
    name,
    unit: publishedText(row.unit),
    marking: publishedText(row.marking),
    base: publishedCell(row.schemeA ?? row.scheme_a ?? row.base),
    named: publishedCell(row.schemeB ?? row.scheme_b ?? row.named),
    difference: publishedCell(row.difference),
  };
}

function findNamedRow(compare: Record<string, unknown> | undefined, name: string): Record<string, unknown> | undefined {
  if (compare === undefined) return undefined;
  for (const key of ["rows", "auxiliary", "ledger", "eclipseEnergy", "eclipse_energy"] as const) {
    const list = compare[key];
    if (!Array.isArray(list)) continue;
    for (const item of list) {
      const row = asRecord(item);
      if (row !== undefined && row.name === name) return row;
    }
  }
  return undefined;
}

function missingQuantity(name: string): CaseQuantityPublished {
  return {
    name,
    unit: CASES_EXPORT_MISSING,
    marking: CASES_EXPORT_MISSING,
    base: CASES_EXPORT_MISSING,
    named: CASES_EXPORT_MISSING,
    difference: CASES_EXPORT_MISSING,
  };
}

function factorsText(factors: readonly CaseFactorPublished[]): string {
  if (factors.length === 0) return CASES_EXPORT_MISSING;
  return factors.map((factor) => `${factor.factor}=${factor.value} ${factor.unit}`).join("; ");
}

function changedInputsText(compare: Record<string, unknown> | undefined): string {
  const raw = compare?.changedInputs ?? compare?.changed_inputs;
  if (typeof raw === "string") return publishedText(raw);
  if (!Array.isArray(raw)) return CASES_EXPORT_MISSING;
  if (raw.length === 0) return "none";
  return raw.map((item) => publishedText(item)).join(" ");
}

function schemeField(
  compare: Record<string, unknown> | undefined,
  camel: string,
  snake: string,
  camelKey: string,
  snakeKey = camelKey,
): string {
  const side = asRecord(compare?.[camel]) ?? asRecord(compare?.[snake]);
  return publishedText(side?.[camelKey] ?? side?.[snakeKey]);
}

function publishedField(compare: Record<string, unknown> | undefined, camel: string, snake: string): string {
  return publishedText(compare?.[camel] ?? compare?.[snake]);
}

function publishedCell(value: unknown): string {
  if (typeof value === "string") return publishedText(value);
  const record = asRecord(value);
  if (record !== undefined) return publishedText(record.raw);
  if (typeof value === "number") return Number.isFinite(value) ? String(value) : CASES_EXPORT_MISSING;
  return CASES_EXPORT_MISSING;
}

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return isRecord(value) ? value : undefined;
}

function publishedText(value: unknown): string {
  if (typeof value !== "string") return CASES_EXPORT_MISSING;
  const trimmed = value.trim();
  return trimmed.length === 0 ? CASES_EXPORT_MISSING : trimmed;
}

function markdownCell(value: string): string {
  return publishedText(value)
    .replaceAll("|", "\\|")
    .replaceAll("\r\n", " ")
    .replaceAll("\n", " ")
    .replaceAll("\r", " ");
}
