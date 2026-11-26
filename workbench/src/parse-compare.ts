import type { CompareCell, CompareRow, ParsedCompare } from "./types.ts";

const HEADER_KEYS = [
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
] as const;

/**
 * 把 `sat compare` 的文本拆成行。
 * 差值列原样保留，这里不做减法，也不补缺值。
 */
export function parseCompare(text: string): ParsedCompare {
  const lines = text.split(/\r?\n/);
  if (lines.at(-1) === "") lines.pop();
  let index = 0;
  const first = lines[index];
  if (first !== "indigit-sat compare") {
    throw new Error("不是 indigit-sat compare 的输出");
  }
  index += 1;

  const header = new Map<string, string>();
  while (index < lines.length) {
    const line = lines[index] ?? "";
    if (line.startsWith("column\t")) break;
    const splitAt = line.indexOf(": ");
    if (splitAt <= 0) throw new Error(`无法读取表头: ${line}`);
    const key = line.slice(0, splitAt);
    const value = line.slice(splitAt + 2);
    if (!HEADER_KEYS.includes(key as (typeof HEADER_KEYS)[number])) {
      throw new Error(`未知表头: ${key}`);
    }
    if (header.has(key)) throw new Error(`重复表头: ${key}`);
    header.set(key, value);
    index += 1;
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

  const notes: string[] = [];
  while (index < lines.length) {
    const line = lines[index] ?? "";
    if (!line.startsWith("note: ")) throw new Error(`无法读取注释: ${line}`);
    notes.push(line.slice("note: ".length));
    index += 1;
  }

  const changedRaw = must(header, "changed_inputs");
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
    rows,
    auxiliary,
    notes,
  };
}

function must(header: Map<string, string>, key: string): string {
  const value = header.get(key);
  if (value === undefined || value.length === 0) throw new Error(`缺少 ${key}`);
  return value;
}

function parseRow(kind: CompareRow["kind"], line: string): CompareRow {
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

function cell(raw: string): CompareCell {
  if (raw === "missing") return { raw, present: false };
  if (!/^-?\d+\.\d+$/.test(raw)) throw new Error(`无法识别的单元格: ${raw}`);
  return { raw, present: true };
}
