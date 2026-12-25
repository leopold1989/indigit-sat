import { quantityLabel, schemeSideLabel } from "./labels.ts";
import { findQuantity, unchangedNames } from "./partition.ts";
import type { CompareCell, CompareRow, EclipseEnergyRow, LedgerRow, ParsedCompare } from "./types.ts";

/** 与 #compare 关键差值同一组已发表量。这里只抄原文，不重算。 */
export const COMPARE_BRIEF_KEY_NAMES = [
  "illumination_sunlit_fraction",
  "eclipse_duration_s",
  "array_generation_w",
  "power_margin_w",
  "body_temperature_envelope_low_k",
  "body_temperature_envelope_high_k",
  "array_temperature_envelope_low_k",
  "array_temperature_envelope_high_k",
] as const;

export const COMPARE_BRIEF_FILENAME = "indigit-sat-compare.md";

const HONESTY_NOTE =
  "计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些数字不是测量，也不是独立验证参考。缺失保持缺失。浏览器只格式化已经加载的已发表对照，不重算差值。";

/**
 * 把已经解析的主对照写成中文 Markdown 简报。
 * 单元格保留命令行原文。missing 仍是 missing。不把字符串再解析成新的浮点结果。
 */
export function formatCompareBrief(compare: ParsedCompare): string {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const lines: string[] = [];
  lines.push("# 方案对比简报", "");
  lines.push("- 来源: 工作台已加载的已发表对照夹具");
  lines.push(`- 模型: \`${compare.modelId}\``);
  lines.push(`- 科学状态: \`${compare.scientificStatus}\``);
  lines.push(`- 输出标记: \`${compare.outputMarking}\``);
  lines.push(`- 节点地方时: \`${compare.nodeKind}\``);
  lines.push(`- 差值类别: \`${compare.differenceClass}\``);
  lines.push(`- 单因素: \`${compare.singleFactor}\``, "");

  lines.push("## 方案身份", "");
  lines.push("| 侧 | 方案编号 | 冻结身份 | 源 SHA-256 |");
  lines.push("|---|---|---|---|");
  lines.push(`| 方案 A | \`${compare.schemeA.id}\` | \`${compare.schemeA.frozenIdentity}\` | \`${compare.schemeA.sourceSha256}\` |`);
  lines.push(`| 方案 B | \`${compare.schemeB.id}\` | \`${compare.schemeB.frozenIdentity}\` | \`${compare.schemeB.sourceSha256}\` |`, "");

  lines.push("## 关键输入", "");
  if (compare.changedInputs.length === 0) {
    lines.push("没有可比较的物理输入差。", "");
  } else {
    lines.push(compare.changedInputs.map((path) => `- \`${path}\``).join("\n"), "");
  }

  lines.push("## 关键差值", "");
  writeQuantityTable(lines, compare, keyDeltaRows(compare), unchanged);

  lines.push("## 已发表对照量", "");
  writeQuantityTable(lines, compare, compare.rows, unchanged);

  lines.push("## 辅助量", "");
  writeQuantityTable(lines, compare, compare.auxiliary, unchanged);

  lines.push("## 能量/功率账本", "");
  writeLedgerTable(lines, compare, compare.ledger, unchanged);

  lines.push("## 地影焦耳", "");
  writeEclipseTable(lines, compare, compare.eclipseEnergy, unchanged);
  lines.push(`- 方案 A 地影结论: \`${compare.eclipseVerdictA}\``);
  lines.push(`- 方案 B 地影结论: \`${compare.eclipseVerdictB}\``, "");

  if (unchanged.length > 0) {
    lines.push("## 不变的量", "");
    lines.push(unchanged.join("、"), "");
  }

  lines.push("## 诚实与边界", "");
  lines.push("- `simulated`");
  lines.push("- `unverified`");
  lines.push("- SAT-REQ-007: not_satisfied");
  lines.push("- Stage F: not_met");
  lines.push(`- ${HONESTY_NOTE}`);

  const notes = compare.notes.filter((note) => note.includes("unverified") || note.includes("simulated") || note.includes("缺失"));
  if (notes.length > 0) {
    lines.push("", "## 对照说明", "");
    for (const note of notes) lines.push(`- ${note}`);
  }

  return `${lines.join("\n")}\n`;
}

function keyDeltaRows(compare: ParsedCompare): CompareRow[] {
  return COMPARE_BRIEF_KEY_NAMES.flatMap((name) => {
    const row = findQuantity(compare, name);
    if (row === undefined) return [];
    return [{
      kind: "value" as const,
      name,
      unit: row.unit,
      marking: row.marking,
      schemeA: row.schemeA,
      schemeB: row.schemeB,
      difference: row.difference,
    }];
  });
}

function writeQuantityTable(
  lines: string[],
  compare: ParsedCompare,
  rows: readonly CompareRow[],
  unchanged: readonly string[],
): void {
  lines.push("| 量 | 单位 | 标记 | 方案 A | 方案 B | 差值 | 方向 |");
  lines.push("|---|---|---|---|---|---|---|");
  for (const row of rows) {
    lines.push(quantityLine(compare, row.name, row.unit, row.marking, row.schemeA, row.schemeB, row.difference, unchanged));
  }
  lines.push("");
}

function writeLedgerTable(
  lines: string[],
  compare: ParsedCompare,
  rows: readonly LedgerRow[],
  unchanged: readonly string[],
): void {
  lines.push("| 量 | 单位 | 标记 | 方案 A | 方案 B | 差值 | 方向 |");
  lines.push("|---|---|---|---|---|---|---|");
  for (const row of rows) {
    lines.push(quantityLine(compare, row.name, row.unit, row.marking, row.schemeA, row.schemeB, row.difference, unchanged));
  }
  lines.push("");
}

function writeEclipseTable(
  lines: string[],
  compare: ParsedCompare,
  rows: readonly EclipseEnergyRow[],
  unchanged: readonly string[],
): void {
  lines.push("| 量 | 单位 | 标记 | 方案 A | 方案 B | 差值 | 方向 |");
  lines.push("|---|---|---|---|---|---|---|");
  for (const row of rows) {
    lines.push(quantityLine(compare, row.name, row.unit, row.marking, row.schemeA, row.schemeB, row.difference, unchanged));
  }
  lines.push("");
}

function quantityLine(
  compare: ParsedCompare,
  name: string,
  unit: string,
  marking: string,
  schemeA: CompareCell,
  schemeB: CompareCell,
  difference: CompareCell,
  unchanged: readonly string[],
): string {
  const label = quantityLabel(name);
  const shownName = label === name ? `\`${name}\`` : `${label} \`${name}\``;
  return `| ${shownName} | ${unit} | ${marking} | ${publishedCell(schemeA)} | ${publishedCell(schemeB)} | ${publishedCell(difference)} | ${publishedDirection(compare, name, difference, unchanged)} |`;
}

function publishedCell(cell: CompareCell): string {
  if (!cell.present || cell.raw === "missing" || cell.raw.length === 0) return "missing";
  return cell.raw;
}

/**
 * 方向只读已发表差值原文的正负。点名不变的量写成不变。
 * 原文为 0 但没有被点名时写成两侧数字相同，差值格子仍保留命令行数字。
 */
function publishedDirection(
  compare: ParsedCompare,
  name: string,
  cell: CompareCell,
  unchanged: readonly string[],
): string {
  if (unchanged.includes(name)) return "不变";
  if (!cell.present || cell.raw === "missing") return "缺失";
  const raw = cell.raw;
  const negative = raw.startsWith("-");
  const digits = (negative ? raw.slice(1) : raw).replace(".", "");
  if (digits.length > 0 && /^0+$/.test(digits)) return "两侧数字相同";
  const higher = schemeSideLabel(compare.differenceClass, "b");
  const lower = schemeSideLabel(compare.differenceClass, "a");
  return negative ? `${higher} 低于${lower}` : `${higher} 高于${lower}`;
}
