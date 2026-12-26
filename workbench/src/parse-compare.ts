import type { CaseFactorLine, CompareRow, DomainLine, EclipseEnergyRow, LedgerRow, ParsedCompare, RefinementRow } from "./types.ts";
import { parseDomain, parseEclipse, parseLedger, parseRefinement, parseRow, parseVerdict } from "./parse-compare-rows.ts";

const REQUIRED_HEADER_KEYS = [
  "model_id",
  "scientific_status",
  "output_marking",
  "node_kind",
  "beta_mapping",
  "difference_class",
  "single_factor",
  "scheme_a.id",
  "scheme_a.frozen_identity",
  "scheme_a.source_sha256",
  "scheme_b.id",
  "scheme_b.frozen_identity",
  "scheme_b.source_sha256",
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
] as const;

const OPTIONAL_HEADER_KEYS = ["derived_factor", "derived_base", "derived_other", "derived_source", "unchanged_quantities", "analysis_case", "analysis_case_label", "case_base"] as const;

const HEADER_KEYS = new Set<string>([...REQUIRED_HEADER_KEYS, ...OPTIONAL_HEADER_KEYS]);

/**
 * 把 `sat compare`、`sat compare-factor` 或 `sat apply-case` 的文本拆成行。
 * 差值列、账本、地影焦耳和细化差原样保留。这里不做减法，不把功率端口加总，也不把焦耳加进瓦特合计。
 */
export function parseCompare(text: string): ParsedCompare {
  const lines = text.split(/\r?\n/);
  if (lines.at(-1) === "") lines.pop();
  let index = 0;
  const first = lines[index];
  if (first !== "indigit-sat compare" && first !== "indigit-sat apply-case") {
    throw new Error("不是 indigit-sat compare 或 apply-case 的输出");
  }
  index += 1;

  const header = new Map<string, string>();
  const caseFactors: CaseFactorLine[] = [];
  while (index < lines.length) {
    const line = lines[index] ?? "";
    if (line.startsWith("column\t")) break;
    if (line === "case_factors") {
      if (caseFactors.length > 0) throw new Error("重复 case_factors");
      index += 1;
      while (index < lines.length && (lines[index] ?? "").startsWith("case_factor\t")) {
        caseFactors.push(parseCaseFactor(lines[index] ?? ""));
        index += 1;
      }
      if (caseFactors.length === 0) throw new Error("case_factors 为空");
      continue;
    }
    const splitAt = line.indexOf(": ");
    if (splitAt <= 0) throw new Error(`无法读取表头: ${line}`);
    const key = line.slice(0, splitAt);
    const value = line.slice(splitAt + 2);
    if (!HEADER_KEYS.has(key)) throw new Error(`未知表头: ${key}`);
    if (header.has(key)) throw new Error(`重复表头: ${key}`);
    header.set(key, value);
    index += 1;
  }
  for (const key of REQUIRED_HEADER_KEYS) {
    if (!header.has(key)) throw new Error(`缺少 ${key}`);
  }

  const column = lines[index];
  if (column !== "column\tquantity\tunit\tmarking\tscheme_a\tscheme_b\tdifference") {
    throw new Error("对照表表头与命令行不一致");
  }
  index += 1;

  const rows: CompareRow[] = [];
  while (index < lines.length && (lines[index] ?? "").startsWith("value\t")) {
    rows.push(parseRow("value", lines[index] ?? ""));
    index += 1;
  }
  if (lines[index] !== "auxiliary") throw new Error("缺少 auxiliary 段");
  index += 1;

  const auxiliary: CompareRow[] = [];
  while (index < lines.length && (lines[index] ?? "").startsWith("auxiliary\t")) {
    auxiliary.push(parseRow("auxiliary", lines[index] ?? ""));
    index += 1;
  }

  if (lines[index] !== "applicability") throw new Error("缺少 applicability 段");
  index += 1;
  const domains: DomainLine[] = [];
  while (index < lines.length && (lines[index] ?? "").startsWith("domain\t")) {
    domains.push(parseDomain(lines[index] ?? ""));
    index += 1;
  }
  if (domains.length === 0) throw new Error("适用域为空");

  if (lines[index] !== "ledger") throw new Error("缺少 ledger 段");
  index += 1;
  const ledger: LedgerRow[] = [];
  while (index < lines.length && (lines[index] ?? "").startsWith("ledger\t")) {
    ledger.push(parseLedger(lines[index] ?? ""));
    index += 1;
  }
  if (ledger.length === 0) throw new Error("账本为空");

  if (lines[index] !== "eclipse_energy") throw new Error("缺少 eclipse_energy 段");
  index += 1;
  const eclipseEnergy: EclipseEnergyRow[] = [];
  while (index < lines.length && (lines[index] ?? "").startsWith("eclipse_energy\t")) {
    eclipseEnergy.push(parseEclipse(lines[index] ?? ""));
    index += 1;
  }
  if (eclipseEnergy.length === 0) throw new Error("地影能量为空");
  const verdictA = parseVerdict(lines[index] ?? "", "scheme_a");
  index += 1;
  const verdictB = parseVerdict(lines[index] ?? "", "scheme_b");
  index += 1;

  if (lines[index] !== "refinement") throw new Error("缺少 refinement 段");
  index += 1;
  const refinement: RefinementRow[] = [];
  while (index < lines.length && (lines[index] ?? "").startsWith("refinement\t")) {
    refinement.push(parseRefinement(lines[index] ?? ""));
    index += 1;
  }
  if (refinement.length === 0) throw new Error("时间细化为空");

  const notes: string[] = [];
  while (index < lines.length) {
    const line = lines[index] ?? "";
    if (!line.startsWith("note: ")) throw new Error(`无法读取注释: ${line}`);
    notes.push(line.slice("note: ".length));
    index += 1;
  }

  const changedRaw = must(header, "changed_inputs");
  const analysisCase = header.get("analysis_case") ?? "";
  const analysisCaseLabel = header.get("analysis_case_label") ?? "";
  const caseBase = header.get("case_base") ?? "";
  if (analysisCase !== "" || analysisCaseLabel !== "" || caseBase !== "" || caseFactors.length > 0) {
    if (analysisCase === "" || analysisCaseLabel === "" || caseBase === "" || caseFactors.length === 0) {
      throw new Error("命名工况缺少编号、名称、初态或因素");
    }
    if (must(header, "difference_class") !== "named_case") {
      throw new Error("命名工况的 difference_class 不是 named_case");
    }
    if (must(header, "single_factor") !== "none") {
      throw new Error("命名工况不应写成单因素");
    }
  }
  return {
    modelId: must(header, "model_id"),
    scientificStatus: must(header, "scientific_status"),
    outputMarking: must(header, "output_marking"),
    nodeKind: must(header, "node_kind"),
    betaMapping: must(header, "beta_mapping"),
    differenceClass: must(header, "difference_class"),
    singleFactor: must(header, "single_factor"),
    schemeA: {
      id: must(header, "scheme_a.id"),
      frozenIdentity: must(header, "scheme_a.frozen_identity"),
      sourceSha256: must(header, "scheme_a.source_sha256"),
    },
    schemeB: {
      id: must(header, "scheme_b.id"),
      frozenIdentity: must(header, "scheme_b.frozen_identity"),
      sourceSha256: must(header, "scheme_b.source_sha256"),
    },
    changedInputs: changedRaw === "none" ? [] : changedRaw.split(" ").filter((item) => item.length > 0),
    derivedFactor: header.get("derived_factor") ?? "",
    derivedBase: header.get("derived_base") ?? "",
    derivedOther: header.get("derived_other") ?? "",
    derivedSource: header.get("derived_source") ?? "",
    samplesPerOrbit: must(header, "samples_per_orbit"),
    sampleSpan: must(header, "sample_span"),
    sharedSampleTimes: must(header, "shared_sample_times"),
    samplePsiFormula: must(header, "sample_psi_formula"),
    sampleTimesSha256: must(header, "sample_times_sha256"),
    samplePsiFirstRad: must(header, "sample_psi_first_rad"),
    samplePsiLastRad: must(header, "sample_psi_last_rad"),
    refinementSamples: must(header, "refinement_samples"),
    refinementMarking: must(header, "refinement_marking"),
    rows,
    auxiliary,
    domains,
    ledger,
    eclipseEnergy,
    eclipseVerdictA: verdictA,
    eclipseVerdictB: verdictB,
    refinement,
    notes,
    unchangedQuantities: header.get("unchanged_quantities") ?? "",
    analysisCase,
    analysisCaseLabel,
    caseBase,
    caseFactors,
  };
}

function parseCaseFactor(line: string): CaseFactorLine {
  const parts = line.split("\t");
  if (parts.length !== 6 || parts[0] !== "case_factor") {
    throw new Error(`无法读取工况因素: ${line}`);
  }
  const factor = parts[1] ?? "";
  const path = parts[2] ?? "";
  const value = parts[3] ?? "";
  const unit = parts[4] ?? "";
  const source = parts[5] ?? "";
  if (factor.length === 0 || path.length === 0 || value.length === 0 || unit.length === 0 || source !== "assumed") {
    throw new Error(`工况因素不完整: ${line}`);
  }
  return { factor, path, value, unit, source };
}

function must(header: Map<string, string>, key: string): string {
  const value = header.get(key);
  if (value === undefined || value.length === 0) throw new Error(`缺少 ${key}`);
  return value;
}
