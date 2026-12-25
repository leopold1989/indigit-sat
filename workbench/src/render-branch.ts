import type { FullBriefFixtureState } from "./ui/full-brief.ts";
import { h } from "./dom.ts";
import type { GltfMount } from "./gltf-mount.ts";
import type { AccessFirstResult } from "./load-fixture.ts";
import { publicUrl } from "./load-fixture.ts";
import { caseKeyFromHash, factorKeyFromHash } from "./audit-keys.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import { lazyImport } from "./lazy-export-bind.ts";
import {
  accessPlaceholder,
  compareLeadPlaceholder,
  detailPlaceholder,
  imagingPlaceholder,
  replaceAuditPlaceholder,
  replaceRecordsPlaceholder,
} from "./render-placeholders.ts";
import type { CompareLeadMount } from "./render-compare.ts";
import { failedShell, setShellStatus } from "./render-shell.ts";
import type { TreeView } from "./tree.ts";
import type {
  BatchCompareReport,
  CaseFixture,
  FactorFixture,
  ProvenanceItem,
  ScreenFixture,
  SweepGridReport,
  SweepReport,
} from "./types.ts";
import type { CompareLeadModule, DeferredRequest } from "./render-types.ts";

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

const loadSecondaryAudit = lazyImport(() => import("./render-secondary.ts"));
const loadAuditViews = lazyImport(() => import("./render-audit-views.ts"));
const loadRenderAudit = lazyImport(() => import("./render-audit.ts"));
const loadDetailViews = lazyImport(() => import("./render-detail-views.ts"));
const loadRenderAccess = lazyImport(() => import("./render-access.ts"));
const loadPartition = lazyImport(() => import("./partition.ts"));

export interface AccessPlayback {
  mount: import("./render-access.ts").AccessMount;
  doc: import("./parse-access.ts").AccessDocument;
}

export interface WorkbenchBranchHost {
  fixture: ScreenFixture;
  request: DeferredRequest;
  access: AccessFirstResult;
  views: Record<TreeView, HTMLElement[]>;
  nodes: {
    schemes: HTMLElement;
    caseNav: HTMLElement | undefined;
    factorNav: HTMLElement | undefined;
    workspace: HTMLElement;
    modelCard: HTMLElement;
    geometry: HTMLElement;
    evidenceSection: HTMLElement;
    provenanceSection: HTMLElement;
    geometryExportHost: HTMLElement;
    provenanceExportHost: HTMLElement;
    gltfMounts: GltfMount[];
    provenanceExportItems: ProvenanceItem[];
    accessNode: HTMLElement;
    accessPlayback: AccessPlayback | null;
    referenceNode: HTMLElement;
    factorsNode: HTMLElement;
    casesNode: HTMLElement;
    ledgerNode: HTMLElement;
    unchangedNode: HTMLElement;
    domainsNode: HTMLElement;
    refinementNode: HTMLElement;
    otherValueNode: HTMLElement;
    auxiliaryNode: HTMLElement;
    notesCard: HTMLElement;
    imagingTrades: HTMLElement;
    compareLeadNode: HTMLElement;
    launchNode: HTMLElement;
    coverageNode: HTMLElement;
    networkNode: HTMLElement;
    islNode: HTMLElement;
    validationNode: HTMLElement;
  };
  fillWorkspaceNav: () => void;
  openFold: (hash: string) => void;
  syncExport: (hash: string) => void;
  syncProvenanceSummary: () => void;
  briefs: {
    batchCompare: FullBriefFixtureState<BatchCompareReport>;
    sweepAltitude: FullBriefFixtureState<SweepReport>;
    sweepLtan: FullBriefFixtureState<SweepReport>;
    sweepGrid: FullBriefFixtureState<SweepGridReport>;
  };
}

export interface WorkbenchBranch {
  ensureAuditViews: () => Promise<void>;
  auditViewsMounted: () => boolean;
  ensureAuditRecords: () => Promise<void>;
  auditRecordsMounted: () => boolean;
  ensureDetailViews: () => Promise<void>;
  detailViewsMounted: () => boolean;
  ensureAccessViews: () => Promise<void>;
  accessViewsMounted: () => boolean;
  fillFactor: (key: FactorKey, fixture: FactorFixture) => void;
  failFactor: (key: FactorKey, message: string) => void;
  fillCase: (key: CaseKey, fixture: CaseFixture) => void;
  failCase: (key: CaseKey, message: string) => void;
  armAccess: () => void;
  fillAccess: (doc: import("./parse-access.ts").AccessDocument, gltfUrl: string) => Promise<import("./render-access.ts").AccessMount | null>;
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
}

export function createWorkbenchBranch(host: WorkbenchBranchHost): WorkbenchBranch {
  const compare = host.fixture.compare;
  const nodes = host.nodes;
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
  let auditRecordsReady = false;
  let auditRecordsJob: Promise<void> | undefined;
  let auditRecordsGeneration = 0;
  let detailViewsReady = false;
  let detailViewsJob: Promise<void> | undefined;
  let accessViewsReady = false;
  let accessViewsJob: Promise<void> | undefined;
  let compareLeadReady = false;
  let compareLeadModule: CompareLeadModule | undefined;
  let batchCompareNode: HTMLElement | null = null;
  let sweepNode: HTMLElement | null = null;
  let sweepGridNode: HTMLElement | null = null;
  let batchCompareArmed = false;
  let sweepArmed = false;
  let sweepGridArmed = false;

  const readBriefState = () => ({
    batchCompare: host.briefs.batchCompare,
    sweepAltitude: host.briefs.sweepAltitude,
    sweepLtan: host.briefs.sweepLtan,
  });

  const replaceViewChild = (view: TreeView, current: HTMLElement, next: HTMLElement): void => {
    const index = host.views[view].indexOf(current);
    current.replaceWith(next);
    if (index >= 0) host.views[view][index] = next;
  };

  const replaceCompareChild = (current: HTMLElement, next: HTMLElement): void => {
    replaceViewChild("compare", current, next);
  };

  const replaceRecordsChild = (current: HTMLElement, next: HTMLElement): void => {
    replaceViewChild("records", current, next);
  };

  const replacePlayback = (next: HTMLElement): void => {
    nodes.accessNode.replaceWith(next);
    nodes.accessNode = next;
    host.views.playback = [nodes.accessNode];
  };

  const replaceCompareLead = (next: HTMLElement): void => {
    const index = host.views.compare.indexOf(nodes.compareLeadNode);
    nodes.compareLeadNode.replaceWith(next);
    nodes.compareLeadNode = next;
    if (index >= 0) host.views.compare[index] = next;
  };

  const replaceLeadChild = (current: HTMLElement | null, built: HTMLElement): HTMLElement => {
    if (current !== null) current.replaceWith(built);
    return built;
  };

  const applyMountedCompareFills = (): void => {
    if (!compareLeadReady || compareLeadModule === undefined) return;
    if (batchCompareNode !== null) {
      if (host.briefs.batchCompare.status === "loaded") {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareLoaded(host.briefs.batchCompare.value));
      } else if (host.briefs.batchCompare.status === "failed") {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareFailed(host.briefs.batchCompare.reason));
      } else if (batchCompareArmed) {
        setShellStatus(batchCompareNode, "batch-compare-status", "正在读取多方案权衡汇总…");
      }
    }
    if (sweepNode !== null) {
      if (host.briefs.sweepAltitude.status === "loaded" && host.briefs.sweepLtan.status === "loaded") {
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepLoaded(host.briefs.sweepAltitude.value, host.briefs.sweepLtan.value));
      } else if (host.briefs.sweepAltitude.status === "failed" || host.briefs.sweepLtan.status === "failed") {
        const reason = host.briefs.sweepAltitude.status === "failed" ? host.briefs.sweepAltitude.reason : host.briefs.sweepLtan.status === "failed" ? host.briefs.sweepLtan.reason : "无法读取参数扫频预览";
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepFailed(reason));
      } else if (sweepArmed) {
        setShellStatus(sweepNode, "sweep-preview-status", "正在读取参数扫频预览…");
      }
    }
    if (sweepGridNode !== null) {
      if (host.briefs.sweepGrid.status === "loaded") {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridLoaded(host.briefs.sweepGrid.value));
      } else if (host.briefs.sweepGrid.status === "failed") {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridFailed(host.briefs.sweepGrid.reason));
      } else if (sweepGridArmed) {
        setShellStatus(sweepGridNode, "sweep-grid-status", "正在读取二维权衡矩阵…");
      }
    }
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
    replaceCompareChild(nodes.factorsNode, nextFactors);
    replaceCompareChild(nodes.casesNode, nextCases);
    nodes.factorsNode = nextFactors;
    nodes.casesNode = nextCases;
  };

  const ensureAuditViews = (): Promise<void> => {
    if (auditViewsReady) return Promise.resolve();
    if (auditViewsJob !== undefined) return auditViewsJob;
    nodes.factorsNode = replaceAuditPlaceholder(nodes.factorsNode, "factors", "只改一项", AUDIT_VIEWS_LOADING_TEXT, replaceCompareChild);
    nodes.casesNode = replaceAuditPlaceholder(nodes.casesNode, "cases", "工况", AUDIT_VIEWS_LOADING_TEXT, replaceCompareChild);
    auditViewsJob = loadAuditViews()
      .then((mod) => {
        const factors = mod.factorSection((key) => {
          host.request.factor(key);
        });
        const cases = mod.caseSection((key) => {
          host.request.case(key);
        });
        replaceCompareChild(nodes.factorsNode, factors.section);
        replaceCompareChild(nodes.casesNode, cases.section);
        nodes.factorsNode = factors.section;
        nodes.casesNode = cases.section;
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
    replaceRecordsChild(nodes.ledgerNode, nextLedger);
    replaceRecordsChild(nodes.unchangedNode, nextUnchanged);
    replaceRecordsChild(nodes.domainsNode, nextDomains);
    replaceRecordsChild(nodes.refinementNode, nextRefinement);
    replaceRecordsChild(nodes.otherValueNode, nextOther);
    replaceRecordsChild(nodes.auxiliaryNode, nextAuxiliary);
    nodes.ledgerNode = nextLedger;
    nodes.unchangedNode = nextUnchanged;
    nodes.domainsNode = nextDomains;
    nodes.refinementNode = nextRefinement;
    nodes.otherValueNode = nextOther;
    nodes.auxiliaryNode = nextAuxiliary;
  };

  const ensureAuditRecords = (): Promise<void> => {
    if (auditRecordsReady) return Promise.resolve();
    if (auditRecordsJob !== undefined) return auditRecordsJob;
    const generation = ++auditRecordsGeneration;
    nodes.ledgerNode = replaceRecordsPlaceholder(nodes.ledgerNode, "ledger", "瓦特账本", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    nodes.unchangedNode = replaceRecordsPlaceholder(nodes.unchangedNode, "unchanged", "不变的量", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    nodes.domainsNode = replaceRecordsPlaceholder(nodes.domainsNode, "domains", "适用域", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    nodes.refinementNode = replaceRecordsPlaceholder(nodes.refinementNode, "refinement", "一轨采样与时间细化", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    nodes.otherValueNode = replaceRecordsPlaceholder(nodes.otherValueNode, "value-other", "对照量", AUDIT_RECORDS_LOADING_TEXT, "card-span-3", replaceRecordsChild);
    nodes.auxiliaryNode = replaceRecordsPlaceholder(nodes.auxiliaryNode, "value-auxiliary", "辅助输出", AUDIT_RECORDS_LOADING_TEXT, "card-span-3", replaceRecordsChild);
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
        replaceRecordsChild(nodes.ledgerNode, nextLedger);
        replaceRecordsChild(nodes.unchangedNode, nextUnchanged);
        replaceRecordsChild(nodes.domainsNode, nextDomains);
        replaceRecordsChild(nodes.refinementNode, nextRefinement);
        replaceRecordsChild(nodes.otherValueNode, nextOther);
        replaceRecordsChild(nodes.auxiliaryNode, nextAuxiliary);
        nodes.ledgerNode = nextLedger;
        nodes.unchangedNode = nextUnchanged;
        nodes.domainsNode = nextDomains;
        nodes.refinementNode = nextRefinement;
        nodes.otherValueNode = nextOther;
        nodes.auxiliaryNode = nextAuxiliary;
        auditRecordsReady = true;
      })
      .catch(() => {
        if (generation !== auditRecordsGeneration) return;
        auditRecordsJob = undefined;
        failAuditRecords();
      });
    return auditRecordsJob;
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
    replaceViewChild("compare", nodes.schemes, nextSchemes);
    replaceViewChild("records", nodes.workspace, nextWorkspace);
    replaceViewChild("records", nodes.modelCard, nextModel);
    replaceViewChild("records", nodes.notesCard, nextNotes);
    replaceViewChild("geometry", nodes.geometry, nextGeometry);
    replaceViewChild("basis", nodes.evidenceSection, nextEvidence);
    replaceViewChild("basis", nodes.provenanceSection, nextProvenance);
    replaceViewChild("imaging", nodes.imagingTrades, nextImaging);
    nodes.schemes = nextSchemes;
    nodes.workspace = nextWorkspace;
    nodes.modelCard = nextModel;
    nodes.notesCard = nextNotes;
    nodes.geometry = nextGeometry;
    nodes.evidenceSection = nextEvidence;
    nodes.provenanceSection = nextProvenance;
    nodes.imagingTrades = nextImaging;
  };

  const ensureDetailViews = (): Promise<void> => {
    if (detailViewsReady) return Promise.resolve();
    if (detailViewsJob !== undefined) return detailViewsJob;
    markDetailPlaceholders(DETAIL_VIEWS_LOADING_TEXT, "loading");
    detailViewsJob = loadDetailViews()
      .then((mod) => {
        const built = mod.buildDetailViews(host.fixture, compare);
        const nextImaging = mod.buildImagingTrades(host.access);
        replaceViewChild("compare", nodes.schemes, built.schemes);
        replaceViewChild("records", nodes.workspace, built.workspace);
        replaceViewChild("records", nodes.modelCard, built.modelCard);
        replaceViewChild("records", nodes.notesCard, built.notesCard);
        replaceViewChild("geometry", nodes.geometry, built.geometry);
        replaceViewChild("basis", nodes.evidenceSection, built.evidenceSection);
        replaceViewChild("basis", nodes.provenanceSection, built.provenanceSection);
        replaceViewChild("imaging", nodes.imagingTrades, nextImaging);
        nodes.schemes = built.schemes;
        nodes.workspace = built.workspace;
        nodes.modelCard = built.modelCard;
        nodes.notesCard = built.notesCard;
        nodes.geometry = built.geometry;
        nodes.evidenceSection = built.evidenceSection;
        nodes.provenanceSection = built.provenanceSection;
        nodes.imagingTrades = nextImaging;
        nodes.geometryExportHost = built.geometryExportHost;
        nodes.provenanceExportHost = built.provenanceExportHost;
        nodes.gltfMounts = [built.mountA, built.mountB];
        nodes.provenanceExportItems.splice(0, nodes.provenanceExportItems.length, ...built.provenance);
        nodes.caseNav = built.caseNav;
        nodes.factorNav = built.factorNav;
        detailViewsReady = true;
        host.fillWorkspaceNav();
        host.openFold(location.hash);
        host.syncExport(location.hash);
      })
      .catch((error: unknown) => {
        detailViewsJob = undefined;
        markDetailPlaceholders(DETAIL_VIEWS_FAILED_TEXT, "error");
        throw error instanceof Error ? error : new Error(DETAIL_VIEWS_FAILED_TEXT);
      });
    return detailViewsJob;
  };

  const failAccessViews = (): void => {
    const retry = (): void => {
      accessViewsJob = undefined;
      void ensureAccessViews();
    };
    replacePlayback(failedShell("access", "成像过境", ACCESS_VIEWS_FAILED_TEXT, "card-span-6", retry));
    nodes.accessPlayback = null;
  };

  const ensureAccessViews = (): Promise<void> => {
    if (accessViewsReady) return Promise.resolve();
    if (accessViewsJob !== undefined) return accessViewsJob;
    replacePlayback(accessPlaceholder(ACCESS_VIEWS_LOADING_TEXT, "loading"));
    accessViewsJob = loadRenderAccess()
      .then((mod) => {
        if (host.access.ok) {
          const built = mod.renderAccessSection(
            host.access.doc,
            publicUrl(`fixtures/${host.access.doc.scheme_id}.gltf`),
            JSON.parse(host.access.text) as unknown,
          );
          replacePlayback(built.section);
          nodes.accessPlayback = { mount: built.mount, doc: host.access.doc };
        } else {
          replacePlayback(mod.renderAccessError(host.access.message));
          nodes.accessPlayback = null;
        }
        accessViewsReady = true;
      })
      .catch(() => {
        accessViewsJob = undefined;
        failAccessViews();
      });
    return accessViewsJob;
  };

  return {
    ensureAuditViews,
    auditViewsMounted: () => auditViewsReady,
    ensureAuditRecords,
    auditRecordsMounted: () => auditRecordsReady,
    ensureDetailViews,
    detailViewsMounted: () => detailViewsReady,
    ensureAccessViews,
    accessViewsMounted: () => accessViewsReady,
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
    armAccess: () => {
      setShellStatus(nodes.accessNode, "access-status", "正在读取成像访问原文…");
    },
    fillAccess: async (doc, gltfUrl) => {
      await ensureAccessViews();
      const mod = await loadRenderAccess();
      const built = mod.renderAccessSection(doc, gltfUrl);
      replacePlayback(built.section);
      nodes.accessPlayback = { mount: built.mount, doc };
      return built.mount;
    },
    failAccess: async (message) => {
      const mod = await loadRenderAccess().catch(() => undefined);
      const built = mod === undefined
        ? failedShell("access", "成像过境", message, "card-span-6")
        : mod.renderAccessError(message);
      replacePlayback(built);
      nodes.accessPlayback = null;
    },
    armReference: () => {
      setShellStatus(nodes.referenceNode, "reference-status", "正在读取地影参考原文…");
    },
    fillReference: async (text) => {
      let detail: typeof import("./render-detail-views.ts");
      try {
        detail = await loadDetailViews();
      } catch {
        throw new Error(DETAIL_VIEWS_FAILED_TEXT);
      }
      const built = detail.referenceLoaded(text);
      const index = host.views.records.indexOf(nodes.referenceNode);
      nodes.referenceNode.replaceWith(built);
      nodes.referenceNode = built;
      if (index >= 0) host.views.records[index] = built;
    },
    failReference: async (message) => {
      let built: HTMLElement;
      try {
        const detail = await loadDetailViews();
        built = detail.referenceFailed(message);
      } catch {
        built = failedShell("reference-eclipse", "地影参考", message, "card-span-3");
      }
      const index = host.views.records.indexOf(nodes.referenceNode);
      nodes.referenceNode.replaceWith(built);
      nodes.referenceNode = built;
      if (index >= 0) host.views.records[index] = built;
    },
    armLaunch: () => {
      setShellStatus(nodes.launchNode, "launch-status", "正在读取发射约束原文…");
    },
    fillLaunch: async (text) => {
      setShellStatus(nodes.launchNode, "launch-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.launchLoaded(text);
      const index = host.views.launch.indexOf(nodes.launchNode);
      nodes.launchNode.replaceWith(built);
      nodes.launchNode = built;
      if (index >= 0) host.views.launch[index] = built;
    },
    failLaunch: (message, retry) => {
      const built = failedShell("launch", "发射约束", message, "card-span-6", retry);
      const index = host.views.launch.indexOf(nodes.launchNode);
      nodes.launchNode.replaceWith(built);
      nodes.launchNode = built;
      if (index >= 0) host.views.launch[index] = built;
    },
    armCoverage: () => {
      setShellStatus(nodes.coverageNode, "coverage-status", "正在读取覆盖与重访原文…");
    },
    fillCoverage: async (text) => {
      setShellStatus(nodes.coverageNode, "coverage-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.coverageLoaded(text);
      const index = host.views.coverage.indexOf(nodes.coverageNode);
      nodes.coverageNode.replaceWith(built);
      nodes.coverageNode = built;
      if (index >= 0) host.views.coverage[index] = built;
    },
    failCoverage: (message, retry) => {
      const built = failedShell("coverage", "覆盖与重访", message, "card-span-6", retry);
      const index = host.views.coverage.indexOf(nodes.coverageNode);
      nodes.coverageNode.replaceWith(built);
      nodes.coverageNode = built;
      if (index >= 0) host.views.coverage[index] = built;
    },
    armNetwork: () => {
      setShellStatus(nodes.networkNode, "network-status", "正在读取导热网络对照…");
    },
    fillNetwork: async (text) => {
      setShellStatus(nodes.networkNode, "network-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.networkLoaded(text);
      const index = host.views["conductance-network"].indexOf(nodes.networkNode);
      nodes.networkNode.replaceWith(built);
      nodes.networkNode = built;
      if (index >= 0) host.views["conductance-network"][index] = built;
    },
    failNetwork: (message, retry) => {
      const built = failedShell("conductance-network", "导热网络", message, "card-span-6", retry);
      const index = host.views["conductance-network"].indexOf(nodes.networkNode);
      nodes.networkNode.replaceWith(built);
      nodes.networkNode = built;
      if (index >= 0) host.views["conductance-network"][index] = built;
    },
    armISL: () => {
      setShellStatus(nodes.islNode, "isl-status", "正在读取星间视线原文…");
    },
    fillISL: async (text) => {
      setShellStatus(nodes.islNode, "isl-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.islLoaded(text);
      const index = host.views.isl.indexOf(nodes.islNode);
      nodes.islNode.replaceWith(built);
      nodes.islNode = built;
      if (index >= 0) host.views.isl[index] = built;
    },
    failISL: (message, retry) => {
      const built = failedShell("isl", "星间视线", message, "card-span-6", retry);
      const index = host.views.isl.indexOf(nodes.islNode);
      nodes.islNode.replaceWith(built);
      nodes.islNode = built;
      if (index >= 0) host.views.isl[index] = built;
    },
    armValidation: () => {
      setShellStatus(nodes.validationNode, "validation-status", "正在读取验证清单原文…");
    },
    fillValidation: async (text) => {
      setShellStatus(nodes.validationNode, "validation-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.validationLoaded(text);
      const index = host.views.validation.indexOf(nodes.validationNode);
      nodes.validationNode.replaceWith(built);
      nodes.validationNode = built;
      if (index >= 0) host.views.validation[index] = built;
    },
    failValidation: (message, retry) => {
      const built = failedShell("validation", "验证清单", message, "card-span-6", retry);
      const index = host.views.validation.indexOf(nodes.validationNode);
      nodes.validationNode.replaceWith(built);
      nodes.validationNode = built;
      if (index >= 0) host.views.validation[index] = built;
    },
    armCompareLead: () => {
      if (compareLeadReady) return;
      replaceCompareLead(compareLeadPlaceholder(COMPARE_LEAD_LOADING_TEXT, "loading"));
    },
    mountCompareLead: (module) => {
      compareLeadModule = module;
      const mounted: CompareLeadMount = module.mountCompareLead(compare, host.fixture, readBriefState);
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
      host.briefs.batchCompare = { status: "loaded", value: report };
      batchCompareArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && batchCompareNode !== null) {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareLoaded(report));
      }
      host.syncProvenanceSummary();
    },
    failBatchCompare: (message) => {
      host.briefs.batchCompare = { status: "failed", reason: message };
      batchCompareArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && batchCompareNode !== null) {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareFailed(message));
      }
      host.syncProvenanceSummary();
    },
    armSweep: () => {
      sweepArmed = true;
      if (sweepNode !== null) setShellStatus(sweepNode, "sweep-preview-status", "正在读取参数扫频预览…");
    },
    fillSweep: (altitude, ltan) => {
      host.briefs.sweepAltitude = { status: "loaded", value: altitude };
      host.briefs.sweepLtan = { status: "loaded", value: ltan };
      sweepArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepNode !== null) {
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepLoaded(altitude, ltan));
      }
      host.syncProvenanceSummary();
    },
    failSweep: (message) => {
      host.briefs.sweepAltitude = { status: "failed", reason: message };
      host.briefs.sweepLtan = { status: "failed", reason: message };
      sweepArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepNode !== null) {
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepFailed(message));
      }
      host.syncProvenanceSummary();
    },
    armSweepGrid: () => {
      sweepGridArmed = true;
      if (sweepGridNode !== null) setShellStatus(sweepGridNode, "sweep-grid-status", "正在读取二维权衡矩阵…");
    },
    fillSweepGrid: (report) => {
      host.briefs.sweepGrid = { status: "loaded", value: report };
      sweepGridArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepGridNode !== null) {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridLoaded(report));
      }
      host.syncProvenanceSummary();
    },
    failSweepGrid: (message) => {
      host.briefs.sweepGrid = { status: "failed", reason: message };
      sweepGridArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepGridNode !== null) {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridFailed(message));
      }
      host.syncProvenanceSummary();
    },
  };
}
