import { h } from "./dom.ts";
import type { AccessFirstResult } from "./load-fixture.ts";
import type { AccessBeat, AccessDocument } from "./parse-access.ts";
import { scanFact, scanLine } from "./render-reading.ts";
import { stateLine } from "./state-line.ts";

/** 区域、过境与这趟母线任务卡。只排版已发表样本，不把样本瓦特加进轨道平均账本。 */

export function buildImagingTrades(access: AccessFirstResult): HTMLElement {
  if (!access.ok) {
    return h("div", { className: "lead-trades" }, [
      missionErrorCard("区域", "access-region", access.message),
      missionErrorCard("过境", "access-pass", access.message),
      missionErrorCard("这趟母线", "access-bus", access.message),
    ]);
  }
  return h("div", { className: "lead-trades" }, [
    regionCard(access.doc),
    passCard(access.doc),
    busCard(access.doc),
  ]);
}

function missionErrorCard(title: string, id: string, message: string): HTMLElement {
  return h("article", { className: "card lead-card state-shell", attrs: { id, "data-state": "error" } }, [
    h("h2", { text: title }),
    stateLine("读取失败", message, "error"),
    h("p", { className: "card-note", text: "这里不编造区域、时间或瓦特。" }),
  ]);
}

function regionCard(doc: AccessDocument): HTMLElement {
  return h("article", { className: "card lead-card", attrs: { id: "access-region" } }, [
    h("h2", { text: "区域" }),
    h("div", { className: "scan-block" }, [
      scanLine("访问", doc.access_id),
      scanLine("假定目标", `${doc.target.source} · ${doc.target.marking}`),
    ]),
    h("p", { className: "info", text: "夹具没有地名。" }),
    h("p", { className: "mission-kicker", text: "光照" }),
    h("p", { text: doc.lighting.label }),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "适用域" }),
      h("p", { className: "info", text: doc.applicability }),
    ]),
  ]);
}

function passCard(doc: AccessDocument): HTMLElement {
  const beats = doc.beats.length === 0
    ? [h("p", { text: "夹具没有节拍时间窗。" })]
    : doc.beats.map((beat) => beatScan(beat));
  return h("article", { className: "card lead-card", attrs: { id: "access-pass" } }, [
    h("h2", { text: "过境" }),
    h("div", { className: "scan-facts" }, [
      scanFact("判定", doc.lighting.verdict, true),
      scanFact("几何可达", publishedBool(doc.lighting.geometry_reachable), false),
      scanFact("光照差", publishedBool(doc.lighting.lighting_poor), false),
    ]),
    h("p", { className: "info", text: "已发表的一次访问，不是实时预报，也不是根据 TLE 或公开星历目录预测的下次过境。" }),
    h("div", { className: "scan-block" }, [
      h("p", { className: "mission-kicker", text: "节拍" }),
      ...beats,
    ]),
    h("a", { text: "五拍播放", attrs: { href: "#access", "data-tree-open": "playback" } }),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan-block" }, [
        scanLine("verdict", doc.lighting.verdict),
        scanLine("geometry_reachable", publishedBool(doc.lighting.geometry_reachable)),
        scanLine("lighting_poor", publishedBool(doc.lighting.lighting_poor)),
      ]),
    ]),
  ]);
}

function busCard(doc: AccessDocument): HTMLElement {
  const summary = doc.summary;
  if (!summary.not_orbit_average_ledger) {
    return h("article", { className: "card lead-card", attrs: { id: "access-bus" } }, [
      h("h2", { text: "这趟母线" }),
      h("p", { className: "notice", text: "样本功率没有标成 not_orbit_average_ledger，这里不显示这些瓦特。", attrs: { role: "alert" } }),
    ]);
  }
  return h("article", { className: "card lead-card", attrs: { id: "access-bus" } }, [
    h("h2", { text: "这趟母线" }),
    h("p", { className: "scan-headline" }, [
      h("span", { className: "lead-side", text: "功率裕度变化" }),
      h("strong", { className: "lead-figure", text: publishedWatt(summary.power_margin_change_w) }),
    ]),
    h("div", { className: "scan-block" }, [
      scanLine("样本功率裕度", publishedWatt(summary.sample_power_margin_w)),
      scanLine("巡航姿态功率裕度", publishedWatt(summary.cruise_power_margin_w)),
      scanLine("样本发电", publishedWatt(summary.sample_generation_w)),
      scanLine("巡航姿态发电", publishedWatt(summary.cruise_generation_w)),
      scanLine("发电变化", publishedWatt(summary.generation_change_w)),
    ]),
    h("p", {
      className: "info",
      text: "稳住中点相对巡航姿态。not_orbit_average_ledger：不是轨道平均账本，不加入 power_margin_w，也不是方案级地影能量或温度包络。",
    }),
  ]);
}

function beatScan(beat: AccessBeat): HTMLElement {
  return scanLine(beatShort(beat.id), `${publishedSeconds(beat.orbit_t0_s)}–${publishedSeconds(beat.orbit_t1_s)}`);
}

function beatShort(id: string): string {
  switch (id) {
    case "wide":
      return "远景";
    case "slew":
      return "机动";
    case "settle":
      return "稳住";
    case "magnify":
      return "放大";
    case "pullback":
      return "拉回";
    default:
      return id;
  }
}

/** 只排版已发表的 JSON 数字，不把样本瓦特加进轨道平均账本。 */
function publishedWatt(value: number): string {
  return `${value.toFixed(6)} W`;
}

function publishedSeconds(value: number): string {
  return `${value.toFixed(6)} s`;
}

function publishedBool(value: boolean): string {
  return value ? "true" : "false";
}
