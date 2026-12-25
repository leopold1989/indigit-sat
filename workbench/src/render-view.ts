import type { LoadedExportText } from "./export-view.ts";
import type { AccessDocument } from "./parse-access.ts";
import type { WorkbenchNodes } from "./render-nodes.ts";
import { failedShell, setShellStatus } from "./render-shell.ts";
import type { CompareLeadModule, WorkbenchView } from "./render-types.ts";
import type { TreeView } from "./tree.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import type {
  BatchCompareReport,
  CaseFixture,
  FactorFixture,
  ParsedCompare,
  ScreenFixture,
  SweepGridReport,
  SweepReport,
} from "./types.ts";

interface WorkbenchBranchApi {
  fillFactor: (key: FactorKey, fixture: FactorFixture) => void;
  failFactor: (key: FactorKey, message: string) => void;
  fillCase: (key: CaseKey, fixture: CaseFixture) => void;
  failCase: (key: CaseKey, message: string) => void;
  auditViewsMounted: () => boolean;
  auditRecordsMounted: () => boolean;
  detailViewsMounted: () => boolean;
  accessViewsMounted: () => boolean;
  fillAccess: (doc: AccessDocument, gltfUrl: string) => Promise<import("./render-access.ts").AccessMount | null>;
  failAccess: (message: string) => Promise<void>;
  fillReference: (text: string) => Promise<void>;
  failReference: (message: string) => Promise<void>;
  fillLaunch: (text: string) => Promise<void>;
  fillCoverage: (text: string) => Promise<void>;
  fillNetwork: (text: string) => Promise<void>;
  fillISL: (text: string) => Promise<void>;
  fillValidation: (text: string) => Promise<void>;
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

export interface WorkbenchViewHost {
  fixture: ScreenFixture;
  compare: ParsedCompare;
  loaded: LoadedExportText;
  nodes: WorkbenchNodes;
  views: Record<TreeView, HTMLElement[]>;
  getBranch: () => WorkbenchBranchApi | undefined;
  ensureBranch: () => Promise<WorkbenchBranchApi>;
  pendingFactorFills: Array<{ key: FactorKey; fixture: FactorFixture }>;
  pendingFactorFails: Array<{ key: FactorKey; message: string }>;
  pendingCaseFills: Array<{ key: CaseKey; fixture: CaseFixture }>;
  pendingCaseFails: Array<{ key: CaseKey; message: string }>;
  ensureAuditViews: () => Promise<void>;
  ensureAuditRecords: () => Promise<void>;
  ensureDetailViews: () => Promise<void>;
  ensureAccessViews: () => Promise<void>;
  syncExport: () => void;
  treeViewListeners: Array<(view: TreeView) => void>;
}

export function createWorkbenchView(host: WorkbenchViewHost): WorkbenchView {
  const {
    fixture,
    compare,
    loaded,
    nodes,
    views,
    getBranch,
    ensureBranch,
    pendingFactorFills,
    pendingFactorFails,
    pendingCaseFills,
    pendingCaseFails,
    ensureAuditViews,
    ensureAuditRecords,
    ensureDetailViews,
    ensureAccessViews,
    syncExport,
    treeViewListeners,
  } = host;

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
      const hostEl = nodes.launchNode.querySelector("#launch-export");
      return hostEl instanceof HTMLElement ? hostEl : undefined;
    },
    coverageExportHost: () => {
      const hostEl = nodes.coverageNode.querySelector("#coverage-export");
      return hostEl instanceof HTMLElement ? hostEl : undefined;
    },
    islExportHost: () => {
      const hostEl = nodes.islNode.querySelector("#isl-export");
      return hostEl instanceof HTMLElement ? hostEl : undefined;
    },
    referenceEclipseExportHost: () => {
      const hostEl = nodes.referenceNode.querySelector("#reference-eclipse-export");
      return hostEl instanceof HTMLElement ? hostEl : undefined;
    },
    validationExportHost: () => {
      const hostEl = nodes.validationNode.querySelector("#validation-export");
      return hostEl instanceof HTMLElement ? hostEl : undefined;
    },
    conductanceNetworkExportHost: () => {
      const hostEl = nodes.networkNode.querySelector("#conductance-network-export");
      return hostEl instanceof HTMLElement ? hostEl : undefined;
    },
    loaded,
    syncExport,
    fillFactor: (key, item) => {
      const branch = getBranch();
      if (branch !== undefined) branch.fillFactor(key, item);
      else pendingFactorFills.push({ key, fixture: item });
    },
    failFactor: (key, message) => {
      const branch = getBranch();
      if (branch !== undefined) branch.failFactor(key, message);
      else pendingFactorFails.push({ key, message });
    },
    fillCase: (key, item) => {
      const branch = getBranch();
      if (branch !== undefined) branch.fillCase(key, item);
      else pendingCaseFills.push({ key, fixture: item });
    },
    failCase: (key, message) => {
      const branch = getBranch();
      if (branch !== undefined) branch.failCase(key, message);
      else pendingCaseFails.push({ key, message });
    },
    ensureAuditViews,
    auditViewsMounted: () => getBranch()?.auditViewsMounted() ?? false,
    ensureAuditRecords,
    auditRecordsMounted: () => getBranch()?.auditRecordsMounted() ?? false,
    ensureDetailViews,
    detailViewsMounted: () => getBranch()?.detailViewsMounted() ?? false,
    ensureAccessViews,
    accessViewsMounted: () => getBranch()?.accessViewsMounted() ?? false,
    ensureBranch: () => ensureBranch().then(() => undefined),
    armAccess: () => {
      setShellStatus(nodes.accessNode, "access-status", "正在读取成像访问原文…");
    },
    fillAccess: async (doc: AccessDocument, gltfUrl: string) => {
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
      const branch = getBranch();
      if (branch !== undefined) branch.armCompareLead();
      else void ensureBranch().then((mod) => {
        mod.armCompareLead();
      });
    },
    mountCompareLead: (module: CompareLeadModule) => {
      const branch = getBranch();
      if (branch !== undefined) branch.mountCompareLead(module);
      else void ensureBranch().then((mod) => {
        mod.mountCompareLead(module);
      });
    },
    failCompareLead: (message) => {
      const branch = getBranch();
      if (branch !== undefined) branch.failCompareLead(message);
      else void ensureBranch().then((mod) => {
        mod.failCompareLead(message);
      });
    },
    compareLeadMounted: () => getBranch()?.compareLeadMounted() ?? false,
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
