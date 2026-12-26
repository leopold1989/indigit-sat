import { csvField } from "../csv.ts";
import {
  FACTOR_FILTER_ALL,
  FACTOR_FILTER_TOTAL,
  factorFilterCatalog,
  type FactorFilterItem,
} from "../factor-filter.ts";
import {
  publishedFactorPath,
  publishedFactorUnit,
} from "./factors-export-published.ts";
import { markdownCell, publishedText } from "./summary-export-format.ts";

/** 授权因素工程表必须带上的诚实边界。仿真不得写成测量。 */
export const FACTORS_EXPORT_HONESTY =
  "simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。";

export const FACTORS_EXPORT_KIND_ALL = "全部";
export const FACTORS_EXPORT_PUBLISHED_KIND = "single_factor";
export const FACTORS_EXPORT_MARKDOWN_FILENAME = "indigit-sat-factors.md";
export const FACTORS_EXPORT_CSV_FILENAME = "indigit-sat-factors.csv";

export const FACTORS_EXPORT_CSV_HEADER = [
  "key",
  "label",
  "group",
  "kind",
  "path",
  "unit",
  "status",
  "note",
  "output_marking",
  "scientific_status",
  "sat_req_007",
  "stage_f",
] as const;

export interface FactorsExportQuery {
  group: string;
  kind: string;
  keyword: string;
}

export interface FactorsExportRow {
  key: string;
  label: string;
  group: string;
  kind: string;
  path: string;
  unit: string;
  status: string;
  note: string;
  marking: string;
}

export interface FactorsExportInput {
  query: FactorsExportQuery;
  hits: readonly FactorsExportRow[];
  total?: number;
}

export function factorsExportMarkdownFilename(): string {
  return FACTORS_EXPORT_MARKDOWN_FILENAME;
}

export function factorsExportCsvFilename(): string {
  return FACTORS_EXPORT_CSV_FILENAME;
}

/** 按现有三十项目录排出工程表行。不改登记顺序，也不补未发表数值。 */
export function factorsExportCatalog(): FactorsExportRow[] {
  return factorFilterCatalog().map((item) => factorsExportRowFromFilterItem(item));
}

export function factorsExportRowFromFilterItem(item: FactorFilterItem): FactorsExportRow {
  return {
    key: item.key,
    label: item.label,
    group: item.domain,
    kind: FACTORS_EXPORT_PUBLISHED_KIND,
    path: publishedFactorPath(item.key),
    unit: publishedFactorUnit(item.key),
    status: "unverified",
    note: item.title,
    marking: "simulated",
  };
}

/** 按分组、类别和关键字过滤工程表行。不改目录本身。 */
export function filterFactorsExport(
  catalog: readonly FactorsExportRow[],
  query: FactorsExportQuery,
): FactorsExportRow[] {
  const group = query.group.trim();
  const kind = query.kind.trim();
  const needle = query.keyword.trim().toLowerCase();
  return catalog.filter((item) => {
    if (group.length > 0 && group !== FACTOR_FILTER_ALL && item.group !== group) return false;
    if (kind.length > 0 && kind !== FACTORS_EXPORT_KIND_ALL && item.kind !== kind) return false;
    if (needle.length === 0) return true;
    return (
      item.label.toLowerCase().includes(needle) ||
      item.key.toLowerCase().includes(needle) ||
      item.note.toLowerCase().includes(needle) ||
      item.path.toLowerCase().includes(needle)
    );
  });
}

/**
 * 把当前筛选命中的授权因素写成中文 Markdown 工程表。
 * 只抄已发表字段。缺值保持 missing。不写时间戳或绝对路径。
 */
export function formatFactorsExportMarkdown(input: FactorsExportInput): string {
  const total = input.total ?? FACTOR_FILTER_TOTAL;
  const hits = input.hits;
  const lines: string[] = [
    "# 只改一项授权因素工程表",
    "",
    `- 筛选词: ${publishedText(input.query.keyword)}`,
    `- 分组: ${publishedText(emptyAsAll(input.query.group, FACTOR_FILTER_ALL))}`,
    `- 类别: ${publishedText(emptyAsAll(input.query.kind, FACTORS_EXPORT_KIND_ALL))}`,
    `- 命中: ${String(hits.length)} / ${String(total)}`,
    "- 输出标记: `simulated`",
    "- 科学状态: `unverified`",
    "- SAT-REQ-007: not_satisfied",
    "- Stage F: not_met",
    "",
    "这些条目来自已经登记的授权因素目录和已发表单因素夹具字段。数值对照仍是 simulated，科学状态仍是 unverified。缺值保持 missing。浏览器不求解，也不改写三十项授权因素。",
    "",
    "## 命中因素",
    "",
    "| 编号 | 名称 | 分组 | 类别 | 参数 | 单位 | 状态 | 说明 |",
    "|---|---|---|---|---|---|---|---|",
  ];
  if (hits.length === 0) {
    lines.push("| missing | missing | missing | missing | missing | missing | missing | 当前筛选没有命中授权因素。 |");
  } else {
    for (const item of hits) {
      lines.push(
        `| \`${markdownCell(item.key)}\` | ${markdownCell(item.label)} | ${markdownCell(item.group)} | ${markdownCell(item.kind)} | \`${markdownCell(item.path)}\` | ${markdownCell(item.unit)} | ${markdownCell(item.status)} | ${markdownCell(item.note)} |`,
      );
    }
  }
  lines.push("");
  if (hits.length === 0) {
    lines.push("当前筛选没有命中授权因素。", "");
  }
  lines.push(FACTORS_EXPORT_HONESTY);
  return `${lines.join("\n")}\n`;
}

/**
 * 把当前筛选命中的授权因素写成 CSV 工程表。
 * 字段按 RFC 4180 转义。0 项时仍保留表头，并另写一行与表头对齐的诚实说明。
 */
export function formatFactorsExportCsv(input: FactorsExportInput): string {
  const total = input.total ?? FACTOR_FILTER_TOTAL;
  const records: string[][] = [FACTORS_EXPORT_CSV_HEADER.map((name) => name)];
  for (const item of input.hits) {
    records.push([
      publishedText(item.key),
      publishedText(item.label),
      publishedText(item.group),
      publishedText(item.kind),
      publishedText(item.path),
      publishedText(item.unit),
      publishedText(item.status),
      publishedText(item.note),
      "simulated",
      "unverified",
      "not_satisfied",
      "not_met",
    ]);
  }
  records.push(honestyCsvRecord(input, total));
  return `${records.map((record) => record.map(csvField).join(",")).join("\n")}\n`;
}

/** 诚实说明行与表头同列：分组、类别落在对应列，命中计数与筛选词写在说明列。 */
function honestyCsvRecord(input: FactorsExportInput, total: number): string[] {
  const keyword = publishedText(input.query.keyword);
  const group = publishedText(emptyAsAll(input.query.group, FACTOR_FILTER_ALL));
  const kind = publishedText(emptyAsAll(input.query.kind, FACTORS_EXPORT_KIND_ALL));
  const hit = `命中 ${String(input.hits.length)} / ${String(total)}`;
  const note = input.hits.length === 0
    ? `${hit}；筛选词 ${keyword}；当前筛选没有命中授权因素。${FACTORS_EXPORT_HONESTY}`
    : `${hit}；筛选词 ${keyword}；只读工程表，不排名。${FACTORS_EXPORT_HONESTY}`;
  return [
    "honesty",
    "只读工程表",
    group,
    kind,
    "missing",
    "missing",
    "unverified",
    note,
    "simulated",
    "unverified",
    "not_satisfied",
    "not_met",
  ];
}

function emptyAsAll(value: string, fallback: string): string {
  return value.trim().length === 0 ? fallback : value;
}