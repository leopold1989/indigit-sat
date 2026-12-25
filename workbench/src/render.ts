import type { FullBriefFixtureState } from "./ui/full-brief.ts";
import { h } from "./dom.ts";
import type { LoadedExportText } from "./export-view.ts";
import type { AccessFirstResult } from "./load-fixture.ts";
import { lazyImport } from "./lazy-export-bind.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import { stateLine } from "./state-line.ts";
import { anchor, treeViewNeedsDetailViews } from "./render-placeholders.ts";
import { treeViewFromHash, type TreeView } from "./tree.ts";
import type { BatchCompareReport, CaseFixture, FactorFixture, ScreenFixture, SweepGridReport, SweepReport } from "./types.ts";
import type { WorkbenchBranch } from "./render-branch.ts";
import type { DeferredRequest, WorkbenchView } from "./render-types.ts";
import { createExportSync, openFold } from "./render-export.ts";
import { createWorkbenchHeader } from "./render-header.ts";
import { createWorkbenchNodes } from "./render-nodes.ts";
import { briefLoad, paintProvenanceSummary } from "./render-provenance.ts";
import { createTreeController, createTreeStage } from "./render-tree.ts";
import { createWorkbenchView } from "./render-view.ts";

export type { CompareLeadModule, DeferredRequest, WorkbenchView } from "./render-types.ts";
export {
  ACCESS_VIEWS_FAILED_TEXT,
  ACCESS_VIEWS_LOADING_TEXT,
  ACCESS_VIEWS_PENDING_TEXT,
  AUDIT_RECORDS_FAILED_TEXT,
  AUDIT_RECORDS_LOADING_TEXT,
  AUDIT_VIEWS_FAILED_TEXT,
  AUDIT_VIEWS_LOADING_TEXT,
  COMPARE_LEAD_FAILED_TEXT,
  COMPARE_LEAD_LOADING_TEXT,
  COMPARE_LEAD_PENDING_TEXT,
  DETAIL_VIEWS_FAILED_TEXT,
  DETAIL_VIEWS_LOADING_TEXT,
  DETAIL_VIEWS_PENDING_TEXT,
  SECONDARY_AUDIT_FAILED_TEXT,
  SECONDARY_AUDIT_LOADING_TEXT,
} from "./render-texts.ts";

const loadPartition = lazyImport(() => import("./partition.ts"));
const loadProvenanceSummary = lazyImport(() => import("./ui/provenance-summary.ts"));
const loadBranch = lazyImport(() => import("./render-branch.ts"));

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
  const chrome = createWorkbenchHeader(fixture, compare, loaded);
  const { header, exportButton, exportStatus, provenanceNote } = chrome;
  const nodes = createWorkbenchNodes();
  const treeStage = createTreeStage(nodes);
  const { views, pool, stage, path, hint } = treeStage;
  const treeViewListeners: Array<(view: TreeView) => void> = [];

  let ensureDetailViews = (): Promise<void> => Promise.resolve();
  const syncExport = createExportSync({
    exportButton,
    exportStatus,
    loaded,
    workspace: nodes.workspace,
    ensureDetailViews: () => ensureDetailViews(),
  });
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
  ensureDetailViews = (): Promise<void> => ensureBranch().then((mod) => mod.ensureDetailViews());
  const ensureAccessViews = (): Promise<void> => ensureBranch().then((mod) => mod.ensureAccessViews());

  const tree = createTreeController({
    views,
    pool,
    stage,
    path,
    treeViewListeners,
    syncExport,
    openFold,
    ensureBranch,
    ensureAccessViews,
    shortcuts: chrome.shortcuts,
  });
  applyTree = tree.applyTree;
  tree.bindTreeInput();

  const footer = h("footer", { className: "footer" }, [
    h("span", { text: "数值来自 Go 命令行夹具。浏览器不求解。" }),
    h("span", { text: "SI · 第一切片 · prototype/ 仍是交互原型" }),
  ]);

  root.replaceChildren(
    header,
    h("main", { className: "bento" }, [path, hint, stage, pool]),
    footer,
  );
  tree.showTree(treeViewFromHash(location.hash), false);
  syncExport(location.hash);
  openFold(location.hash);
  if (treeViewFromHash(location.hash) === "compare") void ensureAuditViews();
  if (treeViewFromHash(location.hash) === "records") void ensureAuditRecords();
  if (treeViewNeedsDetailViews(treeViewFromHash(location.hash))) void ensureDetailViews().catch(() => undefined);
  if (treeViewFromHash(location.hash) === "playback") void ensureAccessViews();

  return createWorkbenchView({
    fixture,
    compare,
    loaded,
    nodes,
    views,
    getBranch: () => branch,
    ensureBranch,
    pendingFactorFills,
    pendingFactorFails,
    pendingCaseFills,
    pendingCaseFails,
    ensureAuditViews,
    ensureAuditRecords,
    ensureDetailViews,
    ensureAccessViews,
    syncExport: () => {
      syncExport(location.hash);
    },
    treeViewListeners,
  });
}
