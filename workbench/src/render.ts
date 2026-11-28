import { downloadFixtureFile } from "./download.ts";
import { h } from "./dom.ts";
import { buildEvidence } from "./evidence.ts";
import {
  currentNavHref,
  exportControlName,
  exportControlText,
  exportFile,
  exportViewFromHash,
} from "./export-view.ts";
import type { LoadedExportText } from "./export-view.ts";
import { auditNodes, caseSection, factorSection, quantitySheet } from "./render-audit.ts";
import type { GltfMount } from "./gltf-view.ts";
import type { AccessDocument } from "./parse-access.ts";
import { renderAccessError, renderAccessSection, type AccessMount } from "./render-access.ts";
import {
  differenceColumnLabel,
  differenceIntro,
  displayCliNumber,
  GEOMETRY_AUTHORITY_NOTE,
  quantityLabel,
  schemeSideLabel,
  showsSimulatedBadge,
  verdictLabel,
  VIEWPORT_LIGHT_NOTE,
} from "./labels.ts";
import { isRecord } from "./json.ts";
import { publicUrl } from "./load-fixture.ts";
import { CASE_VIEWS, casePanelId, FACTOR_GROUPS, factorPanelId, factorView, findQuantity, otherValueRows, temperatureLedgerRows } from "./partition.ts";
import type { CaseKey, FactorKey } from "./partition.ts";
import { buildProvenance, geometryRelation } from "./provenance.ts";
import type { CaseFixture, CompareRow, FactorFixture, ParsedCompare, ProvenanceItem, ScreenFixture } from "./types.ts";

export interface DeferredRequest {
  factor: (key: FactorKey) => void;
  case: (key: CaseKey) => void;
}

export interface WorkbenchView {
  gltf: GltfMount[];
  loaded: LoadedExportText;
  syncExport: () => void;
  fillFactor: (key: FactorKey, fixture: FactorFixture) => void;
  failFactor: (key: FactorKey, message: string) => void;
  fillCase: (key: CaseKey, fixture: CaseFixture) => void;
  failCase: (key: CaseKey, message: string) => void;
  armAccess: () => void;
  fillAccess: (doc: AccessDocument, gltfUrl: string) => AccessMount | null;
  failAccess: (message: string) => void;
  armReference: () => void;
  fillReference: (text: string) => void;
  failReference: (message: string) => void;
}

export function renderLoadError(root: HTMLElement, message: string): void {
  root.replaceChildren(
    h("section", { className: "panel notice-wrap" }, [
      h("h1", { text: "对照没有载入" }),
      h("p", { className: "notice", text: message, attrs: { role: "alert" } }),
      h("p", { text: "工作台不另算光照、地影、功率或温度。" }),
    ]),
  );
}

export function renderWorkbench(root: HTMLElement, fixture: ScreenFixture, request: DeferredRequest): WorkbenchView {
  const compare = fixture.compare;
  const provenance = buildProvenance(fixture);
  const evidence = buildEvidence(fixture);
  const loaded: LoadedExportText = {
    compareText: fixture.cli_text,
    factors: {},
    cases: {},
    accessText: undefined,
    referenceText: undefined,
  };
  const exportButton = h("button", {
    text: "导出主对照",
    attrs: { type: "button", id: "export-current" },
  });
  const exportStatus = h("span", {
    className: "export-status",
    attrs: { id: "export-status", role: "status" },
  });
  exportButton.addEventListener("click", () => {
    const file = exportFile(exportViewFromHash(location.hash), loaded);
    if (file === undefined || exportButton.getAttribute("aria-disabled") === "true") {
      exportStatus.textContent = "这一视图的夹具没有载入，没有导出。";
      return;
    }
    downloadFixtureFile(file.filename, file.body, file.mediaType);
    exportStatus.textContent = `已导出 ${file.filename}。内容是已加载夹具，未验证，simulated。`;
  });

  const theme = h("button", {
    className: "ghost",
    text: "浅色",
    attrs: { type: "button", "aria-pressed": "false" },
  });
  theme.addEventListener("click", () => {
    const light = document.body.classList.toggle("light");
    theme.textContent = light ? "深色" : "浅色";
    theme.setAttribute("aria-pressed", light ? "true" : "false");
  });

  const badges = [
    h("span", { className: "badge badge-unverified", text: compare.scientificStatus === "unverified" ? "未验证" : compare.scientificStatus }),
  ];
  if (showsSimulatedBadge(compare)) {
    badges.push(h("span", { className: "badge badge-sim", text: "仿真" }));
  }
  const changed = compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ");
  const disclosure = h("details", { className: "status-note" }, [
    h("summary", { text: "说明" }),
    h("p", { text: fixture.fixture.notice }),
    h("p", { text: "顶栏「未验证」在核对完成前不撤下。「仿真」表示本屏数值来自仿真，契约标记是 simulated。这两枚标记不再写在每个数字旁边。" }),
    h("p", { text: "地影能量是命令行 eclipse_energy 段，单位是焦耳（J）。契约名是 eclipse_joule。这些焦耳不加入 power_margin_w。" }),
    h("p", { text: "「只改一项」切换已经发表的单因素原文，五组顺序不变。「来源」列出输入类别。冻结身份写在方案的哈希行上。" }),
    metaList([
      ["model_id", compare.modelId],
      ["scientific_status", compare.scientificStatus],
      ["output_marking", compare.outputMarking],
      ["node_kind", compare.nodeKind],
      ["beta_mapping", compare.betaMapping],
      ["difference_class", compare.differenceClass],
      ["single_factor", compare.singleFactor],
      ["changed_inputs", changed],
    ]),
  ]);

  const header = h("header", { className: "top" }, [
    h("div", { className: "brand" }, [
      h("span", { className: "brand-mark", text: "SL", attrs: { "aria-hidden": "true" } }),
      h("div", {}, [h("strong", { text: "数字卫星" }), h("small", { text: "SATELLITE LAB" })]),
    ]),
    h("div", { className: "project" }, [
      h("strong", { text: `${compare.schemeA.id} / ${compare.schemeB.id}` }),
      h("small", { text: "第一切片 · 能量–轨道–热对照" }),
    ]),
    h("div", { className: "top-actions" }, [...badges, disclosure, exportButton, exportStatus, theme]),
  ]);

  const schemes = h("aside", { className: "sidebar", attrs: { id: "schemes" } }, [
    h("p", { className: "side-title", text: "冻结方案" }),
    schemeCard("方案 A", fixture.scheme_a, compare.schemeA.id, rowOf(compare, "orbit_altitude_m"), rowOf(compare, "nodal_local_time_h"), "schemeA", compare.scientificStatus, compare.schemeA),
    schemeCard("方案 B", fixture.scheme_b, compare.schemeB.id, rowOf(compare, "orbit_altitude_m"), rowOf(compare, "nodal_local_time_h"), "schemeB", compare.scientificStatus, compare.schemeB),
    h("nav", { className: "side-nav", attrs: { "aria-label": "工作区" } }, [
      anchor("对照", "#compare"),
      anchor("瓦特账本", "#ledger"),
      anchor("地影能量", "#eclipse-energy"),
      anchor("温度包络", "#temperature"),
      anchor("不变的量", "#unchanged"),
      anchor("工况", "#cases"),
      anchor("单因素", "#factors"),
      anchor("成像过境", "#access"),
      anchor("地影参考", "#reference-eclipse"),
      anchor("几何", "#geometry"),
      anchor("来源", "#provenance"),
      anchor("证据", "#evidence"),
    ]),
    h("p", { className: "side-title factor-nav-title", text: "工况" }),
    h(
      "nav",
      { className: "factor-nav", attrs: { "aria-label": "命名工况" } },
      CASE_VIEWS.map((view) => anchor(view.label, `#${casePanelId(view.key)}`)),
    ),
    h("p", { className: "side-title factor-nav-title", text: "只改一项" }),
    h(
      "nav",
      { className: "factor-nav", attrs: { "aria-label": "只改一项" } },
      FACTOR_GROUPS.map((group) =>
        h("div", { className: "factor-nav-group" }, [
          h("p", { className: "factor-nav-label", text: group.label }),
          ...group.keys.map((key) => {
            const view = factorView(key);
            return anchor(view.label, `#${factorPanelId(view.key)}`);
          }),
        ]),
      ),
    ),
    h("div", { className: "side-group" }, [
      h("p", { className: "side-title", text: "模型层级" }),
      modelRow("环境与时间", "ltan", "升交点地方时 LTAN。本屏只读。"),
      modelRow("电源与热", "只读", "光照、地影、功率裕度、温度包络、瓦特账本和地影能量来自 Go 命令行。"),
      modelRow("地影参考", "只读", "可选的 Orekit 圆锥本影记录。不是权威光照，浏览器不重算。"),
      modelRow("刚体与姿态", "演示", "成像过境只播放 Go 的本体姿态和万向架采样。不是姿态控制，也不是六自由度。"),
      modelRow("姿态控制", "后续", "不在第一切片。没有编辑或求解入口。"),
      modelRow("CCSDS 交换", "后续", "不在第一切片。没有编辑或求解入口。"),
      modelRow("精密星历", "后续", "不在第一切片。没有编辑或求解入口。"),
    ]),
  ]);

  const syncExport = (hash: string): void => {
    const view = exportViewFromHash(hash);
    const file = exportFile(view, loaded);
    exportButton.textContent = exportControlText(view);
    const name = exportControlName(view);
    exportButton.setAttribute("aria-label", file === undefined ? `${name}。夹具未载入，不会写出替代内容` : name);
    if (file === undefined) exportButton.setAttribute("aria-disabled", "true");
    else exportButton.removeAttribute("aria-disabled");
    const href = currentNavHref(view);
    for (const link of schemes.querySelectorAll("a[href]")) {
      if (link.getAttribute("href") === href) link.setAttribute("aria-current", "true");
      else link.removeAttribute("aria-current");
    }
  };
  window.addEventListener("hashchange", () => {
    exportStatus.textContent = "";
    syncExport(location.hash);
  });
  syncExport(location.hash);

  const compareSection = h("section", { className: "panel", attrs: { id: "compare" } }, [
    h("div", { className: "heading" }, [
      h("div", {}, [
        h("small", { text: "实验工作台 / 第一切片" }),
        h("h1", { text: "两个方案的对照" }),
        h("p", { text: differenceIntro(compare) }),
      ]),
    ]),
    leadTrades(compare),
    ...auditNodes(compare),
    quantitySheet(
      "对照量",
      "命令行 value 段里除温度包络以外的行。温度在上面的分区。列入 unchanged_quantities 的差值写成不变。标记列是命令行原文。",
      otherValueRows(compare.rows),
      compare,
      "h2",
    ),
    quantitySheet(
      "辅助输出",
      "命令行 auxiliary 段。差值仍是方案 B 减方案 A。辅助输出不加入账本合计。列入 unchanged_quantities 的差值写成不变。",
      compare.auxiliary,
      compare,
      "h2",
    ),
    h("h2", { text: "命令行注释" }),
    h(
      "ul",
      { className: "notes" },
      compare.notes.map((note) => h("li", { text: note })),
    ),
    h("details", {}, [
      h("summary", { text: "命令行原文" }),
      h("pre", { text: fixture.cli_text }),
    ]),
  ]);

  const mountA = viewport("方案 A", compare.schemeA.id, publicUrl(fixture.gltf.scheme_a));
  const mountB = viewport("方案 B", compare.schemeB.id, publicUrl(fixture.gltf.scheme_b));
  const geometry = h("section", { className: "panel", attrs: { id: "geometry" } }, [
    h("div", { className: "heading" }, [
      h("div", {}, [
        h("small", { text: "显示副本" }),
        h("h2", { text: "glTF" }),
        h("p", { text: `${GEOMETRY_AUTHORITY_NOTE} ${VIEWPORT_LIGHT_NOTE}` }),
        h("p", { text: geometryRelation(fixture.scheme_a, fixture.scheme_b) }),
      ]),
    ]),
    h("div", { className: "viewports" }, [mountA.article, mountB.article]),
    h("details", {}, [
      h("summary", { text: "export-gltf 原文" }),
      h("pre", { text: fixture.export_gltf.scheme_a }),
      h("pre", { text: fixture.export_gltf.scheme_b }),
    ]),
  ]);

  const evidenceSection = h("section", { className: "panel", attrs: { id: "evidence" } }, [
    h("div", { className: "heading" }, [
      h("div", {}, [
        h("small", { text: "资料与证据" }),
        h("h2", { text: "证据" }),
        h("p", { text: "公开登记、assumed 和 simulated 在这一屏都保持未验证。simulated 不进入验证参考。" }),
      ]),
    ]),
    h("div", { className: "sheet-scroll" }, [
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
  ]);

  const provenanceSection = h("aside", { className: "inspector", attrs: { id: "provenance" } }, [
    h("div", { className: "panel-title" }, [h("h2", { text: "来源" }), h("span", { className: "tag", text: "只读" })]),
    h("p", { className: "info", text: "来源类别、单位、参考系或作用点、适用域、不确定度、原始来源。冻结身份写在左侧方案的哈希行上。不确定度在方案里没有字段，记为缺失。工作台不在这里冻结配置。" }),
    h(
      "div",
      { className: "prov-list" },
      provenance.map((item) => provenanceCard(item)),
    ),
    h("details", {}, [
      h("summary", { text: "方案 JSON 原文" }),
      h("pre", { text: fixture.scheme_a_text }),
      h("pre", { text: fixture.scheme_b_text }),
    ]),
  ]);

  let accessNode = deferredShell("access", "成像过境", "打开这一节时读取已发表的成像访问原文。", "access-status");
  let referenceNode = deferredShell("reference-eclipse", "地影参考", "打开这一节时读取已发表的地影参考原文。", "reference-status");
  const factors = factorSection((key) => {
    request.factor(key);
  });
  const cases = caseSection((key) => {
    request.case(key);
  });

  const footer = h("footer", { className: "footer" }, [
    h("span", { text: "数值来自 Go 命令行夹具。浏览器不求解。" }),
    h("span", { text: "SI · 第一切片 · prototype/ 仍是交互原型" }),
  ]);

  root.replaceChildren(
    header,
    h("div", { className: "layout" }, [
      schemes,
      h("main", { className: "main" }, [compareSection, cases.section, factors.section, accessNode, referenceNode, geometry, evidenceSection]),
      provenanceSection,
    ]),
    footer,
  );

  return {
    gltf: [mountA.mount, mountB.mount],
    loaded,
    syncExport: () => {
      syncExport(location.hash);
    },
    fillFactor: factors.fill,
    failFactor: factors.fail,
    fillCase: cases.fill,
    failCase: cases.fail,
    armAccess: () => {
      setShellStatus(accessNode, "access-status", "正在读取成像访问原文…");
    },
    fillAccess: (doc, gltfUrl) => {
      const built = renderAccessSection(doc, gltfUrl);
      accessNode.replaceWith(built.section);
      accessNode = built.section;
      return built.mount;
    },
    failAccess: (message) => {
      const built = renderAccessError(message);
      accessNode.replaceWith(built);
      accessNode = built;
    },
    armReference: () => {
      setShellStatus(referenceNode, "reference-status", "正在读取地影参考原文…");
    },
    fillReference: (text) => {
      const built = referenceLoaded(text);
      referenceNode.replaceWith(built);
      referenceNode = built;
    },
    failReference: (message) => {
      const built = referenceFailed(message);
      referenceNode.replaceWith(built);
      referenceNode = built;
    },
  };
}

function deferredShell(id: string, title: string, message: string, statusKey: string): HTMLElement {
  return h("section", { className: "panel", attrs: { id } }, [
    h("h2", { text: title }),
    h("p", { className: "info", attrs: { role: "status", "data-shell": statusKey }, text: message }),
  ]);
}

function setShellStatus(section: HTMLElement, statusKey: string, message: string): void {
  const status = section.querySelector(`[data-shell="${statusKey}"]`);
  if (status) status.textContent = message;
}

function referenceLoaded(text: string): HTMLElement {
  return h("section", { className: "panel", attrs: { id: "reference-eclipse" } }, [
    h("div", { className: "heading" }, [
      h("div", {}, [
        h("small", { text: "可选参考 / 非权威" }),
        h("h2", { text: "地影参考" }),
        h("p", { text: "这是 sat reference-eclipse 的原文。它不是三十个授权因素之一，也不是三个命名工况之一。权威地影时长仍是圆柱本影。参考圆锥本影单独标记，不写回光照、地影或能量账。浏览器不重算。" }),
      ]),
    ]),
    h("p", { className: "marks" }, [h("span", { className: "badge", text: "参考 / 非权威" })]),
    h("pre", { text }),
  ]);
}

function referenceFailed(message: string): HTMLElement {
  return h("section", { className: "panel", attrs: { id: "reference-eclipse" } }, [
    h("h2", { text: "地影参考" }),
    h("p", { className: "notice", text: message, attrs: { role: "alert" } }),
    h("p", { text: "浏览器不重算地影。权威地影时长仍是已发表的圆柱本影。" }),
  ]);
}

function leadTrades(compare: ParsedCompare): HTMLElement {
  return h("div", { className: "lead-trades" }, [
    leadQuantityCard("功率裕度", compare, "power_margin_w"),
    leadEclipseCard(compare),
    leadTemperatureCard(compare),
  ]);
}

function leadQuantityCard(title: string, compare: ParsedCompare, name: string): HTMLElement {
  const row = findQuantity(compare, name);
  return h("article", { className: "lead-card" }, [h("h2", { text: title }), ...leadLines(compare, row)]);
}

function leadEclipseCard(compare: ParsedCompare): HTMLElement {
  const row = findQuantity(compare, "eclipse_energy_margin_j");
  return h("article", { className: "lead-card" }, [
    h("h2", { text: "地影能量" }),
    ...leadLines(compare, row),
    h("p", { className: "lead-side", text: `${schemeSideLabel(compare.differenceClass, "a")} ${verdictLabel(compare.eclipseVerdictA)}` }),
    h("p", { className: "lead-side", text: `${schemeSideLabel(compare.differenceClass, "b")} ${verdictLabel(compare.eclipseVerdictB)}` }),
  ]);
}

function leadTemperatureCard(compare: ParsedCompare): HTMLElement {
  const rows = temperatureLedgerRows(compare.ledger);
  const body = rows.length === 0
    ? [h("p", { text: "命令行没有温度包络。" })]
    : rows.map((row) =>
      h("p", { className: "lead-line" }, [
        h("span", { className: "lead-side", text: quantityLabel(row.name) }),
        h("strong", {
          text: `${displayCliNumber(row.schemeA.raw, row.schemeA.present)} / ${displayCliNumber(row.schemeB.raw, row.schemeB.present)} ${row.unit}`,
        }),
      ]),
    );
  return h("article", { className: "lead-card" }, [h("h2", { text: "温度包络" }), ...body]);
}

function leadLines(compare: ParsedCompare, row: ReturnType<typeof findQuantity>): HTMLElement[] {
  if (row === undefined) return [h("p", { text: "缺失" })];
  const unit = row.unit;
  return [
    leadLine(schemeSideLabel(compare.differenceClass, "a"), displayCliNumber(row.schemeA.raw, row.schemeA.present), unit, false),
    leadLine(schemeSideLabel(compare.differenceClass, "b"), displayCliNumber(row.schemeB.raw, row.schemeB.present), unit, false),
    leadLine(differenceColumnLabel(compare.differenceClass), displayCliNumber(row.difference.raw, row.difference.present), unit, true),
  ];
}

function leadLine(label: string, value: string, unit: string, primary: boolean): HTMLElement {
  return h("p", { className: "lead-line" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: primary ? "lead-figure" : undefined, text: `${value} ${unit}` }),
  ]);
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
    h("h2", { text: title }),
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
    return h("p", { className: "metric-line" }, [h("span", { text: label }), h("strong", { text: "缺失" })]);
  }
  const cell = row[side];
  const quiet = row.marking === "simulated" || row.marking === scientificStatus ? "" : row.marking;
  const line = h("p", { className: "metric-line" }, [
    h("span", { text: `${label} · ${row.unit}` }),
    h("strong", { text: displayCliNumber(cell.raw, cell.present), attrs: { title: `${cell.raw} · ${row.marking}` } }),
  ]);
  if (quiet.length > 0) line.append(h("small", { text: quiet }));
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
  const canvas = h("canvas", {
    attrs: {
      "aria-label": `${title} ${schemeId} 的 glTF 显示副本。simulated，未验证。几何权威是参数化方案，不是这个场景。`,
    },
  });
  const status = h("p", { className: "gltf-status", attrs: { role: "status" }, text: "正在读取 glTF…" });
  const legend = h("p", { className: "info", text: "" });
  const reset = h("button", { className: "ghost", text: "重置视角", attrs: { type: "button" } });
  const frameBox = h("div", { className: "viewport" }, [canvas]);
  const article = h("article", { className: "gltf-card" }, [
    h("h3", { text: `${title} · ${schemeId}` }),
    status,
    frameBox,
    reset,
    legend,
  ]);
  return { article, mount: { canvas, status, legend, reset, url } };
}

function modelRow(title: string, tag: string, detail: string): HTMLElement {
  return h("div", { className: "model-row" }, [
    h("div", { className: "model-head" }, [h("strong", { text: title }), h("span", { className: "tag", text: tag })]),
    h("small", { text: detail }),
  ]);
}

function anchor(text: string, href: string): HTMLAnchorElement {
  return h("a", { text, attrs: { href } });
}

function metaList(entries: [string, string][]): HTMLDListElement {
  const list = h("dl", { className: "meta" });
  for (const [term, value] of entries) {
    list.append(h("dt", { text: term }), h("dd", { text: value }));
  }
  return list;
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
