import { tableScroll } from "./ui/table-scroll.ts";
import { h } from "./dom.ts";
import { buildEvidence } from "./evidence.ts";
import type { GltfMount } from "./gltf-mount.ts";
import { displayCliNumber, GEOMETRY_VIEWPORT_HONESTY_NOTE } from "./labels.ts";
import { isRecord } from "./json.ts";
import { lazyImport } from "./lazy-export-bind.ts";
import type { AccessFirstResult } from "./load-fixture.ts";
import { publicUrl } from "./load-fixture.ts";
import type { AccessBeat, AccessDocument } from "./parse-access.ts";
import { buildProvenance, geometryRelation } from "./provenance.ts";
import { scanFact, scanLine } from "./render-reading.ts";
import { failedShell } from "./render-shell.ts";
import { stateLine } from "./state-line.ts";
import type { CompareRow, ParsedCompare, ProvenanceItem, ScreenFixture } from "./types.ts";

const loadTradeInspect = lazyImport(() => import("./trade-inspect.ts"));

export interface DetailViews {
  geometry: HTMLElement;
  mountA: GltfMount;
  mountB: GltfMount;
  geometryExportHost: HTMLElement;
  provenanceSection: HTMLElement;
  evidenceSection: HTMLElement;
  provenanceExportHost: HTMLElement;
  provenance: ProvenanceItem[];
  schemes: HTMLElement;
  notesCard: HTMLElement;
  modelCard: HTMLElement;
  workspace: HTMLElement;
  caseNav: HTMLElement;
  factorNav: HTMLElement;
}

export function buildDetailViews(fixture: ScreenFixture, compare: ParsedCompare): DetailViews {
  const provenance = buildProvenance(fixture);
  const evidence = buildEvidence(fixture);
  const mountA = viewport("方案 A", compare.schemeA.id, publicUrl(fixture.gltf.scheme_a));
  const mountB = viewport("方案 B", compare.schemeB.id, publicUrl(fixture.gltf.scheme_b));
  const geometryExportHost = h("div", { className: "geometry-export-host", attrs: { id: "geometry-export" } });
  const geometry = h("section", { className: "card card-span-6", attrs: { id: "geometry" } }, [
    h("h2", { text: "方案几何" }),
    h("p", { text: geometryRelation(fixture.scheme_a, fixture.scheme_b) }),
    geometryExportHost,
    h("div", { className: "viewports" }, [mountA.article, mountB.article]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "export-gltf 原文" }),
      h("pre", { text: fixture.export_gltf.scheme_a }),
      h("pre", { text: fixture.export_gltf.scheme_b }),
    ]),
  ]);

  const evidenceSection = h("section", { className: "card card-span-3", attrs: { id: "evidence" } }, [
    h("h2", { text: "证据" }),
    h("p", { className: "info", text: "全部已登记行在表里。科学状态在核对完成前是未验证。" }),
    h("details", { className: "card-fold", attrs: { "data-fold": "evidence" } }, [
      h("summary", { text: "证据表" }),
      tableScroll("证据表，可横向滚动", [
        h("table", {}, [
          h("caption", { text: "数据项、来源、标记和科学状态。" }),
          h("thead", {}, [
            h("tr", {}, [
              h("th", { text: "数据项", attrs: { scope: "col" } }),
              h("th", { text: "来源", attrs: { scope: "col" } }),
              h("th", { text: "标记", attrs: { scope: "col" } }),
              h("th", { text: "科学状态", attrs: { scope: "col" } }),
            ]),
          ]),
          h(
            "tbody",
            {},
            evidence.map((row) =>
              h("tr", {}, [
                h("th", { text: row.item, attrs: { scope: "row" } }),
                h("td", { text: row.source }),
                h("td", { text: row.mark }),
                h("td", { text: row.status }),
              ]),
            ),
          ),
        ]),
      ]),
    ]),
  ]);

  const provenanceExportHost = h("div", { className: "provenance-export-host", attrs: { id: "provenance-export" } });
  const provenanceSection = h("section", { className: "card card-span-3", attrs: { id: "provenance" } }, [
    h("div", { className: "panel-title" }, [h("h2", { text: "来源" }), h("span", { className: "tag", text: "只读" })]),
    h("p", { className: "info", text: "全部已登记输入在列表里。不确定度没有字段，记为缺失。" }),
    provenanceExportHost,
    h("details", { className: "card-fold", attrs: { "data-fold": "provenance" } }, [
      h("summary", { text: "已登记来源" }),
      h(
        "div",
        { className: "prov-list" },
        provenance.map((item) => provenanceCard(item)),
      ),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "方案 JSON 原文" }),
      h("pre", { text: fixture.scheme_a_text }),
      h("pre", { text: fixture.scheme_b_text }),
    ]),
  ]);

  const schemes = h("section", { className: "card card-span-6", attrs: { id: "schemes" } }, [
    h("h2", { text: "冻结方案" }),
    schemeCard("方案 A", fixture.scheme_a, compare.schemeA.id, rowOf(compare, "orbit_altitude_m"), rowOf(compare, "nodal_local_time_h"), "schemeA", compare.scientificStatus, compare.schemeA),
    schemeCard("方案 B", fixture.scheme_b, compare.schemeB.id, rowOf(compare, "orbit_altitude_m"), rowOf(compare, "nodal_local_time_h"), "schemeB", compare.scientificStatus, compare.schemeB),
  ]);

  const caseNav = h("nav", { className: "factor-nav", attrs: { "aria-label": "命名工况" } });
  const factorNav = h("nav", { className: "factor-nav", attrs: { "aria-label": "只改一项" } });
  const workspace = h("section", { className: "card card-span-6 nav-wrap", attrs: { id: "workspace" } }, [
    h("h2", { text: "工作区" }),
    h("nav", { className: "side-nav", attrs: { "aria-label": "工作区" } }, [
      anchor("区域", "#access-region"),
      anchor("过境", "#access-pass"),
      anchor("这趟母线", "#access-bus"),
      anchor("覆盖与重访", "#coverage"),
      anchor("对照", "#compare"),
      anchor("瓦特账本", "#ledger"),
      anchor("地影能量", "#eclipse-energy"),
      anchor("温度包络", "#temperature"),
      anchor("不变的量", "#unchanged"),
      anchor("工况", "#cases"),
      anchor("只改一项", "#factors"),
      anchor("成像过境", "#access"),
      anchor("地影参考", "#reference-eclipse"),
      anchor("发射约束", "#launch"),
      anchor("导热网络", "#conductance-network"),
      anchor("星间视线", "#isl"),
      anchor("方案几何", "#geometry"),
      anchor("来源", "#provenance"),
      anchor("证据", "#evidence"),
      anchor("验证清单", "#validation"),
    ]),
    h("p", { className: "side-title", text: "工况" }),
    caseNav,
    h("p", { className: "side-title", text: "只改一项" }),
    factorNav,
  ]);

  const modelCard = h("section", { className: "card card-span-3", attrs: { id: "model" } }, [
    h("h2", { text: "模型层级" }),
    modelRow("环境与时间", "ltan", "升交点地方时 LTAN。本屏只读。"),
    modelRow("电源与热", "只读", "光照、地影、功率裕度、温度包络、瓦特账本和地影能量来自 Go 命令行。"),
    modelRow("地影参考", "只读", "可选的 Orekit 圆锥本影记录。不是权威光照，浏览器不重算。"),
    modelRow("刚体与姿态", "演示", "成像过境只播放 Go 的本体姿态和万向架采样。不是姿态控制，也不是六自由度。"),
    modelRow("姿态控制", "后续", "不在第一切片。没有编辑或求解入口。"),
    modelRow("CCSDS 交换", "后续", "不在第一切片。没有编辑或求解入口。"),
    modelRow("精密星历", "后续", "不在第一切片。没有编辑或求解入口。"),
  ]);

  const notesCard = h("section", { className: "card card-span-6", attrs: { id: "notes" } }, [
    h("h2", { text: "命令行注释" }),
    h(
      "ul",
      { className: "notes" },
      compare.notes.map((note) => h("li", { text: note })),
    ),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "命令行原文" }),
      h("pre", { text: fixture.cli_text }),
    ]),
  ]);

  return {
    geometry,
    mountA: mountA.mount,
    mountB: mountB.mount,
    geometryExportHost,
    provenanceSection,
    evidenceSection,
    provenanceExportHost,
    provenance,
    schemes,
    notesCard,
    modelCard,
    workspace,
    caseNav,
    factorNav,
  };
}

export function referenceLoaded(text: string): HTMLElement {
  return h("section", { className: "card card-span-3 reading", attrs: { id: "reference-eclipse" } }, [
    h("h2", { text: "地影参考" }),
    h("div", { className: "reading-marks" }, [h("span", { className: "badge", text: "参考 / 非权威" })]),
    h("div", { className: "reference-eclipse-export-host", attrs: { id: "reference-eclipse-export" } }),
    h("pre", { text }),
  ]);
}

export function referenceFailed(message: string): HTMLElement {
  return failedShell("reference-eclipse", "地影参考", message, "card-span-3");
}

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

function schemeCard(
  title: string,
  scheme: unknown,
  id: string,
  altitude: CompareRow | undefined,
  ltan: CompareRow | undefined,
  side: "schemeA" | "schemeB",
  scientificStatus: string,
  identity: { frozenIdentity: string; sourceSha256: string },
): HTMLElement {
  const name = schemeName(scheme);
  const note = schemeNote(scheme);
  return h("article", { className: "scheme-card" }, [
    h("h3", { text: title }),
    h("p", { className: "scheme-name", text: `${name} · ${id}` }),
    quantityLine("轨道高度", altitude, side, scientificStatus),
    quantityLine("升交点地方时 LTAN", ltan, side, scientificStatus),
    h("p", { className: "metric-line" }, [h("span", { text: "姿态模式" }), h("strong", { text: attitudeModeText(scheme) })]),
    h("p", { className: "metric-line" }, [h("span", { text: "帆板指向" }), h("strong", { text: arrayPointingText(scheme) })]),
    h("p", { className: "metric-line" }, [h("span", { text: "蓄电池" }), h("strong", { text: batteryText(scheme) })]),
    h("p", { className: "hash", text: `冻结身份 ${identity.frozenIdentity || "未冻结"}` }),
    h("p", { className: "hash", text: `源文件 ${identity.sourceSha256 || "缺失"}` }),
    h("p", { className: "info", text: note }),
  ]);
}

function attitudeModeText(scheme: unknown): string {
  return modeTokenText(scheme, "attitude_mode");
}

function arrayPointingText(scheme: unknown): string {
  return modeTokenText(scheme, "array_pointing");
}

function modeTokenText(scheme: unknown, field: "attitude_mode" | "array_pointing"): string {
  if (!isRecord(scheme) || !isRecord(scheme.assumptions) || !isRecord(scheme.assumptions[field])) return "缺失";
  const mode = scheme.assumptions[field];
  const token = typeof mode.mode === "string" ? mode.mode : "缺失";
  const source = typeof mode.source === "string" ? mode.source : "缺失";
  return `${token} · ${source}`;
}

function batteryText(scheme: unknown): string {
  if (!isRecord(scheme) || !isRecord(scheme.assumptions) || !isRecord(scheme.assumptions.battery)) return "缺失";
  const battery = scheme.assumptions.battery;
  const capacity = isRecord(battery.energy_capacity_j) ? battery.energy_capacity_j : undefined;
  const fraction = isRecord(battery.usable_fraction) ? battery.usable_fraction : undefined;
  const efficiency = isRecord(battery.charge_discharge_efficiency) ? battery.charge_discharge_efficiency : undefined;
  const capacityValue = capacity !== undefined && typeof capacity.value === "number" ? String(capacity.value) : "缺失";
  const capacityUnit = capacity !== undefined && typeof capacity.unit === "string" ? capacity.unit : "缺失";
  const fractionValue = fraction !== undefined && typeof fraction.value === "number" ? String(fraction.value) : "缺失";
  const efficiencyValue = efficiency !== undefined && typeof efficiency.value === "number" ? String(efficiency.value) : "缺失";
  const source = capacity !== undefined && typeof capacity.source === "string" ? capacity.source : "缺失";
  return `${capacityValue} ${capacityUnit} · 可用比例 ${fractionValue} · 充放电效率 ${efficiencyValue} · ${source}`;
}

function quantityLine(label: string, row: CompareRow | undefined, side: "schemeA" | "schemeB", scientificStatus: string): HTMLElement {
  if (!row) {
    return h("p", { className: "metric-line" }, [h("span", { text: label }), h("strong", { className: "mark-gap", text: "缺失" })]);
  }
  const cell = row[side];
  const quiet = row.marking === "simulated" || row.marking === scientificStatus ? "" : row.marking;
  const line = h("p", { className: "metric-line" }, [
    h("span", { text: `${label} · ${row.unit}` }),
    h("strong", { text: displayCliNumber(cell.raw, cell.present), attrs: { title: `${cell.raw} · ${row.marking}` } }),
  ]);
  if (quiet.length > 0) line.append(h("small", { text: quiet }));
  void loadTradeInspect()
    .then((mod) => {
      mod.bindTradeInspect(line, mod.READING_KICKER, mod.singleCellInspectFacts(label, cell, row.unit));
    })
    .catch(() => undefined);
  return line;
}

function provenanceCard(item: ProvenanceItem): HTMLElement {
  return h("article", { className: "prov-item" }, [
    h("h3", { text: item.label }),
    h("p", { className: "prov-value", text: item.valueText }),
    definition("方案", item.scheme),
    definition("来源类别", item.source),
    definition("单位", item.unit),
    definition("参考系或作用点", item.frame),
    definition("适用域", item.domain),
    definition("不确定度", item.uncertainty),
    definition("登记或原始来源", item.origin),
    definition("冻结配置身份", item.frozenIdentity),
    definition("冻结状态", item.frozenState),
  ]);
}

function definition(term: string, value: string): HTMLElement {
  return h("p", { className: "def" }, [h("span", { text: term }), h("span", { text: value })]);
}

function viewport(title: string, schemeId: string, url: string): { article: HTMLElement; mount: GltfMount } {
  const viewName = schemeId.length > 0 ? schemeId : "缺失";
  const canvas = h("canvas", {
    attrs: {
      "aria-label": `${title} ${viewName} 的 glTF 显示副本。simulated，未验证。几何权威是参数化方案，不是这个场景。`,
    },
  });
  const status = h("p", {
    className: "gltf-status",
    attrs: { role: "status", "data-state": "loading" },
    text: "正在读取 glTF…",
  });
  const legend = h("p", { className: "info", text: GEOMETRY_VIEWPORT_HONESTY_NOTE });
  const reset = h("button", {
    className: "ghost viewport-reset",
    text: "重置视角",
    attrs: { type: "button", "aria-label": `重置${title}默认视角` },
  });
  const resetStatus = h("p", {
    className: "viewport-reset-status",
    attrs: { role: "status", "aria-live": "polite", "aria-atomic": "true" },
    text: "",
  });
  const frameBox = h("div", {
    className: "viewport viewport-large",
    attrs: {
      tabindex: "0",
      role: "application",
      "aria-label": `${title} ${viewName} 三维视口。聚焦后按 R 重置默认视角。`,
    },
  }, [canvas]);
  const titleNode = h("h3", { text: viewName });
  const nodes = h("div", {
    className: "node-tree",
    attrs: { "aria-label": `${viewName} 的已发表节点` },
  }, [
    stateLine("正在读取", "正在读取已发表节点…", "loading"),
  ]);
  const prefixNote = h("div", { className: "prefix-note", attrs: { hidden: "hidden" } });
  const article = h("article", { className: "gltf-card" }, [
    h("p", { className: "mission-kicker", text: title }),
    titleNode,
    prefixNote,
    h("div", { className: "gltf-bench" }, [nodes, frameBox]),
    status,
    reset,
    resetStatus,
    legend,
  ]);
  return {
    article,
    mount: {
      canvas,
      viewport: frameBox,
      status,
      legend,
      reset,
      resetStatus,
      url,
      title: titleNode,
      nodes,
      prefixNote,
      requestedSchemeId: schemeId,
    },
  };
}

function modelRow(title: string, tag: string, detail: string): HTMLElement {
  return h("div", { className: "model-row" }, [
    h("div", { className: "model-head" }, [h("strong", { text: title }), h("span", { className: "tag", text: tag })]),
    h("small", { text: detail }),
  ]);
}

function anchor(text: string, href: string): HTMLAnchorElement {
  return h("a", { text, attrs: { href, "aria-label": text } });
}

function rowOf(compare: ParsedCompare, name: string): CompareRow | undefined {
  return compare.rows.find((row) => row.name === name);
}

function schemeName(value: unknown): string {
  if (typeof value === "object" && value !== null && "name" in value && typeof value.name === "string") return value.name;
  return "缺失";
}

function schemeNote(value: unknown): string {
  if (typeof value === "object" && value !== null && "note" in value && typeof value.note === "string") return value.note;
  return "";
}
