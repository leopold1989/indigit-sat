import { compareLeadPlaceholder } from "./render-placeholders.ts";
import type { CompareLeadMount } from "./render-compare.ts";
import { setShellStatus } from "./render-shell.ts";
import { COMPARE_LEAD_LOADING_TEXT } from "./render-texts.ts";
import type { CompareLeadModule } from "./render-types.ts";
import type { BranchRuntime } from "./render-branch-shared.ts";
import type { WorkbenchBranch } from "./render-branch-types.ts";

export function attachCompareBranch(
  runtime: BranchRuntime,
): Pick<
  WorkbenchBranch,
  | "armCompareLead"
  | "mountCompareLead"
  | "failCompareLead"
  | "compareLeadMounted"
  | "armBatchCompare"
  | "fillBatchCompare"
  | "failBatchCompare"
  | "armSweep"
  | "fillSweep"
  | "failSweep"
  | "armSweepGrid"
  | "fillSweepGrid"
  | "failSweepGrid"
> {
  const { host, compare, replaceCompareLead, replaceLeadChild } = runtime;
  let compareLeadReady = false;
  let compareLeadModule: CompareLeadModule | undefined;
  let batchCompareNode: HTMLElement | null = null;
  let sweepNode: HTMLElement | null = null;
  let sweepGridNode: HTMLElement | null = null;
  let batchCompareArmed = false;
  let sweepArmed = false;
  let sweepGridArmed = false;

  const readBriefState = () => ({
    batchCompare: host.briefs.batchCompare,
    sweepAltitude: host.briefs.sweepAltitude,
    sweepLtan: host.briefs.sweepLtan,
  });

  const applyMountedCompareFills = (): void => {
    if (!compareLeadReady || compareLeadModule === undefined) return;
    if (batchCompareNode !== null) {
      if (host.briefs.batchCompare.status === "loaded") {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareLoaded(host.briefs.batchCompare.value));
      } else if (host.briefs.batchCompare.status === "failed") {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareFailed(host.briefs.batchCompare.reason));
      } else if (batchCompareArmed) {
        setShellStatus(batchCompareNode, "batch-compare-status", "正在读取多方案权衡汇总…");
      }
    }
    if (sweepNode !== null) {
      if (host.briefs.sweepAltitude.status === "loaded" && host.briefs.sweepLtan.status === "loaded") {
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepLoaded(host.briefs.sweepAltitude.value, host.briefs.sweepLtan.value));
      } else if (host.briefs.sweepAltitude.status === "failed" || host.briefs.sweepLtan.status === "failed") {
        const reason = host.briefs.sweepAltitude.status === "failed" ? host.briefs.sweepAltitude.reason : host.briefs.sweepLtan.status === "failed" ? host.briefs.sweepLtan.reason : "无法读取参数扫频预览";
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepFailed(reason));
      } else if (sweepArmed) {
        setShellStatus(sweepNode, "sweep-preview-status", "正在读取参数扫频预览…");
      }
    }
    if (sweepGridNode !== null) {
      if (host.briefs.sweepGrid.status === "loaded") {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridLoaded(host.briefs.sweepGrid.value));
      } else if (host.briefs.sweepGrid.status === "failed") {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridFailed(host.briefs.sweepGrid.reason));
      } else if (sweepGridArmed) {
        setShellStatus(sweepGridNode, "sweep-grid-status", "正在读取二维权衡矩阵…");
      }
    }
  };

  return {
    armCompareLead: () => {
      if (compareLeadReady) return;
      replaceCompareLead(compareLeadPlaceholder(COMPARE_LEAD_LOADING_TEXT, "loading"));
    },
    mountCompareLead: (module) => {
      compareLeadModule = module;
      const mounted: CompareLeadMount = module.mountCompareLead(compare, host.fixture, readBriefState);
      batchCompareNode = mounted.batchCompareNode;
      sweepNode = mounted.sweepNode;
      sweepGridNode = mounted.sweepGridNode;
      replaceCompareLead(mounted.root);
      compareLeadReady = true;
      applyMountedCompareFills();
    },
    failCompareLead: (message) => {
      if (compareLeadReady) return;
      replaceCompareLead(compareLeadPlaceholder(message, "error"));
    },
    compareLeadMounted: () => compareLeadReady,
    armBatchCompare: () => {
      batchCompareArmed = true;
      if (batchCompareNode !== null) setShellStatus(batchCompareNode, "batch-compare-status", "正在读取多方案权衡汇总…");
    },
    fillBatchCompare: (report) => {
      host.briefs.batchCompare = { status: "loaded", value: report };
      batchCompareArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && batchCompareNode !== null) {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareLoaded(report));
      }
      host.syncProvenanceSummary();
    },
    failBatchCompare: (message) => {
      host.briefs.batchCompare = { status: "failed", reason: message };
      batchCompareArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && batchCompareNode !== null) {
        batchCompareNode = replaceLeadChild(batchCompareNode, compareLeadModule.renderBatchCompareFailed(message));
      }
      host.syncProvenanceSummary();
    },
    armSweep: () => {
      sweepArmed = true;
      if (sweepNode !== null) setShellStatus(sweepNode, "sweep-preview-status", "正在读取参数扫频预览…");
    },
    fillSweep: (altitude, ltan) => {
      host.briefs.sweepAltitude = { status: "loaded", value: altitude };
      host.briefs.sweepLtan = { status: "loaded", value: ltan };
      sweepArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepNode !== null) {
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepLoaded(altitude, ltan));
      }
      host.syncProvenanceSummary();
    },
    failSweep: (message) => {
      host.briefs.sweepAltitude = { status: "failed", reason: message };
      host.briefs.sweepLtan = { status: "failed", reason: message };
      sweepArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepNode !== null) {
        sweepNode = replaceLeadChild(sweepNode, compareLeadModule.renderSweepFailed(message));
      }
      host.syncProvenanceSummary();
    },
    armSweepGrid: () => {
      sweepGridArmed = true;
      if (sweepGridNode !== null) setShellStatus(sweepGridNode, "sweep-grid-status", "正在读取二维权衡矩阵…");
    },
    fillSweepGrid: (report) => {
      host.briefs.sweepGrid = { status: "loaded", value: report };
      sweepGridArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepGridNode !== null) {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridLoaded(report));
      }
      host.syncProvenanceSummary();
    },
    failSweepGrid: (message) => {
      host.briefs.sweepGrid = { status: "failed", reason: message };
      sweepGridArmed = false;
      if (compareLeadReady && compareLeadModule !== undefined && sweepGridNode !== null) {
        sweepGridNode = replaceLeadChild(sweepGridNode, compareLeadModule.renderSweepGridFailed(message));
      }
      host.syncProvenanceSummary();
    },
  };
}
