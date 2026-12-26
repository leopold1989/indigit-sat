import { csvField } from "./csv.ts";
import { ruleText, statuses, visibleRows, type Screening, type View } from "./screening.ts";

export function axes(data: Screening): string[] {
  const { report } = data;
  return "param" in report ? [report.param] : [report.x_param, report.y_param];
}

function rows(data: Screening, view: View): string[][] {
  return visibleRows(data, view).map(({ point, status, checks }) => [
    String(point.index), ...("param_value" in point ? [point.param_value] : [point.x_value, point.y_value]),
    point.power_margin_w, point.temp_min_c, point.temp_max_c, status,
    checks.map((c) => `${c.metric}=${c.status}`).join(" / "), point.frozen_identity,
  ]);
}

function columns(data: Screening): string[] {
  return ["index", ...axes(data), "power_margin_w", "temp_min_c", "temp_max_c", "status", "checks", "frozen_identity"];
}

function metadata(data: Screening, view: View): Record<string, string> {
  const { counts, report } = data;
  return {
    selection: view, selected_count: String(counts[view]), point_count: String(counts.all),
    pass: String(counts.pass), fail: String(counts.fail), unknown: String(counts.unknown),
    constraints: ruleText(data), baseline_id: report.baseline_id,
    baseline_frozen_identity: report.baseline_frozen_identity, baseline_source_sha256: report.baseline_source_sha256,
    output_marking: report.honesty.output_marking, scientific_status: report.honesty.scientific_status,
    sat_req_007: report.honesty.sat_req_007, stage_f: report.honesty.stage_f,
  };
}

export function screeningCsv(data: Screening, view: View): string {
  const meta = metadata(data, view);
  // 方案 ID 来自本地导入的文件。防止表格软件将其解释为公式。
  if (/^\s*[=+@-]/.test(meta.baseline_id ?? "")) meta.baseline_id = "'" + meta.baseline_id;
  const lines = [
    [...columns(data), ...Object.keys(meta)],
    ...rows(data, view).map((cells) => [...cells, ...Object.values(meta)]),
  ];
  return lines.map((cells) => cells.map(csvField).join(",")).join("\n") + "\n";
}

export function screeningMarkdown(data: Screening, view: View): string {
  const fields = columns(data);
  const meta = metadata(data, view);
  const safe = (s: string) => s.replace(/[\r\n]/g, " ").replaceAll("`", "&#96;");
  return [
    `# 采样点筛选 · ${statuses[view]}`, "",
    ...Object.entries(meta).map(([key, value]) => `- ${key}: \`${safe(value)}\``),
    "", "| " + fields.join(" | ") + " |", "|" + fields.map(() => "---").join("|") + "|",
    ...rows(data, view).map((cells) => "| " + cells.join(" | ") + " |"), "",
  ].join("\n");
}
