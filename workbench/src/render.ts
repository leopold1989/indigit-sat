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
import type { AccessMount } from "./render-access.ts";
import { showsSimulatedBadge } from "./labels-first.ts";
import { lazyImport } from "./lazy-export-bind.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import {
  createShortcutHelpTrigger,
  decideShortcutHelpAction,
  shortcutTargetFromEvent,
} from "./ui/shortcut-keys.ts";
import type { ShortcutHelp } from "./ui/shortcut-help.ts";
import { stateLine } from "./state-line.ts";
import { deferredShell, failedShell, setShellStatus } from "./render-shell.ts";
import {
  accessPlaceholder,
  anchor,
  auditViewsPlaceholder,
  compareLeadPlaceholder,
  detailPlaceholder,
  imagingPlaceholder,
  recordsPlaceholder,
  treeViewNeedsDetailViews,
} from "./render-placeholders.ts";
import { isTreeView, treeCrumbs, treeHash, treeParent, treeViewFromHash, type TreeView } from "./tree.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import type { BatchCompareReport, CaseFixture, FactorFixture, ProvenanceItem, ScreenFixture, SweepGridReport, SweepReport } from "./types.ts";
import type { WorkbenchBranch } from "./render-branch.ts";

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
  ensureAccessViews: () => Promise<void>;
  accessViewsMounted: () => boolean;
  ensureBranch: () => Promise<void>;
  armAccess: () => void;
  fillAccess: (doc: AccessDocument, gltfUrl: string) => Promise<AccessMount | null>;
  failAccess: (message: string) => Promise<void>;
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

export const ACCESS_VIEWS_LOADING_TEXT = "正在加载成像过境…";
export const ACCESS_VIEWS_FAILED_TEXT =
  "成像过境没有载入。这里不编造数字，也不写出替代内容。可重试。";
export const ACCESS_VIEWS_PENDING_TEXT =
  "打开五拍播放时读取已发表的成像访问。浏览器不求解。";

const loadPartition = lazyImport(() => import("./partition.ts"));
const loadProvenanceSummary = lazyImport(() => import("./ui/provenance-summary.ts"));
const loadShortcutHelp = lazyImport(() => import("./ui/shortcut-help.ts"));
const loadBranch = lazyImport(() => import("./render-branch.ts"));
const loadDisclosure = lazyImport(() => import("./render-disclosure.ts"));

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
  const disclosure = h("details", { className: "status-note" }, [
    h("summary", { text: "说明" }),
  ]);
  const ensureDisclosure = (): void => {
    void loadDisclosure()
      .then((mod) => {
        mod.fillDisclosure(disclosure, fixture, compare);
      })
      .catch(() => {
        if (disclosure.querySelector("[data-disclosure-body]") !== null) return;
        disclosure.append(h("p", {
          attrs: { "data-disclosure-body": "true" },
          text: "说明没有载入。这里不编造数字，也不写出替代内容。",
        }));
      });
  };
  disclosure.addEventListener("toggle", () => {
    if (disclosure.open) ensureDisclosure();
  });
  ensureDisclosure();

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

  const nodes = {
    schemes: detailPlaceholder("schemes", "冻结方案", DETAIL_VIEWS_PENDING_TEXT, "card-span-6"),
    caseNav: undefined as HTMLElement | undefined,
    factorNav: undefined as HTMLElement | undefined,
    workspace: detailPlaceholder("workspace", "工作区", DETAIL_VIEWS_PENDING_TEXT, "card-span-6"),
    modelCard: detailPlaceholder("model", "模型层级", DETAIL_VIEWS_PENDING_TEXT, "card-span-3"),
    geometry: detailPlaceholder("geometry", "方案几何", DETAIL_VIEWS_PENDING_TEXT, "card-span-6"),
    evidenceSection: detailPlaceholder("evidence", "证据", DETAIL_VIEWS_PENDING_TEXT, "card-span-3"),
    provenanceSection: detailPlaceholder("provenance", "来源", DETAIL_VIEWS_PENDING_TEXT, "card-span-3"),
    geometryExportHost: h("div", { className: "geometry-export-host", attrs: { id: "geometry-export" } }) as HTMLElement,
    provenanceExportHost: h("div", { className: "provenance-export-host", attrs: { id: "provenance-export" } }) as HTMLElement,
    gltfMounts: [] as GltfMount[],
    provenanceExportItems: [] as ProvenanceItem[],
    accessNode: accessPlaceholder(ACCESS_VIEWS_PENDING_TEXT, "pending"),
    accessPlayback: null as { mount: AccessMount; doc: AccessDocument } | null,
    referenceNode: deferredShell("reference-eclipse", "地影参考", "打开这一节时读取已发表的地影参考原文。", "reference-status"),
    factorsNode: auditViewsPlaceholder("factors", "只改一项", "打开对照层时读取已发表的单因素原文。", "pending"),
    casesNode: auditViewsPlaceholder("cases", "工况", "打开对照层时读取已发表的命名工况原文。", "pending"),
    ledgerNode: recordsPlaceholder("ledger", "瓦特账本", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6"),
    unchangedNode: recordsPlaceholder("unchanged", "不变的量", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6"),
    domainsNode: recordsPlaceholder("domains", "适用域", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6"),
    refinementNode: recordsPlaceholder("refinement", "一轨采样与时间细化", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6"),
    otherValueNode: recordsPlaceholder("value-other", "对照量", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-3"),
    auxiliaryNode: recordsPlaceholder("value-auxiliary", "辅助输出", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-3"),
    notesCard: detailPlaceholder("notes", "命令行注释", DETAIL_VIEWS_PENDING_TEXT, "card-span-6"),
    imagingTrades: imagingPlaceholder(DETAIL_VIEWS_PENDING_TEXT, "pending"),
    compareLeadNode: compareLeadPlaceholder(COMPARE_LEAD_PENDING_TEXT, "pending"),
    launchNode: deferredShell("launch", "发射约束", "打开这一节时读取已发表的发射约束原文。", "launch-status"),
    coverageNode: deferredShell("coverage", "覆盖与重访", "打开这一节时读取已发表的覆盖与重访原文。", "coverage-status"),
    networkNode: deferredShell("conductance-network", "导热网络", "打开这一节时读取已发表的导热网络对照。", "network-status"),
    islNode: deferredShell("isl", "星间视线", "打开这一节时读取已发表的星间视线原文。", "isl-status"),
    validationNode: deferredShell(
      "validation",
      "验证清单",
      location.hash === "#validation" ? "正在读取验证清单原文…" : "打开这一节时读取已发表的验证清单原文。",
      "validation-status",
    ),
  };
  nodes.launchNode.classList.remove("card-span-3");
  nodes.launchNode.classList.add("card-span-6");
  nodes.coverageNode.classList.remove("card-span-3");
  nodes.coverageNode.classList.add("card-span-6");
  nodes.networkNode.classList.remove("card-span-3");
  nodes.networkNode.classList.add("card-span-6");
  nodes.islNode.classList.remove("card-span-3");
  nodes.islNode.classList.add("card-span-6");
  nodes.validationNode.classList.remove("card-span-3");
  nodes.validationNode.classList.add("card-span-6");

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
    for (const link of nodes.workspace.querySelectorAll("a[href]")) {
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

  const briefs = {
    batchCompare: { status: "pending" } as FullBriefFixtureState<BatchCompareReport>,
    sweepAltitude: { status: "pending" } as FullBriefFixtureState<SweepReport>,
    sweepLtan: { status: "pending" } as FullBriefFixtureState<SweepReport>,
    sweepGrid: { status: "pending" } as FullBriefFixtureState<SweepGridReport>,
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
      batchCompare: briefLoad(briefs.batchCompare),
      sweepAltitude: briefLoad(briefs.sweepAltitude),
      sweepLtan: briefLoad(briefs.sweepLtan),
      sweepGrid: briefLoad(briefs.sweepGrid),
    }), provenanceSummaryMod.fixtureStatusText);
  };
  void loadProvenanceSummary()
    .then((mod) => {
      provenanceSummaryMod = mod;
      syncProvenanceSummary();
    })
    .catch(() => undefined);
  const fillWorkspaceNav = (): void => {
    if (nodes.caseNav === undefined || nodes.factorNav === undefined) return;
    const caseHost = nodes.caseNav;
    const factorHost = nodes.factorNav;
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
  const networkDoor = treeCard(
    "conductance-network",
    "导热网络",
    "已发表的线性导热。节点只是帆板、本体和散热面。浏览器不解这个网络。",
  );
  networkDoor.classList.remove("card-span-3");
  networkDoor.classList.add("card-span-6");
  const islDoor = treeCard(
    "isl",
    "星间视线",
    "两份设计轨道在假定轨道正午的距离和地球遮挡。浏览器不求解视线。",
  );
  islDoor.classList.remove("card-span-3");
  islDoor.classList.add("card-span-6");
  const validationDoor = treeCard(
    "validation",
    "验证清单",
    "已发表方案量的台账。参考测量、误差和不确定度保持缺失。浏览器不计算误差。",
  );
  validationDoor.classList.remove("card-span-3");
  validationDoor.classList.add("card-span-6");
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
    imaging: [nodes.imagingTrades, coverageDoor],
    playback: [nodes.accessNode],
    compare: [nodes.compareLeadNode, nodes.factorsNode, nodes.casesNode, nodes.schemes, launchDoor, islDoor, networkDoor, recordsDoor],
    launch: [nodes.launchNode],
    coverage: [nodes.coverageNode],
    "conductance-network": [nodes.networkNode],
    isl: [nodes.islNode],
    validation: [nodes.validationNode],
    records: [nodes.ledgerNode, nodes.referenceNode, nodes.unchangedNode, nodes.domainsNode, nodes.refinementNode, nodes.otherValueNode, nodes.auxiliaryNode, nodes.notesCard, nodes.modelCard, nodes.workspace],
    basis: [nodes.provenanceSection, nodes.evidenceSection, validationDoor],
    geometry: [nodes.geometry],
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
    const nodesOut: HTMLElement[] = [];
    crumbs.forEach((crumb, index) => {
      if (index > 0) nodesOut.push(h("span", { className: "tree-sep", text: "/", attrs: { "aria-hidden": "true" } }));
      const current = index === crumbs.length - 1;
      nodesOut.push(h("button", {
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
    return nodesOut;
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
    if (view !== "root") void ensureBranch();
    if (view === "playback") void ensureAccessViews();
    if (!changed || !animateEnter || window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      stage.classList.remove("tree-enter");
      return;
    }
    stage.classList.remove("tree-enter");
    void stage.offsetWidth;
    stage.classList.add("tree-enter");
    const current = path.querySelector("[aria-current='true']");
    if (current instanceof HTMLElement) {
      const headerEl = document.querySelector("header.top");
      const headerBottom = headerEl instanceof HTMLElement ? headerEl.getBoundingClientRect().bottom : 0;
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

  let branch: WorkbenchBranch | undefined;
  let branchJob: Promise<WorkbenchBranch> | undefined;
  const pendingFactorFills: Array<{ key: FactorKey; fixture: FactorFixture }> = [];
  const pendingFactorFails: Array<{ key: FactorKey; message: string }> = [];
  const pendingCaseFills: Array<{ key: CaseKey; fixture: CaseFixture }> = [];
  const pendingCaseFails: Array<{ key: CaseKey; message: string }> = [];

  const ensureBranch = (): Promise<WorkbenchBranch> => {
    if (branch !== undefined) return Promise.resolve(branch);
    if (branchJob !== undefined) return branchJob;
    branchJob = loadBranch()
      .then((mod) => {
        branch = mod.createWorkbenchBranch({
          fixture,
          request,
          access,
          views,
          nodes,
          fillWorkspaceNav,
          openFold,
          syncExport,
          syncProvenanceSummary,
          briefs,
        });
        for (const item of pendingFactorFills.splice(0)) branch.fillFactor(item.key, item.fixture);
        for (const item of pendingFactorFails.splice(0)) branch.failFactor(item.key, item.message);
        for (const item of pendingCaseFills.splice(0)) branch.fillCase(item.key, item.fixture);
        for (const item of pendingCaseFails.splice(0)) branch.failCase(item.key, item.message);
        return branch;
      })
      .catch((error: unknown) => {
        branchJob = undefined;
        throw error instanceof Error ? error : new Error("非首屏装配没有载入。这里不编造数字，也不写出替代内容。可重试。");
      });
    return branchJob;
  };

  const ensureAuditViews = (): Promise<void> => ensureBranch().then((mod) => mod.ensureAuditViews());
  const ensureAuditRecords = (): Promise<void> => ensureBranch().then((mod) => mod.ensureAuditRecords());
  const ensureDetailViews = (): Promise<void> => ensureBranch().then((mod) => mod.ensureDetailViews());
  const ensureAccessViews = (): Promise<void> => ensureBranch().then((mod) => mod.ensureAccessViews());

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

  const footer = h("footer", { className: "footer" }, [
    h("span", { text: "数值来自 Go 命令行夹具。浏览器不求解。" }),
    h("span", { text: "SI · 第一切片 · prototype/ 仍是交互原型" }),
  ]);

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
  if (treeViewFromHash(location.hash) === "playback") void ensureAccessViews();

  return {
    get gltf() {
      return nodes.gltfMounts;
    },
    get geometryExportHost() {
      return nodes.geometryExportHost;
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
      return nodes.provenanceExportHost;
    },
    provenanceExport: {
      items: nodes.provenanceExportItems,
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
      const host = nodes.launchNode.querySelector("#launch-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    coverageExportHost: () => {
      const host = nodes.coverageNode.querySelector("#coverage-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    islExportHost: () => {
      const host = nodes.islNode.querySelector("#isl-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    referenceEclipseExportHost: () => {
      const host = nodes.referenceNode.querySelector("#reference-eclipse-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    validationExportHost: () => {
      const host = nodes.validationNode.querySelector("#validation-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    conductanceNetworkExportHost: () => {
      const host = nodes.networkNode.querySelector("#conductance-network-export");
      return host instanceof HTMLElement ? host : undefined;
    },
    loaded,
    syncExport: () => {
      syncExport(location.hash);
    },
    fillFactor: (key, item) => {
      if (branch !== undefined) branch.fillFactor(key, item);
      else pendingFactorFills.push({ key, fixture: item });
    },
    failFactor: (key, message) => {
      if (branch !== undefined) branch.failFactor(key, message);
      else pendingFactorFails.push({ key, message });
    },
    fillCase: (key, item) => {
      if (branch !== undefined) branch.fillCase(key, item);
      else pendingCaseFills.push({ key, fixture: item });
    },
    failCase: (key, message) => {
      if (branch !== undefined) branch.failCase(key, message);
      else pendingCaseFails.push({ key, message });
    },
    ensureAuditViews,
    auditViewsMounted: () => branch?.auditViewsMounted() ?? false,
    ensureAuditRecords,
    auditRecordsMounted: () => branch?.auditRecordsMounted() ?? false,
    ensureDetailViews,
    detailViewsMounted: () => branch?.detailViewsMounted() ?? false,
    ensureAccessViews,
    accessViewsMounted: () => branch?.accessViewsMounted() ?? false,
    ensureBranch: () => ensureBranch().then(() => undefined),
    armAccess: () => {
      setShellStatus(nodes.accessNode, "access-status", "正在读取成像访问原文…");
    },
    fillAccess: async (doc, gltfUrl) => {
      const mod = await ensureBranch();
      return mod.fillAccess(doc, gltfUrl);
    },
    failAccess: async (message) => {
      const mod = await ensureBranch();
      await mod.failAccess(message);
    },
    armReference: () => {
      setShellStatus(nodes.referenceNode, "reference-status", "正在读取地影参考原文…");
    },
    fillReference: async (text) => {
      const mod = await ensureBranch();
      await mod.fillReference(text);
    },
    failReference: async (message) => {
      const mod = await ensureBranch();
      await mod.failReference(message);
    },
    armLaunch: () => {
      setShellStatus(nodes.launchNode, "launch-status", "正在读取发射约束原文…");
    },
    fillLaunch: async (text) => {
      const mod = await ensureBranch();
      await mod.fillLaunch(text);
    },
    failLaunch: (message, retry) => {
      const built = failedShell("launch", "发射约束", message, "card-span-6", retry);
      const index = views.launch.indexOf(nodes.launchNode);
      nodes.launchNode.replaceWith(built);
      nodes.launchNode = built;
      if (index >= 0) views.launch[index] = built;
    },
    armCoverage: () => {
      setShellStatus(nodes.coverageNode, "coverage-status", "正在读取覆盖与重访原文…");
    },
    fillCoverage: async (text) => {
      const mod = await ensureBranch();
      await mod.fillCoverage(text);
    },
    failCoverage: (message, retry) => {
      const built = failedShell("coverage", "覆盖与重访", message, "card-span-6", retry);
      const index = views.coverage.indexOf(nodes.coverageNode);
      nodes.coverageNode.replaceWith(built);
      nodes.coverageNode = built;
      if (index >= 0) views.coverage[index] = built;
    },
    armNetwork: () => {
      setShellStatus(nodes.networkNode, "network-status", "正在读取导热网络对照…");
    },
    fillNetwork: async (text) => {
      const mod = await ensureBranch();
      await mod.fillNetwork(text);
    },
    failNetwork: (message, retry) => {
      const built = failedShell("conductance-network", "导热网络", message, "card-span-6", retry);
      const index = views["conductance-network"].indexOf(nodes.networkNode);
      nodes.networkNode.replaceWith(built);
      nodes.networkNode = built;
      if (index >= 0) views["conductance-network"][index] = built;
    },
    armISL: () => {
      setShellStatus(nodes.islNode, "isl-status", "正在读取星间视线原文…");
    },
    fillISL: async (text) => {
      const mod = await ensureBranch();
      await mod.fillISL(text);
    },
    failISL: (message, retry) => {
      const built = failedShell("isl", "星间视线", message, "card-span-6", retry);
      const index = views.isl.indexOf(nodes.islNode);
      nodes.islNode.replaceWith(built);
      nodes.islNode = built;
      if (index >= 0) views.isl[index] = built;
    },
    armValidation: () => {
      setShellStatus(nodes.validationNode, "validation-status", "正在读取验证清单原文…");
    },
    fillValidation: async (text) => {
      const mod = await ensureBranch();
      await mod.fillValidation(text);
    },
    failValidation: (message, retry) => {
      const built = failedShell("validation", "验证清单", message, "card-span-6", retry);
      const index = views.validation.indexOf(nodes.validationNode);
      nodes.validationNode.replaceWith(built);
      nodes.validationNode = built;
      if (index >= 0) views.validation[index] = built;
    },
    armCompareLead: () => {
      if (branch !== undefined) branch.armCompareLead();
      else void ensureBranch().then((mod) => {
        mod.armCompareLead();
      });
    },
    mountCompareLead: (module) => {
      if (branch !== undefined) branch.mountCompareLead(module);
      else void ensureBranch().then((mod) => {
        mod.mountCompareLead(module);
      });
    },
    failCompareLead: (message) => {
      if (branch !== undefined) branch.failCompareLead(message);
      else void ensureBranch().then((mod) => {
        mod.failCompareLead(message);
      });
    },
    compareLeadMounted: () => branch?.compareLeadMounted() ?? false,
    armBatchCompare: () => {
      void ensureBranch().then((mod) => {
        mod.armBatchCompare();
      });
    },
    fillBatchCompare: (report) => {
      void ensureBranch().then((mod) => {
        mod.fillBatchCompare(report);
      });
    },
    failBatchCompare: (message) => {
      void ensureBranch().then((mod) => {
        mod.failBatchCompare(message);
      });
    },
    armSweep: () => {
      void ensureBranch().then((mod) => {
        mod.armSweep();
      });
    },
    fillSweep: (altitude, ltan) => {
      void ensureBranch().then((mod) => {
        mod.fillSweep(altitude, ltan);
      });
    },
    failSweep: (message) => {
      void ensureBranch().then((mod) => {
        mod.failSweep(message);
      });
    },
    armSweepGrid: () => {
      void ensureBranch().then((mod) => {
        mod.armSweepGrid();
      });
    },
    fillSweepGrid: (report) => {
      void ensureBranch().then((mod) => {
        mod.fillSweepGrid(report);
      });
    },
    failSweepGrid: (message) => {
      void ensureBranch().then((mod) => {
        mod.failSweepGrid(message);
      });
    },
    get accessPlayback() {
      return nodes.accessPlayback;
    },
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

