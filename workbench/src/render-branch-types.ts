import type { FullBriefFixtureState } from "./ui/full-brief.ts";
import type { GltfMount } from "./gltf-mount.ts";
import type { AccessFirstResult } from "./load-fixture.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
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
