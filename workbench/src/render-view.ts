import type { CompareLeadModule } from "./render-types.ts";
import type { WorkbenchView, WorkbenchViewHost } from "./render-view-types.ts";
import { geometryExportPayload, provenanceExportPayload, queryExportHost } from "./render-view-export.ts";
import { workbenchViewSecondary } from "./render-view-secondary.ts";

export type { WorkbenchViewHost } from "./render-view-types.ts";

export function createWorkbenchView(host: WorkbenchViewHost): WorkbenchView {
  const {
    loaded,
    nodes,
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
    geometryExport: geometryExportPayload(host),
    get provenanceExportHost() {
      return nodes.provenanceExportHost;
    },
    provenanceExport: provenanceExportPayload(host),
    launchExportHost: () => queryExportHost(nodes.launchNode, "#launch-export"),
    coverageExportHost: () => queryExportHost(nodes.coverageNode, "#coverage-export"),
    islExportHost: () => queryExportHost(nodes.islNode, "#isl-export"),
    referenceEclipseExportHost: () => queryExportHost(nodes.referenceNode, "#reference-eclipse-export"),
    validationExportHost: () => queryExportHost(nodes.validationNode, "#validation-export"),
    conductanceNetworkExportHost: () => queryExportHost(nodes.networkNode, "#conductance-network-export"),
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
    ...workbenchViewSecondary(host),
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
