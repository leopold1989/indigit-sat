import { lazyImport } from "./lazy-export-bind.ts";
import { attachAuditBranch } from "./render-branch-audit.ts";
import { attachCompareBranch } from "./render-branch-compare.ts";
import { attachDetailBranch } from "./render-branch-detail.ts";
import { attachSecondaryBranch } from "./render-branch-secondary.ts";
import { createBranchRuntime } from "./render-branch-shared.ts";
import type { WorkbenchBranch, WorkbenchBranchHost } from "./render-branch-types.ts";

export type { AccessPlayback, WorkbenchBranch, WorkbenchBranchHost } from "./render-branch-types.ts";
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

const loadSecondaryAudit = lazyImport(() => import("./render-secondary.ts"));
const loadAuditViews = lazyImport(() => import("./render-audit-views.ts"));
const loadRenderAudit = lazyImport(() => import("./render-audit.ts"));
const loadDetailViews = lazyImport(() => import("./render-detail-views.ts"));
const loadRenderAccess = lazyImport(() => import("./render-access.ts"));
const loadPartition = lazyImport(() => import("./partition.ts"));

export function createWorkbenchBranch(host: WorkbenchBranchHost): WorkbenchBranch {
  const runtime = createBranchRuntime(host);
  return {
    ...attachAuditBranch(runtime, { loadAuditViews, loadRenderAudit, loadPartition }),
    ...attachDetailBranch(runtime, { loadDetailViews, loadRenderAccess }),
    ...attachSecondaryBranch(runtime, { loadSecondaryAudit }),
    ...attachCompareBranch(runtime),
  };
}
