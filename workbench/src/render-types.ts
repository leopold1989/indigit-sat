import type { GltfMount } from "./gltf-mount.ts";
import type { LoadedExportText } from "./export-view.ts";
import type { AccessDocument } from "./parse-access.ts";
import type { AccessMount } from "./render-access.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import type { TreeView } from "./tree.ts";
import type {
  BatchCompareReport,
  CaseFixture,
  FactorFixture,
  ProvenanceItem,
  SweepGridReport,
  SweepReport,
} from "./types.ts";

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
