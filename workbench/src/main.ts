import { lazyImport } from "./lazy-export-bind.ts";
import { loadFirstScreen } from "./load-fixture.ts";
import { hashNeedsCompareLead, treeViewFromHash } from "./tree.ts";
import { hashRouteId } from "./ui/hash-route.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import { COMPARE_LEAD_FAILED_TEXT, renderLoadError, renderWorkbench } from "./render.ts";
import type { CompareLeadModule, DeferredRequest, WorkbenchView } from "./render.ts";
import { createLoadGate } from "./load-gate.ts";
import { loadCase, loadFactor, revealAuditHash } from "./main-audit-loaders.ts";
import {
  bindConductanceNetworkExport,
  bindCoverageExport,
  bindISLExport,
  bindLaunchExport,
  bindProvenanceExport,
  bindReferenceEclipseExport,
  bindValidationExport,
} from "./main-exports.ts";
import {
  loadCoverageInto,
  loadISLInto,
  loadLaunchInto,
  loadNetworkInto,
  loadReferenceInto,
  loadValidationInto,
} from "./main-secondary-loaders.ts";
import { bindThreeViewports } from "./main-three-viewports.ts";
import {
  markFirstPaintDrawn,
  mountFirstPaintProgress,
  paintFrame,
} from "./main-view-state.ts";
import "./styles.css";

const root = document.querySelector("#app");
if (!(root instanceof HTMLElement)) {
  throw new Error("缺少 #app");
}

const queuedFactors: FactorKey[] = [];
const queuedCases: CaseKey[] = [];
let batchCompareJob: Promise<void> | undefined;
let sweepJob: Promise<void> | undefined;
let sweepGridJob: Promise<void> | undefined;
let compareLeadModule: Promise<CompareLeadModule> | undefined;
const loadTradeInspect = lazyImport(() => import("./trade-inspect.ts"));
const loadCompareFixture = lazyImport(() => import("./load-compare-fixture.ts"));
const compareLeadGate = createLoadGate();
const request: DeferredRequest = {
  factor(key) {
    queuedFactors.push(key);
  },
  case(key) {
    queuedCases.push(key);
  },
};

try {
  const reportFirstPaint = mountFirstPaintProgress(root);
  const first = await loadFirstScreen(reportFirstPaint);
  markFirstPaintDrawn(root);
  await paintFrame();
  const view = renderWorkbench(root, first.screen, request, first.access);
  void loadTradeInspect()
    .then((mod) => {
      mod.mountTradeInspect();
    })
    .catch(() => undefined);
  const syncThree = bindThreeViewports(view);
  const syncProvenanceExport = bindProvenanceExport(view);
  const syncLaunchExport = bindLaunchExport(view);
  const syncCoverageExport = bindCoverageExport(view);
  const syncISLExport = bindISLExport(view);
  const syncReferenceEclipseExport = bindReferenceEclipseExport(view);
  const syncValidationExport = bindValidationExport(view);
  const syncConductanceNetworkExport = bindConductanceNetworkExport(view);
  view.subscribeTreeView((tree) => {
    syncThree(tree);
    syncProvenanceExport(tree);
    syncLaunchExport(tree);
    syncCoverageExport(tree);
    syncISLExport(tree);
    syncReferenceEclipseExport(tree);
    syncValidationExport(tree);
    syncConductanceNetworkExport(tree);
    if (tree !== "root") void view.ensureBranch().catch(() => undefined);
    if (tree === "compare") void view.ensureAuditViews();
    if (tree === "records") void view.ensureAuditRecords();
    if (tree === "playback") void view.ensureAccessViews().catch(() => undefined);
    if (tree === "geometry" || tree === "basis" || tree === "compare" || tree === "records" || tree === "imaging") void view.ensureDetailViews().catch(() => undefined);
  });
  const initialTree = treeViewFromHash(window.location.hash);
  syncThree(initialTree);
  syncProvenanceExport(initialTree);
  syncLaunchExport(initialTree);
  syncCoverageExport(initialTree);
  syncISLExport(initialTree);
  syncReferenceEclipseExport(initialTree);
  syncValidationExport(initialTree);
  syncConductanceNetworkExport(initialTree);
  openDeferred(view, window.location.hash);
  request.factor = (key) => {
    void loadFactor(view, key);
  };
  request.case = (key) => {
    void loadCase(view, key);
  };
  for (const key of queuedFactors.splice(0)) request.factor(key);
  for (const key of queuedCases.splice(0)) request.case(key);
  const hash = window.location.hash;
  openDeferred(view, hash);
  if (treeViewFromHash(hash) === "compare") {
    void view.ensureAuditViews().then(() => {
      void revealAuditHash(hash);
    });
  } else if (treeViewFromHash(hash) === "records") {
    void view.ensureAuditRecords().then(() => {
      void revealAuditHash(hash);
    });
  } else {
    void revealAuditHash(hash);
  }
  if (treeViewFromHash(hash) !== "root") void view.ensureBranch().catch(() => undefined);
  if (treeViewFromHash(hash) === "playback") void view.ensureAccessViews().catch(() => undefined);
  if (treeViewFromHash(hash) === "geometry" || treeViewFromHash(hash) === "basis" || treeViewFromHash(hash) === "compare" || treeViewFromHash(hash) === "records" || treeViewFromHash(hash) === "imaging") {
    void view.ensureDetailViews().then(() => {
      void revealAuditHash(hash);
    }).catch(() => undefined);
  }
  window.addEventListener("hashchange", () => {
    if (!hashNeedsCompareLead(location.hash)) compareLeadGate.cancel();
    openDeferred(view, location.hash);
    const nextTree = treeViewFromHash(location.hash);
    if (nextTree !== "root") void view.ensureBranch().catch(() => undefined);
    if (nextTree === "compare") void view.ensureAuditViews();
    if (nextTree === "records") void view.ensureAuditRecords();
    if (nextTree === "playback") void view.ensureAccessViews().catch(() => undefined);
    if (nextTree === "geometry" || nextTree === "basis" || nextTree === "compare" || nextTree === "records" || nextTree === "imaging") void view.ensureDetailViews().catch(() => undefined);
  });
} catch (error) {
  const message = error instanceof Error ? error.message : "无法读取显示夹具";
  renderLoadError(root, message);
}

function openDeferred(view: WorkbenchView, hash: string): void {
  const id = hashRouteId(hash);
  if (id === "reference-eclipse") void loadReferenceInto(view);
  if (id === "launch") void loadLaunchInto(view);
  if (id === "coverage") void loadCoverageInto(view);
  if (id === "conductance-network") void loadNetworkInto(view);
  if (id === "isl") void loadISLInto(view);
  if (id === "validation") void loadValidationInto(view);
  if (hashNeedsCompareLead(hash)) {
    void loadCompareLeadInto(view);
  }
  if (treeViewFromHash(hash) === "compare") void view.ensureAuditViews();
  if (treeViewFromHash(hash) === "records") void view.ensureAuditRecords();
}

function loadCompareModule(): Promise<CompareLeadModule> {
  compareLeadModule ??= import("./render-compare.ts").catch((error: unknown) => {
    compareLeadModule = undefined;
    throw error;
  });
  return compareLeadModule;
}

async function loadCompareLeadInto(view: WorkbenchView): Promise<void> {
  const token = compareLeadGate.begin();
  try {
    await view.ensureBranch();
  } catch {
    if (!compareLeadGate.isCurrent(token) || !hashNeedsCompareLead(location.hash)) return;
    view.failCompareLead(COMPARE_LEAD_FAILED_TEXT);
    return;
  }
  if (!compareLeadGate.isCurrent(token) || !hashNeedsCompareLead(location.hash)) return;
  if (!view.compareLeadMounted()) view.armCompareLead();
  try {
    const module = await loadCompareModule();
    if (!compareLeadGate.isCurrent(token) || !hashNeedsCompareLead(location.hash)) return;
    if (!view.compareLeadMounted()) view.mountCompareLead(module);
  } catch {
    if (!compareLeadGate.isCurrent(token) || !hashNeedsCompareLead(location.hash)) return;
    view.failCompareLead(COMPARE_LEAD_FAILED_TEXT);
    return;
  }
  if (!compareLeadGate.isCurrent(token) || !hashNeedsCompareLead(location.hash) || !view.compareLeadMounted()) return;
  void loadBatchCompareInto(view);
  void loadSweepInto(view);
  void loadSweepGridInto(view);
}

async function loadBatchCompareInto(view: WorkbenchView): Promise<void> {
  if (batchCompareJob !== undefined) return batchCompareJob;
  view.armBatchCompare();
  batchCompareJob = loadCompareFixture()
    .then((mod) => mod.loadBatchCompare())
    .then((loaded) => {
      view.fillBatchCompare(loaded.report);
    })
    .catch((error: unknown) => {
      batchCompareJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取多方案权衡汇总";
      view.failBatchCompare(message);
    });
  return batchCompareJob;
}

async function loadSweepInto(view: WorkbenchView): Promise<void> {
  if (sweepJob !== undefined) return sweepJob;
  view.armSweep();
  sweepJob = loadCompareFixture()
    .then((mod) => mod.loadSweepReports())
    .then((loaded) => {
      view.fillSweep(loaded.altitude, loaded.ltan);
    })
    .catch((error: unknown) => {
      sweepJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取参数扫频预览";
      view.failSweep(message);
    });
  return sweepJob;
}

async function loadSweepGridInto(view: WorkbenchView): Promise<void> {
  if (sweepGridJob !== undefined) return sweepGridJob;
  view.armSweepGrid();
  sweepGridJob = loadCompareFixture()
    .then((mod) => mod.loadSweepGrid())
    .then((loaded) => {
      view.fillSweepGrid(loaded.report);
    })
    .catch((error: unknown) => {
      sweepGridJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取二维权衡矩阵";
      view.failSweepGrid(message);
    });
  return sweepGridJob;
}
