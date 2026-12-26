import type { LoadedExportText } from "./export-view.ts";
import type { AccessDocument } from "./parse-access.ts";
import type { WorkbenchNodes } from "./render-nodes.ts";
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

export interface WorkbenchBranchApi {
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

export type { WorkbenchView };