import type { CompareCell, CompareRow, DomainLine, EclipseEnergyRow, LedgerRow, RefinementRow } from "./types.ts";

export function parseRow(kind: CompareRow["kind"], line: string): CompareRow {
  const parts = line.split("\t");
  if (parts.length !== 7) throw new Error(`列数不是 7: ${line}`);
  const name = parts[1] ?? "";
  const unit = parts[2] ?? "";
  const marking = parts[3] ?? "";
  if (name.length === 0 || unit.length === 0 || marking.length === 0) {
    throw new Error(`行缺少名称、单位或标记: ${line}`);
  }
  return {
    kind,
    name,
    unit,
    marking,
    schemeA: cell(parts[4] ?? ""),
    schemeB: cell(parts[5] ?? ""),
    difference: cell(parts[6] ?? ""),
  };
}

export function parseDomain(line: string): DomainLine {
  const parts = line.split("\t");
  if (parts.length !== 3) throw new Error(`适用域列数不是 3: ${line}`);
  const model = parts[1] ?? "";
  const text = parts[2] ?? "";
  if (model.length === 0 || text.length === 0) throw new Error(`适用域缺少模型或正文: ${line}`);
  return { model, text };
}

export function parseLedger(line: string): LedgerRow {
  const parts = line.split("\t");
  if (parts.length !== 10) throw new Error(`账本列数不是 10: ${line}`);
  const name = parts[1] ?? "";
  const unit = parts[2] ?? "";
  const role = parts[3] ?? "";
  const sign = parts[4] ?? "";
  const owner = parts[5] ?? "";
  const marking = parts[6] ?? "";
  if (name.length === 0 || unit.length === 0 || role.length === 0 || sign.length === 0 || owner.length === 0 || marking.length === 0) {
    throw new Error(`账本行缺少字段: ${line}`);
  }
  return {
    name,
    unit,
    role,
    sign,
    owner,
    marking,
    schemeA: cell(parts[7] ?? ""),
    schemeB: cell(parts[8] ?? ""),
    difference: cell(parts[9] ?? ""),
  };
}

export function parseEclipse(line: string): EclipseEnergyRow {
  const parts = line.split("\t");
  if (parts.length !== 10) throw new Error(`地影能量列数不是 10: ${line}`);
  const name = parts[1] ?? "";
  const unit = parts[2] ?? "";
  const role = parts[3] ?? "";
  const sign = parts[4] ?? "";
  const owner = parts[5] ?? "";
  const marking = parts[6] ?? "";
  if (name.length === 0 || unit !== "J" || role !== "eclipse_joule" || sign !== "not_in_power_total" || owner.length === 0 || marking !== "simulated") {
    throw new Error(`地影能量行不符合账本旁的焦耳合同: ${line}`);
  }
  if (name === "power_margin_w") throw new Error("地影能量段含有 power_margin_w");
  return {
    name,
    unit,
    role,
    sign,
    owner,
    marking,
    schemeA: cell(parts[7] ?? ""),
    schemeB: cell(parts[8] ?? ""),
    difference: cell(parts[9] ?? ""),
  };
}

export function parseVerdict(line: string, side: "scheme_a" | "scheme_b"): string {
  const parts = line.split("\t");
  if (parts.length !== 4 || parts[0] !== "eclipse_verdict" || parts[1] !== side) {
    throw new Error(`地影结论行无法识别: ${line}`);
  }
  const verdict = parts[2] ?? "";
  if (verdict !== "carries" && verdict !== "deficit") throw new Error(`地影结论不是 carries 或 deficit: ${line}`);
  if (parts[3] !== "simulated") throw new Error(`地影结论的标记不是 simulated: ${line}`);
  return verdict;
}

export function parseRefinement(line: string): RefinementRow {
  const parts = line.split("\t");
  if (parts.length !== 9) throw new Error(`细化列数不是 9: ${line}`);
  const name = parts[1] ?? "";
  const unit = parts[2] ?? "";
  const scheme = parts[3] ?? "";
  const baseSamples = parts[4] ?? "";
  const fineSamples = parts[5] ?? "";
  if (name.length === 0 || unit.length === 0 || (scheme !== "scheme_a" && scheme !== "scheme_b")) {
    throw new Error(`细化行无法识别: ${line}`);
  }
  if (!/^\d+$/.test(baseSamples) || !/^\d+$/.test(fineSamples)) {
    throw new Error(`细化样本数无法识别: ${line}`);
  }
  return {
    name,
    unit,
    scheme,
    baseSamples,
    fineSamples,
    base: cell(parts[6] ?? ""),
    fine: cell(parts[7] ?? ""),
    absDelta: cell(parts[8] ?? ""),
  };
}

function cell(raw: string): CompareCell {
  if (raw === "missing") return { raw, present: false };
  if (!/^-?\d+\.\d+$/.test(raw)) throw new Error(`无法识别的单元格: ${raw}`);
  return { raw, present: true };
}
