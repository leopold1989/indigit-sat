import type { PointSession } from "./point-marks.ts";
import { h } from "./dom.ts";
import { bindDownload, briefButton, formatPublishedHonestyLine, liveStatus } from "./render-compare-shared.ts";
import { axes, coordinates, metrics, reason, ruleText, statuses, visibleRows, type Screening, type ScreenedPoint, type View } from "./screening.ts";
import { availableViews, pairViews, type PairView, type ScreeningPair } from "./screening-compare.ts";
import { pairCsv, pairMarkdown, screeningCsv, screeningMarkdown } from "./screening-export.ts";
import { label, shown } from "./screening-map.ts";
import { screeningMap } from "./render-screening-map.ts";

function table(headers: string[], body: HTMLElement[], title: string, paired = false): HTMLElement {
  if (!body.length) return h("p", { className: "card-note", text: "此分类没有采样点。选择「全部」查看原始点集。" });
  const head = h("tr", {}, headers.map((text) => h("th", { text, attrs: { scope: "col" } })));
  const className = paired ? "compact-table pair-table" : "compact-table";
  return h("div", { className: "sheet-scroll", attrs: { tabindex: "0", role: "region", "aria-label": title } }, [
    h("table", { className, attrs: { "aria-label": title } }, [h("thead", {}, [head]), h("tbody", {}, body)]),
  ]);
}

function verdict(row: ScreenedPoint): HTMLElement {
  return h("strong", { text: statuses[row.status], className: "screen-" + row.status });
}

function singleTable(data: Screening, view: View): HTMLElement {
  const headers = ["序号", "判定", ...axes(data).map((axis) => label(axis)), "裕度 W", "最低 °C", "最高 °C", "判定依据"];
  const body = visibleRows(data, view).map((row) => {
    const { point } = row;
    const values = [...coordinates(row), point.power_margin_w, point.temp_min_c, point.temp_max_c];
    return h("tr", { attrs: { "data-screening-index": String(point.index) } }, [
      h("th", { text: String(point.index), attrs: { scope: "row" } }),
      h("td", { attrs: { "data-label": "判定" } }, [verdict(row)]),
      ...values.map((v, i) => h("td", { attrs: { "data-label": headers[i + 2] ?? "" } }, [h("span", { className: "num", text: shown(v) })])),
      h("td", { text: reason(row), attrs: { "data-label": "判定依据" } }),
    ]);
  });
  return table(headers, body, "采样点筛选结果 · " + statuses[view]);
}

function side(row: ScreenedPoint, name: string): HTMLElement {
  const p = row.point;
  const cell = (key: string, value: string) => h("span", { className: "pair-value" }, [
    h("span", { text: key }), h("span", { text: shown(value), className: "num" }),
  ]);
  return h("td", { attrs: { "data-label": name } }, [
    verdict(row), h("span", { text: reason(row), className: "pair-reason" }),
    h("div", { className: "pair-metrics" }, [
      cell("裕度 W", p.power_margin_w), cell("最低 °C", p.temp_min_c), cell("最高 °C", p.temp_max_c),
    ]),
  ]);
}

function pairTable(pair: ScreeningPair, view: PairView): HTMLElement {
  const left = "A · " + pair.a.report.baseline_name;
  const right = "B · " + pair.b.report.baseline_name;
  const names = axes(pair.a);
  const body = pair.groups[view].map(({ a, b, changes }) => {
    const index = String(a.point.index);
    const coords = coordinates(a).map((value, i) => h("span", { text: label(names[i]!, shown(value)) }));
    if (changes.length) coords.push(h("span", { className: "check-difference", text: "差异 · " + changes.map((m) => metrics[m].name).join("、") }));
    return h("tr", { attrs: { "data-screening-index": index } }, [
      h("th", { attrs: { scope: "row" } }, [h("span", { text: "序号 " + index }), ...coords]),
      side(a, left), side(b, right),
    ]);
  });
  return table(["采样点", left, right], body, "同坐标采样点对照 · " + pairViews[view], true);
}

function source(data: Screening, prefix: string): HTMLElement[] {
  const { report } = data;
  return [
    h("p", { text: prefix + report.baseline_id + " · " + report.headline }),
    h("p", { text: "冻结身份 " + report.baseline_frozen_identity }),
    h("p", { text: "源文件 " + report.baseline_source_sha256 }),
  ];
}

interface Filters<V extends string> {
  views: [V, ...V[]];
  names: Record<V, string>;
  indices: (view: V) => number[];
  render: (view: V) => HTMLElement;
  csv: (view: V) => string;
  md: (view: V) => string;
}

function results<V extends string>(data: Screening, filters: Filters<V>, initial: V, choose: (v: V) => void,
  state: PointSession, pair?: ScreeningPair): HTMLElement {
  const other = pair?.b;
  const { report } = data;
  const { views, names, indices } = filters;
  const count = (v: V) => indices(v).length;
  let view = initial;
  const host = h("div");
  const map = screeningMap(data, pair, host, state, () => {
    show(views[0]);
    choose(views[0]);
  });
  const status = liveStatus();
  const csv = briefButton("下载 CSV", "screening-csv", "下载当前筛选结果 CSV");
  const md = briefButton("下载 Markdown", "screening-md", "下载当前筛选结果 Markdown");
  const filename = () => "indigit-sat-" + (other ? "pair-" : "") + ("param" in report ? "sweep-" : "grid-") + view;
  bindDownload(csv, status, () => filename() + ".csv", () => filters.csv(view), "text/csv");
  bindDownload(md, status, () => filename() + ".md", () => filters.md(view), "text/markdown");
  const buttons = views.map((key) => {
    const button = briefButton(names[key] + " " + count(key), "screening-" + key);
    button.addEventListener("click", () => { show(key); choose(key); });
    return button;
  });
  function show(key: V): void {
    view = key;
    buttons.forEach((b, i) => b.setAttribute("aria-pressed", String(key === views[i])));
    host.replaceChildren(filters.render(view));
    map.filter(indices(view));
    csv.disabled = md.disabled = count(view) === 0;
    status.textContent = names[view] + " · 显示 " + count(view) + " / " + data.counts.all + " 个点，导出仅含当前分类。";
  }
  show(view);
  const kind = "param" in report ? "一维扫频" : "二维网格";
  return h("div", { className: "screen-results" }, [
    h("h3", { text: other ? kind + " · 同坐标对照" : report.baseline_name + " · " + kind }),
    h("p", { className: "screen-rules", text: ruleText(data) }),
    ...(other ? [h("p", { className: "card-note", text: "仅对照相同坐标，其他输入可能不同。「约束值缺失」包含已判为未通过的点，可与「判定不同」重叠。" })] : []),
    h("div", { className: "compare-brief", attrs: { role: "group", "aria-label": "按判定筛选" } }, buttons.slice(0, 4)),
    ...(other ? [h("div", { className: "compare-brief", attrs: { role: "group", "aria-label": "按单项差异筛选" } }, [
      h("span", { text: "单项判定不同" }), ...buttons.slice(4),
    ])] : []),
    map.bulk, map.root, map.tray, host, h("div", { className: "compare-brief" }, [csv, md, status]),
    h("details", {}, [
      h("summary", { text: "源方案与报告身份" }),
      h("p", { text: report.model_id + " · " + report.node_kind }),
      ...source(data, other ? "A · " : ""), ...(other ? source(other, "B · ") : []),
    ]),
    h("p", { className: "card-note", text: formatPublishedHonestyLine(report.honesty) }),
  ]);
}

export function singleResults(data: Screening, initial: View, choose: (v: View) => void, state: PointSession): HTMLElement {
  return results<View>(data, {
    views: ["all", "pass", "fail", "unknown"], names: statuses, indices: (v) => visibleRows(data, v).map((r) => r.point.index),
    render: (v) => singleTable(data, v), csv: (v) => screeningCsv(data, v), md: (v) => screeningMarkdown(data, v),
  }, initial, choose, state);
}

export function pairResults(pair: ScreeningPair, initial: PairView, choose: (v: PairView) => void, state: PointSession): HTMLElement {
  return results<PairView>(pair.a, {
    views: availableViews(pair), names: pairViews, indices: (v) => pair.groups[v].map((r) => r.a.point.index),
    render: (v) => pairTable(pair, v), csv: (v) => pairCsv(pair, v), md: (v) => pairMarkdown(pair, v),
  }, initial, choose, state, pair);
}
