import type { FullBriefFixtureState } from "./ui/full-brief.ts";
import type { ProvenanceSummary } from "./ui/provenance-summary.ts";
import { downloadFixtureFile } from "./download.ts";
import { h } from "./dom.ts";
import {
  currentNavHref,
  exportControlName,
  exportControlText,
  exportFile,
  exportViewFromHash,
} from "./export-view.ts";
import type { LoadedExportText } from "./export-view.ts";
import type { GltfMount } from "./gltf-mount.ts";
import type { AccessFirstResult } from "./load-fixture.ts";
import type { AccessDocument } from "./parse-access.ts";
import { renderAccessError, renderAccessSection, type AccessMount } from "./render-access.ts";
import {
  differenceIntro,
  GEOMETRY_AUTHORITY_NOTE,
  showsSimulatedBadge,
  VIEWPORT_LIGHT_NOTE,
} from "./labels.ts";
import { lazyImport } from "./lazy-export-bind.ts";
import { publicUrl } from "./load-fixture.ts";
import { caseKeyFromHash, factorKeyFromHash } from "./audit-keys.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import {
  createShortcutHelpTrigger,
  decideShortcutHelpAction,
  shortcutTargetFromEvent,
} from "./ui/shortcut-keys.ts";
import type { ShortcutHelp } from "./ui/shortcut-help.ts";
import { stateLine } from "./state-line.ts";
import { deferredShell, failedShell, setShellStatus } from "./render-shell.ts";
import type { CompareLeadMount } from "./render-compare.ts";
import { isTreeView, treeCrumbs, treeHash, treeParent, treeViewFromHash, type TreeView } from "./tree.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import type { BatchCompareReport, CaseFixture, FactorFixture, ProvenanceItem, ScreenFixture, SweepGridReport, SweepReport } from "./types.ts";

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
  ensureAuditViews: () => Promise<void>;
  auditViewsMounted: () => boolean;
  ensureAuditRecords: () => Promise<void>;
  auditRecordsMounted: () => boolean;
  ensureDetailViews: () => Promise<void>;
  detailViewsMounted: () => boolean;
  armAccess: () => void;
  fillAccess: (doc: AccessDocument, gltfUrl: string) => AccessMount | null;
  failAccess: (message: string) => void;
  armReference: () => void;
  fillReference: (text: string) => Promise<void>;
  failReference: (message: string) => Promise<void>;
  armLaunch: () => void;
  fillLaunch: (text: string) => Promise<void>;
  failLaunch: (message: string, retry?: () => void) => void;
  armCoverage: () => void;
  fillCoverage: (text: string) => Promise<void>;
  failCoverage: (message: string, retry?: () => void) => void;
  armNetwork: () => void;
  fillNetwork: (text: string) => Promise<void>;
  failNetwork: (message: string, retry?: () => void) => void;
  armISL: () => void;
  fillISL: (text: string) => Promise<void>;
  failISL: (message: string, retry?: () => void) => void;
  armValidation: () => void;
  fillValidation: (text: string) => Promise<void>;
  failValidation: (message: string, retry?: () => void) => void;
  armCompareLead: () => void;
  mountCompareLead: (module: CompareLeadModule) => void;
  failCompareLead: (message: string) => void;
  compareLeadMounted: () => boolean;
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
  geometryExportHost: HTMLElement;
  geometryExport: {
    scheme_a: {
      scheme: unknown;
      id: string;
      frozen_identity: string;
      source_sha256: string;
      gltf_path: string;
    };
    scheme_b: {
      scheme: unknown;
      id: string;
      frozen_identity: string;
      source_sha256: string;
      gltf_path: string;
    };
  };
  provenanceExportHost: HTMLElement;
  provenanceExport: {
    items: ProvenanceItem[];
    scheme_a: {
      id: string;
      frozen_identity: string;
      source_sha256: string;
    };
    scheme_b: {
      id: string;
      frozen_identity: string;
      source_sha256: string;
    };
    output_marking: string;
    scientific_status: string;
  };
  launchExportHost: () => HTMLElement | undefined;
  coverageExportHost: () => HTMLElement | undefined;
  islExportHost: () => HTMLElement | undefined;
  referenceEclipseExportHost: () => HTMLElement | undefined;
  validationExportHost: () => HTMLElement | undefined;
  conductanceNetworkExportHost: () => HTMLElement | undefined;
  subscribeTreeView: (listener: (view: TreeView) => void) => void;
}

export interface CompareLeadModule {
  mountCompareLead: typeof import("./render-compare.ts").mountCompareLead;
  renderBatchCompareLoaded: typeof import("./render-compare.ts").renderBatchCompareLoaded;
  renderBatchCompareFailed: typeof import("./render-compare.ts").renderBatchCompareFailed;
  renderSweepLoaded: typeof import("./render-compare.ts").renderSweepLoaded;
  renderSweepFailed: typeof import("./render-compare.ts").renderSweepFailed;
  renderSweepGridLoaded: typeof import("./render-compare.ts").renderSweepGridLoaded;
  renderSweepGridFailed: typeof import("./render-compare.ts").renderSweepGridFailed;
}

export const COMPARE_LEAD_LOADING_TEXT = "正在加载方案对照…";
export const COMPARE_LEAD_FAILED_TEXT =
  "方案对照没有载入。已保留只改一项、工况与冻结方案可供查阅。";
export const COMPARE_LEAD_PENDING_TEXT =
  "打开方案对照时读取已发表对照、参数差异与扫频。浏览器不求解。";

export const SECONDARY_AUDIT_LOADING_TEXT = "正在加载次级审计视图…";
export const SECONDARY_AUDIT_FAILED_TEXT =
  "次级审计视图没有载入。这里不编造数字，也不写出替代内容。可重试。";

export const AUDIT_VIEWS_LOADING_TEXT = "正在加载工况与只改一项…";
export const AUDIT_VIEWS_FAILED_TEXT =
  "工况与只改一项没有载入。这里不编造数字，也不写出替代内容。可重试。";

export const AUDIT_RECORDS_LOADING_TEXT = "正在加载账本与记录…";
export const AUDIT_RECORDS_FAILED_TEXT =
  "账本与记录没有载入。这里不编造数字，也不写出替代内容。可重试。";

export const DETAIL_VIEWS_LOADING_TEXT = "正在加载非首屏视图…";
export const DETAIL_VIEWS_FAILED_TEXT =
  "非首屏视图没有载入。这里不编造数字，也不写出替代内容。可重试。";
export const DETAIL_VIEWS_PENDING_TEXT =
  "打开这一节时读取已发表的方案几何、来源、证据、冻结方案或账本记录。浏览器不求解。";

const loadSecondaryAudit = lazyImport(() => import("./render-secondary.ts"));
const loadAuditViews = lazyImport(() => import("./render-audit-views.ts"));
const loadRenderAudit = lazyImport(() => import("./render-audit.ts"));
const loadDetailViews = lazyImport(() => import("./render-detail-views.ts"));
const loadPartition = lazyImport(() => import("./partition.ts"));
const loadProvenanceSummary = lazyImport(() => import("./ui/provenance-summary.ts"));
const loadShortcutHelp = lazyImport(() => import("./ui/shortcut-help.ts"));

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
  }, [
    h("summary", { text: "冻结基线与已加载夹具" }),
  ]);

  const shortcutTrigger = createShortcutHelpTrigger();
  let shortcuts: ShortcutHelp = {
    trigger: shortcutTrigger,
    isOpen: () => false,
    open: () => undefined,
    close: () => undefined,
  };
  let pendingShortcutOpen = false;
  const shortcutsReady = loadShortcutHelp()
    .then((mod) => {
      shortcuts = mod.mountShortcutHelp(shortcutTrigger);
      shortcutTrigger.removeEventListener("click", onEarlyShortcutClick);
      document.removeEventListener("keydown", onEarlyShortcutKey, true);
      if (pendingShortcutOpen) {
        pendingShortcutOpen = false;
        shortcuts.open();
      }
      return shortcuts;
    })
    .catch(() => shortcuts);
  const onEarlyShortcutClick = (): void => {
    pendingShortcutOpen = true;
    void shortcutsReady;
  };
  const onEarlyShortcutKey = (event: KeyboardEvent): void => {
    const action = decideShortcutHelpAction({
      event: {
        key: event.key,
        code: event.code,
        shiftKey: event.shiftKey,
        ctrlKey: event.ctrlKey,
        metaKey: event.metaKey,
        altKey: event.altKey,
      },
      target: shortcutTargetFromEvent(event),
      dialogOpen: false,
    });
    if (action !== "toggle") return;
    event.preventDefault();
    pendingShortcutOpen = true;
    void shortcutsReady;
  };
  shortcutTrigger.addEventListener("click", onEarlyShortcutClick);
  document.addEventListener("keydown", onEarlyShortcutKey, true);
  const header = h("header", { className: "top" }, [
    h("div", { className: "brand" }, [
      h("span", { className: "brand-mark", text: "SL", attrs: { "aria-hidden": "true" } }),
      h("div", {}, [h("strong", { text: "数字卫星" }), h("small", { text: "SATELLITE LAB" })]),
    ]),
    h("div", { className: "project" }, [
      h("h1", { text: `${compare.schemeA.id} / ${compare.schemeB.id}` }),
      h("small", { text: "已发表对照" }),
    ]),
    h("div", { className: "top-actions" }, [...badges, disclosure, provenanceNote, exportButton, exportStatus, shortcutTrigger, theme]),
  ]);

  let schemes = detailPlaceholder("schemes", "冻结方案", DETAIL_VIEWS_PENDING_TEXT, "card-span-6");
  let caseNav: HTMLElement | undefined;
  let factorNav: HTMLElement | undefined;
  let workspace = detailPlaceholder("workspace", "工作区", DETAIL_VIEWS_PENDING_TEXT, "card-span-6");
  let modelCard = detailPlaceholder("model", "模型层级", DETAIL_VIEWS_PENDING_TEXT, "card-span-3");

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
    if (treeViewNeedsDetailViews(treeViewFromHash(hash))) void ensureDetailViews().catch(() => undefined);
  };
  let applyTree = (_hash: string, _animate: boolean): void => undefined;
  window.addEventListener("hashchange", () => {
    exportStatus.textContent = "";
    applyTree(location.hash, true);
    syncExport(location.hash);
    openFold(location.hash);
  });

  let geometry = detailPlaceholder("geometry", "方案几何", DETAIL_VIEWS_PENDING_TEXT, "card-span-6");
  let evidenceSection = detailPlaceholder("evidence", "证据", DETAIL_VIEWS_PENDING_TEXT, "card-span-3");
  let provenanceSection = detailPlaceholder("provenance", "来源", DETAIL_VIEWS_PENDING_TEXT, "card-span-3");
  let geometryExportHost: HTMLElement = h("div", { className: "geometry-export-host", attrs: { id: "geometry-export" } });
  let provenanceExportHost: HTMLElement = h("div", { className: "provenance-export-host", attrs: { id: "provenance-export" } });
  let gltfMounts: GltfMount[] = [];
  const provenanceExportItems: ProvenanceItem[] = [];
  let detailViewsReady = false;
  let detailViewsJob: Promise<void> | undefined;

  let accessPlayback: { mount: AccessMount; doc: AccessDocument } | null = null;
  let accessNode: HTMLElement;
  if (access.ok) {
    const built = renderAccessSection(
      access.doc,
      publicUrl(`fixtures/${access.doc.scheme_id}.gltf`),
      JSON.parse(access.text) as unknown,
    );
    accessNode = built.section;
    accessPlayback = { mount: built.mount, doc: access.doc };
  } else {
    accessNode = renderAccessError(access.message);
  }
  let referenceNode = deferredShell("reference-eclipse", "地影参考", "打开这一节时读取已发表的地影参考原文。", "reference-status");
  let factorsNode = auditViewsPlaceholder("factors", "只改一项", "打开对照层时读取已发表的单因素原文。", "pending");
  let casesNode = auditViewsPlaceholder("cases", "工况", "打开对照层时读取已发表的命名工况原文。", "pending");
  let factorsFill: ((key: FactorKey, fixture: FactorFixture) => void) | undefined;
  let factorsFail: ((key: FactorKey, message: string) => void) | undefined;
  let casesFill: ((key: CaseKey, fixture: CaseFixture) => void) | undefined;
  let casesFail: ((key: CaseKey, message: string) => void) | undefined;
  let auditViewsReady = false;
  let auditViewsJob: Promise<void> | undefined;
  const pendingFactorFills: Array<{ key: FactorKey; fixture: FactorFixture }> = [];
  const pendingFactorFails: Array<{ key: FactorKey; message: string }> = [];
  const pendingCaseFills: Array<{ key: CaseKey; fixture: CaseFixture }> = [];
  const pendingCaseFails: Array<{ key: CaseKey; message: string }> = [];
  let ledgerNode = recordsPlaceholder("ledger", "瓦特账本", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6");
  let unchangedNode = recordsPlaceholder("unchanged", "不变的量", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6");
  let domainsNode = recordsPlaceholder("domains", "适用域", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6");
  let refinementNode = recordsPlaceholder("refinement", "一轨采样与时间细化", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6");
  let otherValueNode = recordsPlaceholder("value-other", "对照量", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-3");
  let auxiliaryNode = recordsPlaceholder("value-auxiliary", "辅助输出", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-3");
  let auditRecordsReady = false;
  let auditRecordsJob: Promise<void> | undefined;
  let auditRecordsGeneration = 0;
  let notesCard = detailPlaceholder("notes", "命令行注释", DETAIL_VIEWS_PENDING_TEXT, "card-span-6");
  let imagingTrades = imagingPlaceholder(DETAIL_VIEWS_PENDING_TEXT, "pending");

  const footer = h("footer", { className: "footer" }, [
    h("span", { text: "数值来自 Go 命令行夹具。浏览器不求解。" }),
    h("span", { text: "SI · 第一切片 · prototype/ 仍是交互原型" }),
  ]);

  let compareLeadNode = compareLeadPlaceholder(COMPARE_LEAD_PENDING_TEXT, "pending");
  let compareLeadReady = false;
  let compareLeadModule: CompareLeadModule | undefined;
  let batchCompareNode: HTMLElement | null = null;
  let sweepNode: HTMLElement | null = null;
  let sweepGridNode: HTMLElement | null = null;
  let batchCompareBrief: FullBriefFixtureState<BatchCompareReport> = { status: "pending" };
  let sweepAltitudeBrief: FullBriefFixtureState<SweepReport> = { status: "pending" };
  let sweepLtanBrief: FullBriefFixtureState<SweepReport> = { status: "pending" };
  let sweepGridBrief: FullBriefFixtureState<SweepGridReport> = { status: "pending" };
  let batchCompareArmed = false;
  let sweepArmed = false;
  let sweepGridArmed = false;
  const readBriefState = () => ({
    batchCompare: batchCompareBrief,
    sweepAltitude: sweepAltitudeBrief,
    sweepLtan: sweepLtanBrief,
  });
  const replaceCompareLead = (next: HTMLElement): void => {
    const index = views.compare.indexOf(compareLeadNode);
    compareLeadNode.replaceWith(next);
    compareLeadNode = next;
    if (index >= 0) views.compare[index] = next;
  };
  const replaceLeadChild = (current: HTMLElement | null, built: HTMLElement): HTMLElement => {
    if (current !== null) current.replaceWith(built);
    return built;
  };
  const applyMountedCompareFills = (): void => {
    if (!compareLeadReady || compareLeadModule === undefined) return;
    if (batchCompareNode !== null) {
      if (batchCompareBrief.status === "loaded") {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareLoaded(batchCompareBrief.value));
      } else if (batchCompareBrief.status === "failed") {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareFailed(batchCompareBrief.reason));
      } else if (batchCompareArmed) {
        setShellStatus(batchCompareNode, "batch-compare-status", "正在读取多方案权衡汇总…");
      }
    }
    if (sweepNode !== null) {
      if (sweepAltitudeBrief.status === "loaded" && sweepLtanBrief.status === "loaded") {
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepLoaded(sweepAltitudeBrief.value, sweepLtanBrief.value));
      } else if (sweepAltitudeBrief.status === "failed" || sweepLtanBrief.status === "failed") {
        const reason = sweepAltitudeBrief.status === "failed" ? sweepAltitudeBrief.reason : sweepLtanBrief.status === "failed" ? sweepLtanBrief.reason : "无法读取参数扫频预览";
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepFailed(reason));
      } else if (sweepArmed) {
        setShellStatus(sweepNode, "sweep-preview-status", "正在读取参数扫频预览…");
      }
    }
    if (sweepGridNode !== null) {
      if (sweepGridBrief.status === "loaded") {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridLoaded(sweepGridBrief.value));
      } else if (sweepGridBrief.status === "failed") {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridFailed(sweepGridBrief.reason));
      } else if (sweepGridArmed) {
        setShellStatus(sweepGridNode, "sweep-grid-status", "正在读取二维权衡矩阵…");
      }
    }
  };
  let provenanceSummaryMod: Awaited<ReturnType<typeof loadProvenanceSummary>> | undefined;
  const syncProvenanceSummary = (): void => {
    if (provenanceSummaryMod === undefined) return;
    paintProvenanceSummary(provenanceNote, provenanceSummaryMod.buildProvenanceSummary({
      schemeAId: compare.schemeA.id,
      schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
      schemeBId: compare.schemeB.id,
      schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
      authorizedFactorCount: provenanceSummaryMod.AUTHORIZED_FACTOR_COUNT,
      compare: { status: "loaded" },
      batchCompare: briefLoad(batchCompareBrief),
      sweepAltitude: briefLoad(sweepAltitudeBrief),
      sweepLtan: briefLoad(sweepLtanBrief),
      sweepGrid: briefLoad(sweepGridBrief),
    }), provenanceSummaryMod.fixtureStatusText);
  };
  void loadProvenanceSummary()
    .then((mod) => {
      provenanceSummaryMod = mod;
      syncProvenanceSummary();
    })
    .catch(() => undefined);
  const fillWorkspaceNav = (): void => {
    if (caseNav === undefined || factorNav === undefined) return;
    const caseHost = caseNav;
    const factorHost = factorNav;
    void loadPartition()
      .then((mod) => {
        caseHost.replaceChildren(...mod.CASE_VIEWS.map((view) => anchor(view.label, `#${mod.casePanelId(view.key)}`)));
        factorHost.replaceChildren(
          ...mod.FACTOR_GROUPS.map((group) =>
            h("div", { className: "factor-nav-group" }, [
              h("p", { className: "factor-nav-label", text: group.label }),
              ...group.keys.map((key) => {
                const view = mod.factorView(key);
                return anchor(view.label, `#${mod.factorPanelId(view.key)}`);
              }),
            ]),
          ),
        );
        syncExport(location.hash);
      })
      .catch(() => undefined);
  };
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
    imaging: [imagingTrades, coverageDoor],
    playback: [accessNode],
    compare: [compareLeadNode, factorsNode, casesNode, schemes, launchDoor, islDoor, networkDoor, recordsDoor],
    launch: [launchNode],
    coverage: [coverageNode],
    "conductance-network": [networkNode],
    isl: [islNode],
    validation: [validationNode],
    records: [ledgerNode, referenceNode, unchangedNode, domainsNode, refinementNode, otherValueNode, auxiliaryNode, notesCard, modelCard, workspace],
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

  const replaceCompareChild = (current: HTMLElement, next: HTMLElement): void => {
    const index = views.compare.indexOf(current);
    current.replaceWith(next);
    if (index >= 0) views.compare[index] = next;
  };

  const applyPendingAuditFills = (): void => {
    if (factorsFill !== undefined) {
      for (const item of pendingFactorFills.splice(0)) factorsFill(item.key, item.fixture);
      if (factorsFail !== undefined) {
        for (const item of pendingFactorFails.splice(0)) factorsFail(item.key, item.message);
      }
    }
    if (casesFill !== undefined) {
      for (const item of pendingCaseFills.splice(0)) casesFill(item.key, item.fixture);
      if (casesFail !== undefined) {
        for (const item of pendingCaseFails.splice(0)) casesFail(item.key, item.message);
      }
    }
  };

  const revealAuditHash = (): void => {
    const factor = factorKeyFromHash(location.hash);
    const analysisCase = caseKeyFromHash(location.hash);
    if (factor === undefined && analysisCase === undefined) return;
    const requested = location.hash;
    void loadRenderAudit()
      .then((mod) => {
        if (location.hash !== requested) return;
        if (factor !== undefined) mod.revealFactorControl(factor);
        else if (analysisCase !== undefined) mod.revealCaseControl(analysisCase);
      })
      .catch(() => undefined);
  };

  const failAuditViews = (): void => {
    const retry = (): void => {
      auditViewsJob = undefined;
      void ensureAuditViews();
    };
    const nextFactors = failedShell("factors", "只改一项", AUDIT_VIEWS_FAILED_TEXT, "card-span-6", retry);
    const nextCases = failedShell("cases", "工况", AUDIT_VIEWS_FAILED_TEXT, "card-span-6", retry);
    replaceCompareChild(factorsNode, nextFactors);
    replaceCompareChild(casesNode, nextCases);
    factorsNode = nextFactors;
    casesNode = nextCases;
  };

  const ensureAuditViews = (): Promise<void> => {
    if (auditViewsReady) return Promise.resolve();
    if (auditViewsJob !== undefined) return auditViewsJob;
    factorsNode = replaceAuditPlaceholder(factorsNode, "factors", "只改一项", AUDIT_VIEWS_LOADING_TEXT, replaceCompareChild);
    casesNode = replaceAuditPlaceholder(casesNode, "cases", "工况", AUDIT_VIEWS_LOADING_TEXT, replaceCompareChild);
    auditViewsJob = loadAuditViews()
      .then((mod) => {
        const factors = mod.factorSection((key) => {
          request.factor(key);
        });
        const cases = mod.caseSection((key) => {
          request.case(key);
        });
        replaceCompareChild(factorsNode, factors.section);
        replaceCompareChild(casesNode, cases.section);
        factorsNode = factors.section;
        casesNode = cases.section;
        factorsFill = factors.fill;
        factorsFail = factors.fail;
        casesFill = cases.fill;
        casesFail = cases.fail;
        auditViewsReady = true;
        applyPendingAuditFills();
        revealAuditHash();
      })
      .catch(() => {
        auditViewsJob = undefined;
        failAuditViews();
      });
    return auditViewsJob;
  };

  const replaceRecordsChild = (current: HTMLElement, next: HTMLElement): void => {
    const index = views.records.indexOf(current);
    current.replaceWith(next);
    if (index >= 0) views.records[index] = next;
  };

  const failAuditRecords = (): void => {
    const retry = (): void => {
      auditRecordsJob = undefined;
      void ensureAuditRecords();
    };
    const nextLedger = failedShell("ledger", "瓦特账本", AUDIT_RECORDS_FAILED_TEXT, "card-span-6", retry);
    const nextUnchanged = failedShell("unchanged", "不变的量", AUDIT_RECORDS_FAILED_TEXT, "card-span-6", retry);
    const nextDomains = failedShell("domains", "适用域", AUDIT_RECORDS_FAILED_TEXT, "card-span-6", retry);
    const nextRefinement = failedShell("refinement", "一轨采样与时间细化", AUDIT_RECORDS_FAILED_TEXT, "card-span-6", retry);
    const nextOther = failedShell("value-other", "对照量", AUDIT_RECORDS_FAILED_TEXT, "card-span-3", retry);
    const nextAuxiliary = failedShell("value-auxiliary", "辅助输出", AUDIT_RECORDS_FAILED_TEXT, "card-span-3", retry);
    replaceRecordsChild(ledgerNode, nextLedger);
    replaceRecordsChild(unchangedNode, nextUnchanged);
    replaceRecordsChild(domainsNode, nextDomains);
    replaceRecordsChild(refinementNode, nextRefinement);
    replaceRecordsChild(otherValueNode, nextOther);
    replaceRecordsChild(auxiliaryNode, nextAuxiliary);
    ledgerNode = nextLedger;
    unchangedNode = nextUnchanged;
    domainsNode = nextDomains;
    refinementNode = nextRefinement;
    otherValueNode = nextOther;
    auxiliaryNode = nextAuxiliary;
  };

  const ensureAuditRecords = (): Promise<void> => {
    if (auditRecordsReady) return Promise.resolve();
    if (auditRecordsJob !== undefined) return auditRecordsJob;
    const generation = ++auditRecordsGeneration;
    ledgerNode = replaceRecordsPlaceholder(ledgerNode, "ledger", "瓦特账本", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    unchangedNode = replaceRecordsPlaceholder(unchangedNode, "unchanged", "不变的量", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    domainsNode = replaceRecordsPlaceholder(domainsNode, "domains", "适用域", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    refinementNode = replaceRecordsPlaceholder(refinementNode, "refinement", "一轨采样与时间细化", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    otherValueNode = replaceRecordsPlaceholder(otherValueNode, "value-other", "对照量", AUDIT_RECORDS_LOADING_TEXT, "card-span-3", replaceRecordsChild);
    auxiliaryNode = replaceRecordsPlaceholder(auxiliaryNode, "value-auxiliary", "辅助输出", AUDIT_RECORDS_LOADING_TEXT, "card-span-3", replaceRecordsChild);
    auditRecordsJob = Promise.all([loadRenderAudit(), loadPartition()])
      .then(([mod, partition]) => {
        if (generation !== auditRecordsGeneration) return;
        const nextLedger = mod.ledgerCard(compare);
        const supporting = mod.supportingCards(compare);
        const nextUnchanged = supporting[0];
        const nextDomains = supporting[1];
        const nextRefinement = supporting[2];
        if (nextUnchanged === undefined || nextDomains === undefined || nextRefinement === undefined) {
          throw new Error(AUDIT_RECORDS_FAILED_TEXT);
        }
        const nextOther = h("section", { className: "card card-span-3" }, [
          mod.quantitySheet(
            "对照量",
            "命令行 value 段里除温度包络以外的行。温度在温度包络卡片。列入 unchanged_quantities 的差值写成不变。标记列是命令行原文。",
            partition.otherValueRows(compare.rows),
            compare,
            "h2",
          ),
        ]);
        const nextAuxiliary = h("section", { className: "card card-span-3" }, [
          mod.quantitySheet(
            "辅助输出",
            "命令行 auxiliary 段。差值仍是方案 B 减方案 A。辅助输出不加入账本合计。列入 unchanged_quantities 的差值写成不变。",
            compare.auxiliary,
            compare,
            "h2",
          ),
        ]);
        replaceRecordsChild(ledgerNode, nextLedger);
        replaceRecordsChild(unchangedNode, nextUnchanged);
        replaceRecordsChild(domainsNode, nextDomains);
        replaceRecordsChild(refinementNode, nextRefinement);
        replaceRecordsChild(otherValueNode, nextOther);
        replaceRecordsChild(auxiliaryNode, nextAuxiliary);
        ledgerNode = nextLedger;
        unchangedNode = nextUnchanged;
        domainsNode = nextDomains;
        refinementNode = nextRefinement;
        otherValueNode = nextOther;
        auxiliaryNode = nextAuxiliary;
        auditRecordsReady = true;
      })
      .catch(() => {
        if (generation !== auditRecordsGeneration) return;
        auditRecordsJob = undefined;
        failAuditRecords();
      });
    return auditRecordsJob;
  };

  const replaceViewChild = (view: TreeView, current: HTMLElement, next: HTMLElement): void => {
    const index = views[view].indexOf(current);
    current.replaceWith(next);
    if (index >= 0) views[view][index] = next;
  };

  const markDetailPlaceholders = (message: string, kind: "loading" | "error"): void => {
    const retry = kind === "error"
      ? (): void => {
          detailViewsJob = undefined;
          void ensureDetailViews().catch(() => undefined);
        }
      : undefined;
    const next = (id: string, title: string, span: "card-span-3" | "card-span-6"): HTMLElement =>
      kind === "error"
        ? failedShell(id, title, message, span, retry)
        : detailPlaceholder(id, title, message, span, "loading");
    const nextSchemes = next("schemes", "冻结方案", "card-span-6");
    const nextWorkspace = next("workspace", "工作区", "card-span-6");
    const nextModel = next("model", "模型层级", "card-span-3");
    const nextNotes = next("notes", "命令行注释", "card-span-6");
    const nextGeometry = next("geometry", "方案几何", "card-span-6");
    const nextEvidence = next("evidence", "证据", "card-span-3");
    const nextProvenance = next("provenance", "来源", "card-span-3");
    const nextImaging = imagingPlaceholder(message, kind, retry);
    replaceViewChild("compare", schemes, nextSchemes);
    replaceViewChild("records", workspace, nextWorkspace);
    replaceViewChild("records", modelCard, nextModel);
    replaceViewChild("records", notesCard, nextNotes);
    replaceViewChild("geometry", geometry, nextGeometry);
    replaceViewChild("basis", evidenceSection, nextEvidence);
    replaceViewChild("basis", provenanceSection, nextProvenance);
    replaceViewChild("imaging", imagingTrades, nextImaging);
    schemes = nextSchemes;
    workspace = nextWorkspace;
    modelCard = nextModel;
    notesCard = nextNotes;
    geometry = nextGeometry;
    evidenceSection = nextEvidence;
    provenanceSection = nextProvenance;
    imagingTrades = nextImaging;
  };

  const ensureDetailViews = (): Promise<void> => {
    if (detailViewsReady) return Promise.resolve();
    if (detailViewsJob !== undefined) return detailViewsJob;
    markDetailPlaceholders(DETAIL_VIEWS_LOADING_TEXT, "loading");
    detailViewsJob = loadDetailViews()
      .then((mod) => {
        const built = mod.buildDetailViews(fixture, compare);
        const nextImaging = mod.buildImagingTrades(access);
        replaceViewChild("compare", schemes, built.schemes);
        replaceViewChild("records", workspace, built.workspace);
        replaceViewChild("records", modelCard, built.modelCard);
        replaceViewChild("records", notesCard, built.notesCard);
        replaceViewChild("geometry", geometry, built.geometry);
        replaceViewChild("basis", evidenceSection, built.evidenceSection);
        replaceViewChild("basis", provenanceSection, built.provenanceSection);
        replaceViewChild("imaging", imagingTrades, nextImaging);
        schemes = built.schemes;
        workspace = built.workspace;
        modelCard = built.modelCard;
        notesCard = built.notesCard;
        geometry = built.geometry;
        evidenceSection = built.evidenceSection;
        provenanceSection = built.provenanceSection;
        imagingTrades = nextImaging;
        geometryExportHost = built.geometryExportHost;
        provenanceExportHost = built.provenanceExportHost;
        gltfMounts = [built.mountA, built.mountB];
        provenanceExportItems.splice(0, provenanceExportItems.length, ...built.provenance);
        caseNav = built.caseNav;
        factorNav = built.factorNav;
        detailViewsReady = true;
        fillWorkspaceNav();
        openFold(location.hash);
        syncExport(location.hash);
      })
      .catch((error: unknown) => {
        detailViewsJob = undefined;
        markDetailPlaceholders(DETAIL_VIEWS_FAILED_TEXT, "error");
        throw error instanceof Error ? error : new Error(DETAIL_VIEWS_FAILED_TEXT);
      });
    return detailViewsJob;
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
  if (treeViewFromHash(location.hash) === "compare") void ensureAuditViews();
  if (treeViewFromHash(location.hash) === "records") void ensureAuditRecords();
  if (treeViewNeedsDetailViews(treeViewFromHash(location.hash))) void ensureDetailViews().catch(() => undefined);

  return {
    get gltf() {
      return gltfMounts;
    },
    get geometryExportHost() {
      return geometryExportHost;
    },
    geometryExport: {
      scheme_a: {
        scheme: fixture.scheme_a,
        id: compare.schemeA.id,
        frozen_identity: compare.schemeA.frozenIdentity,
        source_sha256: compare.schemeA.sourceSha256,
        gltf_path: fixture.gltf.scheme_a,
      },
      scheme_b: {
        scheme: fixture.scheme_b,
        id: compare.schemeB.id,
        frozen_identity: compare.schemeB.frozenIdentity,
        source_sha256: compare.schemeB.sourceSha256,
        gltf_path: fixture.gltf.scheme_b,
      },
    },
    get provenanceExportHost() {
      return provenanceExportHost;
    },
    provenanceExport: {
      items: provenanceExportItems,
      scheme_a: {
        id: compare.schemeA.id,
        frozen_identity: compare.schemeA.frozenIdentity,
        source_sha256: compare.schemeA.sourceSha256,
      },
      scheme_b: {
        id: compare.schemeB.id,
        frozen_identity: compare.schemeB.frozenIdentity,
        source_sha256: compare.schemeB.sourceSha256,
      },
      output_marking: compare.outputMarking,
      scientific_status: compare.scientificStatus,
    },
    launchExportHost: () => {
      const host = launchNode.querySelector("#launch-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    coverageExportHost: () => {
      const host = coverageNode.querySelector("#coverage-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    islExportHost: () => {
      const host = islNode.querySelector("#isl-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    referenceEclipseExportHost: () => {
      const host = referenceNode.querySelector("#reference-eclipse-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    validationExportHost: () => {
      const host = validationNode.querySelector("#validation-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    conductanceNetworkExportHost: () => {
      const host = networkNode.querySelector("#conductance-network-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    loaded,
    syncExport: () => {
      syncExport(location.hash);
    },
    fillFactor: (key, fixture) => {
      if (factorsFill !== undefined) factorsFill(key, fixture);
      else pendingFactorFills.push({ key, fixture });
    },
    failFactor: (key, message) => {
      if (factorsFail !== undefined) factorsFail(key, message);
      else pendingFactorFails.push({ key, message });
    },
    fillCase: (key, fixture) => {
      if (casesFill !== undefined) casesFill(key, fixture);
      else pendingCaseFills.push({ key, fixture });
    },
    failCase: (key, message) => {
      if (casesFail !== undefined) casesFail(key, message);
      else pendingCaseFails.push({ key, message });
    },
    ensureAuditViews,
    auditViewsMounted: () => auditViewsReady,
    ensureAuditRecords,
    auditRecordsMounted: () => auditRecordsReady,
    ensureDetailViews,
    detailViewsMounted: () => detailViewsReady,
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
    fillReference: async (text) => {
      let detail: typeof import("./render-detail-views.ts");
      try {
        detail = await loadDetailViews();
      } catch {
        throw new Error(DETAIL_VIEWS_FAILED_TEXT);
      }
      const built = detail.referenceLoaded(text);
      const index = views.records.indexOf(referenceNode);
      referenceNode.replaceWith(built);
      referenceNode = built;
      if (index >= 0) views.records[index] = built;
    },
    failReference: async (message) => {
      let built: HTMLElement;
      try {
        const detail = await loadDetailViews();
        built = detail.referenceFailed(message);
      } catch {
        built = failedShell("reference-eclipse", "地影参考", message, "card-span-3");
      }
      const index = views.records.indexOf(referenceNode);
      referenceNode.replaceWith(built);
      referenceNode = built;
      if (index >= 0) views.records[index] = built;
    },
    armLaunch: () => {
      setShellStatus(launchNode, "launch-status", "正在读取发射约束原文…");
    },
    fillLaunch: async (text) => {
      setShellStatus(launchNode, "launch-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.launchLoaded(text);
      const index = views.launch.indexOf(launchNode);
      launchNode.replaceWith(built);
      launchNode = built;
      if (index >= 0) views.launch[index] = built;
    },
    failLaunch: (message, retry) => {
      const built = failedShell("launch", "发射约束", message, "card-span-6", retry);
      const index = views.launch.indexOf(launchNode);
      launchNode.replaceWith(built);
      launchNode = built;
      if (index >= 0) views.launch[index] = built;
    },
    armCoverage: () => {
      setShellStatus(coverageNode, "coverage-status", "正在读取覆盖与重访原文…");
    },
    fillCoverage: async (text) => {
      setShellStatus(coverageNode, "coverage-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.coverageLoaded(text);
      const index = views.coverage.indexOf(coverageNode);
      coverageNode.replaceWith(built);
      coverageNode = built;
      if (index >= 0) views.coverage[index] = built;
    },
    failCoverage: (message, retry) => {
      const built = failedShell("coverage", "覆盖与重访", message, "card-span-6", retry);
      const index = views.coverage.indexOf(coverageNode);
      coverageNode.replaceWith(built);
      coverageNode = built;
      if (index >= 0) views.coverage[index] = built;
    },
    armNetwork: () => {
      setShellStatus(networkNode, "network-status", "正在读取导热网络对照…");
    },
    fillNetwork: async (text) => {
      setShellStatus(networkNode, "network-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.networkLoaded(text);
      const index = views["conductance-network"].indexOf(networkNode);
      networkNode.replaceWith(built);
      networkNode = built;
      if (index >= 0) views["conductance-network"][index] = built;
    },
    failNetwork: (message, retry) => {
      const built = failedShell("conductance-network", "导热网络", message, "card-span-6", retry);
      const index = views["conductance-network"].indexOf(networkNode);
      networkNode.replaceWith(built);
      networkNode = built;
      if (index >= 0) views["conductance-network"][index] = built;
    },
    armISL: () => {
      setShellStatus(islNode, "isl-status", "正在读取星间视线原文…");
    },
    fillISL: async (text) => {
      setShellStatus(islNode, "isl-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.islLoaded(text);
      const index = views.isl.indexOf(islNode);
      islNode.replaceWith(built);
      islNode = built;
      if (index >= 0) views.isl[index] = built;
    },
    failISL: (message, retry) => {
      const built = failedShell("isl", "星间视线", message, "card-span-6", retry);
      const index = views.isl.indexOf(islNode);
      islNode.replaceWith(built);
      islNode = built;
      if (index >= 0) views.isl[index] = built;
    },
    armValidation: () => {
      setShellStatus(validationNode, "validation-status", "正在读取验证清单原文…");
    },
    fillValidation: async (text) => {
      setShellStatus(validationNode, "validation-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.validationLoaded(text);
      const index = views.validation.indexOf(validationNode);
      validationNode.replaceWith(built);
      validationNode = built;
      if (index >= 0) views.validation[index] = built;
    },
    failValidation: (message, retry) => {
      const built = failedShell("validation", "验证清单", message, "card-span-6", retry);
      const index = views.validation.indexOf(validationNode);
      validationNode.replaceWith(built);
      validationNode = built;
      if (index >= 0) views.validation[index] = built;
    },
    armCompareLead: () => {
      if (compareLeadReady) return;
      replaceCompareLead(compareLeadPlaceholder(COMPARE_LEAD_LOADING_TEXT, "loading"));
    },
    mountCompareLead: (module) => {
      compareLeadModule = module;
      const mounted: CompareLeadMount = module.mountCompareLead(compare, fixture, readBriefState);
      batchCompareNode = mounted.batchCompareNode;
      sweepNode = mounted.sweepNode;
      sweepGridNode = mounted.sweepGridNode;
      replaceCompareLead(mounted.root);
      compareLeadReady = true;
      applyMountedCompareFills();
    },
    failCompareLead: (message) => {
      if (compareLeadReady) return;
      replaceCompareLead(compareLeadPlaceholder(message, "error"));
    },
    compareLeadMounted: () => compareLeadReady,
    armBatchCompare: () => {
      batchCompareArmed = true;
      if (batchCompareNode !== null) setShellStatus(batchCompareNode, "batch-compare-status", "正在读取多方案权衡汇总…");
    },
    fillBatchCompare: (report) => {
      batchCompareBrief = { status: "loaded", value: report };
      batchCompareArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && batchCompareNode !== null) {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareLoaded(report));
      }
      syncProvenanceSummary();
    },
    failBatchCompare: (message) => {
      batchCompareBrief = { status: "failed", reason: message };
      batchCompareArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && batchCompareNode !== null) {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareFailed(message));
      }
      syncProvenanceSummary();
    },
    armSweep: () => {
      sweepArmed = true;
      if (sweepNode !== null) setShellStatus(sweepNode, "sweep-preview-status", "正在读取参数扫频预览…");
    },
    fillSweep: (altitude, ltan) => {
      sweepAltitudeBrief = { status: "loaded", value: altitude };
      sweepLtanBrief = { status: "loaded", value: ltan };
      sweepArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepNode !== null) {
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepLoaded(altitude, ltan));
      }
      syncProvenanceSummary();
    },
    failSweep: (message) => {
      sweepAltitudeBrief = { status: "failed", reason: message };
      sweepLtanBrief = { status: "failed", reason: message };
      sweepArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepNode !== null) {
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepFailed(message));
      }
      syncProvenanceSummary();
    },
    armSweepGrid: () => {
      sweepGridArmed = true;
      if (sweepGridNode !== null) setShellStatus(sweepGridNode, "sweep-grid-status", "正在读取二维权衡矩阵…");
    },
    fillSweepGrid: (report) => {
      sweepGridBrief = { status: "loaded", value: report };
      sweepGridArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepGridNode !== null) {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridLoaded(report));
      }
      syncProvenanceSummary();
    },
    failSweepGrid: (message) => {
      sweepGridBrief = { status: "failed", reason: message };
      sweepGridArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepGridNode !== null) {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridFailed(message));
      }
      syncProvenanceSummary();
    },
    accessPlayback,
    subscribeTreeView: (listener) => {
      treeViewListeners.push(listener);
    },
  };
}

function auditViewsPlaceholder(
  id: "factors" | "cases",
  title: string,
  message: string,
  kind: "pending" | "loading",
): HTMLElement {
  return h("section", {
    className: "card card-span-6 state-shell",
    attrs: { id, "aria-busy": kind === "loading" ? "true" : "false", "data-state": kind },
  }, [
    h("h2", { text: title }),
    stateLine(kind === "loading" ? "正在读取" : "待读取", message, kind),
    h("p", { className: "card-note", text: "这里只呈现已经发表的夹具。浏览器不求解。" }),
  ]);
}

function recordsPlaceholder(
  id: string,
  title: string,
  message: string,
  kind: "pending" | "loading",
  span: "card-span-3" | "card-span-6",
): HTMLElement {
  return h("section", {
    className: `card ${span} state-shell`,
    attrs: { id, "aria-busy": kind === "loading" ? "true" : "false", "data-state": kind },
  }, [
    h("h2", { text: title }),
    stateLine(kind === "loading" ? "正在读取" : "待读取", message, kind),
    h("p", { className: "card-note", text: "这里只呈现已经发表的夹具。浏览器不求解。" }),
  ]);
}

function replaceRecordsPlaceholder(
  current: HTMLElement,
  id: string,
  title: string,
  message: string,
  span: "card-span-3" | "card-span-6",
  replace: (current: HTMLElement, next: HTMLElement) => void,
): HTMLElement {
  const next = recordsPlaceholder(id, title, message, "loading", span);
  replace(current, next);
  return next;
}

function replaceAuditPlaceholder(
  current: HTMLElement,
  id: "factors" | "cases",
  title: string,
  message: string,
  replace: (current: HTMLElement, next: HTMLElement) => void,
): HTMLElement {
  const next = auditViewsPlaceholder(id, title, message, "loading");
  replace(current, next);
  return next;
}

function compareLeadPlaceholder(message: string, kind: "pending" | "loading" | "error"): HTMLElement {
  const mark = kind === "loading" ? "正在读取" : kind === "error" ? "读取失败" : "待读取";
  return h("div", {
    className: "compare-lead state-shell",
    attrs: { id: "compare", "data-state": kind, "aria-busy": kind === "loading" ? "true" : "false" },
  }, [
    h("h2", { text: "方案对照" }),
    stateLine(mark, message, kind === "pending" ? "pending" : kind),
    h("p", { className: "card-note", text: "对照表、参数差异与扫频只呈现已经发表的夹具。浏览器不求解。" }),
  ]);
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

function paintProvenanceSummary(
  host: HTMLElement,
  summary: ProvenanceSummary,
  fixtureStatusText: (fixture: ProvenanceSummary["fixtures"][number]) => string,
): void {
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

function treeViewNeedsDetailViews(view: TreeView): boolean {
  return view === "geometry" || view === "basis" || view === "compare" || view === "records" || view === "imaging";
}

function imagingPlaceholder(message: string, kind: "pending" | "loading" | "error", retry?: () => void): HTMLElement {
  if (kind === "error") {
    return h("div", { className: "lead-trades" }, [
      failedShell("access-region", "区域", message, "card-span-3", retry),
      failedShell("access-pass", "过境", message, "card-span-3", retry),
      failedShell("access-bus", "这趟母线", message, "card-span-3", retry),
    ]);
  }
  return h("div", {
    className: "lead-trades state-shell",
    attrs: { "data-state": kind, "aria-busy": kind === "loading" ? "true" : "false" },
  }, [
    detailPlaceholder("access-region", "区域", message, "card-span-3", kind),
    detailPlaceholder("access-pass", "过境", message, "card-span-3", kind),
    detailPlaceholder("access-bus", "这趟母线", message, "card-span-3", kind),
  ]);
}

function detailPlaceholder(
  id: string,
  title: string,
  message: string,
  span: "card-span-3" | "card-span-6",
  kind: "pending" | "loading" = "pending",
): HTMLElement {
  return h("section", {
    className: `card ${span} state-shell`,
    attrs: { id, "aria-busy": kind === "loading" ? "true" : "false", "data-state": kind },
  }, [
    h("h2", { text: title }),
    stateLine(kind === "loading" ? "正在读取" : "待读取", message, kind),
    h("p", { className: "card-note", text: "这里只呈现已经发表的夹具。浏览器不求解。" }),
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
