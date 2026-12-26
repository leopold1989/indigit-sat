import { createOnceLazyMount, lazyImport, mountTextExportIfCurrent } from "./lazy-export-bind.ts";
import type { TreeView } from "./tree.ts";
import type { WorkbenchView } from "./render.ts";

let remountLaunchExport = (): void => undefined;
let remountCoverageExport = (): void => undefined;
let remountISLExport = (): void => undefined;
let remountReferenceEclipseExport = (): void => undefined;
let remountValidationExport = (): void => undefined;
let remountConductanceNetworkExport = (): void => undefined;

export function remountLaunchExportBar(): void {
  remountLaunchExport();
}

export function remountCoverageExportBar(): void {
  remountCoverageExport();
}

export function remountISLExportBar(): void {
  remountISLExport();
}

export function remountReferenceEclipseExportBar(): void {
  remountReferenceEclipseExport();
}

export function remountValidationExportBar(): void {
  remountValidationExport();
}

export function remountConductanceNetworkExportBar(): void {
  remountConductanceNetworkExport();
}

export function bindProvenanceExport(view: WorkbenchView): (tree: TreeView) => void {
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

export function bindLaunchExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadLaunchExportModule = lazyImport(() => import("./ui/launch-export-bar.ts"));
  const sync = (tree: TreeView): void => {
    if (tree === "launch") {
      void mountTextExportIfCurrent(
        loadLaunchExportModule,
        () => view.launchExportHost(),
        () => view.loaded.launchText,
        (mod, host, text) => mod.mountLaunchExportBar(host, { text }),
      );
    }
  };
  remountLaunchExport = () => sync("launch");
  return sync;
}

export function bindCoverageExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadCoverageExportModule = lazyImport(() => import("./ui/coverage-export-bar.ts"));
  const sync = (tree: TreeView): void => {
    if (tree === "coverage") {
      void mountTextExportIfCurrent(
        loadCoverageExportModule,
        () => view.coverageExportHost(),
        () => view.loaded.coverageText,
        (mod, host, text) => mod.mountCoverageExportBar(host, { text }),
      );
    }
  };
  remountCoverageExport = () => sync("coverage");
  return sync;
}

export function bindISLExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadISLExportModule = lazyImport(() => import("./ui/isl-export-bar.ts"));
  const sync = (tree: TreeView): void => {
    if (tree === "isl") {
      void mountTextExportIfCurrent(
        loadISLExportModule,
        () => view.islExportHost(),
        () => view.loaded.islText,
        (mod, host, text) => mod.mountISLExportBar(host, { text }),
      );
    }
  };
  remountISLExport = () => sync("isl");
  return sync;
}

export function bindReferenceEclipseExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadReferenceEclipseExportModule = lazyImport(() => import("./ui/reference-eclipse-export-bar.ts"));
  const sync = (tree: TreeView): void => {
    if (tree === "records") {
      void mountTextExportIfCurrent(
        loadReferenceEclipseExportModule,
        () => view.referenceEclipseExportHost(),
        () => view.loaded.referenceText,
        (mod, host, text) => mod.mountReferenceEclipseExportBar(host, { text }),
      );
    }
  };
  remountReferenceEclipseExport = () => sync("records");
  return sync;
}

export function bindValidationExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadValidationExportModule = lazyImport(() => import("./ui/validation-export-bar.ts"));
  const sync = (tree: TreeView): void => {
    if (tree === "validation") {
      void mountTextExportIfCurrent(
        loadValidationExportModule,
        () => view.validationExportHost(),
        () => view.loaded.validationText,
        (mod, host, text) => mod.mountValidationExportBar(host, { text }),
      );
    }
  };
  remountValidationExport = () => sync("validation");
  return sync;
}

export function bindConductanceNetworkExport(view: WorkbenchView): (tree: TreeView) => void {
  const loadConductanceNetworkExportModule = lazyImport(() => import("./ui/conductance-network-export-bar.ts"));
  const sync = (tree: TreeView): void => {
    if (tree === "conductance-network") {
      void mountTextExportIfCurrent(
        loadConductanceNetworkExportModule,
        () => view.conductanceNetworkExportHost(),
        () => view.loaded.networkText,
        (mod, host, text) => mod.mountConductanceNetworkExportBar(host, { text }),
      );
    }
  };
  remountConductanceNetworkExport = () => sync("conductance-network");
  return sync;
}
