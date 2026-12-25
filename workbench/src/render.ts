import { BATCH_COMPARE_CSV_FILENAME, formatBatchCompareCsv, formatBatchCompareMarkdown } from "./batch-compare-export.ts";
import { formatSweepCsv, sweepCsvFilename } from "./sweep-export.ts";
import {
  SWEEP_POINT_DETAIL_METRICS,
  formatSweepFocusMarkdown,
  formatSweepPointDetail,
  isSweepPointNavKey,
  moveSweepPointSelection,
} from "./ui/sweep-point-focus.ts";
import {
  SWEEP_GRID_CSV_FILENAME,
  SWEEP_GRID_METRICS,
  buildSweepGridMatrix,
  formatSweepGridCellDetail,
  formatSweepGridCsv,
  formatSweepGridMetricMarkdown,
  isSweepGridMetricId,
  moveSweepGridSelection,
  sweepGridCrosshairKind,
  sweepGridExtremaLabel,
  sweepGridHeaderCrosshair,
  sweepGridMetricLabel,
  type SweepGridExtremaMark,
  type SweepGridMetricId,
} from "./sweep-grid-export.ts";
import { FULL_BRIEF_FILENAME, formatFullEngineeringBriefMarkdown, type FullBriefFixtureState } from "./ui/full-brief.ts";
import {
  AUTHORIZED_FACTOR_COUNT,
  buildProvenanceSummary,
  fixtureStatusText,
  type ProvenanceSummary,
} from "./ui/provenance-summary.ts";
import { renderSweepTrendCharts } from "./ui/sweep-trend-chart.ts";
import { applyCopyStatus, bindCopyButton, copyText } from "./clipboard.ts";
import { formatCompareMetricCopyFromParsed } from "./ui/metric-copy.ts";
import {
  SCHEME_INPUT_DIFF_HONESTY,
  SCHEME_INPUT_DIFF_IDENTICAL_NOTE,
  SCHEME_INPUT_DIFF_MISSING,
  SCHEME_INPUT_DIFF_VIEW_ALL,
  SCHEME_INPUT_DIFF_VIEW_DIFF,
  SCHEME_INPUT_DIFF_VIEW_OPTIONS,
  buildSchemeInputDiff,
  filterSchemeInputDiffRows,
  formatSchemeInputDiffMarkdown,
  type SchemeInputDiffReport,
  type SchemeInputDiffViewId,
} from "./ui/scheme-input-diff.ts";
import { tableScroll } from "./ui/table-scroll.ts";
import { COMPARE_BRIEF_FILENAME, formatCompareBrief } from "./compare-export.ts";
import { COMPARE_BRIEF_KEY_NAMES, publishedScanDirection } from "./compare-published.ts";
import { downloadFixtureFile } from "./download.ts";
import { publishedCell } from "./published.ts";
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
import { caseSection, eclipseEnergyTable, factorSection, ledgerCard, quantitySheet, supportingCards, temperatureEnvelopeTable } from "./render-audit.ts";
import type { GltfMount } from "./gltf-mount.ts";
import type { AccessFirstResult } from "./load-fixture.ts";
import type { AccessBeat, AccessDocument } from "./parse-access.ts";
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
  GEOMETRY_VIEWPORT_HONESTY_NOTE,
  VIEWPORT_LIGHT_NOTE,
} from "./labels.ts";
import { isRecord } from "./json.ts";
import {
  agreementLabel,
  consistencyLabel,
  disagreementLabel,
  parseLaunchReports,
  publishedMark,
} from "./parse-launch.ts";
import type { LaunchReport } from "./parse-launch.ts";
import { coverageLabel, parseCoverageReport, publishedBoolWord, publishedInterval } from "./parse-coverage.ts";
import type { CoverageReport, CoverageScheme } from "./parse-coverage.ts";
import { islLimitLabel, islSampleLabel, losLabel, parseISLReport } from "./parse-isl.ts";
import type { ISLCraft, ISLLink, ISLReport } from "./parse-isl.ts";
import {
  inventoryGapLabel,
  inventoryGroupLabel,
  inventoryQuantityLabel,
  parseValidationRecord,
  validationStateLabel,
} from "./parse-validation.ts";
import type { ValidationRecord, ValidationRow, ValidationScheme } from "./parse-validation.ts";
import { publicUrl } from "./load-fixture.ts";
import { parseCompare } from "./parse-compare.ts";
import { CASE_VIEWS, casePanelId, differenceText, FACTOR_GROUPS, factorPanelId, factorView, findQuantity, otherValueRows, temperatureLedgerRows, unchangedNames } from "./partition.ts";
import { bindTradeInspect, READING_KICKER, readingInspectFacts, singleCellInspectFacts } from "./trade-inspect.ts";
import type { CaseKey, FactorKey } from "./partition.ts";
import { buildProvenance, geometryRelation } from "./provenance.ts";
import { mountShortcutHelp } from "./ui/shortcut-help.ts";
import {
  COMPARE_FOCUS_ALL,
  COMPARE_FOCUS_OPTIONS,
  COMPARE_TABLE_METRICS,
  applyCompareFocus,
  compareMetricDimension,
  type CompareTableMetric,
} from "./ui/compare-focus.ts";
import {
  BATCH_COMPARE_SORT_DEFAULT,
  batchCompareAriaSort,
  batchCompareRowFocusAnnouncement,
  batchCompareSortAnnouncement,
  batchCompareSortMark,
  isBatchCompareDefaultOrder,
  isBatchCompareSortableMetric,
  nextBatchCompareSort,
  restoreBatchCompareSort,
  sortBatchCompareRows,
  toggleBatchCompareRowFocus,
  type BatchCompareSortState,
} from "./ui/batch-compare-sort.ts";
import {
  BATCH_COMPARE_COLUMN_VIEW_ALL,
  BATCH_COMPARE_COLUMN_VIEW_OPTIONS,
  batchCompareColumnViewAnnouncement,
  batchCompareColumnVisible,
  batchCompareExtremaByScheme,
  batchCompareExtremaLabel,
  batchCompareExtremaTitle,
  isBatchCompareColumnViewId,
  reconcileBatchCompareSortForColumnView,
  type BatchCompareColumnViewId,
  type BatchCompareExtremaMark,
} from "./ui/batch-compare-view.ts";
import { stateLine } from "./state-line.ts";
import { isTreeView, treeCrumbs, treeHash, treeParent, treeViewFromHash, type TreeView } from "./tree.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import {
  parseCompareViewState,
  replaceViewHash,
  serializeCompareViewHash,
} from "./ui/view-hash.ts";
import type { BatchCompareReport, BatchCompareRow, CaseFixture, CompareRow, FactorFixture, ParsedCompare, ProvenanceItem, ScreenFixture, SweepGridReport, SweepPoint, SweepReport } from "./types.ts";

const LIVE_STATUS_ATTRS = { role: "status", "aria-live": "polite", "aria-atomic": "true" } as const;

const SWEEP_TABLE_METRICS = SWEEP_POINT_DETAIL_METRICS.slice(0, 10);

function liveStatus(className = "compare-brief-status"): HTMLElement {
  return h("p", { className, attrs: { ...LIVE_STATUS_ATTRS } });
}

function briefButton(text: string, id: string, ariaLabel = text): HTMLButtonElement {
  return h("button", {
    text,
    attrs: { type: "button", id, "aria-label": ariaLabel },
  });
}

function formatPublishedHonestyLine(honesty: {
  output_marking: string;
  scientific_status: string;
  sat_req_007: string;
  stage_f: string;
}): string {
  return `output_marking: ${honesty.output_marking} · scientific_status: ${honesty.scientific_status} · SAT-REQ-007: ${honesty.sat_req_007} · Stage F: ${honesty.stage_f}`;
}

const BROWSER_DOES_NOT_SOLVE =
  "同时改高度和 LTAN 的主对照仍是方案差值。浏览器不派生方案，不旋转法向，不把发电法向换成太阳方向，不把容量乘可用比例，不把可用比例乘进可用能量，不把充放电效率乘进可用能量，不把宽度乘高度，不把电池效率乘进发电，不把效率温度系数乘进发电，不把装填因子乘进发电，不把入射角修正乘进发电，不把寿命末期退化乘进发电，不把线损乘进发电，不把设计裕度乘进发电，不把本体到散热面导热写进温度，不把帆板到本体导热写进温度，不解已发表的线性导热网络，不把帆板太阳吸收率写进热残差，不把基板太阳吸收率写进热残差，不把帆板红外发射率、本体太阳吸收率或本体红外发射率写进热账，不把地影负载乘地影时长，不把发射率写进热辐射或地球红外吸收，不把太阳吸收率写进太阳直射或反照吸收，不把地球反照率写进包络反照吸收，不把假定地球红外通量写进包络地球红外吸收，不把赤纬写进 β，也不重算发电、地影能量或温度。";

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
  armLaunch: () => void;
  fillLaunch: (text: string) => void;
  failLaunch: (message: string) => void;
  armCoverage: () => void;
  fillCoverage: (text: string) => void;
  failCoverage: (message: string) => void;
  armNetwork: () => void;
  fillNetwork: (text: string) => void;
  failNetwork: (message: string) => void;
  armISL: () => void;
  fillISL: (text: string) => void;
  failISL: (message: string) => void;
  armValidation: () => void;
  fillValidation: (text: string) => void;
  failValidation: (message: string) => void;
  armBatchCompare: () => void;
  fillBatchCompare: (report: BatchCompareReport) => void;
  failBatchCompare: (message: string) => void;
  armSweep: () => void;
  fillSweep: (altitude: SweepReport, ltan: SweepReport) => void;
  failSweep: (message: string) => void;
  armSweepGrid: () => void;
  fillSweepGrid: (report: SweepGridReport) => void;
  failSweepGrid: (message: string) => void;
  accessPlayback: { mount: AccessMount; doc: AccessDocument } | null;
  subscribeTreeView: (listener: (view: TreeView) => void) => void;
}

export function renderLoadError(root: HTMLElement, message: string): void {
  root.replaceChildren(
    h("section", { className: "card state-shell", attrs: { "data-state": "error" } }, [
      h("h1", { text: "对照没有载入" }),
      stateLine("读取失败", message, "error"),
      h("p", { className: "card-note", text: "工作台不另算光照、地影、功率或温度，也不编造数字。" }),
    ]),
  );
}

export function renderWorkbench(
  root: HTMLElement,
  fixture: ScreenFixture,
  request: DeferredRequest,
  access: AccessFirstResult,
): WorkbenchView {
  const compare = fixture.compare;
  const provenance = buildProvenance(fixture);
  const evidence = buildEvidence(fixture);
  const loaded: LoadedExportText = {
    compareText: fixture.cli_text,
    factors: {},
    cases: {},
    accessText: access.ok ? access.text : undefined,
    referenceText: undefined,
    launchText: undefined,
    coverageText: undefined,
    networkText: undefined,
    islText: undefined,
    validationText: undefined,
  };
  const exportButton = h("button", {
    className: "primary",
    text: "导出主对照",
    attrs: { type: "button", id: "export-current" },
  });
  const exportStatus = h("span", {
    className: "export-status",
    attrs: { id: "export-status", role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  exportButton.addEventListener("click", () => {
    const file = exportFile(exportViewFromHash(location.hash), loaded);
    if (file === undefined || exportButton.getAttribute("aria-disabled") === "true") {
      exportStatus.dataset.state = "blocked";
      exportStatus.textContent = "这一视图的夹具没有载入，没有导出。";
      return;
    }
    downloadFixtureFile(file.filename, file.body, file.mediaType);
    exportStatus.dataset.state = "done";
    exportStatus.textContent = `已导出 ${file.filename}。内容是已加载夹具，未验证，simulated。`;
  });

  const theme = h("button", {
    className: "ghost",
    text: "深色",
    attrs: { type: "button", "aria-pressed": "false", "aria-label": "切换到深色" },
  });
  theme.addEventListener("click", () => {
    const dark = document.body.classList.toggle("dark");
    theme.textContent = dark ? "浅色" : "深色";
    theme.setAttribute("aria-pressed", dark ? "true" : "false");
    theme.setAttribute("aria-label", dark ? "切换到浅色" : "切换到深色");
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
    h("p", { text: differenceIntro(compare) }),
    h("p", { text: "地影能量是命令行 eclipse_energy 段，单位是焦耳（J）。契约名是 eclipse_joule。这些焦耳不加入 power_margin_w。" }),
    h("p", { text: "「只改一项」切换已经发表的单因素原文，五组顺序不变。「来源」列出输入类别。冻结身份写在方案的哈希行上。不确定度在方案里没有字段，记为缺失。工作台不在这里冻结配置。" }),
    h("p", { text: "三十份对照按子系统分成五组：轨道与光照、姿态与指向、负载与蓄电池、帆板发电、热控。一次显示一项。用「只改一项」卡片里的按钮，或工作区里的同名链接，切换已经生成的 compare-factor 夹具。工况不占这三十个按钮。成像过境仍是 #access。" }),
    h("p", { text: BROWSER_DOES_NOT_SOLVE }),
    h("p", { text: "三份工况只组合已经授权的因素，假定值写在命令行 case_factors 里。用工况按钮切换 apply-case 夹具。方案列里的初态是套用前的方案，工况是套用后的派生方案。这不是单因素结论，也不是同时改高度和 LTAN 的方案差值。" }),
    h("p", { text: `${GEOMETRY_AUTHORITY_NOTE} ${VIEWPORT_LIGHT_NOTE}` }),
    h("p", { text: "公开登记、assumed 和 simulated 在这一屏都保持未验证。simulated 不进入验证参考。" }),
    h("p", { text: "地影参考是 sat reference-eclipse 的原文。它不是三十个授权因素之一，也不是三个命名工况之一。权威地影时长仍是圆柱本影。参考圆锥本影单独标记，不写回光照、地影或能量账。浏览器不重算。" }),
    h("p", { text: "发射约束在方案对照的下一层，锚点是 #launch。页面只显示已经发表的质量、包络、入轨假定和一致性结论。浏览器不求解运载能力，不重算入轨，也不改写轨道高度或 LTAN。" }),
    h("p", { text: "已发表线性导热网络在方案对照的下一层，锚点是 #conductance-network。页面只显示 Go 已经写出的方案对照。它不是第三十一个授权因素。浏览器不解这个网络，也不把样本瓦特写入轨道账。" }),
    h("p", { text: "星间视线在方案对照的下一层，锚点是 #isl。页面只显示已经发表的轨道正午距离和地球遮挡。浏览器不求解视线、距离或遮挡，也不根据星历目录预测下一次建链。" }),
    h("p", { text: "验证清单在依据的下一层，锚点是 #validation。页面只显示已经发表的台账。模型输出仍是仿真，科学状态仍是未验证。参考测量、误差和不确定度保持缺失。浏览器不计算误差、残差或验证。SAT-REQ-007 未满足，阶段 F 未退出。" }),
    h("p", { text: "多方案权衡汇总在 #compare 里，读取 Go 预计算的 batch-compare.json。页面只显示四套冻结预设方案已经发表的高度、升交点地方时 LTAN、日照分数、地影时长、发电、母线负载、功率裕度、地影结论和温度包络。浏览器不重算，不排名。缺值保持 missing。SAT-REQ-007: not_satisfied。Stage F: not_met。" }),
    h("p", { text: "参数扫频预览在 #compare 里，读取 Go 预计算的 sweep-altitude.json 与 sweep-ltan.json。页面只显示方案 A 沿轨道高度或升交点地方时 LTAN 已经发表的日照分数、地影时长、发电、母线负载、功率裕度、地影结论和温度包络。趋势图只映射这些已发表点位。浏览器不重算，不排名。缺值保持 missing。SAT-REQ-007: not_satisfied。Stage F: not_met。" }),
    h("p", { text: "二维权衡矩阵在 #compare 里，读取 Go 预计算的 sweep-grid-altitude-ltan.json。页面只显示方案 A 在轨道高度 × 升交点地方时 LTAN 网格上已经发表的日照分数、地影时长、功率裕度和本体/帆板温度包络低值。浏览器不重算，不排名。缺值保持 missing。SAT-REQ-007: not_satisfied。Stage F: not_met。" }),
    h("p", { text: "顶栏「冻结基线与已加载夹具」只读列出方案 A / 方案 B 的冻结身份、三十项授权因素，以及主对照、batch-compare.json、sweep-altitude.json、sweep-ltan.json、sweep-grid-altitude-ltan.json 的已加载、待读取或读取失败。浏览器不重算。" }),
    h("p", { text: "打开后第一屏只有四张根卡：区域成像、方案对照、依据、方案几何。点开一枝后路径更新，子卡换上，最多三层。Escape 返回上一层。区域成像里是区域、过境和这趟母线。过境是这一次已发表的访问，不是根据星历目录预测的下次过境，再进一层才是五拍播放。这趟母线的瓦特是稳住中点相对巡航姿态，不是轨道平均账本，不加入 power_margin_w，也不是方案级地影能量或温度包络。覆盖与重访在区域成像的下一层，锚点是 #coverage，打开后才读取已经发表的结论。浏览器不求解覆盖，不重算重访。方案对照里是功率裕度、地影能量和温度包络，只改一项和工况排在后面。轨道高度和升交点地方时 LTAN 仍是方案输入。" }),
    h("p", { text: "成像过境播放 Go 的采样，不另解轨道、姿态或成像几何。稳住中点的数字不是轨道平均账本。" }),
    h("p", { text: "适用域每一行是命令行 domain 段的原文。这是工程记录，不是领域评审通过。" }),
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

  const provenanceNote = h("details", {
    className: "status-note provenance-summary",
    attrs: { id: "provenance-summary" },
  });

  const shortcuts = mountShortcutHelp();
  const header = h("header", { className: "top" }, [
    h("div", { className: "brand" }, [
      h("span", { className: "brand-mark", text: "SL", attrs: { "aria-hidden": "true" } }),
      h("div", {}, [h("strong", { text: "数字卫星" }), h("small", { text: "SATELLITE LAB" })]),
    ]),
    h("div", { className: "project" }, [
      h("h1", { text: `${compare.schemeA.id} / ${compare.schemeB.id}` }),
      h("small", { text: "已发表对照" }),
    ]),
    h("div", { className: "top-actions" }, [...badges, disclosure, provenanceNote, exportButton, exportStatus, shortcuts.trigger, theme]),
  ]);

  const schemes = h("section", { className: "card card-span-6", attrs: { id: "schemes" } }, [
    h("h2", { text: "冻结方案" }),
    schemeCard("方案 A", fixture.scheme_a, compare.schemeA.id, rowOf(compare, "orbit_altitude_m"), rowOf(compare, "nodal_local_time_h"), "schemeA", compare.scientificStatus, compare.schemeA),
    schemeCard("方案 B", fixture.scheme_b, compare.schemeB.id, rowOf(compare, "orbit_altitude_m"), rowOf(compare, "nodal_local_time_h"), "schemeB", compare.scientificStatus, compare.schemeB),
  ]);

  const workspace = h("section", { className: "card card-span-6 nav-wrap" }, [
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
    h(
      "nav",
      { className: "factor-nav", attrs: { "aria-label": "命名工况" } },
      CASE_VIEWS.map((view) => anchor(view.label, `#${casePanelId(view.key)}`)),
    ),
    h("p", { className: "side-title", text: "只改一项" }),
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
  ]);

  const modelCard = h("section", { className: "card card-span-3" }, [
    h("h2", { text: "模型层级" }),
    modelRow("环境与时间", "ltan", "升交点地方时 LTAN。本屏只读。"),
    modelRow("电源与热", "只读", "光照、地影、功率裕度、温度包络、瓦特账本和地影能量来自 Go 命令行。"),
    modelRow("地影参考", "只读", "可选的 Orekit 圆锥本影记录。不是权威光照，浏览器不重算。"),
    modelRow("刚体与姿态", "演示", "成像过境只播放 Go 的本体姿态和万向架采样。不是姿态控制，也不是六自由度。"),
    modelRow("姿态控制", "后续", "不在第一切片。没有编辑或求解入口。"),
    modelRow("CCSDS 交换", "后续", "不在第一切片。没有编辑或求解入口。"),
    modelRow("精密星历", "后续", "不在第一切片。没有编辑或求解入口。"),
  ]);

  const openFold = (hash: string): void => {
    const id = hashRouteId(hash);
    if (id !== "temperature" && id !== "eclipse-energy" && id !== "evidence" && id !== "provenance") return;
    const fold = document.querySelector(`details[data-fold="${id}"]`);
    if (fold instanceof HTMLDetailsElement) fold.open = true;
  };
  const syncExport = (hash: string): void => {
    const view = exportViewFromHash(hash);
    const file = exportFile(view, loaded);
    exportButton.textContent = exportControlText(view);
    const name = exportControlName(view);
    exportButton.setAttribute("aria-label", file === undefined ? `${name}。夹具未载入，不会写出替代内容` : name);
    if (file === undefined) {
      exportButton.setAttribute("aria-disabled", "true");
      exportStatus.dataset.state = "blocked";
      exportStatus.textContent = "夹具还没载入，导出不会写出替代内容。";
    } else {
      exportButton.removeAttribute("aria-disabled");
      if (exportStatus.dataset.state === "blocked") {
        delete exportStatus.dataset.state;
        exportStatus.textContent = "";
      }
    }
    const href = currentNavHref(view, hash);
    for (const link of workspace.querySelectorAll("a[href]")) {
      if (link.getAttribute("href") === href) link.setAttribute("aria-current", "true");
      else link.removeAttribute("aria-current");
    }
  };
  let applyTree = (_hash: string, _animate: boolean): void => undefined;
  window.addEventListener("hashchange", () => {
    exportStatus.textContent = "";
    applyTree(location.hash, true);
    syncExport(location.hash);
    openFold(location.hash);
  });

  const mountA = viewport("方案 A", compare.schemeA.id, publicUrl(fixture.gltf.scheme_a));
  const mountB = viewport("方案 B", compare.schemeB.id, publicUrl(fixture.gltf.scheme_b));
  const geometry = h("section", { className: "card card-span-6", attrs: { id: "geometry" } }, [
    h("h2", { text: "方案几何" }),
    h("p", { text: geometryRelation(fixture.scheme_a, fixture.scheme_b) }),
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

  const provenanceSection = h("section", { className: "card card-span-3", attrs: { id: "provenance" } }, [
    h("div", { className: "panel-title" }, [h("h2", { text: "来源" }), h("span", { className: "tag", text: "只读" })]),
    h("p", { className: "info", text: "全部已登记输入在列表里。不确定度没有字段，记为缺失。" }),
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

  let accessPlayback: { mount: AccessMount; doc: AccessDocument } | null = null;
  let accessNode: HTMLElement;
  if (access.ok) {
    const built = renderAccessSection(access.doc, publicUrl(`fixtures/${access.doc.scheme_id}.gltf`));
    accessNode = built.section;
    accessPlayback = { mount: built.mount, doc: access.doc };
  } else {
    accessNode = renderAccessError(access.message);
  }
  let referenceNode = deferredShell("reference-eclipse", "地影参考", "打开这一节时读取已发表的地影参考原文。", "reference-status");
  const factors = factorSection((key) => {
    request.factor(key);
  });
  const cases = caseSection((key) => {
    request.case(key);
  });
  const valueCards = [
    h("section", { className: "card card-span-3" }, [
      quantitySheet(
        "对照量",
        "命令行 value 段里除温度包络以外的行。温度在温度包络卡片。列入 unchanged_quantities 的差值写成不变。标记列是命令行原文。",
        otherValueRows(compare.rows),
        compare,
        "h2",
      ),
    ]),
    h("section", { className: "card card-span-3" }, [
      quantitySheet(
        "辅助输出",
        "命令行 auxiliary 段。差值仍是方案 B 减方案 A。辅助输出不加入账本合计。列入 unchanged_quantities 的差值写成不变。",
        compare.auxiliary,
        compare,
        "h2",
      ),
    ]),
  ];
  const notesCard = h("section", { className: "card card-span-6" }, [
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

  const footer = h("footer", { className: "footer" }, [
    h("span", { text: "数值来自 Go 命令行夹具。浏览器不求解。" }),
    h("span", { text: "SI · 第一切片 · prototype/ 仍是交互原型" }),
  ]);

  let batchCompareNode = batchComparePending();
  batchCompareNode.classList.remove("card-span-3");
  batchCompareNode.classList.add("card-span-6");
  let sweepNode = sweepPending();
  sweepNode.classList.remove("card-span-3");
  sweepNode.classList.add("card-span-6");
  let sweepGridNode = sweepGridPending();
  sweepGridNode.classList.remove("card-span-3");
  sweepGridNode.classList.add("card-span-6");
  let batchCompareBrief: FullBriefFixtureState<BatchCompareReport> = { status: "pending" };
  let sweepAltitudeBrief: FullBriefFixtureState<SweepReport> = { status: "pending" };
  let sweepLtanBrief: FullBriefFixtureState<SweepReport> = { status: "pending" };
  let sweepGridBrief: FullBriefFixtureState<SweepGridReport> = { status: "pending" };
  const readFullBrief = () => formatFullEngineeringBriefMarkdown({
    compare,
    batchCompare: batchCompareBrief,
    sweepAltitude: sweepAltitudeBrief,
    sweepLtan: sweepLtanBrief,
  });
  const syncProvenanceSummary = (): void => {
    paintProvenanceSummary(provenanceNote, buildProvenanceSummary({
      schemeAId: compare.schemeA.id,
      schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
      schemeBId: compare.schemeB.id,
      schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
      authorizedFactorCount: AUTHORIZED_FACTOR_COUNT,
      compare: { status: "loaded" },
      batchCompare: briefLoad(batchCompareBrief),
      sweepAltitude: briefLoad(sweepAltitudeBrief),
      sweepLtan: briefLoad(sweepLtanBrief),
      sweepGrid: briefLoad(sweepGridBrief),
    }));
  };
  syncProvenanceSummary();
  let launchNode = deferredShell("launch", "发射约束", "打开这一节时读取已发表的发射约束原文。", "launch-status");
  launchNode.classList.remove("card-span-3");
  launchNode.classList.add("card-span-6");
  let coverageNode = deferredShell("coverage", "覆盖与重访", "打开这一节时读取已发表的覆盖与重访原文。", "coverage-status");
  coverageNode.classList.remove("card-span-3");
  coverageNode.classList.add("card-span-6");
  const launchDoor = treeCard(
    "launch",
    "发射约束",
    "已发表的质量、包络和入轨假定，以及 Go 写出的一致性结论。浏览器不求解运载。",
  );
  launchDoor.classList.remove("card-span-3");
  launchDoor.classList.add("card-span-6");
  const coverageDoor = treeCard(
    "coverage",
    "覆盖与重访",
    "同一假定区域上已经发表的几何覆盖。重访间隔没有发表时保持缺失。浏览器不求解覆盖，不重算重访。",
  );
  coverageDoor.classList.remove("card-span-3");
  coverageDoor.classList.add("card-span-6");
  let networkNode = deferredShell("conductance-network", "导热网络", "打开这一节时读取已发表的导热网络对照。", "network-status");
  networkNode.classList.remove("card-span-3");
  networkNode.classList.add("card-span-6");
  const networkDoor = treeCard(
    "conductance-network",
    "导热网络",
    "已发表的线性导热。节点只是帆板、本体和散热面。浏览器不解这个网络。",
  );
  networkDoor.classList.remove("card-span-3");
  networkDoor.classList.add("card-span-6");
  let islNode = deferredShell("isl", "星间视线", "打开这一节时读取已发表的星间视线原文。", "isl-status");
  islNode.classList.remove("card-span-3");
  islNode.classList.add("card-span-6");
  const islDoor = treeCard(
    "isl",
    "星间视线",
    "两份设计轨道在假定轨道正午的距离和地球遮挡。浏览器不求解视线。",
  );
  let validationNode = deferredShell(
    "validation",
    "验证清单",
    location.hash === "#validation" ? "正在读取验证清单原文…" : "打开这一节时读取已发表的验证清单原文。",
    "validation-status",
  );
  validationNode.classList.remove("card-span-3");
  validationNode.classList.add("card-span-6");
  const validationDoor = treeCard(
    "validation",
    "验证清单",
    "已发表方案量的台账。参考测量、误差和不确定度保持缺失。浏览器不计算误差。",
  );
  validationDoor.classList.remove("card-span-3");
  validationDoor.classList.add("card-span-6");
  islDoor.classList.remove("card-span-3");
  islDoor.classList.add("card-span-6");
  const recordsDoor = treeCard(
    "records",
    "账本与记录",
    "瓦特账本、地影参考、不变的量、适用域和命令行原文。浏览器不重算。",
  );
  recordsDoor.classList.remove("card-span-3");
  recordsDoor.classList.add("card-span-6");
  const rootCards = [
    treeCard("imaging", "区域成像", "已发表的一次访问。打开后是区域、过境和这趟母线。过境可以再进五拍播放。"),
    treeCard("compare", "方案对照", "功率裕度、地影能量和温度包络。只改一项和工况在同一层。轨道高度和升交点地方时 LTAN 仍是方案输入。"),
    treeCard("basis", "依据", "来源与证据。核对完成前科学状态是未验证。"),
    treeCard("geometry", "方案几何", "两个方案的 glTF 视口。几何权威仍是带单位的参数化方案。"),
  ];
  const views: Record<TreeView, HTMLElement[]> = {
    root: rootCards,
    imaging: [missionTrades(access), coverageDoor],
    playback: [accessNode],
    compare: [leadTrades(compare, fixture, batchCompareNode, sweepNode, sweepGridNode, readFullBrief), factors.section, cases.section, schemes, launchDoor, islDoor, networkDoor, recordsDoor],
    launch: [launchNode],
    coverage: [coverageNode],
    "conductance-network": [networkNode],
    isl: [islNode],
    validation: [validationNode],
    records: [ledgerCard(compare), referenceNode, ...supportingCards(compare), ...valueCards, notesCard, modelCard, workspace],
    basis: [provenanceSection, evidenceSection, validationDoor],
    geometry: [geometry],
  };
  const pool = h("div", { attrs: { id: "tree-pool", hidden: "hidden" } });
  const stage = h("div", { className: "tree-stage", attrs: { id: "tree-stage", tabindex: "-1" } });
  const path = h("nav", { className: "tree-path", attrs: { "aria-label": "路径" } });
  const hint = h("p", { className: "tree-hint", text: "回车或空格打开下一层。Escape 返回上一层。按 ? 打开快捷键帮助。" });
  let currentView: TreeView | null = null;
  const treeViewListeners: Array<(view: TreeView) => void> = [];
  let leaveTimer = 0;

  const crumbButtons = (view: TreeView): HTMLElement[] => {
    const crumbs = treeCrumbs(view);
    const nodes: HTMLElement[] = [];
    crumbs.forEach((crumb, index) => {
      if (index > 0) nodes.push(h("span", { className: "tree-sep", text: "/", attrs: { "aria-hidden": "true" } }));
      const current = index === crumbs.length - 1;
      nodes.push(h("button", {
        className: current ? undefined : "ghost",
        text: crumb.label,
        attrs: {
          type: "button",
          "data-tree-open": crumb.view,
          "aria-label": current ? `当前位置 ${crumb.label}` : `打开 ${crumb.label}`,
          ...(current ? { "aria-current": "true" } : {}),
        },
      }));
    });
    return nodes;
  };

  const placeTree = (view: TreeView): void => {
    for (const node of [...stage.children]) pool.append(node);
    for (const node of views[view]) stage.append(node);
    currentView = view;
    path.replaceChildren(...crumbButtons(view));
    for (const listener of treeViewListeners) listener(view);
  };

  const showTree = (view: TreeView, animateEnter: boolean): void => {
    const changed = view !== currentView;
    placeTree(view);
    stage.classList.remove("tree-leave");
    if (!changed || !animateEnter || window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      stage.classList.remove("tree-enter");
      return;
    }
    stage.classList.remove("tree-enter");
    void stage.offsetWidth;
    stage.classList.add("tree-enter");
    const current = path.querySelector("[aria-current='true']");
    if (current instanceof HTMLElement) {
      const header = document.querySelector("header.top");
      const headerBottom = header instanceof HTMLElement ? header.getBoundingClientRect().bottom : 0;
      current.style.scrollMarginTop = `${Math.ceil(headerBottom + 8)}px`;
      current.focus();
    }
  };

  const goTree = (view: TreeView): void => {
    const commit = (): void => {
      const hash = treeHash(view);
      if (hash === "") {
        if (location.hash !== "" && location.hash !== "#") {
          history.pushState(null, "", `${location.pathname}${location.search}`);
        }
        showTree("root", true);
        syncExport("");
        openFold("");
        return;
      }
      if (location.hash === hash) {
        showTree(view, true);
        syncExport(hash);
        openFold(hash);
        return;
      }
      location.hash = hash;
    };
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduce || currentView === null || currentView === view) {
      commit();
      return;
    }
    stage.classList.remove("tree-enter");
    stage.classList.add("tree-leave");
    window.clearTimeout(leaveTimer);
    leaveTimer = window.setTimeout(() => {
      stage.classList.remove("tree-leave");
      commit();
    }, 120);
  };

  applyTree = (hash: string, animate: boolean): void => {
    window.clearTimeout(leaveTimer);
    stage.classList.remove("tree-leave");
    showTree(treeViewFromHash(hash), animate);
  };

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      if (shortcuts.isOpen()) {
        event.preventDefault();
        shortcuts.close();
        return;
      }
      if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLSelectElement) return;
      if (event.defaultPrevented) return;
      if (currentView === null || currentView === "root") return;
      event.preventDefault();
      goTree(treeParent(currentView));
      return;
    }
    const openKey = event.key === "Enter" || event.key === " ";
    if (!openKey) return;
    const opener = event.target instanceof Element ? event.target.closest("[data-tree-open]") : null;
    if (!(opener instanceof HTMLElement)) return;
    const next = opener.dataset.treeOpen;
    if (!isTreeView(next)) return;
    event.preventDefault();
    goTree(next);
  });
  document.addEventListener("click", (event) => {
    const opener = event.target instanceof Element ? event.target.closest("[data-tree-open]") : null;
    if (!(opener instanceof HTMLElement)) return;
    const next = opener.dataset.treeOpen;
    if (!isTreeView(next)) return;
    event.preventDefault();
    goTree(next);
  });

  root.replaceChildren(
    header,
    h("main", { className: "bento" }, [path, hint, stage, pool]),
    footer,
  );
  showTree(treeViewFromHash(location.hash), false);
  syncExport(location.hash);
  openFold(location.hash);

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
      views.playback = [accessNode];
      return built.mount;
    },
    failAccess: (message) => {
      const built = renderAccessError(message);
      accessNode.replaceWith(built);
      accessNode = built;
      views.playback = [accessNode];
    },
    armReference: () => {
      setShellStatus(referenceNode, "reference-status", "正在读取地影参考原文…");
    },
    fillReference: (text) => {
      const built = referenceLoaded(text);
      const index = views.records.indexOf(referenceNode);
      referenceNode.replaceWith(built);
      referenceNode = built;
      if (index >= 0) views.records[index] = built;
    },
    failReference: (message) => {
      const built = referenceFailed(message);
      const index = views.records.indexOf(referenceNode);
      referenceNode.replaceWith(built);
      referenceNode = built;
      if (index >= 0) views.records[index] = built;
    },
    armLaunch: () => {
      setShellStatus(launchNode, "launch-status", "正在读取发射约束原文…");
    },
    fillLaunch: (text) => {
      const built = launchLoaded(text);
      const index = views.launch.indexOf(launchNode);
      launchNode.replaceWith(built);
      launchNode = built;
      if (index >= 0) views.launch[index] = built;
    },
    failLaunch: (message) => {
      const built = launchFailed(message);
      const index = views.launch.indexOf(launchNode);
      launchNode.replaceWith(built);
      launchNode = built;
      if (index >= 0) views.launch[index] = built;
    },
    armCoverage: () => {
      setShellStatus(coverageNode, "coverage-status", "正在读取覆盖与重访原文…");
    },
    fillCoverage: (text) => {
      const built = coverageLoaded(text);
      const index = views.coverage.indexOf(coverageNode);
      coverageNode.replaceWith(built);
      coverageNode = built;
      if (index >= 0) views.coverage[index] = built;
    },
    failCoverage: (message) => {
      const built = coverageFailed(message);
      const index = views.coverage.indexOf(coverageNode);
      coverageNode.replaceWith(built);
      coverageNode = built;
      if (index >= 0) views.coverage[index] = built;
    },
    armNetwork: () => {
      setShellStatus(networkNode, "network-status", "正在读取导热网络对照…");
    },
    fillNetwork: (text) => {
      const built = networkLoaded(text);
      const index = views["conductance-network"].indexOf(networkNode);
      networkNode.replaceWith(built);
      networkNode = built;
      if (index >= 0) views["conductance-network"][index] = built;
    },
    failNetwork: (message) => {
      const built = networkFailed(message);
      const index = views["conductance-network"].indexOf(networkNode);
      networkNode.replaceWith(built);
      networkNode = built;
      if (index >= 0) views["conductance-network"][index] = built;
    },
    armISL: () => {
      setShellStatus(islNode, "isl-status", "正在读取星间视线原文…");
    },
    fillISL: (text) => {
      const built = islLoaded(text);
      const index = views.isl.indexOf(islNode);
      islNode.replaceWith(built);
      islNode = built;
      if (index >= 0) views.isl[index] = built;
    },
    failISL: (message) => {
      const built = islFailed(message);
      const index = views.isl.indexOf(islNode);
      islNode.replaceWith(built);
      islNode = built;
      if (index >= 0) views.isl[index] = built;
    },
    armValidation: () => {
      setShellStatus(validationNode, "validation-status", "正在读取验证清单原文…");
    },
    fillValidation: (text) => {
      const built = validationLoaded(text);
      const index = views.validation.indexOf(validationNode);
      validationNode.replaceWith(built);
      validationNode = built;
      if (index >= 0) views.validation[index] = built;
    },
    failValidation: (message) => {
      const built = validationFailed(message);
      const index = views.validation.indexOf(validationNode);
      validationNode.replaceWith(built);
      validationNode = built;
      if (index >= 0) views.validation[index] = built;
    },
    armBatchCompare: () => {
      setShellStatus(batchCompareNode, "batch-compare-status", "正在读取多方案权衡汇总…");
    },
    fillBatchCompare: (report) => {
      batchCompareBrief = { status: "loaded", value: report };
      const built = batchCompareLoaded(report);
      batchCompareNode.replaceWith(built);
      batchCompareNode = built;
      syncProvenanceSummary();
    },
    failBatchCompare: (message) => {
      batchCompareBrief = { status: "failed", reason: message };
      const built = batchCompareFailed(message);
      batchCompareNode.replaceWith(built);
      batchCompareNode = built;
      syncProvenanceSummary();
    },
    armSweep: () => {
      setShellStatus(sweepNode, "sweep-preview-status", "正在读取参数扫频预览…");
    },
    fillSweep: (altitude, ltan) => {
      sweepAltitudeBrief = { status: "loaded", value: altitude };
      sweepLtanBrief = { status: "loaded", value: ltan };
      const built = sweepLoaded(altitude, ltan);
      sweepNode.replaceWith(built);
      sweepNode = built;
      syncProvenanceSummary();
    },
    failSweep: (message) => {
      sweepAltitudeBrief = { status: "failed", reason: message };
      sweepLtanBrief = { status: "failed", reason: message };
      const built = sweepFailed(message);
      sweepNode.replaceWith(built);
      sweepNode = built;
      syncProvenanceSummary();
    },
    armSweepGrid: () => {
      setShellStatus(sweepGridNode, "sweep-grid-status", "正在读取二维权衡矩阵…");
    },
    fillSweepGrid: (report) => {
      sweepGridBrief = { status: "loaded", value: report };
      const built = sweepGridLoaded(report);
      sweepGridNode.replaceWith(built);
      sweepGridNode = built;
      syncProvenanceSummary();
    },
    failSweepGrid: (message) => {
      sweepGridBrief = { status: "failed", reason: message };
      const built = sweepGridFailed(message);
      sweepGridNode.replaceWith(built);
      sweepGridNode = built;
      syncProvenanceSummary();
    },
    accessPlayback,
    subscribeTreeView: (listener) => {
      treeViewListeners.push(listener);
    },
  };
}

function briefLoad<T>(state: FullBriefFixtureState<T>): { status: "loaded" | "pending" | "failed"; reason?: string } {
  if (state.status === "failed") return { status: "failed", reason: state.reason };
  if (state.status === "loaded") return { status: "loaded" };
  return { status: "pending" };
}

function identityFold(label: string, prefix: string, frozenIdentity: string): HTMLElement {
  return h("details", { className: "provenance-identity" }, [
    h("summary", { text: `${label} 冻结身份前缀 ${prefix}` }),
    h("p", { className: "hash", text: frozenIdentity || "未冻结" }),
  ]);
}

function paintProvenanceSummary(host: HTMLElement, summary: ProvenanceSummary): void {
  const open = host instanceof HTMLDetailsElement ? host.open : false;
  const identityOpen = new Set(
    [...host.querySelectorAll("details.provenance-identity")].flatMap((node, index) =>
      node instanceof HTMLDetailsElement && node.open ? [index] : [],
    ),
  );
  const fixtureItems = summary.fixtures.map((fixture) =>
    h("li", {
      text: `${fixture.label} ${fixture.filename}：${fixtureStatusText(fixture)}`,
      attrs: { "data-fixture": fixture.key, "data-state": fixture.status },
    }),
  );
  host.replaceChildren(
    h("summary", { text: summary.title }),
    identityFold(summary.schemeA.schemeLabel, summary.schemeA.prefix, summary.schemeA.frozenIdentity),
    identityFold(summary.schemeB.schemeLabel, summary.schemeB.prefix, summary.schemeB.frozenIdentity),
    h("p", { text: `授权单因素 ${String(summary.authorizedFactorCount)} 项` }),
    h("ul", { className: "provenance-fixtures" }, fixtureItems),
    h("p", {
      className: "provenance-honesty",
      text: `${summary.honesty.outputMarking} · ${summary.honesty.scientificStatus} · ${summary.honesty.satReq007} · ${summary.honesty.stageF}`,
    }),
  );
  if (host instanceof HTMLDetailsElement) host.open = open;
  for (const [index, node] of [...host.querySelectorAll("details.provenance-identity")].entries()) {
    if (node instanceof HTMLDetailsElement) node.open = identityOpen.has(index);
  }
}

function treeCard(view: TreeView, title: string, note: string): HTMLButtonElement {
  return h("button", {
    className: "card tree-card card-span-3",
    attrs: { type: "button", "data-tree-open": view, "aria-label": `打开 ${title}` },
  }, [
    h("span", { className: "tree-kicker", text: "打开" }),
    h("span", { className: "tree-title", text: title }),
    h("span", { className: "tree-note", text: note }),
  ]);
}

function deferredShell(id: string, title: string, message: string, statusKey: string): HTMLElement {
  const loading = message.startsWith("正在读取");
  const kind = loading ? "loading" : "pending";
  return h("section", {
    className: "card card-span-3 state-shell",
    attrs: { id, "aria-busy": loading ? "true" : "false", "data-state": kind },
  }, [
    h("h2", { text: title }),
    stateLine(loading ? "正在读取" : "待读取", message, kind, statusKey),
  ]);
}

function setShellStatus(section: HTMLElement, statusKey: string, message: string): void {
  section.setAttribute("aria-busy", "true");
  section.dataset.state = "loading";
  const status = section.querySelector(`[data-shell="${statusKey}"]`);
  if (!(status instanceof HTMLElement)) return;
  status.dataset.state = "loading";
  status.classList.remove("notice");
  const mark = status.querySelector(".state-mark");
  const detail = status.querySelector(".state-detail");
  if (mark instanceof HTMLElement) {
    mark.dataset.state = "loading";
    mark.textContent = "正在读取";
  }
  if (detail instanceof HTMLElement) detail.textContent = message;
  else status.textContent = message;
}

function failedShell(id: string, title: string, message: string, span: string): HTMLElement {
  return h("section", {
    className: `card ${span} state-shell`,
    attrs: { id, "data-state": "error" },
  }, [
    h("h2", { text: title }),
    stateLine("读取失败", message, "error"),
    h("p", { className: "card-note", text: "这里不编造数字，也不写出替代内容。" }),
  ]);
}

function referenceLoaded(text: string): HTMLElement {
  return h("section", { className: "card card-span-3 reading", attrs: { id: "reference-eclipse" } }, [
    h("h2", { text: "地影参考" }),
    h("div", { className: "reading-marks" }, [h("span", { className: "badge", text: "参考 / 非权威" })]),
    h("pre", { text }),
  ]);
}

function referenceFailed(message: string): HTMLElement {
  return failedShell("reference-eclipse", "地影参考", message, "card-span-3");
}

function launchLoaded(text: string): HTMLElement {
  let reports: LaunchReport[];
  try {
    reports = parseLaunchReports(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "发射约束原文读不出来";
    return launchFailed(message);
  }
  const first = reports[0];
  return h("section", { className: "card card-span-6 reading", attrs: { id: "launch" } }, [
    h("h2", { text: "发射约束" }),
    h("p", {
      className: "card-note",
      text: "已发表的质量、包络和入轨假定。浏览器不求解运载能力，不重算入轨，也不改写轨道高度或升交点地方时 LTAN。这不是火箭飞行，也不是运载选型。",
    }),
    readingMarks(first?.scientificStatus ?? "", first?.outputMarking ?? ""),
    h("div", { className: "lead-trades" }, reports.map((report) => launchCard(report))),
  ]);
}

function networkLoaded(text: string): HTMLElement {
  let compare: ReturnType<typeof parseCompare>;
  try {
    compare = parseCompare(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "导热网络对照读不出来";
    return networkFailed(message);
  }
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const lines = [
    ...temperatureLedgerRows(compare.ledger),
    ...compare.ledger.filter((row) => row.name === "array_generation_w" || row.name === "power_margin_w"),
    ...compare.eclipseEnergy,
  ];
  return h("section", { className: "card card-span-6 reading", attrs: { id: "conductance-network" } }, [
    h("h2", { text: "导热网络" }),
    h("p", {
      className: "card-note",
      text: "已发表的线性导热。节点只是帆板、本体和散热面。浏览器只显示命令行原文，不解这个网络，也不把差值为 0 的发电或地影焦耳改写成不变。",
    }),
    readingMarks(compare.scientificStatus, compare.outputMarking),
    h("div", { className: "scan" }, [
      scanLine("difference_class", compare.differenceClass),
      scanLine("single_factor", compare.singleFactor === "" ? "缺失" : compare.singleFactor),
      scanLine("changed_inputs", compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ")),
      ...lines.map((row) => scanLine(
        quantityLabel(row.name),
        `${compare.schemeA.id} ${displayCliNumber(row.schemeA.raw, row.schemeA.present)} ${row.unit} · ${compare.schemeB.id} ${displayCliNumber(row.schemeB.raw, row.schemeB.present)} ${row.unit} · 对照 ${differenceText(unchanged, row.name, row.difference)}`,
      )),
    ]),
    h("ul", { className: "notes" }, compare.notes.filter((note) => note.includes("线性导热网络")).map((note) => h("li", { text: note }))),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "命令行原文" }),
      h("pre", { text }),
    ]),
  ]);
}

function networkFailed(message: string): HTMLElement {
  return failedShell("conductance-network", "导热网络", message, "card-span-6");
}

function islLoaded(text: string): HTMLElement {
  let report: ISLReport;
  try {
    report = parseISLReport(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "星间视线原文读不出来";
    return islFailed(message);
  }
  return h("section", { className: "card card-span-6 reading", attrs: { id: "isl" } }, [
    h("h2", { text: "星间视线" }),
    h("p", {
      className: "card-note",
      text: "两份设计轨道在假定轨道正午的几何视线。浏览器不求解距离或地球遮挡，也不根据星历目录预测下一次建链。高度和升交点地方时 LTAN 仍是方案输入。",
    }),
    h("div", { className: "reading-marks" }, [
      honestyChip(publishedMark(report.scientificStatus)),
      honestyChip(publishedMark(report.outputMarking)),
    ]),
    h("div", { className: "lead-trades" }, [
      islSummary(report),
      ...report.craft.map((craft) => islCraftCard(craft)),
      ...report.links.map((link) => islLinkCard(link)),
    ]),
  ]);
}

function islFailed(message: string): HTMLElement {
  return failedShell("isl", "星间视线", message, "card-span-6");
}

function validationLoaded(text: string): HTMLElement {
  let record: ValidationRecord;
  try {
    record = parseValidationRecord(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "验证清单原文读不出来";
    return validationFailed(message);
  }
  return h("section", { className: "card card-span-6 reading", attrs: { id: "validation" } }, [
    h("h2", { text: "验证清单" }),
    h("div", { className: "reading-marks" }, [
      honestyChip(publishedMark(record.scientificStatus)),
      honestyChip(publishedMark(record.outputMarking)),
    ]),
    h("div", { className: "reading-stack" }, [
      validationSummary(record),
      ...record.schemes.map((scheme) => validationSchemeCard(scheme, record)),
    ]),
  ]);
}

function validationFailed(message: string): HTMLElement {
  return failedShell("validation", "验证清单", message, "card-span-6");
}

function validationSummary(record: ValidationRecord): HTMLElement {
  return h("article", { className: "card inventory-card" }, [
    h("h2", { text: "台账" }),
    h("div", { className: "scan-facts" }, [
      scanFact("SAT-REQ-007", validationStateLabel(record.satReq007), false),
      scanFact("阶段 F 退出", validationStateLabel(record.stageFExit), false),
      scanFact("精度门", validationStateLabel(record.accuracyGate), false),
      scanFact("校准来源角色", validationStateLabel(record.calibrationSourceRole), false),
      scanFact("验证来源角色", validationStateLabel(record.validationSourceRole), false),
      scanFact("校准来源", inventoryGapLabel(record.calibrationSource), false),
      scanFact("验证来源", inventoryGapLabel(record.validationSource), false),
      scanFact("校准集", validationStateLabel(record.calibrationSet), false),
      scanFact("独立验证集", validationStateLabel(record.independentValidationSet), false),
      scanFact("已登记文献", validationStateLabel(record.literatureRole), false),
      scanFact("文献是否提升", validationStateLabel(record.registeredLiterature), false),
      scanFact("参考测量", inventoryGapLabel(record.referenceMeasurement), false),
      scanFact("误差", inventoryGapLabel(record.error), false),
      scanFact("不确定度", inventoryGapLabel(record.uncertainty), false),
      scanFact("仿真写成测量", validationStateLabel(record.simulatedAsMeasurement), false),
      scanFact("仿真当作验证参考", validationStateLabel(record.simulatedAsValidationReference), false),
      scanFact("可选地影参考", validationStateLabel(record.optionalEclipseReference), false),
      scanFact("时间细化", validationStateLabel(record.timeRefinement), false),
      scanFact("授权因素", validationStateLabel(record.authorizedFactors), false),
      scanFact("能量账", validationStateLabel(record.energyLedger), false),
      scanFact("方案轨道", validationStateLabel(record.orbitInputs), false),
      scanFact("方案份数", blankAsMissing(record.schemeCount), false),
      scanFact("已发表量行数", blankAsMissing(record.quantityCount), false),
    ]),
  ]);
}

function validationSchemeCard(scheme: ValidationScheme, record: ValidationRecord): HTMLElement {
  const title = scheme.schemeId === "" ? "缺失" : scheme.schemeId;
  const marks = scheme.scientificStatus === record.scientificStatus
    ? []
    : [honestyChip(publishedMark(scheme.scientificStatus))];
  const facts = [scanFact("节点地方时", publishedMark(scheme.nodeKind), false)];
  if (scheme.outputMarking !== record.outputMarking) {
    facts.unshift(scanFact("标记", publishedMark(scheme.outputMarking), false));
  }
  return h("article", { className: "card inventory-card" }, [
    h("h2", { className: title === "缺失" ? "mark-gap" : undefined, text: title }),
    ...(marks.length > 0 ? [h("div", { className: "reading-marks" }, marks)] : []),
    h("p", { className: "hash", text: `冻结身份 ${blankAsMissing(scheme.frozenIdentity)}` }),
    h("div", { className: "scan-facts" }, facts),
    ...rowsByGroup(scheme.rows).map((rows) => validationGroup(rows, scheme, record)),
  ]);
}

function rowsByGroup(rows: readonly ValidationRow[]): ValidationRow[][] {
  const order: string[] = [];
  const buckets = new Map<string, ValidationRow[]>();
  for (const row of rows) {
    const bucket = buckets.get(row.group);
    if (bucket === undefined) {
      order.push(row.group);
      buckets.set(row.group, [row]);
    } else {
      bucket.push(row);
    }
  }
  const grouped: ValidationRow[][] = [];
  for (const group of order) {
    const bucket = buckets.get(group);
    if (bucket !== undefined) grouped.push(bucket);
  }
  return grouped;
}

function validationGroup(rows: readonly ValidationRow[], scheme: ValidationScheme, record: ValidationRecord): HTMLElement {
  return h("div", { className: "reading-group" }, [
    h("h3", { text: inventoryGroupLabel(rows[0]?.group ?? "") }),
    ...rows.map((row) => validationReadingRow(row, scheme, record)),
  ]);
}

function validationReadingRow(row: ValidationRow, scheme: ValidationScheme, record: ValidationRecord): HTMLElement {
  const figure = inventoryModelOutput(row);
  const children: Node[] = [
    h("p", { className: "scan-line" }, [
      h("span", { className: "lead-side", text: inventoryQuantityLabel(row.quantity) }),
      h("strong", { className: figure.includes("缺失") ? "lead-figure mark-gap" : "lead-figure", text: figure }),
    ]),
  ];
  if (!rowRepeatsShown(row, scheme, record)) {
    children.push(h("p", { className: "reading-honesty", text: validationHonesty(row) }));
  }
  return h("div", { className: "reading-row" }, children);
}

/** 这一行的标记和缺口与方案卡、台账抬头相同，再写一遍不增加信息。 */
function rowRepeatsShown(row: ValidationRow, scheme: ValidationScheme, record: ValidationRecord): boolean {
  return row.outputMarking === scheme.outputMarking
    && row.scientificStatus === scheme.scientificStatus
    && row.referenceMeasurement === record.referenceMeasurement
    && row.error === record.error
    && row.uncertainty === record.uncertainty
    && row.calibrationSource === record.calibrationSource
    && row.validationSource === record.validationSource;
}

function validationHonesty(row: ValidationRow): string {
  return [
    publishedMark(row.outputMarking),
    publishedMark(row.scientificStatus),
    `参考测量 ${inventoryGapLabel(row.referenceMeasurement)}`,
    `误差 ${inventoryGapLabel(row.error)}`,
    `不确定度 ${inventoryGapLabel(row.uncertainty)}`,
    `校准来源 ${inventoryGapLabel(row.calibrationSource)}`,
    `验证来源 ${inventoryGapLabel(row.validationSource)}`,
  ].join(" · ");
}

function inventoryModelOutput(row: ValidationRow): string {
  if (row.group === "eclipse_verdict") return verdictLabel(row.modelOutput);
  if (row.modelOutput === "" || row.modelOutput === "missing") return "缺失";
  if (row.unit === "") return displayCliNumber(row.modelOutput, true);
  return `${displayCliNumber(row.modelOutput, true)} ${row.unit}`;
}

function islSummary(report: ISLReport): HTMLElement {
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: islSampleLabel(report.sample) }),
    noteLine(publishedMark(report.psiSource)),
    h("div", { className: "scan" }, [
      scanLine("ψ", publishedQuantity(report.psiRad, report.psiUnit)),
      scanLine("地名", publishedMark(report.placeName)),
      scanLine("历元", publishedMark(report.epoch)),
      scanLine("航天器", blankAsMissing(report.spacecraftCount)),
      scanLine("视线", blankAsMissing(report.linkCount)),
      scanLine("地球半径", publishedQuantity(report.earthRadiusM, report.earthRadiusUnit)),
      scanLine("太阳赤纬", publishedQuantity(report.solarDeclinationRad, report.solarDeclinationUnit)),
      scanLine("星历目录", islLimitLabel(report.catalog)),
      scanLine("下一次建链", islLimitLabel(report.nextPass)),
      scanLine("能量账", publishedMark(report.energyLedger)),
      scanLine("授权因素", publishedMark(report.authorizedFactors)),
      scanLine("方案轨道", publishedMark(report.orbitInputs)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("sample", blankAsMissing(report.sample)),
        scanLine("psi_rad", blankAsMissing(report.psiRad)),
        scanLine("psi_source", blankAsMissing(report.psiSource)),
        scanLine("spacecraft_count", blankAsMissing(report.spacecraftCount)),
        scanLine("link_count", blankAsMissing(report.linkCount)),
        scanLine("place_name", blankAsMissing(report.placeName)),
        scanLine("epoch", blankAsMissing(report.epoch)),
        scanLine("catalog", blankAsMissing(report.catalog)),
        scanLine("next_pass", blankAsMissing(report.nextPass)),
        scanLine("scientific_status", blankAsMissing(report.scientificStatus)),
        scanLine("output_marking", blankAsMissing(report.outputMarking)),
      ]),
    ]),
  ]);
}

function islCraftCard(craft: ISLCraft): HTMLElement {
  const title = craft.schemeId === "" ? "缺失" : craft.schemeId;
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: title }),
    noteLine(publishedMark(craft.altitudeSource)),
    h("div", { className: "scan" }, [
      scanLine("轨道高度", publishedQuantity(craft.altitudeM, craft.altitudeUnit)),
      scanLine("升交点地方时", publishedLocalTime(craft.ltanH, craft.ltanUnit, craft.nodeKind)),
      scanLine("半长轴", publishedQuantity(craft.semiMajorAxisM, craft.semiMajorAxisUnit)),
      scanLine("倾角", publishedQuantity(craft.inclinationRad, craft.inclinationUnit)),
      scanLine("半长轴标记", publishedMark(craft.semiMajorAxisMarking)),
      scanLine("倾角标记", publishedMark(craft.inclinationMarking)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("frozen_identity", blankAsMissing(craft.frozenIdentity)),
        scanLine("altitude_m", blankAsMissing(craft.altitudeM)),
        scanLine("ltan_h", blankAsMissing(craft.ltanH)),
        scanLine("node_kind", blankAsMissing(craft.nodeKind)),
        scanLine("semi_major_axis_m", blankAsMissing(craft.semiMajorAxisM)),
        scanLine("inclination_rad", blankAsMissing(craft.inclinationRad)),
      ]),
    ]),
  ]);
}

function islLinkCard(link: ISLLink): HTMLElement {
  const from = link.fromSchemeId === "" ? "缺失" : link.fromSchemeId;
  const to = link.toSchemeId === "" ? "缺失" : link.toSchemeId;
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: losLabel(link.geometricLos) }),
    noteLine(`${from} → ${to}`),
    h("div", { className: "scan" }, [
      scanLine("距离", publishedQuantity(link.rangeM, link.rangeUnit)),
      scanLine("距离标记", publishedMark(link.rangeMarking)),
      scanLine("地球遮挡", publishedBoolWord(link.earthOcculted)),
      scanLine("视线标记", publishedMark(link.geometricLosMarking)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("from_scheme_id", blankAsMissing(link.fromSchemeId)),
        scanLine("to_scheme_id", blankAsMissing(link.toSchemeId)),
        scanLine("range_m", blankAsMissing(link.rangeM)),
        scanLine("earth_occulted", blankAsMissing(link.earthOcculted)),
        scanLine("geometric_los", blankAsMissing(link.geometricLos)),
      ]),
    ]),
  ]);
}

function launchFailed(message: string): HTMLElement {
  return failedShell("launch", "发射约束", message, "card-span-6");
}

function coverageLoaded(text: string): HTMLElement {
  let report: CoverageReport;
  try {
    report = parseCoverageReport(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "覆盖与重访原文读不出来";
    return coverageFailed(message);
  }
  return h("section", { className: "card card-span-6 reading", attrs: { id: "coverage" } }, [
    h("h2", { text: "覆盖与重访" }),
    h("p", {
      className: "card-note",
      text: "同一假定区域上已经发表的几何覆盖。浏览器不求解覆盖，不重算重访，也不根据星历目录预测下一次过境。高度和升交点地方时 LTAN 仍是方案输入。",
    }),
    h("div", { className: "reading-marks" }, [
      honestyChip(publishedMark(report.scientificStatus)),
      honestyChip(publishedMark(report.outputMarking)),
    ]),
    h("div", { className: "lead-trades" }, [coverageSummary(report), ...report.schemes.map((scheme) => coverageSchemeCard(scheme))]),
  ]);
}

function coverageFailed(message: string): HTMLElement {
  return failedShell("coverage", "覆盖与重访", message, "card-span-6");
}

function coverageSummary(report: CoverageReport): HTMLElement {
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: "同一假定区域" }),
    noteLine(publishedBoolWord(report.sameTarget)),
    h("div", { className: "scan" }, [
      scanLine("沿轨角", publishedQuantity(report.targetOrbitAngleRad, report.targetOrbitAngleUnit)),
      scanLine("跨轨角", publishedQuantity(report.targetCrossTrackRad, report.targetCrossTrackUnit)),
      scanLine("已发表访问", blankAsMissing(report.publishedAccessCount)),
      scanLine("几何覆盖", blankAsMissing(report.coverageCount)),
      scanLine("重访间隔", publishedInterval(report.revisitIntervalS, report.revisitIntervalUnit)),
      scanLine("地名", publishedMark(report.placeName)),
      scanLine("历元", publishedMark(report.epoch)),
      scanLine("目标来源", publishedMark(report.targetOrbitAngleSource)),
      scanLine("重访来源", publishedMark(report.revisitIntervalSource)),
      scanLine("能量账", publishedMark(report.energyLedger)),
      scanLine("授权因素", publishedMark(report.authorizedFactors)),
      scanLine("方案轨道", publishedMark(report.orbitInputs)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("same_target", blankAsMissing(report.sameTarget)),
        scanLine("coverage_count", blankAsMissing(report.coverageCount)),
        scanLine("revisit_interval_s", blankAsMissing(report.revisitIntervalS)),
        scanLine("place_name", blankAsMissing(report.placeName)),
        scanLine("epoch", blankAsMissing(report.epoch)),
        scanLine("scientific_status", blankAsMissing(report.scientificStatus)),
        scanLine("output_marking", blankAsMissing(report.outputMarking)),
      ]),
    ]),
  ]);
}

function coverageSchemeCard(scheme: CoverageScheme): HTMLElement {
  const title = scheme.schemeId === "" ? "缺失" : scheme.schemeId;
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: title }),
    noteLine(scheme.lightingLabel === "" ? "缺失" : scheme.lightingLabel),
    h("div", { className: "scan" }, [
      scanLine("访问", blankAsMissing(scheme.accessId)),
      scanLine("几何覆盖", coverageLabel(scheme.coverage)),
      scanLine("几何可达", publishedBoolWord(scheme.geometryReachable)),
      scanLine("光照差", publishedBoolWord(scheme.lightingPoor)),
      scanLine("目标太阳高度", publishedQuantity(scheme.sunElevationRad, scheme.sunElevationUnit)),
      scanLine("太阳高度标记", publishedMark(scheme.sunElevationMarking)),
      scanLine("轨道高度", publishedQuantity(scheme.altitudeM, scheme.altitudeUnit)),
      scanLine("升交点地方时", publishedLocalTime(scheme.ltanH, scheme.ltanUnit, scheme.nodeKind)),
      scanLine("高度来源", publishedMark(scheme.altitudeSource)),
      scanLine("访问来源", publishedMark(scheme.accessSource)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("coverage", blankAsMissing(scheme.coverage)),
        scanLine("geometry_reachable", blankAsMissing(scheme.geometryReachable)),
        scanLine("lighting_verdict", blankAsMissing(scheme.lightingVerdict)),
        scanLine("lighting_poor", blankAsMissing(scheme.lightingPoor)),
      ]),
    ]),
  ]);
}

function launchCard(report: LaunchReport): HTMLElement {
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: consistencyLabel(report.consistency) }),
    noteLine(report.schemeId === "" ? "缺失" : report.schemeId),
    h("div", { className: "scan" }, [
      scanLine("质量", publishedQuantity(report.massKg, report.massUnit)),
      scanLine("包络", publishedEnvelope(report)),
      scanLine("入轨高度", publishedQuantity(report.injectionAltitudeM, report.injectionAltitudeUnit)),
      scanLine("入轨升交点地方时", publishedLocalTime(report.injectionLtanH, report.injectionLtanUnit, report.injectionNodeKind)),
      scanLine("方案轨道高度", publishedQuantity(report.schemeAltitudeM, report.schemeAltitudeUnit)),
      scanLine("方案升交点地方时", publishedLocalTime(report.schemeLtanH, report.schemeLtanUnit, report.schemeNodeKind)),
      scanLine("高度对照", agreementLabel(report.altitudeAgreement)),
      scanLine("LTAN 对照", agreementLabel(report.ltanAgreement)),
      scanLine("不一致项", disagreementLabel(report.disagreement)),
      scanLine("来源", `质量 ${publishedMark(report.massSource)} · 包络 ${publishedMark(report.envelopeSource)} · 入轨 ${publishedMark(report.injectionAltitudeSource)}`),
      scanLine("质量、质心、惯量", publishedMark(report.massProperties)),
      scanLine("能量账", publishedMark(report.energyLedger)),
      scanLine("方案轨道", publishedMark(report.orbitInputs)),
      scanLine("授权因素", publishedMark(report.authorizedFactors)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("injection_consistency", blankAsMissing(report.consistency)),
        scanLine("altitude_agreement", blankAsMissing(report.altitudeAgreement)),
        scanLine("ltan_agreement", blankAsMissing(report.ltanAgreement)),
        scanLine("disagreement", blankAsMissing(report.disagreement)),
        scanLine("mass_source", blankAsMissing(report.massSource)),
        scanLine("scientific_status", blankAsMissing(report.scientificStatus)),
        scanLine("output_marking", blankAsMissing(report.outputMarking)),
      ]),
    ]),
  ]);
}

function blankAsMissing(word: string): string {
  return word === "" ? "缺失" : word;
}

function publishedQuantity(value: string, unit: string): string {
  if (value === "" || unit === "") return "缺失";
  return `${displayCliNumber(value, true)} ${unit}`;
}

/** 三条已发表边长并列显示，不计算体积。 */
function publishedEnvelope(report: LaunchReport): string {
  if (report.envelopeXM === "" || report.envelopeYM === "" || report.envelopeZM === "" || report.envelopeUnit === "") return "缺失";
  return `${displayCliNumber(report.envelopeXM, true)} × ${displayCliNumber(report.envelopeYM, true)} × ${displayCliNumber(report.envelopeZM, true)} ${report.envelopeUnit}`;
}

function publishedLocalTime(value: string, unit: string, nodeKind: string): string {
  const quantity = publishedQuantity(value, unit);
  if (quantity === "缺失" && nodeKind === "") return "缺失";
  return `${quantity} · ${publishedMark(nodeKind)}`;
}

function missionTrades(access: AccessFirstResult): HTMLElement {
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

function noteLine(text: string): HTMLElement {
  const honest = text.includes("缺失") || text.includes("仿真") || text.includes("未验证") || text.includes("假定");
  return h("p", { className: honest ? "reading-honesty" : "card-note", text });
}

function honestyChip(text: string): HTMLElement {
  const names = ["badge"];
  if (text.includes("仿真")) names.push("badge-sim");
  if (text.includes("缺失")) names.push("mark-gap");
  return h("span", { className: names.join(" "), text });
}

function readingMarks(scientificStatus: string, outputMarking: string): HTMLElement {
  return h("div", { className: "reading-marks" }, [
    honestyChip(publishedMark(scientificStatus)),
    honestyChip(publishedMark(outputMarking)),
  ]);
}

function scanFact(label: string, value: string, wide: boolean): HTMLElement {
  return h("p", { className: wide ? "scan-fact scan-fact-wide" : "scan-fact" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: value.includes("缺失") ? "mark-gap" : undefined, text: value }),
  ]);
}

function scanLine(label: string, value: string): HTMLElement {
  return h("p", { className: "scan-line" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: value.includes("缺失") ? "mark-gap" : undefined, text: value }),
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

function leadTrades(
  compare: ParsedCompare,
  fixture: ScreenFixture,
  batchCompare: HTMLElement,
  sweepPreview: HTMLElement,
  sweepGrid: HTMLElement,
  readFullBrief: () => string,
): HTMLElement {
  return h("div", { className: "compare-lead", attrs: { id: "compare" } }, [
    compareBriefBar(compare, readFullBrief),
    keyDeltaCard(compare),
    schemeInputDiffCard(compare, fixture),
    h("div", { className: "lead-trades" }, [
      leadQuantityCard("功率裕度", compare, "power_margin_w"),
      leadEclipseCard(compare),
      leadTemperatureCard(compare),
    ]),
    batchCompare,
    sweepPreview,
    sweepGrid,
  ]);
}

function schemeInputDiffCard(compare: ParsedCompare, fixture: ScreenFixture): HTMLElement {
  const report = buildSchemeInputDiff({
    schemeA: fixture.scheme_a,
    schemeB: fixture.scheme_b,
    schemeAId: compare.schemeA.id,
    schemeBId: compare.schemeB.id,
    schemeASourceSha256: compare.schemeA.sourceSha256,
    schemeBSourceSha256: compare.schemeB.sourceSha256,
    schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
    schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
  });
  let view: SchemeInputDiffViewId = SCHEME_INPUT_DIFF_VIEW_DIFF;
  const filterStatus = liveStatus("compare-brief-status scheme-input-diff-filter-status");
  const copyStatus = liveStatus("compare-brief-status scheme-input-diff-copy-status");
  const tableHost = h("div", { className: "scheme-input-diff-table-host" });
  const empty = h("p", {
    className: "card-note scheme-input-diff-empty",
    attrs: { id: "scheme-input-diff-empty" },
  });
  const buttons = SCHEME_INPUT_DIFF_VIEW_OPTIONS.map((option) =>
    h("button", {
      text: option.label,
      attrs: {
        type: "button",
        id: `scheme-input-diff-${option.id}`,
        "data-scheme-input-diff-view": option.id,
        "aria-pressed": option.id === view ? "true" : "false",
        "aria-label": option.label,
      },
    }),
  );
  const copy = h("button", {
    text: "复制参数差异 Markdown",
    attrs: { type: "button", id: "scheme-input-diff-copy-markdown", "aria-label": "复制参数差异 Markdown" },
  });
  bindCopyButton(copy, copyStatus, () => formatSchemeInputDiffMarkdown(report, view), "已复制参数差异 Markdown");
  const applyView = (): void => {
    for (const button of buttons) {
      const pressed = button.getAttribute("data-scheme-input-diff-view") === view;
      button.setAttribute("aria-pressed", pressed ? "true" : "false");
    }
    renderSchemeInputDiffTable(tableHost, empty, report, view);
    filterStatus.textContent = view === SCHEME_INPUT_DIFF_VIEW_ALL ? "当前显示全部参数" : "当前显示仅差异";
  };
  for (const button of buttons) {
    button.addEventListener("click", () => {
      const next = button.getAttribute("data-scheme-input-diff-view") ?? "";
      if (next !== SCHEME_INPUT_DIFF_VIEW_DIFF && next !== SCHEME_INPUT_DIFF_VIEW_ALL) return;
      view = next;
      applyView();
    });
  }
  applyView();
  return h("article", { className: "card scheme-input-diff", attrs: { id: "scheme-input-diff" } }, [
    h("h2", { text: "方案 A / B 输入参数差异" }),
    h("p", {
      className: "card-note",
      text: "只读已加载方案夹具里真实存在的输入字段。缺值保持缺失。差值是中立的 B − A，不排名。浏览器不求解。",
    }),
    h("p", { className: "hash", text: `方案 A ${report.identityA.schemeId} · 源 ${report.identityA.sourceSha256}` }),
    h("p", { className: "hash", text: `方案 B ${report.identityB.schemeId} · 源 ${report.identityB.sourceSha256}` }),
    h("p", { className: "card-note", text: SCHEME_INPUT_DIFF_HONESTY }),
    h("div", { className: "scheme-input-diff-toggle", attrs: { role: "group", "aria-label": "输入参数差异筛选" } }, buttons),
    filterStatus,
    empty,
    tableHost,
    h("div", { className: "compare-brief" }, [
      h("div", { className: "compare-brief-actions" }, [copy]),
      copyStatus,
    ]),
  ]);
}

function renderSchemeInputDiffTable(
  host: HTMLElement,
  empty: HTMLElement,
  report: SchemeInputDiffReport,
  view: SchemeInputDiffViewId,
): void {
  const visible = filterSchemeInputDiffRows(report.rows, view);
  host.replaceChildren();
  if (report.identical) {
    empty.hidden = false;
    empty.textContent = SCHEME_INPUT_DIFF_IDENTICAL_NOTE;
  } else if (visible.length === 0) {
    empty.hidden = false;
    empty.textContent = "当前筛选没有差异行。";
  } else {
    empty.hidden = true;
    empty.textContent = "";
  }
  if (report.rows.length === 0) return;
  const table = h("table", { className: "scheme-input-diff-table compact-table" });
  table.append(
    h("thead", {}, [
      h("tr", {}, ["参数", "单位", "方案 A", "方案 B", "差值 B − A"].map((label) => h("th", { text: label }))),
    ]),
  );
  const body = h("tbody");
  for (const row of report.rows) {
    const hidden = view === SCHEME_INPUT_DIFF_VIEW_DIFF && row.same;
    body.append(
      h("tr", {
        className: row.same ? "scheme-input-diff-row scheme-input-diff-same" : "scheme-input-diff-row scheme-input-diff-changed",
        attrs: {
          "data-same": row.same ? "true" : "false",
          ...(hidden ? { hidden: "hidden" } : {}),
        },
      }, [
        h("th", { text: row.name, attrs: { "data-label": "参数" } }),
        schemeInputDiffCell(row.unit, "单位"),
        schemeInputDiffCell(row.schemeA, "方案 A"),
        schemeInputDiffCell(row.schemeB, "方案 B"),
        schemeInputDiffCell(row.delta, "差值 B − A"),
      ]),
    );
  }
  table.append(body);
  host.append(tableScroll("方案 A / B 输入参数差异表，可横向滚动", [table]));
}

function schemeInputDiffCell(value: string, label: string): HTMLElement {
  return h("td", {
    className: value === SCHEME_INPUT_DIFF_MISSING ? "mark-gap" : undefined,
    text: value,
    attrs: { "data-label": label },
  });
}

function batchComparePending(): HTMLElement {
  return deferredShell(
    "batch-compare",
    "多方案权衡汇总",
    "打开方案对照时读取 Go 预计算的多方案权衡 JSON。",
    "batch-compare-status",
  );
}

function batchCompareFailed(message: string): HTMLElement {
  return failedShell("batch-compare", "多方案权衡汇总", message, "card-span-6");
}

/** 只呈现已经发表的多方案权衡 JSON。不排名，不涂通过或失败，缺值保持 missing。 */
function batchCompareLoaded(report: BatchCompareReport): HTMLElement {
  const details = h("details", { className: "card-fold batch-compare-fold", attrs: { open: "open" } }, [
    h("summary", { text: "多方案权衡汇总" }),
    h("p", {
      className: "card-note",
      text: "四套冻结预设方案的已发表轨道、光照、地影、发电、母线负载、功率裕度和温度包络。数字来自 Go 的 sat batch-compare。浏览器不重算，不排名，也不把地影结论涂成通过或失败。缺值保持 missing。数值列可标出本列最小与最大，这是中立数值极值，不是优劣排名。",
    }),
    h("p", {
      className: "card-note",
      text: formatPublishedHonestyLine(report.honesty),
    }),
    batchCompareActions(report),
    batchCompareFocusHost(report),
    h("p", { className: "card-note", text: report.honesty.note }),
  ]);
  const section = h("section", {
    className: "card card-span-6 reading batch-compare",
    attrs: { id: "batch-compare" },
  }, [
    h("h2", { text: "多方案权衡汇总" }),
    details,
  ]);
  return section;
}

function batchCompareActions(report: BatchCompareReport): HTMLElement {
  const status = liveStatus();
  const copy = h("button", {
    text: "复制多方案权衡表（Markdown）",
    attrs: { type: "button", id: "batch-compare-copy-markdown", "aria-label": "复制多方案权衡表（Markdown）" },
  });
  const download = h("button", {
    text: "下载多方案 CSV",
    attrs: { type: "button", id: "batch-compare-download-csv", "aria-label": "下载多方案 CSV" },
  });
  bindCopyButton(copy, status, () => formatBatchCompareMarkdown(report));
  bindDownload(download, status, BATCH_COMPARE_CSV_FILENAME, () => formatBatchCompareCsv(report), "text/csv");
  return h("div", { className: "compare-brief" }, [
    h("div", { className: "compare-brief-actions" }, [copy, download]),
    status,
  ]);
}

function batchCompareFocusHost(report: BatchCompareReport): HTMLElement {
  const table = batchCompareTable(report);
  const sortStatus = liveStatus("compare-brief-status batch-compare-sort-status");
  const columnViewStatus = liveStatus("compare-brief-status batch-compare-column-view-status");
  const restore = h("button", {
    className: "ghost",
    text: "恢复默认顺序",
    attrs: {
      type: "button",
      id: "batch-compare-restore-order",
      "aria-label": "恢复默认顺序",
      disabled: "disabled",
    },
  });
  const host = h("div", { className: "compare-focus-host", attrs: { "data-compare-focus": COMPARE_FOCUS_ALL } }, [
    compareFocusBar(),
    h("p", {
      className: "card-note",
      text: "维度聚焦只改变对照表的阅读范围。数值、单位与 simulated / unverified 标识保持原文。完整工程简报始终导出全部维度。",
    }),
    batchCompareColumnViewBar(),
    h("p", {
      className: "card-note",
      text: "列视图只控制表格可见列。核心指标突出轨道、能源与热主线。数值列的最小与最大是中立数值极值，不是优劣排名。复制 Markdown 与下载 CSV 始终导出全量原序数据。",
    }),
    columnViewStatus,
    h("div", { className: "batch-compare-sort-bar" }, [
      h("p", {
        className: "card-note",
        text: "列排序只改变阅读顺序。仅解析 Go 已发表数字文本；missing 排在末位。不排名。复制 Markdown 与下载 CSV 仍按原始发表顺序。",
      }),
      restore,
      sortStatus,
    ]),
    tableScroll("多方案权衡表，可横向滚动", [table]),
  ]);
  let sortState: BatchCompareSortState = BATCH_COMPARE_SORT_DEFAULT;
  let focusedSchemeId: string | null = null;
  let columnView: BatchCompareColumnViewId = BATCH_COMPARE_COLUMN_VIEW_ALL;
  const applyTableView = (): void => {
    renderBatchCompareBody(table, report, sortState, focusedSchemeId);
    applyBatchCompareSortChrome(table, restore, sortState);
    applyBatchCompareColumnView(table, columnView);
    applyCompareFocus(host, parseCompareViewState(location.hash).focus);
  };
  const buttons = Array.from(host.querySelectorAll<HTMLButtonElement>("button[data-compare-focus]"));
  for (const button of buttons) {
    button.addEventListener("click", () => {
      const next = button.dataset.compareFocus;
      if (next === undefined) return;
      const focus = COMPARE_FOCUS_OPTIONS.find((option) => option.id === next)?.id;
      if (focus === undefined) return;
      applyCompareFocus(host, focus);
      replaceViewHash(serializeCompareViewHash(focus));
    });
  }
  const columnButtons = Array.from(host.querySelectorAll<HTMLButtonElement>("button[data-batch-compare-column-view]"));
  for (const button of columnButtons) {
    button.addEventListener("click", () => {
      const next = button.dataset.batchCompareColumnView ?? "";
      if (!isBatchCompareColumnViewId(next) || next === columnView) return;
      columnView = next;
      const reconciled = reconcileBatchCompareSortForColumnView(sortState, columnView);
      sortState = reconciled.state;
      applyTableView();
      applyBatchCompareColumnViewChrome(host, columnView);
      columnViewStatus.textContent = batchCompareColumnViewAnnouncement(columnView, reconciled.restored);
      if (reconciled.restored) {
        sortStatus.textContent = batchCompareSortAnnouncement(sortState, "");
      }
      button.focus();
    });
  }
  host.addEventListener("click", (event) => {
    const target = event.target;
    if (!(target instanceof Element)) return;
    const sortButton = target.closest<HTMLButtonElement>("button[data-compare-sort]");
    if (sortButton !== null && host.contains(sortButton)) {
      const metric = sortButton.dataset.compareSort ?? "";
      if (!isBatchCompareSortableMetric(metric)) return;
      if (!batchCompareColumnVisible(metric, columnView)) return;
      sortState = nextBatchCompareSort(sortState, metric);
      applyTableView();
      sortStatus.textContent = batchCompareSortAnnouncement(sortState, batchCompareMetricLabel(metric));
      sortButton.focus();
      return;
    }
    const rowButton = target.closest<HTMLButtonElement>("button.batch-compare-row-focus");
    if (rowButton !== null && host.contains(rowButton)) {
      const schemeId = rowButton.dataset.schemeId ?? "";
      const schemeName = rowButton.dataset.schemeName ?? schemeId;
      focusedSchemeId = toggleBatchCompareRowFocus(focusedSchemeId, schemeId);
      applyTableView();
      sortStatus.textContent = batchCompareRowFocusAnnouncement(schemeName, focusedSchemeId === schemeId);
      host.querySelector<HTMLButtonElement>(`button.batch-compare-row-focus[data-scheme-id="${schemeId}"]`)?.focus();
    }
  });
  restore.addEventListener("click", () => {
    if (isBatchCompareDefaultOrder(sortState)) return;
    sortState = restoreBatchCompareSort();
    applyTableView();
    sortStatus.textContent = batchCompareSortAnnouncement(sortState, "");
  });
  applyTableView();
  applyBatchCompareColumnViewChrome(host, columnView);
  window.addEventListener("hashchange", () => {
    if (hashRouteId(location.hash) !== "compare") return;
    applyCompareFocus(host, parseCompareViewState(location.hash).focus);
  });
  return host;
}

function batchCompareColumnViewBar(): HTMLElement {
  return h("div", {
    className: "segmented batch-compare-column-view",
    attrs: { role: "group", "aria-label": "对照表列视图" },
  }, BATCH_COMPARE_COLUMN_VIEW_OPTIONS.map((option) => {
    const button = h("button", {
      className: "ghost",
      text: option.label,
      attrs: {
        type: "button",
        "aria-pressed": option.id === BATCH_COMPARE_COLUMN_VIEW_ALL ? "true" : "false",
        "aria-label": option.label,
      },
    });
    button.dataset.batchCompareColumnView = option.id;
    return button;
  }));
}

function applyBatchCompareColumnViewChrome(root: HTMLElement, view: BatchCompareColumnViewId): void {
  for (const button of root.querySelectorAll<HTMLButtonElement>("button[data-batch-compare-column-view]")) {
    const id = button.dataset.batchCompareColumnView ?? "";
    button.setAttribute("aria-pressed", id === view ? "true" : "false");
  }
}

function applyBatchCompareColumnView(table: HTMLElement, view: BatchCompareColumnViewId): void {
  table.dataset.columnView = view;
  for (const cell of table.querySelectorAll<HTMLElement>("[data-compare-metric]")) {
    const metric = cell.dataset.compareMetric ?? "";
    cell.classList.toggle("batch-compare-col-hidden", !batchCompareColumnVisible(metric, view));
  }
}

function compareFocusBar(): HTMLElement {
  return h("div", {
    className: "compare-focus",
    attrs: { role: "group", "aria-label": "对照表维度聚焦" },
  }, COMPARE_FOCUS_OPTIONS.map((option) => {
    const button = h("button", {
      className: "ghost",
      text: option.label,
      attrs: {
        type: "button",
        "aria-pressed": option.id === COMPARE_FOCUS_ALL ? "true" : "false",
        "aria-label": `聚焦${option.label}`,
      },
    });
    button.dataset.compareFocus = option.id;
    return button;
  }));
}

const BATCH_COMPARE_METRIC_LABELS: Record<CompareTableMetric, string> = {
  scheme: "方案",
  altitude_m: "高度 m",
  ltan_hours: "LTAN h",
  illumination_sunlit_fraction: "日照分数",
  eclipse_duration_s: "地影时长 s",
  array_generation_w: "发电 W",
  bus_load_w: "母线负载 W",
  power_margin_w: "功率裕度 W",
  eclipse_verdict: "地影结论",
  body_temperature_envelope_low_k: "本体低 K",
  body_temperature_envelope_high_k: "本体高 K",
  array_temperature_envelope_low_k: "帆板低 K",
  array_temperature_envelope_high_k: "帆板高 K",
};

function batchCompareMetricLabel(metric: CompareTableMetric): string {
  return BATCH_COMPARE_METRIC_LABELS[metric];
}

function batchCompareTable(report: BatchCompareReport): HTMLElement {
  const header = h("tr", {}, COMPARE_TABLE_METRICS.map((metric) => batchCompareHeader(metric)));
  return h("table", { className: "batch-compare-table" }, [
    h("thead", {}, [header]),
    h("tbody", {}, report.rows.map((row) => batchCompareTableRow(row, false, batchCompareExtremaByScheme(report.rows)))),
  ]);
}

function batchCompareHeader(metric: CompareTableMetric): HTMLElement {
  const text = batchCompareMetricLabel(metric);
  const cell = h("th");
  tagCompareMetric(cell, metric);
  if (!isBatchCompareSortableMetric(metric)) {
    cell.textContent = text;
    return cell;
  }
  cell.setAttribute("aria-sort", "none");
  const button = h("button", {
    className: "ghost batch-compare-sort",
    attrs: { type: "button", "aria-label": `按 ${text} 排序` },
  }, [
    h("span", { className: "batch-compare-sort-label", text }),
    h("span", { className: "batch-compare-sort-mark", attrs: { "aria-hidden": "true" } }),
  ]);
  button.dataset.compareSort = metric;
  cell.append(button);
  return cell;
}

function renderBatchCompareBody(
  table: HTMLElement,
  report: BatchCompareReport,
  sortState: BatchCompareSortState,
  focusedSchemeId: string | null,
): void {
  const tbody = table.querySelector("tbody");
  if (tbody === null) return;
  const ordered = sortBatchCompareRows(report.rows, sortState);
  const extrema = batchCompareExtremaByScheme(report.rows);
  tbody.replaceChildren(...ordered.map((row) => batchCompareTableRow(row, focusedSchemeId === row.scheme_id, extrema)));
}

function applyBatchCompareSortChrome(
  table: HTMLElement,
  restore: HTMLButtonElement,
  sortState: BatchCompareSortState,
): void {
  for (const header of table.querySelectorAll<HTMLTableCellElement>("th[aria-sort]")) {
    const metric = header.dataset.compareMetric ?? "";
    const direction = isBatchCompareSortableMetric(metric)
      ? batchCompareAriaSort(sortState, metric)
      : "none";
    header.setAttribute("aria-sort", direction);
    const mark = header.querySelector(".batch-compare-sort-mark");
    if (mark !== null) mark.textContent = batchCompareSortMark(direction);
  }
  restore.disabled = isBatchCompareDefaultOrder(sortState);
}

function batchCompareTableRow(
  row: BatchCompareRow,
  focused: boolean,
  extrema: ReturnType<typeof batchCompareExtremaByScheme>,
): HTMLElement {
  const focus = h("button", {
    className: "ghost batch-compare-row-focus",
    attrs: {
      type: "button",
      "aria-pressed": focused ? "true" : "false",
      "aria-label": `参照高亮 ${row.scheme_name}`,
    },
  }, [
    h("span", { className: "batch-compare-name", text: `${row.scheme_name} · ${row.scheme_id}` }),
  ]);
  focus.dataset.schemeId = row.scheme_id;
  focus.dataset.schemeName = row.scheme_name;
  const scheme = h("th", { className: "batch-compare-scheme" }, [
    focus,
    h("span", { className: "hash", text: row.frozen_identity }),
  ]);
  tagCompareMetric(scheme, "scheme");
  const markOf = (metric: CompareTableMetric): BatchCompareExtremaMark | null => {
    if (!isBatchCompareSortableMetric(metric)) return null;
    return extrema[metric].get(row.scheme_id) ?? null;
  };
  const cells: HTMLElement[] = [scheme];
  for (const metric of COMPARE_TABLE_METRICS) {
    if (metric === "scheme") continue;
    cells.push(batchCompareCell(row[metric], metric, metric === "eclipse_verdict" ? null : markOf(metric)));
  }
  const tr = h("tr", focused ? { className: "batch-compare-row-focused" } : {}, cells);
  tr.dataset.schemeId = row.scheme_id;
  return tr;
}

function tagCompareMetric(cell: HTMLElement, metric: CompareTableMetric): void {
  cell.dataset.compareMetric = metric;
  cell.dataset.compareDimension = compareMetricDimension(metric);
}

function publishedNumSpan(shown: string): HTMLElement {
  return h("span", {
    className: shown === "missing" ? "num mark-gap" : "num",
    text: shown,
  });
}

function batchCompareCell(
  value: string,
  metric: CompareTableMetric,
  mark: BatchCompareExtremaMark | null,
): HTMLElement {
  const shown = publishedCell(value);
  const children: HTMLElement[] = [publishedNumSpan(shown)];
  const title = batchCompareExtremaTitle(mark);
  const label = batchCompareExtremaLabel(mark);
  if (shown !== "missing" && mark !== null && title.length > 0 && label.length > 0) {
    children.push(h("span", { className: "batch-compare-extrema", text: label }));
  }
  const cell = h("td", {}, children);
  tagCompareMetric(cell, metric);
  if (shown !== "missing" && mark !== null && title.length > 0) {
    cell.classList.add(mark === "min" ? "batch-compare-extrema-min" : "batch-compare-extrema-max");
    cell.setAttribute("title", title);
  }
  return cell;
}

function sweepPending(): HTMLElement {
  return deferredShell(
    "sweep-preview",
    "参数扫频预览（Go 预计算 · 方案 A）",
    "打开方案对照时读取 Go 预计算的方案 A 扫频 JSON。",
    "sweep-preview-status",
  );
}

function sweepFailed(message: string): HTMLElement {
  return failedShell("sweep-preview", "参数扫频预览（Go 预计算 · 方案 A）", message, "card-span-6");
}

/** 只呈现已经发表的方案 A 扫频 JSON。不排名，不涂通过或失败，缺值保持 missing。 */
function sweepLoaded(altitude: SweepReport, ltan: SweepReport): HTMLElement {
  let current = altitude;
  let selectedIndex: number | null = null;
  const tableHost = tableScroll("参数扫频表，可横向滚动");
  const chartHost = h("div", {
    className: "sweep-trend-host",
    attrs: {
      tabindex: "0",
      role: "group",
      "aria-label": "扫频趋势图。点击数据点，或用左右方向键、Home、End 选择已发表工况点。Escape 清除选中。",
    },
  });
  const honestyLine = h("p", { className: "card-note" });
  const note = h("p", { className: "card-note" });
  const rangeLine = h("p", { className: "card-note" });
  const baselineLine = h("p", { className: "hash" });
  const detail = h("p", {
    className: "sweep-preview-detail",
    attrs: { id: "sweep-preview-detail", "aria-live": "polite", "aria-atomic": "true" },
  });
  const status = liveStatus();
  const download = h("button", {
    text: "下载当前扫频 CSV",
    attrs: { type: "button", id: "sweep-download-csv", "aria-label": "下载当前扫频 CSV" },
  });
  const copyMarkdown = h("button", {
    text: "复制当前扫频 Markdown",
    attrs: { type: "button", id: "sweep-copy-markdown", "aria-label": "复制当前扫频 Markdown" },
  });
  const resetFocus = h("button", {
    text: "重置选中",
    attrs: { type: "button", id: "sweep-clear-focus", "aria-label": "重置当前扫频选中工况点" },
  });
  const altitudeButton = h("button", {
    text: "轨道高度 altitude_m",
    attrs: { type: "button", id: "sweep-param-altitude", "aria-pressed": "true" },
  });
  const ltanButton = h("button", {
    text: "升交点地方时 ltan_hours",
    attrs: { type: "button", id: "sweep-param-ltan", "aria-pressed": "false" },
  });
  const paintDetail = (): void => {
    detail.textContent = formatSweepPointDetail(current, selectedIndex);
  };
  const paintCharts = (): void => {
    chartHost.innerHTML = renderSweepTrendCharts(current, selectedIndex);
  };
  const paintTable = (focusRow: boolean): void => {
    tableHost.replaceChildren(sweepTable(current, selectedIndex, (index, focus) => {
      selectPoint(index, focus);
    }));
    syncSweepPointSelection(tableHost, selectedIndex, focusRow);
  };
  const selectPoint = (index: number | null, focusRow: boolean): void => {
    selectedIndex = index;
    paintCharts();
    paintTable(focusRow);
    paintDetail();
  };
  const show = (report: SweepReport): void => {
    current = report;
    selectedIndex = null;
    altitudeButton.setAttribute("aria-pressed", report.param === "altitude_m" ? "true" : "false");
    ltanButton.setAttribute("aria-pressed", report.param === "ltan_hours" ? "true" : "false");
    rangeLine.textContent = `扫频参数 ${report.param}，从 ${report.from} 到 ${report.to}，步长 ${report.step}，共 ${String(report.point_count)} 点。`;
    baselineLine.textContent = `基线冻结身份 ${report.baseline_frozen_identity}`;
    honestyLine.textContent = formatPublishedHonestyLine(report.honesty);
    note.textContent = report.honesty.note;
    paintCharts();
    paintTable(false);
    paintDetail();
    status.textContent = "";
    status.classList.remove("mark-gap");
  };
  const onNavKey = (event: KeyboardEvent, fromRow: boolean): void => {
    if (!isSweepPointNavKey(event.key)) return;
    if (event.key === "Escape" && selectedIndex === null) return;
    event.preventDefault();
    event.stopPropagation();
    selectedIndex = moveSweepPointSelection(selectedIndex, event.key, current.points.length);
    paintCharts();
    paintTable(fromRow || selectedIndex !== null);
    paintDetail();
    if (selectedIndex === null) chartHost.focus();
  };
  altitudeButton.addEventListener("click", () => {
    show(altitude);
  });
  ltanButton.addEventListener("click", () => {
    show(ltan);
  });
  resetFocus.addEventListener("click", () => {
    selectPoint(null, false);
  });
  chartHost.addEventListener("click", (event) => {
    const target = event.target instanceof Element ? event.target.closest("[data-sweep-index]") : null;
    if (!(target instanceof Element)) return;
    const index = Number(target.getAttribute("data-sweep-index"));
    if (!Number.isInteger(index)) return;
    selectPoint(index, false);
  });
  chartHost.addEventListener("keydown", (event) => {
    onNavKey(event, false);
  });
  tableHost.addEventListener("keydown", (event) => {
    onNavKey(event, true);
  });
  bindCopyButton(copyMarkdown, status, () => formatSweepFocusMarkdown(current), "已复制当前扫频 Markdown");
  bindDownload(download, status, () => sweepCsvFilename(current.param), () => formatSweepCsv(current), "text/csv");
  show(altitude);
  const details = h("details", { className: "card-fold sweep-preview-fold", attrs: { open: "open" } }, [
    h("summary", { text: "参数扫频预览（Go 预计算 · 方案 A）" }),
    h("p", {
      className: "card-note",
      text: "方案 A 沿轨道高度或升交点地方时 LTAN 的已发表日照分数、地影时长、发电、母线负载、功率裕度、地影结论和温度包络。数字来自 Go 的 sat sweep。浏览器不重算，不排名，也不把地影结论涂成通过或失败。缺值保持 missing。趋势图只映射已发表点位，missing 处折线断开。点击趋势图数据点或表格行，或用左右方向键、Home、End 选择已发表工况点；Escape 或重置选中恢复未选中。详情条只抄该点已发表原文，missing 显示为缺失。",
    }),
    h("div", {
      className: "sweep-toggle",
      attrs: { role: "group", "aria-label": "扫频参数" },
    }, [altitudeButton, ltanButton]),
    rangeLine,
    baselineLine,
    honestyLine,
    chartHost,
    detail,
    h("div", { className: "compare-brief" }, [
      h("div", { className: "compare-brief-actions" }, [copyMarkdown, download, resetFocus]),
      status,
    ]),
    tableHost,
    note,
  ]);
  const section = h("section", {
    className: "card card-span-6 reading sweep-preview",
    attrs: { id: "sweep-preview" },
  }, [
    h("h2", { text: "参数扫频预览（Go 预计算 · 方案 A）" }),
    details,
  ]);
  section.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || selectedIndex === null) return;
    if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLSelectElement) return;
    event.preventDefault();
    event.stopPropagation();
    selectPoint(null, false);
  });
  return section;
}

function sweepTable(
  report: SweepReport,
  selectedIndex: number | null,
  onSelect: (index: number, focusRow: boolean) => void,
): HTMLElement {
  const header = h("tr", {}, [
    h("th", { text: report.param }),
    ...SWEEP_TABLE_METRICS.map((metric) => h("th", { text: metric.label })),
  ]);
  return h("table", {
    className: "sweep-preview-table",
    attrs: { "aria-label": "参数扫频工况表" },
  }, [
    h("thead", {}, [header]),
    h("tbody", {}, report.points.map((point) => sweepTableRow(point, point.index, selectedIndex === point.index, onSelect))),
  ]);
}

function sweepTableRow(
  point: SweepPoint,
  index: number,
  selected: boolean,
  onSelect: (index: number, focusRow: boolean) => void,
): HTMLElement {
  const row = h("tr", {
    className: selected ? "sweep-preview-row-selected" : "",
    attrs: {
      tabindex: selected || index === 0 ? "0" : "-1",
      "aria-selected": selected ? "true" : "false",
      "data-sweep-index": String(index),
      "aria-label": `扫频工况点 ${publishedCell(point.param_value)}`,
    },
  }, [
    h("th", { className: "sweep-preview-param" }, [
      h("span", { className: "sweep-preview-value", text: publishedCell(point.param_value) }),
      h("span", { className: "hash", text: point.frozen_identity }),
    ]),
    ...SWEEP_TABLE_METRICS.map((metric) => sweepCell(String(point[metric.key]))),
  ]);
  row.addEventListener("click", () => {
    onSelect(index, true);
  });
  row.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onSelect(index, true);
    }
  });
  return row;
}

function syncSweepPointSelection(host: HTMLElement, selectedIndex: number | null, focusRow: boolean): void {
  const rows = [...host.querySelectorAll<HTMLElement>("tbody tr[data-sweep-index]")];
  for (const [index, row] of rows.entries()) {
    const selected = selectedIndex === index;
    row.tabIndex = selected || (selectedIndex === null && index === 0) ? 0 : -1;
    row.setAttribute("aria-selected", selected ? "true" : "false");
    row.classList.toggle("sweep-preview-row-selected", selected);
    if (selected && focusRow) row.focus();
  }
}

function sweepCell(value: string): HTMLElement {
  return h("td", {}, [publishedNumSpan(publishedCell(value))]);
}

function sweepGridPending(): HTMLElement {
  return deferredShell(
    "sweep-grid",
    "二维权衡矩阵（Go 预计算 · 方案 A）",
    "打开方案对照时读取 Go 预计算的方案 A 二维网格 JSON。",
    "sweep-grid-status",
  );
}

function sweepGridFailed(message: string): HTMLElement {
  return failedShell("sweep-grid", "二维权衡矩阵（Go 预计算 · 方案 A）", message, "card-span-6");
}

/** 只呈现已经发表的方案 A 二维网格 JSON。不排名，不涂通过或失败，缺值保持 missing。 */
function sweepGridLoaded(report: SweepGridReport): HTMLElement {
  let current: SweepGridMetricId = "illumination_sunlit_fraction";
  let selectedX = 0;
  let selectedY = 0;
  const tableHost = tableScroll("二维权衡矩阵，可横向滚动");
  const metricLine = h("p", { className: "card-note" });
  const detail = h("p", {
    className: "sweep-grid-detail",
    attrs: { id: "sweep-grid-detail", "aria-live": "polite", "aria-atomic": "true" },
  });
  const buttons = SWEEP_GRID_METRICS.map((metric) => h("button", {
    text: metric.label,
    attrs: {
      type: "button",
      id: `sweep-grid-metric-${metric.id}`,
      "aria-pressed": metric.id === current ? "true" : "false",
      "aria-label": `显示${metric.label}`,
    },
  }));
  const status = liveStatus();
  const copyMarkdown = h("button", {
    text: "复制当前指标 Markdown",
    attrs: { type: "button", id: "sweep-grid-copy-markdown", "aria-label": "复制当前指标 Markdown" },
  });
  const copy = h("button", {
    text: "复制 CSV",
    attrs: { type: "button", id: "sweep-grid-copy-csv", "aria-label": "复制二维权衡矩阵 CSV" },
  });
  const download = h("button", {
    text: "下载 CSV",
    attrs: { type: "button", id: "sweep-grid-download-csv", "aria-label": "下载二维权衡矩阵 CSV" },
  });
  const paintDetail = (): void => {
    detail.textContent = formatSweepGridCellDetail(report, selectedX, selectedY);
  };
  const show = (metric: SweepGridMetricId): void => {
    current = metric;
    for (const [index, button] of buttons.entries()) {
      const id = SWEEP_GRID_METRICS[index]?.id;
      button.setAttribute("aria-pressed", id === metric ? "true" : "false");
    }
    metricLine.textContent = `当前指标 ${sweepGridMetricLabel(metric)}（${metric}）。行是 ${report.y_param}，列是 ${report.x_param}。`;
    const restoreFocus = tableHost.contains(document.activeElement)
      && document.activeElement instanceof HTMLElement
      && document.activeElement.classList.contains("sweep-grid-cell");
    tableHost.replaceChildren(sweepGridTable(report, metric, selectedX, selectedY, (xIndex, yIndex, focusCell) => {
      selectedX = xIndex;
      selectedY = yIndex;
      paintDetail();
      syncSweepGridSelection(tableHost, selectedX, selectedY, focusCell);
    }));
    paintDetail();
    if (restoreFocus) syncSweepGridSelection(tableHost, selectedX, selectedY, true);
    status.textContent = "";
    status.classList.remove("mark-gap");
  };
  for (const [index, button] of buttons.entries()) {
    button.addEventListener("click", () => {
      const id = SWEEP_GRID_METRICS[index]?.id;
      if (id === undefined || !isSweepGridMetricId(id)) return;
      show(id);
    });
  }
  bindCopyButton(copyMarkdown, status, () => formatSweepGridMetricMarkdown(report, current), "已复制当前指标 Markdown");
  bindCopyButton(copy, status, () => formatSweepGridCsv(report), "已复制 CSV");
  bindDownload(download, status, SWEEP_GRID_CSV_FILENAME, () => formatSweepGridCsv(report), "text/csv");
  show(current);
  const details = h("details", { className: "card-fold sweep-grid-fold", attrs: { open: "open" } }, [
    h("summary", { text: "二维权衡矩阵（Go 预计算 · 方案 A）" }),
    h("p", {
      className: "card-note",
      text: "方案 A 在轨道高度 × 升交点地方时 LTAN 网格上的已发表日照分数、地影时长、功率裕度和本体/帆板温度包络低值。数字来自 Go 的 sat sweep-grid。浏览器不重算，不排名，也不把结论涂成通过或失败。缺值保持 missing。低饱和底色只表示当前指标已发表数值的相对层次。最小与最大只标当前指标的中立极值。点选或用方向键、Enter、Space 选中格子后，对应行首、列首与同行同列给出柔和十字引导，下方详情条列出该点已发表原文。可复制当前指标的 Markdown 表。",
    }),
    h("p", {
      className: "card-note",
      text: `X 轴 ${report.x_param} 从 ${report.x_min} 到 ${report.x_max}，${String(report.x_steps)} 步；Y 轴 ${report.y_param} 从 ${report.y_min} 到 ${report.y_max}，${String(report.y_steps)} 步；共 ${String(report.point_count)} 点。`,
    }),
    h("p", { className: "hash", text: `基线冻结身份 ${report.baseline_frozen_identity}` }),
    h("p", { className: "hash", text: `基础方案源 SHA-256 ${report.baseline_source_sha256}` }),
    h("p", {
      className: "card-note",
      text: `simulated · unverified · SAT-REQ-007: not_satisfied · Stage F: not_met · output_marking: ${report.honesty.output_marking} · scientific_status: ${report.honesty.scientific_status}`,
    }),
    h("div", {
      className: "sweep-grid-toggle",
      attrs: { role: "group", "aria-label": "二维权衡矩阵指标" },
    }, buttons),
    metricLine,
    h("div", { className: "compare-brief" }, [
      h("div", { className: "compare-brief-actions" }, [copyMarkdown, copy, download]),
      status,
    ]),
    tableHost,
    detail,
    h("p", { className: "card-note", text: report.honesty.note }),
  ]);
  return h("section", {
    className: "card card-span-6 reading sweep-grid",
    attrs: { id: "sweep-grid" },
  }, [
    h("h2", { text: "二维权衡矩阵（Go 预计算 · 方案 A）" }),
    details,
  ]);
}

function sweepGridTable(
  report: SweepGridReport,
  metric: SweepGridMetricId,
  selectedX: number,
  selectedY: number,
  onSelect: (xIndex: number, yIndex: number, focusCell: boolean) => void,
): HTMLElement {
  const matrix = buildSweepGridMatrix(report, metric);
  const header = h("tr", {}, [
    h("th", { text: `${matrix.yParam} \\ ${matrix.xParam}` }),
    ...matrix.xValues.map((value, xIndex) => {
      const th = h("th", {
        text: value,
        attrs: { "data-x-index": String(xIndex) },
      });
      if (sweepGridHeaderCrosshair("column", xIndex, selectedX, selectedY)) {
        th.classList.add("sweep-grid-cross-header");
      }
      return th;
    }),
  ]);
  return h("table", {
    className: "sweep-grid-table",
    attrs: { role: "grid", "aria-label": "二维权衡矩阵工况格" },
  }, [
    h("caption", { className: "sweep-grid-caption", text: `${sweepGridMetricLabel(metric)} · ${metric}` }),
    h("thead", {}, [header]),
    h("tbody", {}, matrix.yValues.map((yValue, yIndex) => {
      const axis = h("th", {
        className: "sweep-grid-axis",
        text: yValue,
        attrs: { "data-y-index": String(yIndex) },
      });
      if (sweepGridHeaderCrosshair("row", yIndex, selectedX, selectedY)) {
        axis.classList.add("sweep-grid-cross-header");
      }
      return h("tr", {}, [
        axis,
        ...(matrix.cells[yIndex] ?? []).map((value, xIndex) => sweepGridCell({
          value,
          intensity: matrix.intensities[yIndex]?.[xIndex] ?? null,
          equalFinite: matrix.equalFinite,
          extrema: matrix.extrema[yIndex]?.[xIndex] ?? null,
          selected: xIndex === selectedX && yIndex === selectedY,
          selectedX,
          selectedY,
          xIndex,
          yIndex,
          xValue: matrix.xValues[xIndex] ?? "missing",
          yValue,
          xSteps: matrix.xValues.length,
          ySteps: matrix.yValues.length,
          onSelect,
        })),
      ]);
    })),
  ]);
}

function sweepGridCell(input: {
  value: string;
  intensity: number | null;
  equalFinite: boolean;
  extrema: SweepGridExtremaMark | null;
  selected: boolean;
  selectedX: number;
  selectedY: number;
  xIndex: number;
  yIndex: number;
  xValue: string;
  yValue: string;
  xSteps: number;
  ySteps: number;
  onSelect: (xIndex: number, yIndex: number, focusCell: boolean) => void;
}): HTMLElement {
  const shown = publishedCell(input.value);
  const extremaText = sweepGridExtremaLabel(input.extrema);
  const children: Node[] = [publishedNumSpan(shown)];
  if (extremaText.length > 0) {
    children.push(h("span", { className: "sweep-grid-extrema", text: extremaText }));
  }
  const cell = h("td", {
    className: "sweep-grid-cell",
    attrs: {
      tabindex: input.selected ? "0" : "-1",
      role: "gridcell",
      "aria-selected": input.selected ? "true" : "false",
      "data-x-index": String(input.xIndex),
      "data-y-index": String(input.yIndex),
      "aria-label": sweepGridCellLabel(input.xValue, input.yValue, shown, extremaText),
    },
  }, children);
  if (shown !== "missing" && input.intensity !== null && Number.isFinite(input.intensity)) {
    if (input.equalFinite) {
      cell.classList.add("sweep-grid-heat-equal");
    } else {
      cell.classList.add("sweep-grid-heat");
      cell.style.setProperty("--sweep-grid-t", String(input.intensity));
    }
  }
  applySweepGridCrosshairClass(cell, input.xIndex, input.yIndex, input.selectedX, input.selectedY);
  cell.addEventListener("click", () => {
    input.onSelect(input.xIndex, input.yIndex, true);
  });
  cell.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      input.onSelect(input.xIndex, input.yIndex, true);
      return;
    }
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight" && event.key !== "ArrowUp" && event.key !== "ArrowDown") {
      return;
    }
    event.preventDefault();
    const next = moveSweepGridSelection(input.xIndex, input.yIndex, event.key, input.xSteps, input.ySteps);
    input.onSelect(next.xIndex, next.yIndex, true);
  });
  return cell;
}

function sweepGridCellLabel(xValue: string, yValue: string, shown: string, extremaText: string): string {
  const extrema = extremaText.length === 0 ? "" : `，${extremaText}`;
  return `轨道高度 ${xValue} m，升交点地方时 LTAN ${yValue} h，当前指标 ${shown}${extrema}`;
}

function applySweepGridCrosshairClass(
  cell: HTMLElement,
  xIndex: number,
  yIndex: number,
  selectedX: number,
  selectedY: number,
): void {
  cell.classList.remove("sweep-grid-cross-row", "sweep-grid-cross-col");
  const kind = sweepGridCrosshairKind(xIndex, yIndex, selectedX, selectedY);
  if (kind === "row") cell.classList.add("sweep-grid-cross-row");
  if (kind === "column") cell.classList.add("sweep-grid-cross-col");
}

function syncSweepGridSelection(host: HTMLElement, xIndex: number, yIndex: number, focusCell: boolean): void {
  for (const cell of host.querySelectorAll<HTMLElement>(".sweep-grid-cell")) {
    const selected = cell.dataset.xIndex === String(xIndex) && cell.dataset.yIndex === String(yIndex);
    cell.tabIndex = selected ? 0 : -1;
    cell.setAttribute("aria-selected", selected ? "true" : "false");
    applySweepGridCrosshairClass(
      cell,
      Number(cell.dataset.xIndex),
      Number(cell.dataset.yIndex),
      xIndex,
      yIndex,
    );
    if (selected && focusCell) cell.focus();
  }
  for (const header of host.querySelectorAll<HTMLElement>("thead th[data-x-index]")) {
    header.classList.toggle(
      "sweep-grid-cross-header",
      sweepGridHeaderCrosshair("column", Number(header.dataset.xIndex), xIndex, yIndex),
    );
  }
  for (const header of host.querySelectorAll<HTMLElement>("th.sweep-grid-axis[data-y-index]")) {
    header.classList.toggle(
      "sweep-grid-cross-header",
      sweepGridHeaderCrosshair("row", Number(header.dataset.yIndex), xIndex, yIndex),
    );
  }
}

function bindDownload(
  button: HTMLElement,
  status: HTMLElement,
  filename: string | (() => string),
  readBody: () => string,
  mediaType: "text/markdown" | "text/csv",
): void {
  button.addEventListener("click", () => {
    const name = typeof filename === "function" ? filename() : filename;
    downloadFixtureFile(name, readBody(), mediaType);
    status.textContent = `已下载 ${name}`;
    status.classList.remove("mark-gap");
  });
}

/** 只格式化已经加载的主对照。完整简报在点击时读取当前夹具状态。复制和下载都不调用 sat，也不重算。 */
function compareBriefBar(compare: ParsedCompare, readFullBrief: () => string): HTMLElement {
  const status = liveStatus();
  const copy = briefButton("复制 Markdown 简报", "compare-copy-brief", "复制 Markdown 简报");
  const download = briefButton("下载 .md 文件", "compare-download-brief", "下载方案对照 Markdown 文件");
  const printBrief = briefButton("打印简报", "compare-print-brief", "打印工程简报");
  const copyFull = briefButton("复制完整简报（Markdown）", "compare-copy-full-brief", "复制完整简报（Markdown）");
  const downloadFull = briefButton("下载完整简报（.md）", "compare-download-full-brief", "下载完整简报（.md）");
  printBrief.addEventListener("click", () => {
    if (typeof window !== "undefined" && typeof window.print === "function") {
      window.print();
    }
  });
  bindCopyButton(copy, status, () => formatCompareBrief(compare));
  bindDownload(download, status, COMPARE_BRIEF_FILENAME, () => formatCompareBrief(compare), "text/markdown");
  bindCopyButton(copyFull, status, readFullBrief);
  bindDownload(downloadFull, status, FULL_BRIEF_FILENAME, readFullBrief, "text/markdown");
  return h("div", { className: "compare-brief compare-brief-bar" }, [
    h("div", { className: "compare-brief-actions" }, [copy, download, printBrief, copyFull, downloadFull]),
    status,
  ]);
}

/** 只读命令行已经发表的两侧和差值。方向只看差值原文的正负，不重算。 */
function keyDeltaCard(compare: ParsedCompare): HTMLElement {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const sideA = schemeSideLabel(compare.differenceClass, "a");
  const sideB = schemeSideLabel(compare.differenceClass, "b");
  const differenceLabel = differenceColumnLabel(compare.differenceClass);
  return h("article", { className: "card key-deltas" }, [
    h("h2", { text: "关键差值" }),
    h("p", {
      className: "card-note",
      text: "日照分数、地影时长、发电、功率裕度和温度包络。数字是命令行原文。方向只读已发表差值的正负，不重算，也不把结论涂成通过或失败。",
    }),
    h(
      "div",
      { className: "key-delta-list" },
      COMPARE_BRIEF_KEY_NAMES.map((name) => keyDeltaRow(compare, name, unchanged, sideA, sideB, differenceLabel)),
    ),
  ]);
}

function keyDeltaRow(
  compare: ParsedCompare,
  name: string,
  unchanged: readonly string[],
  sideA: string,
  sideB: string,
  differenceLabel: string,
): HTMLElement {
  const label = quantityLabel(name);
  const status = metricCopyStatus();
  const copy = metricCopyControls(label, status, () => formatCompareMetricCopyFromParsed(compare, name));
  const row = findQuantity(compare, name);
  if (row === undefined) {
    return h("div", { className: "key-delta-row" }, [
      h("span", { className: "key-delta-name", text: label }),
      h("span", { className: "mark-gap", text: "缺失" }),
      copy,
    ]);
  }
  const shownA = displayCliNumber(row.schemeA.raw, row.schemeA.present);
  const shownB = displayCliNumber(row.schemeB.raw, row.schemeB.present);
  const shownDifference = differenceText(unchanged, name, row.difference);
  const cue = publishedScanDirection(compare.differenceClass, name, row.difference, unchanged);
  const line = h("div", { className: "key-delta-row" }, [
    h("span", { className: "key-delta-name", text: label }),
    keyDeltaValue(sideA, shownA, row.unit),
    keyDeltaValue(sideB, shownB, row.unit),
    keyDeltaValue(differenceLabel, shownDifference, row.unit),
    h("span", {
      className: cue === "缺失" ? "key-delta-cue mark-gap" : "key-delta-cue",
      text: cue,
    }),
    copy,
  ]);
  bindTradeInspect(line, READING_KICKER, readingInspectFacts({
    sideA,
    sideB,
    differenceLabel,
    schemeA: row.schemeA,
    schemeB: row.schemeB,
    difference: row.difference,
    unit: row.unit,
    shownA,
    shownB,
    shownDifference,
    ...quantityMeta(compare, name),
    ownerVisible: false,
  }));
  return line;
}

function keyDeltaValue(label: string, value: string, unit: string): HTMLElement {
  return h("span", { className: "key-delta-value" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: value.includes("缺失") ? "mark-gap" : undefined, text: scanValue(value, unit) }),
  ]);
}

/** 扫描行里，缺失和不变不跟单位。无量纲单位 1 不重复写在数字后面。 */
function scanValue(value: string, unit: string): string {
  if (value === "缺失" || value === "不变" || unit.length === 0 || unit === "1") return value;
  return `${value} ${unit}`;
}

function leadQuantityCard(title: string, compare: ParsedCompare, name: string): HTMLElement {
  const row = findQuantity(compare, name);
  const status = metricCopyStatus();
  return h("article", { className: "card lead-card" }, [
    leadCardHead(title, quantityLabel(name), compare, name, status),
    h("div", { className: "scan-block" }, leadLines(compare, name, row)),
  ]);
}

function leadEclipseCard(compare: ParsedCompare): HTMLElement {
  const row = findQuantity(compare, "eclipse_energy_margin_j");
  const status = metricCopyStatus();
  return h("article", { className: "card lead-card", attrs: { id: "eclipse-energy" } }, [
    h("div", { className: "lead-card-head" }, [
      h("h2", { text: "地影能量" }),
      metricCopyControls(quantityLabel("eclipse_energy_margin_j"), status, () => formatCompareMetricCopyFromParsed(compare, "eclipse_energy_margin_j")),
    ]),
    h("div", { className: "scan-block" }, leadLines(compare, "eclipse_energy_margin_j", row)),
    h("p", { className: "lead-side", text: `${schemeSideLabel(compare.differenceClass, "a")} ${verdictLabel(compare.eclipseVerdictA)}` }),
    h("p", { className: "lead-side", text: `${schemeSideLabel(compare.differenceClass, "b")} ${verdictLabel(compare.eclipseVerdictB)}` }),
    h("details", { className: "card-fold", attrs: { "data-fold": "eclipse-energy" } }, [
      h("summary", { text: "对照表" }),
      eclipseEnergyTable(compare),
    ]),
  ]);
}

function leadTemperatureCard(compare: ParsedCompare): HTMLElement {
  const rows = temperatureLedgerRows(compare.ledger);
  const body = rows.length === 0
    ? [h("p", { text: "命令行没有温度包络。" })]
    : rows.map((row) => temperatureLeadLine(compare, row));
  const children: Node[] = [h("h2", { text: "温度包络" }), h("div", { className: "scan-block" }, body)];
  if (rows.length > 0) {
    children.push(
      h("details", { className: "card-fold", attrs: { "data-fold": "temperature" } }, [
        h("summary", { text: "对照表" }),
        temperatureEnvelopeTable(compare),
      ]),
    );
  }
  return h("article", { className: "card lead-card", attrs: { id: "temperature" } }, children);
}

function leadCardHead(
  title: string,
  metricLabel: string,
  compare: ParsedCompare,
  name: string,
  status: HTMLElement,
): HTMLElement {
  return h("div", { className: "lead-card-head" }, [
    h("h2", { text: title }),
    metricCopyControls(metricLabel, status, () => formatCompareMetricCopyFromParsed(compare, name)),
  ]);
}

function leadLines(compare: ParsedCompare, name: string, row: ReturnType<typeof findQuantity>): HTMLElement[] {
  if (row === undefined) return [h("p", { className: "mark-gap", text: "缺失" })];
  const unit = row.unit;
  const shownA = displayCliNumber(row.schemeA.raw, row.schemeA.present);
  const shownB = displayCliNumber(row.schemeB.raw, row.schemeB.present);
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const shownDifference = differenceText(unchanged, name, row.difference);
  const cue = publishedScanDirection(compare.differenceClass, name, row.difference, unchanged);
  const lines = [
    leadLine(schemeSideLabel(compare.differenceClass, "a"), shownA, unit, false),
    leadLine(schemeSideLabel(compare.differenceClass, "b"), shownB, unit, false),
    leadLine(differenceColumnLabel(compare.differenceClass), shownDifference, unit, true),
    leadLine("方向", cue, "", false),
  ];
  const facts = readingInspectFacts({
    sideA: schemeSideLabel(compare.differenceClass, "a"),
    sideB: schemeSideLabel(compare.differenceClass, "b"),
    differenceLabel: differenceColumnLabel(compare.differenceClass),
    schemeA: row.schemeA,
    schemeB: row.schemeB,
    difference: row.difference,
    unit,
    shownA,
    shownB,
    shownDifference,
    ...quantityMeta(compare, name),
    ownerVisible: false,
  });
  for (const line of lines) bindTradeInspect(line, READING_KICKER, facts);
  return lines;
}

function temperatureLeadLine(
  compare: ParsedCompare,
  row: ReturnType<typeof temperatureLedgerRows>[number],
): HTMLElement {
  const unchanged = unchangedNames(compare.unchangedQuantities);
  const shownDifference = differenceText(unchanged, row.name, row.difference);
  const cue = publishedScanDirection(compare.differenceClass, row.name, row.difference, unchanged);
  const shownA = displayCliNumber(row.schemeA.raw, row.schemeA.present);
  const shownB = displayCliNumber(row.schemeB.raw, row.schemeB.present);
  const label = quantityLabel(row.name);
  const status = metricCopyStatus();
  const line = scanLine(
    label,
    `${scanValue(shownA, row.unit)} / ${scanValue(shownB, row.unit)} · ${differenceColumnLabel(compare.differenceClass)} ${scanValue(shownDifference, row.unit)} · ${cue}`,
  );
  line.append(metricCopyControls(label, status, () => formatCompareMetricCopyFromParsed(compare, row.name)));
  bindTradeInspect(line, READING_KICKER, readingInspectFacts({
    sideA: schemeSideLabel(compare.differenceClass, "a"),
    sideB: schemeSideLabel(compare.differenceClass, "b"),
    differenceLabel: differenceColumnLabel(compare.differenceClass),
    schemeA: row.schemeA,
    schemeB: row.schemeB,
    difference: row.difference,
    unit: row.unit,
    emitDifference: differenceText(unchangedNames(compare.unchangedQuantities), row.name, row.difference),
    role: row.role,
    sign: row.sign,
    owner: row.owner,
    ownerVisible: false,
  }));
  return line;
}

function metricCopyStatus(): HTMLElement {
  return liveStatus("compare-brief-status metric-copy-status");
}

function metricCopyControls(label: string, status: HTMLElement, readText: () => string): HTMLElement {
  return h("span", { className: "metric-copy-controls" }, [
    metricCopyButton(label, status, readText),
    status,
  ]);
}

function metricCopyButton(label: string, status: HTMLElement, readText: () => string): HTMLElement {
  const button = h("button", {
    className: "ghost metric-copy",
    text: "复制",
    attrs: { type: "button", "aria-label": `复制${label}` },
  });
  button.addEventListener("click", (event) => {
    event.stopPropagation();
    void copyText(readText()).then((result) => {
      if (typeof document !== "undefined") {
        for (const node of document.querySelectorAll(".metric-copy-status")) {
          if (node !== status) {
            node.textContent = "";
            node.classList.remove("mark-gap");
          }
        }
      }
      applyCopyStatus(status, result, `已复制${label}`);
    });
  });
  return button;
}

function quantityMeta(compare: ParsedCompare, name: string): { role?: string; sign?: string; owner?: string } {
  const ledger = compare.ledger.find((item) => item.name === name);
  if (ledger !== undefined) return { role: ledger.role, sign: ledger.sign, owner: ledger.owner };
  const energy = compare.eclipseEnergy.find((item) => item.name === name);
  if (energy !== undefined) return { role: energy.role, sign: energy.sign, owner: energy.owner };
  return {};
}

function leadLine(label: string, value: string, unit: string, primary: boolean): HTMLElement {
  const names: string[] = [];
  if (primary) names.push("lead-figure");
  if (value.includes("缺失")) names.push("mark-gap");
  return h("p", { className: "scan-line" }, [
    h("span", { className: "lead-side", text: label }),
    h("strong", { className: names.length > 0 ? names.join(" ") : undefined, text: scanValue(value, unit) }),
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
  bindTradeInspect(line, READING_KICKER, singleCellInspectFacts(label, cell, row.unit));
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
