import type { PointMark } from "./point-marks.ts";
import { csvField } from "./csv.ts";
import { axes, coordinates, ruleText, statuses, visibleRows, type ScreenedPoint, type Screening, type View } from "./screening.ts";
import { pairViews, type PairView, type ScreeningPair } from "./screening-compare.ts";

interface Sheet {
  fields: string[];
  rows: string[][];
  meta: Record<string, string>;
}

const resultFields = ["power_margin_w", "temp_min_c", "temp_max_c", "status", "checks", "frozen_identity"];

function resultCells({ point, status, checks }: ScreenedPoint): string[] {
  return [point.power_margin_w, point.temp_min_c, point.temp_max_c, status,
    checks.map((c) => c.metric + "=" + c.status).join(" / "), point.frozen_identity];
}

function identity({ report }: Screening, prefix = ""): Record<string, string> {
  return {
    [prefix + "baseline_id"]: report.baseline_id,
    [prefix + "baseline_frozen_identity"]: report.baseline_frozen_identity,
    [prefix + "baseline_source_sha256"]: report.baseline_source_sha256,
  };
}

function boundary({ report: { honesty } }: Screening): Record<string, string> {
  const { output_marking, scientific_status, sat_req_007, stage_f } = honesty;
  return { output_marking, scientific_status, sat_req_007, stage_f };
}

function singleSheet(data: Screening, view: View): Sheet {
  const { counts } = data;
  return {
    fields: ["index", ...axes(data), ...resultFields],
    rows: visibleRows(data, view).map((row) => [String(row.point.index), ...coordinates(row), ...resultCells(row)]),
    meta: {
      selection: view, selected_count: String(counts[view]), point_count: String(counts.all),
      pass: String(counts.pass), fail: String(counts.fail), unknown: String(counts.unknown),
      constraints: ruleText(data), ...identity(data), ...boundary(data),
    },
  };
}

function pairSheet({ a, b, groups }: ScreeningPair, view: PairView): Sheet {
  return {
    fields: ["index", ...axes(a), ...resultFields.map((f) => "a_" + f), ...resultFields.map((f) => "b_" + f), "changed_checks"],
    rows: groups[view].map((row) => [
      String(row.a.point.index), ...coordinates(row.a), ...resultCells(row.a), ...resultCells(row.b), row.changes.join(" / ") || "none",
    ]),
    meta: {
      selection: view, selected_count: String(groups[view].length), point_count: String(groups.all.length),
      different: String(groups.different.length), both_pass: String(groups.both.length), missing: String(groups.missing.length),
      same_status_different_checks: String(groups.detail.length),
      model_id: a.report.model_id, node_kind: a.report.node_kind, constraints: ruleText(a),
      ...identity(a, "a_"), ...identity(b, "b_"), ...boundary(a),
    },
  };
}

function sheetText(cell: string): string {
  return /^\s*[=+@-]/.test(cell) ? "'" + cell : cell;
}

function csv({ fields, rows, meta }: Sheet): string {
  // 方案及模型标识来自本地文件，避免被表格软件当作公式。
  const metadata = Object.values(meta).map(sheetText);
  const lines = [
    [...fields, ...Object.keys(meta)],
    ...rows.map((cells) => [...cells, ...metadata]),
  ];
  return lines.map((cells) => cells.map(csvField).join(",")).join("\n") + "\n";
}

function markdown({ fields, rows, meta }: Sheet, title: string): string {
  const safe = (s: string) => s.replace(/[\r\n]/g, " ").replaceAll("`", "&#96;");
  return [
    "# " + title, "",
    ...Object.entries(meta).map(([key, value]) => "- " + key + ": `" + safe(value) + "`"),
    "", "| " + fields.join(" | ") + " |", "|" + fields.map(() => "---").join("|") + "|",
    ...rows.map((cells) => "| " + cells.join(" | ") + " |"), "",
  ].join("\n");
}

export function screeningCsv(data: Screening, view: View): string {
  return csv(singleSheet(data, view));
}

export function screeningMarkdown(data: Screening, view: View): string {
  return markdown(singleSheet(data, view), "采样点筛选 · " + statuses[view]);
}

export function pairCsv(pair: ScreeningPair, view: PairView): string {
  return csv(pairSheet(pair, view));
}

export function pairMarkdown(pair: ScreeningPair, view: PairView): string {
  return markdown(pairSheet(pair, view), "同坐标采样点对照 · " + pairViews[view]);
}

/** 清单始终取自未过滤的全量数据。备注是用户输入，不作为表格公式或 Markdown 语法。 */
export function markedExport(data: Screening, pair: ScreeningPair | undefined, marks: PointMark[], format: "csv" | "md"): string {
  const sheet = pair ? pairSheet(pair, "all") : singleSheet(data, "all");
  sheet.fields.push("review_state", "review_note");
  sheet.meta.selection = "marked";
  sheet.meta.selected_count = String(marks.length);
  sheet.rows = marks.map(({ index, note, progress }) => {
    const text = format === "csv" ? sheetText(note) :
      note.replace(/[\r\n]+/g, " ").replace(/[&<>\x60|\\[\]*_~!]/gu, (ch) => "&#" + ch.charCodeAt(0) + ";");
    return [...sheet.rows[index]!, progress ?? "pending", text];
  });
  return format === "csv" ? csv(sheet) : markdown(sheet, "复核清单 · 按原始序号");
}
