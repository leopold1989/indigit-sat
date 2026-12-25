import { CASE_EXPORT_FILES, FACTOR_EXPORT_FILES } from "./export-view.ts";
import { h } from "./dom.ts";
import { fetchFixtureText, FIRST_PAINT_STEPS, loadBatchCompare, loadFirstScreen, loadSweepGrid, loadSweepReports, publicUrl } from "./load-fixture.ts";
import { parseCompare } from "./parse-compare.ts";
import { caseKeyFromHash, factorKeyFromHash } from "./partition.ts";
import { hashNeedsCompareLead, treeViewFromHash, type TreeView } from "./tree.ts";
import { hashRouteId, hashRouteSelector } from "./ui/hash-route.ts";
import type { CaseKey, FactorKey } from "./partition.ts";
import { revealCaseControl, revealFactorControl } from "./render-audit.ts";
import { COMPARE_LEAD_FAILED_TEXT, renderLoadError, renderWorkbench } from "./render.ts";
import { mountTradeInspect } from "./trade-inspect.ts";
import type { CompareLeadModule, DeferredRequest, WorkbenchView } from "./render.ts";
import type { CaseFixture, FactorFixture } from "./types.ts";
import {
  VIEWPORT_LOAD_FAILED_TEXT,
  VIEWPORT_LOADING_TEXT,
  clearViewportFallback,
  createLoadGate,
  showViewportFallback,
  treeViewNeedsAccess,
  treeViewNeedsGltf,
  viewportHost,
  type ViewportHandle,
} from "./viewport-load.ts";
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
  mountTradeInspect();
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
  const factor = factorKeyFromHash(hash);
  const analysisCase = caseKeyFromHash(hash);
  if (factor !== undefined) {
    revealFactorControl(factor);
  } else if (analysisCase !== undefined) {
    revealCaseControl(analysisCase);
  } else if (hash.length > 1) {
    const selector = hashRouteSelector(hash);
    if (selector.length > 0) document.querySelector(selector)?.scrollIntoView();
  }
  window.addEventListener("hashchange", () => {
    if (!hashNeedsCompareLead(location.hash)) compareLeadGate.cancel();
    openDeferred(view, location.hash);
  });
} catch (error) {
  const message = error instanceof Error ? error.message : "无法读取显示夹具";
  renderLoadError(root, message);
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

  const paintHosts = (canvases: HTMLCanvasElement[], text: string, kind: "loading" | "error"): void => {
    for (const canvas of canvases) {
      const host = viewportHost(canvas);
      if (host) showViewportFallback(host, text, kind);
    }
  };
  const clearHosts = (canvases: HTMLCanvasElement[]): void => {
    for (const canvas of canvases) {
      const host = viewportHost(canvas);
      if (host) clearViewportFallback(host);
    }
  };

  const releaseGltf = (): void => {
    gltfGate.cancel();
    for (const handle of gltfHandles) handle.dispose();
    gltfHandles = [];
    gltfMounted = false;
    gltfLoading = false;
    clearHosts(view.gltf.map((mount) => mount.canvas));
  };
  const releaseAccess = (): void => {
    accessGate.cancel();
    accessHandle?.dispose();
    accessHandle = null;
    accessMounted = false;
    accessLoading = false;
    const canvas = view.accessPlayback?.mount.canvas;
    if (canvas) clearHosts([canvas]);
  };

  const ensureGltf = async (): Promise<void> => {
    if (gltfMounted || gltfLoading) return;
    gltfLoading = true;
    const token = gltfGate.begin();
    const canvases = view.gltf.map((mount) => mount.canvas);
    paintHosts(canvases, VIEWPORT_LOADING_TEXT, "loading");
    try {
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
      paintHosts(view.gltf.map((mount) => mount.canvas), VIEWPORT_LOAD_FAILED_TEXT, "error");
    } finally {
      if (gltfGate.isCurrent(token)) gltfLoading = false;
    }
  };

  const ensureAccess = async (): Promise<void> => {
    if (accessMounted || accessLoading || view.accessPlayback === null) return;
    accessLoading = true;
    const token = accessGate.begin();
    paintHosts([view.accessPlayback.mount.canvas], VIEWPORT_LOADING_TEXT, "loading");
    try {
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
      if (canvas) paintHosts([canvas], VIEWPORT_LOAD_FAILED_TEXT, "error");
    } finally {
      if (accessGate.isCurrent(token)) accessLoading = false;
    }
  };

  let geometryExportMounted = false;
  let geometryExportModule: Promise<typeof import("./ui/geometry-export-bar.ts")> | undefined;
  const loadGeometryExportModule = (): Promise<typeof import("./ui/geometry-export-bar.ts")> => {
    geometryExportModule ??= import("./ui/geometry-export-bar.ts").catch((error: unknown) => {
      geometryExportModule = undefined;
      throw error;
    });
    return geometryExportModule;
  };
  const ensureGeometryExport = async (): Promise<void> => {
    if (geometryExportMounted) return;
    try {
      const mod = await loadGeometryExportModule();
      mod.mountGeometryExportBar(view.geometryExportHost, view.geometryExport);
      geometryExportMounted = true;
    } catch {
      geometryExportMounted = false;
    }
  };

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
  let provenanceExportMounted = false;
  let provenanceExportModule: Promise<typeof import("./ui/provenance-export-bar.ts")> | undefined;
  const loadProvenanceExportModule = (): Promise<typeof import("./ui/provenance-export-bar.ts")> => {
    provenanceExportModule ??= import("./ui/provenance-export-bar.ts").catch((error: unknown) => {
      provenanceExportModule = undefined;
      throw error;
    });
    return provenanceExportModule;
  };
  const ensureProvenanceExport = async (): Promise<void> => {
    if (provenanceExportMounted) return;
    try {
      const mod = await loadProvenanceExportModule();
      mod.mountProvenanceExportBar(view.provenanceExportHost, view.provenanceExport);
      provenanceExportMounted = true;
    } catch {
      provenanceExportMounted = false;
    }
  };
  return (tree: TreeView): void => {
    if (tree === "basis") void ensureProvenanceExport();
  };
}

function bindLaunchExport(view: WorkbenchView): (tree: TreeView) => void {
  let launchExportModule: Promise<typeof import("./ui/launch-export-bar.ts")> | undefined;
  const loadLaunchExportModule = (): Promise<typeof import("./ui/launch-export-bar.ts")> => {
    launchExportModule ??= import("./ui/launch-export-bar.ts").catch((error: unknown) => {
      launchExportModule = undefined;
      throw error;
    });
    return launchExportModule;
  };
  const ensureLaunchExport = async (): Promise<void> => {
    const host = view.launchExportHost();
    const text = view.loaded.launchText;
    if (host === undefined || text === undefined) return;
    try {
      const mod = await loadLaunchExportModule();
      const current = view.launchExportHost();
      if (current !== host || view.loaded.launchText !== text) return;
      mod.mountLaunchExportBar(host, { text });
    } catch {
      // 导出栏加载失败时保留已发表卡片，不写出替代摘要。
    }
  };
  return (tree: TreeView): void => {
    if (tree === "launch") void ensureLaunchExport();
  };
}

function bindCoverageExport(view: WorkbenchView): (tree: TreeView) => void {
  let coverageExportModule: Promise<typeof import("./ui/coverage-export-bar.ts")> | undefined;
  const loadCoverageExportModule = (): Promise<typeof import("./ui/coverage-export-bar.ts")> => {
    coverageExportModule ??= import("./ui/coverage-export-bar.ts").catch((error: unknown) => {
      coverageExportModule = undefined;
      throw error;
    });
    return coverageExportModule;
  };
  const ensureCoverageExport = async (): Promise<void> => {
    const host = view.coverageExportHost();
    const text = view.loaded.coverageText;
    if (host === undefined || text === undefined) return;
    try {
      const mod = await loadCoverageExportModule();
      const current = view.coverageExportHost();
      if (current !== host || view.loaded.coverageText !== text) return;
      mod.mountCoverageExportBar(host, { text });
    } catch {
      // 导出栏加载失败时保留已发表卡片，不写出替代摘要。
    }
  };
  return (tree: TreeView): void => {
    if (tree === "coverage") void ensureCoverageExport();
  };
}

function bindISLExport(view: WorkbenchView): (tree: TreeView) => void {
  let islExportModule: Promise<typeof import("./ui/isl-export-bar.ts")> | undefined;
  const loadISLExportModule = (): Promise<typeof import("./ui/isl-export-bar.ts")> => {
    islExportModule ??= import("./ui/isl-export-bar.ts").catch((error: unknown) => {
      islExportModule = undefined;
      throw error;
    });
    return islExportModule;
  };
  const ensureISLExport = async (): Promise<void> => {
    const host = view.islExportHost();
    const text = view.loaded.islText;
    if (host === undefined || text === undefined) return;
    try {
      const mod = await loadISLExportModule();
      const current = view.islExportHost();
      if (current !== host || view.loaded.islText !== text) return;
      mod.mountISLExportBar(host, { text });
    } catch {
      // 导出栏加载失败时保留已发表卡片，不写出替代摘要。
    }
  };
  return (tree: TreeView): void => {
    if (tree === "isl") void ensureISLExport();
  };
}

function bindReferenceEclipseExport(view: WorkbenchView): (tree: TreeView) => void {
  let referenceEclipseExportModule: Promise<typeof import("./ui/reference-eclipse-export-bar.ts")> | undefined;
  const loadReferenceEclipseExportModule = (): Promise<typeof import("./ui/reference-eclipse-export-bar.ts")> => {
    referenceEclipseExportModule ??= import("./ui/reference-eclipse-export-bar.ts").catch((error: unknown) => {
      referenceEclipseExportModule = undefined;
      throw error;
    });
    return referenceEclipseExportModule;
  };
  const ensureReferenceEclipseExport = async (): Promise<void> => {
    const host = view.referenceEclipseExportHost();
    const text = view.loaded.referenceText;
    if (host === undefined || text === undefined) return;
    try {
      const mod = await loadReferenceEclipseExportModule();
      const current = view.referenceEclipseExportHost();
      if (current !== host || view.loaded.referenceText !== text) return;
      mod.mountReferenceEclipseExportBar(host, { text });
    } catch {
      // 导出栏加载失败时保留已发表卡片，不写出替代摘要。
    }
  };
  return (tree: TreeView): void => {
    if (tree === "records") void ensureReferenceEclipseExport();
  };
}

function bindValidationExport(view: WorkbenchView): (tree: TreeView) => void {
  let validationExportModule: Promise<typeof import("./ui/validation-export-bar.ts")> | undefined;
  const loadValidationExportModule = (): Promise<typeof import("./ui/validation-export-bar.ts")> => {
    validationExportModule ??= import("./ui/validation-export-bar.ts").catch((error: unknown) => {
      validationExportModule = undefined;
      throw error;
    });
    return validationExportModule;
  };
  const ensureValidationExport = async (): Promise<void> => {
    const host = view.validationExportHost();
    const text = view.loaded.validationText;
    if (host === undefined || text === undefined) return;
    try {
      const mod = await loadValidationExportModule();
      const current = view.validationExportHost();
      if (current !== host || view.loaded.validationText !== text) return;
      mod.mountValidationExportBar(host, { text });
    } catch {
      // 导出栏加载失败时保留已发表卡片，不写出替代摘要。
    }
  };
  return (tree: TreeView): void => {
    if (tree === "validation") void ensureValidationExport();
  };
}

function bindConductanceNetworkExport(view: WorkbenchView): (tree: TreeView) => void {
  let conductanceNetworkExportModule: Promise<typeof import("./ui/conductance-network-export-bar.ts")> | undefined;
  const loadConductanceNetworkExportModule = (): Promise<typeof import("./ui/conductance-network-export-bar.ts")> => {
    conductanceNetworkExportModule ??= import("./ui/conductance-network-export-bar.ts").catch((error: unknown) => {
      conductanceNetworkExportModule = undefined;
      throw error;
    });
    return conductanceNetworkExportModule;
  };
  const ensureConductanceNetworkExport = async (): Promise<void> => {
    const host = view.conductanceNetworkExportHost();
    const text = view.loaded.networkText;
    if (host === undefined || text === undefined) return;
    try {
      const mod = await loadConductanceNetworkExportModule();
      const current = view.conductanceNetworkExportHost();
      if (current !== host || view.loaded.networkText !== text) return;
      mod.mountConductanceNetworkExportBar(host, { text });
    } catch {
      // 导出栏加载失败时保留已发表卡片，不写出替代摘要。
    }
  };
  return (tree: TreeView): void => {
    if (tree === "conductance-network") void ensureConductanceNetworkExport();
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
  batchCompareJob = loadBatchCompare()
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
  sweepJob = loadSweepReports()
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
  sweepGridJob = loadSweepGrid()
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
    .then((reference) => {
      view.loaded.referenceText = reference.text;
      view.fillReference(reference.text);
      view.syncExport();
      remountReferenceEclipseExport();
    })
    .catch((error: unknown) => {
      referenceJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取地影参考";
      view.failReference(message);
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
    .then((text) => {
      view.loaded.launchText = text;
      view.fillLaunch(text);
      view.syncExport();
      remountLaunchExport();
    })
    .catch((error: unknown) => {
      launchJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取发射约束";
      view.failLaunch(message);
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
    .then((text) => {
      view.loaded.coverageText = text;
      view.fillCoverage(text);
      view.syncExport();
      remountCoverageExport();
    })
    .catch((error: unknown) => {
      coverageJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取覆盖与重访";
      view.failCoverage(message);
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
    .then((text) => {
      view.loaded.islText = text;
      view.fillISL(text);
      view.syncExport();
      remountISLExport();
    })
    .catch((error: unknown) => {
      islJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取星间视线";
      view.failISL(message);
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
    .then((text) => {
      view.loaded.validationText = text;
      view.fillValidation(text);
      view.syncExport();
      remountValidationExport();
    })
    .catch((error: unknown) => {
      validationJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取验证清单";
      view.failValidation(message);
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
    .then((text) => {
      view.loaded.networkText = text;
      view.fillNetwork(text);
      view.syncExport();
      remountConductanceNetworkExport();
    })
    .catch((error: unknown) => {
      networkJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取导热网络对照";
      view.failNetwork(message);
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
