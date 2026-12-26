import { h } from "./dom.ts";
import { fetchFixtureText } from "./load-fixture.ts";
import { bindDownload, briefButton, formatPublishedHonestyLine, liveStatus } from "./render-compare-shared.ts";
import { parseScreening, reason, ruleText, statuses, visibleRows, type Screening, type View } from "./screening.ts";
import { axes, screeningCsv, screeningMarkdown } from "./screening-export.ts";

const examples = [
  ["scheme-3u-dd", "3U · 地方时扫频"],
  ["grid-3u", "3U · 高度与地方时网格"],
  ["scheme-6u-dd", "6U · 地方时扫频"],
  ["scheme-a", "方案 A · 地方时扫频"],
] as const;
const labels: Record<string, string> = {
  altitude_m: "高度 m", ltan_hours: "LTAN h", battery_capacity_j: "储能 J",
  array_cell_efficiency: "电池片效率", sunlit_load_w: "日照负载 W", eclipse_load_w: "地影负载 W",
};

function resultsTable(data: Screening, view: View): HTMLElement {
  const rows = visibleRows(data, view);
  if (!rows.length) return h("p", { className: "card-note", text: "此分类没有采样点。选择「全部」查看原始点集。" });
  const headers = ["序号", "判定", ...axes(data).map((axis) => labels[axis] ?? axis), "裕度 W", "最低 °C", "最高 °C", "判定依据"];
  const head = h("tr", {}, headers.map((text) => h("th", { text, attrs: { scope: "col" } })));
  const body = rows.map((row) => {
    const { point, status } = row;
    const coordinates = "param_value" in point ? [point.param_value] : [point.x_value, point.y_value];
    const values = [...coordinates, point.power_margin_w, point.temp_min_c, point.temp_max_c];
    return h("tr", { attrs: { "data-screening-index": String(point.index) } }, [
      h("th", { text: String(point.index), attrs: { scope: "row" } }),
      h("td", { attrs: { "data-label": "判定" } }, [h("strong", { text: statuses[status], className: "screen-" + status })]),
      ...values.map((v, i) => h("td", { attrs: { "data-label": headers[i + 2] ?? "" } }, [h("span", { className: "num", text: v === "missing" ? "缺失" : v.replace(/\.0+$/, "") })])),
      h("td", { text: reason(row), attrs: { "data-label": "判定依据" } }),
    ]);
  });
  const title = "采样点筛选结果 · " + statuses[view];
  return h("div", { className: "sheet-scroll", attrs: { tabindex: "0", role: "region", "aria-label": title } }, [
    h("table", { className: "compact-table", attrs: { "aria-label": title } }, [h("thead", {}, [head]), h("tbody", {}, body)]),
  ]);
}

function results(data: Screening): HTMLElement {
  let view: View = "all";
  const { report, counts } = data;
  const host = h("div");
  const status = liveStatus();
  const csv = briefButton("下载 CSV", "screening-csv", "下载当前筛选结果 CSV");
  const md = briefButton("下载 Markdown", "screening-md", "下载当前筛选结果 Markdown");
  const filename = () => `indigit-sat-${"param" in report ? "sweep" : "grid"}-${view}`;
  bindDownload(csv, status, () => filename() + ".csv", () => screeningCsv(data, view), "text/csv");
  bindDownload(md, status, () => filename() + ".md", () => screeningMarkdown(data, view), "text/markdown");
  const views: View[] = ["all", "pass", "fail", "unknown"];
  const buttons = views.map((key) => {
    const button = briefButton(`${statuses[key]} ${counts[key]}`, "screening-" + key);
    button.addEventListener("click", () => show(key));
    return button;
  });
  function show(key: View): void {
    view = key;
    buttons.forEach((b, i) => b.setAttribute("aria-pressed", String(key === views[i])));
    host.replaceChildren(resultsTable(data, view));
    csv.disabled = md.disabled = counts[view] === 0;
    status.textContent = `${statuses[view]} · 显示 ${counts[view]} / ${counts.all} 个点，导出仅含当前分类。`;
  }
  show("all");
  return h("div", { className: "screen-results" }, [
    h("h3", { text: report.baseline_name + " · " + ("param" in report ? "一维扫频" : "二维网格") }),
    h("p", { className: "screen-rules", text: ruleText(data) }),
    h("div", { className: "compare-brief", attrs: { role: "group", "aria-label": "按判定筛选" } }, buttons),
    host, h("div", { className: "compare-brief" }, [csv, md, status]),
    h("details", {}, [
      h("summary", { text: "源方案与报告身份" }),
      h("p", { text: report.baseline_id + " · " + report.headline }),
      h("p", { text: "冻结身份 " + report.baseline_frozen_identity }),
      h("p", { text: "源文件 " + report.baseline_source_sha256 }),
    ]),
    h("p", { className: "card-note", text: formatPublishedHonestyLine(report.honesty) }),
  ]);
}

/** 文件只在本地读取。快速切换报告时仅最后一次读取可以更新视图。 */
export function screeningCard(): HTMLElement {
  const select = h("select", { attrs: { "aria-label": "选择已筛选的示例报告" } }, [
    h("option", { text: "选择示例报告", attrs: { value: "" } }),
    ...examples.map(([value, text]) => h("option", { text, attrs: { value } })),
  ]);
  const input = h("input", { attrs: { type: "file", accept: ".json,application/json", hidden: "" } });
  const open = briefButton("打开本地 JSON", "screening-open");
  const feedback = liveStatus();
  const host = h("div", { attrs: { id: "screening-results", hidden: "" } });
  let revision = 0;
  async function load(read?: () => Promise<string>): Promise<void> {
    const current = ++revision;
    host.hidden = true;
    host.replaceChildren();
    feedback.classList.remove("mark-gap");
    feedback.textContent = read ? "正在读取报告…" : "";
    if (!read) return;
    try {
      const text = await read();
      if (current !== revision) return;
      const data = parseScreening(text);
      host.replaceChildren(results(data));
      host.hidden = false;
      feedback.textContent = `已读取 ${data.counts.all} 个采样点`;
    } catch (error) {
      if (current !== revision) return;
      feedback.textContent = error instanceof Error ? error.message : "无法读取报告";
      feedback.classList.add("mark-gap");
    }
  }
  select.addEventListener("change", () => {
    const id = select.value;
    void load(id ? () => fetchFixtureText(`fixtures/screening/${id}.json`) : undefined);
  });
  open.addEventListener("click", () => input.click());
  input.addEventListener("change", () => {
    const file = input.files?.[0];
    if (!file) return;
    input.value = "";
    select.value = "";
    void load(async () => {
      if (file.size > 2 * 1024 * 1024) throw new Error("报告超过 2 MiB，请检查文件。");
      return file.text();
    });
  });
  return h("section", { className: "card card-span-6 screening", attrs: { id: "screening", "aria-labelledby": "screening-title" } }, [
    h("h2", { text: "可行域筛选", attrs: { id: "screening-title" } }),
    h("p", { className: "card-note", text: "查看 Go 已判定的采样点。选择示例，或打开带约束的 sweep / sweep-grid JSON。文件仅在本地读取，示例阈值仅供演示。" }),
    h("div", { className: "compare-brief" }, [select, open, input, feedback]), host,
  ]);
}
