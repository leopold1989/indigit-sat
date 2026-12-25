import { CASE_EXPORT_FILES, FACTOR_EXPORT_FILES } from "./export-view.ts";
import { h } from "./dom.ts";
import { createOnceLazyMount, lazyImport, mountTextExportIfCurrent } from "./lazy-export-bind.ts";
import { fetchFixtureText, FIRST_PAINT_STEPS, loadFirstScreen, publicUrl } from "./load-fixture.ts";
import { caseKeyFromHash, factorKeyFromHash } from "./audit-keys.ts";
import { hashNeedsCompareLead, treeViewFromHash, type TreeView } from "./tree.ts";
import { hashRouteId, hashRouteSelector } from "./ui/hash-route.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import { COMPARE_LEAD_FAILED_TEXT, renderLoadError, renderWorkbench } from "./render.ts";
import type { CompareLeadModule, DeferredRequest, WorkbenchView } from "./render.ts";
import type { CaseFixture, FactorFixture } from "./types.ts";
import { createLoadGate } from "./load-gate.ts";
import type { ViewportHandle } from "./viewport-load.ts";
import "./styles.css";

const root = document.querySelector("#app");
if (!(root instanceof HTMLElement)) {
  throw new Error("缺少 #app");
}

const queuedFactors: FactorKey[] = [];
const queuedCases: CaseKey[] = [];
const factorJobs = new Map<FactorKey, Promise<string>>();
const caseJobs = new Map<CaseKey, Promise<string>>();
let referenceJob: Promise<void> | undefined;
let launchJob: Promise<void> | undefined;
let networkJob: Promise<void> | undefined;
let validationJob: Promise<void> | undefined;
let batchCompareJob: Promise<void> | undefined;
let sweepJob: Promise<void> | undefined;
let sweepGridJob: Promise<void> | undefined;
let compareLeadModule: Promise<CompareLeadModule> | undefined;
const loadRenderAudit = lazyImport(() => import("./render-audit.ts"));
const loadTradeInspect = lazyImport(() => import("./trade-inspect.ts"));
const loadCompareFixture = lazyImport(() => import("./load-compare-fixture.ts"));
const loadParseCompare = lazyImport(() => import("./parse-compare.ts"));
const loadViewport = lazyImport(() => import("./viewport-load.ts"));

function treeViewNeedsGltf(view: TreeView): boolean {
  return view === "geometry";
}

function treeViewNeedsAccess(view: TreeView): boolean {
  return view === "playback";
}
let remountLaunchExport = (): void => undefined;
let remountCoverageExport = (): void => undefined;
let remountISLExport = (): void => undefined;
let remountReferenceEclipseExport = (): void => undefined;
let remountValidationExport = (): void => undefined;
let remountConductanceNetworkExport = (): void => undefined;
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
  remountLaunchExport = () => syncLaunchExport("launch");
  const syncCoverageExport = bindCoverageExport(view);
  remountCoverageExport = () => syncCoverageExport("coverage");
  const syncISLExport = bindISLExport(view);
  remountISLExport = () => syncISLExport("isl");
  const syncReferenceEclipseExport = bindReferenceEclipseExport(view);
  remountReferenceEclipseExport = () => syncReferenceEclipseExport("records");
  const syncValidationExport = bindValidationExport(view);
  remountValidationExport = () => syncValidationExport("validation");
  const syncConductanceNetworkExport = bindConductanceNetworkExport(view);
  remountConductanceNetworkExport = () => syncConductanceNetworkExport("conductance-network");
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

async function revealAuditHash(hash: string): Promise<void> {
  const factor = factorKeyFromHash(hash);
  const analysisCase = caseKeyFromHash(hash);
  if (factor !== undefined || analysisCase !== undefined) {
    try {
      const mod = await loadRenderAudit();
      if (location.hash !== hash) return;
      if (factor !== undefined) mod.revealFactorControl(factor);
      else if (analysisCase !== undefined) mod.revealCaseControl(analysisCase);
    } catch {
      // 账本滚动辅助没有载入。保留当前视图，不编造位置。
    }
    return;
  }
  if (hash.length > 1) {
    const selector = hashRouteSelector(hash);
    if (selector.length > 0) document.querySelector(selector)?.scrollIntoView();
  }
}

function bindThreeViewports(view: WorkbenchView): (tree: TreeView) => void {
  const gltfGate = createLoadGate();
  const accessGate = createLoadGate();
  let gltfHandles: ViewportHandle[] = [];
  let accessHandle: ViewportHandle | null = null;
  let gltfMounted = false;
  let accessMounted = false;
  let gltfLoading = false;
  let accessLoading = false;
  let gltfModule: Promise<typeof import("./gltf-view.ts")> | undefined;
  let accessModule: Promise<typeof import("./access-view.ts")> | undefined;

  const loadGltfModule = (): Promise<typeof import("./gltf-view.ts")> => {
    gltfModule ??= import("./gltf-view.ts").catch((error: unknown) => {
      gltfModule = undefined;
      throw error;
    });
    return gltfModule;
  };
  const loadAccessModule = (): Promise<typeof import("./access-view.ts")> => {
    accessModule ??= import("./access-view.ts").catch((error: unknown) => {
      accessModule = undefined;
      throw error;
    });
    return accessModule;
  };

  const paintHosts = async (canvases: HTMLCanvasElement[], text: string, kind: "loading" | "error"): Promise<void> => {
    const viewport = await loadViewport();
    for (const canvas of canvases) {
      const host = viewport.viewportHost(canvas);
      if (host) viewport.showViewportFallback(host, text, kind);
    }
  };
  const clearHosts = async (canvases: HTMLCanvasElement[]): Promise<void> => {
    const viewport = await loadViewport();
    for (const canvas of canvases) {
      const host = viewport.viewportHost(canvas);
      if (host) viewport.clearViewportFallback(host);
    }
  };

  const releaseGltf = (): void => {
    gltfGate.cancel();
    for (const handle of gltfHandles) handle.dispose();
    gltfHandles = [];
    gltfMounted = false;
    gltfLoading = false;
    void clearHosts(view.gltf.map((mount) => mount.canvas));
  };
  const releaseAccess = (): void => {
    accessGate.cancel();
    accessHandle?.dispose();
    accessHandle = null;
    accessMounted = false;
    accessLoading = false;
    const canvas = view.accessPlayback?.mount.canvas;
    if (canvas) void clearHosts([canvas]);
  };

  const ensureGltf = async (): Promise<void> => {
    if (gltfMounted || gltfLoading) return;
    gltfLoading = true;
    const token = gltfGate.begin();
    try {
      await view.ensureDetailViews();
      if (view.gltf.length === 0) return;
      const viewport = await loadViewport();
      await paintHosts(view.gltf.map((mount) => mount.canvas), viewport.VIEWPORT_LOADING_TEXT, "loading");
      const mod = await loadGltfModule();
      if (!gltfGate.isCurrent(token)) return;
      const handles: ViewportHandle[] = [];
      for (const mount of view.gltf) {
        const handle = await mod.mountGltf(mount, { isCurrent: () => gltfGate.isCurrent(token) });
        if (!gltfGate.isCurrent(token)) {
          handle?.dispose();
          for (const item of handles) item.dispose();
          return;
        }
        if (handle) handles.push(handle);
      }
      gltfHandles = handles;
      gltfMounted = true;
    } catch {
      if (!gltfGate.isCurrent(token)) return;
      const failed = await loadViewport().catch(() => undefined);
      await paintHosts(view.gltf.map((mount) => mount.canvas), failed?.VIEWPORT_LOAD_FAILED_TEXT ?? "三维视口没有载入。已保留文字、表格与 SVG 视图可供查阅。", "error");
    } finally {
      if (gltfGate.isCurrent(token)) gltfLoading = false;
    }
  };

  const ensureAccess = async (): Promise<void> => {
    if (accessMounted || accessLoading) return;
    accessLoading = true;
    const token = accessGate.begin();
    try {
      await view.ensureAccessViews();
      if (!accessGate.isCurrent(token) || view.accessPlayback === null) return;
      const viewport = await loadViewport();
      await paintHosts([view.accessPlayback.mount.canvas], viewport.VIEWPORT_LOADING_TEXT, "loading");
      const mod = await loadAccessModule();
      if (!accessGate.isCurrent(token) || view.accessPlayback === null) return;
      const handle = await mod.mountAccess(view.accessPlayback.mount, view.accessPlayback.doc, {
        isCurrent: () => accessGate.isCurrent(token),
      });
      if (!accessGate.isCurrent(token)) {
        handle?.dispose();
        return;
      }
      accessHandle = handle;
      accessMounted = handle !== null;
    } catch {
      if (!accessGate.isCurrent(token)) return;
      const canvas = view.accessPlayback?.mount.canvas;
      const failed = await loadViewport().catch(() => undefined);
      if (canvas) await paintHosts([canvas], failed?.VIEWPORT_LOAD_FAILED_TEXT ?? "三维视口没有载入。已保留文字、表格与 SVG 视图可供查阅。", "error");
    } finally {
      if (accessGate.isCurrent(token)) accessLoading = false;
    }
  };

  const loadGeometryExportModule = lazyImport(() => import("./ui/geometry-export-bar.ts"));
  const ensureGeometryExport = createOnceLazyMount(async () => {
    await view.ensureDetailViews();
    const mod = await loadGeometryExportModule();
    mod.mountGeometryExportBar(view.geometryExportHost, view.geometryExport);
  });

  return (tree: TreeView): void => {
    if (treeViewNeedsGltf(tree)) {
      void ensureGltf();
      void ensureGeometryExport();
    } else releaseGltf();
    if (treeViewNeedsAccess(tree)) void ensureAccess();
    else releaseAccess();
  };
}

function bindProvenanceExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadProvenanceExportModule = lazyImport(() => import("./ui/provenance-export-bar.ts"));
  const ensureProvenanceExport = createOnceLazyMount(async () => {
    await view.ensureDetailViews();
    const mod = await loadProvenanceExportModule();
    mod.mountProvenanceExportBar(view.provenanceExportHost, view.provenanceExport);
  });
  return (tree: TreeView): void => {
    if (tree === "basis") void ensureProvenanceExport();
  };
}

function bindLaunchExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadLaunchExportModule = lazyImport(() => import("./ui/launch-export-bar.ts"));
  return (tree: TreeView): void => {
    if (tree === "launch") {
      void mountTextExportIfCurrent(
        loadLaunchExportModule,
        () => view.launchExportHost(),
        () => view.loaded.launchText,
        (mod, host, text) => mod.mountLaunchExportBar(host, { text }),
      );
    }
  };
}

function bindCoverageExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadCoverageExportModule = lazyImport(() => import("./ui/coverage-export-bar.ts"));
  return (tree: TreeView): void => {
    if (tree === "coverage") {
      void mountTextExportIfCurrent(
        loadCoverageExportModule,
        () => view.coverageExportHost(),
        () => view.loaded.coverageText,
        (mod, host, text) => mod.mountCoverageExportBar(host, { text }),
      );
    }
  };
}

function bindISLExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadISLExportModule = lazyImport(() => import("./ui/isl-export-bar.ts"));
  return (tree: TreeView): void => {
    if (tree === "isl") {
      void mountTextExportIfCurrent(
        loadISLExportModule,
        () => view.islExportHost(),
        () => view.loaded.islText,
        (mod, host, text) => mod.mountISLExportBar(host, { text }),
      );
    }
  };
}

function bindReferenceEclipseExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadReferenceEclipseExportModule = lazyImport(() => import("./ui/reference-eclipse-export-bar.ts"));
  return (tree: TreeView): void => {
    if (tree === "records") {
      void mountTextExportIfCurrent(
        loadReferenceEclipseExportModule,
        () => view.referenceEclipseExportHost(),
        () => view.loaded.referenceText,
        (mod, host, text) => mod.mountReferenceEclipseExportBar(host, { text }),
      );
    }
  };
}

function bindValidationExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadValidationExportModule = lazyImport(() => import("./ui/validation-export-bar.ts"));
  return (tree: TreeView): void => {
    if (tree === "validation") {
      void mountTextExportIfCurrent(
        loadValidationExportModule,
        () => view.validationExportHost(),
        () => view.loaded.validationText,
        (mod, host, text) => mod.mountValidationExportBar(host, { text }),
      );
    }
  };
}

function bindConductanceNetworkExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadConductanceNetworkExportModule = lazyImport(() => import("./ui/conductance-network-export-bar.ts"));
  return (tree: TreeView): void => {
    if (tree === "conductance-network") {
      void mountTextExportIfCurrent(
        loadConductanceNetworkExportModule,
        () => view.conductanceNetworkExportHost(),
        () => view.loaded.networkText,
        (mod, host, text) => mod.mountConductanceNetworkExportBar(host, { text }),
      );
    }
  };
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

async function loadFactor(view: WorkbenchView, key: FactorKey): Promise<void> {
  try {
    const text = await loadFactorText(key);
    const { parseCompare } = await loadParseCompare();
    const fixture: FactorFixture = { cli_text: text, compare: parseCompare(text) };
    view.loaded.factors[key] = text;
    view.fillFactor(key, fixture);
    view.syncExport();
  } catch (error) {
    view.failFactor(key, error instanceof Error ? error.message : "无法读取这一份夹具");
    view.syncExport();
  }
}

function loadFactorText(key: FactorKey): Promise<string> {
  const existing = factorJobs.get(key);
  if (existing !== undefined) return existing;
  const pending = fetchFixtureText(`fixtures/${FACTOR_EXPORT_FILES[key]}`).catch((error: unknown) => {
    factorJobs.delete(key);
    throw error;
  });
  factorJobs.set(key, pending);
  return pending;
}

async function loadCase(view: WorkbenchView, key: CaseKey): Promise<void> {
  try {
    const text = await loadCaseText(key);
    const { parseCompare } = await loadParseCompare();
    const fixture: CaseFixture = { cli_text: text, compare: parseCompare(text) };
    view.loaded.cases[key] = text;
    view.fillCase(key, fixture);
    view.syncExport();
  } catch (error) {
    view.failCase(key, error instanceof Error ? error.message : "无法读取这一份夹具");
    view.syncExport();
  }
}

function loadCaseText(key: CaseKey): Promise<string> {
  const existing = caseJobs.get(key);
  if (existing !== undefined) return existing;
  const pending = fetchFixtureText(`fixtures/${CASE_EXPORT_FILES[key]}`).catch((error: unknown) => {
    caseJobs.delete(key);
    throw error;
  });
  caseJobs.set(key, pending);
  return pending;
}

async function loadReferenceInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.referenceText !== undefined) {
    remountReferenceEclipseExport();
    return;
  }
  if (referenceJob !== undefined) return referenceJob;
  view.armReference();
  referenceJob = loadReferenceEclipse()
    .then(async (reference) => {
      view.loaded.referenceText = reference.text;
      await view.fillReference(reference.text);
      view.syncExport();
      remountReferenceEclipseExport();
    })
    .catch(async (error: unknown) => {
      referenceJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取地影参考";
      await view.failReference(message);
      view.syncExport();
    });
  return referenceJob;
}

async function loadLaunchInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.launchText !== undefined) {
    remountLaunchExport();
    return;
  }
  if (launchJob !== undefined) return launchJob;
  view.armLaunch();
  launchJob = fetchFixtureText("fixtures/launch-constraint.txt")
    .then(async (text) => {
      await view.fillLaunch(text);
      view.loaded.launchText = text;
      view.syncExport();
      remountLaunchExport();
    })
    .catch((error: unknown) => {
      launchJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取发射约束";
      view.failLaunch(message, () => {
        launchJob = undefined;
        void loadLaunchInto(view);
      });
      view.syncExport();
    });
  return launchJob;
}

let coverageJob: Promise<void> | undefined;
let islJob: Promise<void> | undefined;

async function loadCoverageInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.coverageText !== undefined) {
    remountCoverageExport();
    return;
  }
  if (coverageJob !== undefined) return coverageJob;
  view.armCoverage();
  coverageJob = fetchFixtureText("fixtures/coverage.txt")
    .then(async (text) => {
      await view.fillCoverage(text);
      view.loaded.coverageText = text;
      view.syncExport();
      remountCoverageExport();
    })
    .catch((error: unknown) => {
      coverageJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取覆盖与重访";
      view.failCoverage(message, () => {
        coverageJob = undefined;
        void loadCoverageInto(view);
      });
      view.syncExport();
    });
  return coverageJob;
}

async function loadISLInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.islText !== undefined) {
    remountISLExport();
    return;
  }
  if (islJob !== undefined) return islJob;
  view.armISL();
  islJob = fetchFixtureText("fixtures/isl.txt")
    .then(async (text) => {
      await view.fillISL(text);
      view.loaded.islText = text;
      view.syncExport();
      remountISLExport();
    })
    .catch((error: unknown) => {
      islJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取星间视线";
      view.failISL(message, () => {
        islJob = undefined;
        void loadISLInto(view);
      });
      view.syncExport();
    });
  return islJob;
}

async function loadValidationInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.validationText !== undefined) {
    remountValidationExport();
    return;
  }
  if (validationJob !== undefined) return validationJob;
  view.armValidation();
  validationJob = fetchFixtureText("fixtures/validation-record.txt")
    .then(async (text) => {
      await view.fillValidation(text);
      view.loaded.validationText = text;
      view.syncExport();
      remountValidationExport();
    })
    .catch((error: unknown) => {
      validationJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取验证清单";
      view.failValidation(message, () => {
        validationJob = undefined;
        void loadValidationInto(view);
      });
      view.syncExport();
    });
  return validationJob;
}

async function loadNetworkInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.networkText !== undefined) {
    remountConductanceNetworkExport();
    return;
  }
  if (networkJob !== undefined) return networkJob;
  view.armNetwork();
  networkJob = fetchFixtureText("fixtures/compare-conductance-network.txt")
    .then(async (text) => {
      await view.fillNetwork(text);
      view.loaded.networkText = text;
      view.syncExport();
      remountConductanceNetworkExport();
    })
    .catch((error: unknown) => {
      networkJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取导热网络对照";
      view.failNetwork(message, () => {
        networkJob = undefined;
        void loadNetworkInto(view);
      });
      view.syncExport();
    });
  return networkJob;
}

async function loadReferenceEclipse(): Promise<{ text: string }> {
  const url = publicUrl("fixtures/reference-eclipse.txt");
  const response = await fetch(url);
  if (!response.ok) throw new Error(`无法读取 ${url}（${String(response.status)}）`);
  return { text: await response.text() };
}

/** 首屏六份夹具的确定进度。份数来自已经完成的读取，不是计时。 */
function mountFirstPaintProgress(root: HTMLElement): (done: number, total: number) => void {
  const boot = root.querySelector(".boot");
  if (!(boot instanceof HTMLElement)) return () => undefined;
  const meter = h("progress", {
    className: "boot-progress",
    attrs: {
      max: String(FIRST_PAINT_STEPS),
      value: "0",
      "aria-label": "首屏夹具已读完的份数",
    },
  });
  const count = h("p", { className: "boot-count", text: `0/${String(FIRST_PAINT_STEPS)}` });
  boot.append(meter, count);
  return (done, total) => {
    meter.max = total;
    meter.value = done;
    count.textContent = `${String(done)}/${String(total)}`;
    meter.setAttribute("aria-valuetext", `已读完 ${String(done)} / ${String(total)} 份`);
  };
}

/** 六份都读完后才改口。进度仍是已完成份数，不按时间填充。 */
function markFirstPaintDrawn(root: HTMLElement): void {
  const boot = root.querySelector(".boot");
  if (!(boot instanceof HTMLElement)) return;
  const label = boot.querySelector(".boot-label");
  if (label instanceof HTMLElement) label.textContent = "首屏夹具已读完，正在绘制工作台…";
}

function paintFrame(): Promise<void> {
  return new Promise((resolve) => {
    requestAnimationFrame(() => resolve());
  });
}
