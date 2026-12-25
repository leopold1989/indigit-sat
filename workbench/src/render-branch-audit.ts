import { h } from "./dom.ts";
import { caseKeyFromHash, factorKeyFromHash } from "./audit-keys.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import { replaceAuditPlaceholder, replaceRecordsPlaceholder } from "./render-placeholders.ts";
import { failedShell } from "./render-shell.ts";
import type { CaseFixture, FactorFixture } from "./types.ts";
import {
  AUDIT_RECORDS_FAILED_TEXT,
  AUDIT_RECORDS_LOADING_TEXT,
  AUDIT_VIEWS_FAILED_TEXT,
  AUDIT_VIEWS_LOADING_TEXT,
} from "./render-texts.ts";
import type { BranchRuntime } from "./render-branch-shared.ts";
import type { WorkbenchBranch } from "./render-branch-types.ts";

export interface AuditBranchLoaders {
  loadAuditViews: () => Promise<typeof import("./render-audit-views.ts")>;
  loadRenderAudit: () => Promise<typeof import("./render-audit.ts")>;
  loadPartition: () => Promise<typeof import("./partition.ts")>;
}

export function attachAuditBranch(
  runtime: BranchRuntime,
  loaders: AuditBranchLoaders,
): Pick<
  WorkbenchBranch,
  | "ensureAuditViews"
  | "auditViewsMounted"
  | "ensureAuditRecords"
  | "auditRecordsMounted"
  | "fillFactor"
  | "failFactor"
  | "fillCase"
  | "failCase"
> {
  const { host, compare, nodes, replaceCompareChild, replaceRecordsChild } = runtime;
  let factorsFill: ((key: FactorKey, fixture: FactorFixture) => void) | undefined;
  let factorsFail: ((key: FactorKey, message: string) => void) | undefined;
  let casesFill: ((key: CaseKey, fixture: CaseFixture) => void) | undefined;
  let casesFail: ((key: CaseKey, message: string) => void) | undefined;
  let auditViewsReady = false;
  let auditViewsJob: Promise<void> | undefined;
  const pendingFactorFills: Array<{ key: FactorKey; fixture: FactorFixture }> = [];
  const pendingFactorFails: Array<{ key: FactorKey; message: string }> = [];
  const pendingCaseFills: Array<{ key: CaseKey; fixture: CaseFixture }> = [];
  const pendingCaseFails: Array<{ key: CaseKey; message: string }> = [];
  let auditRecordsReady = false;
  let auditRecordsJob: Promise<void> | undefined;
  let auditRecordsGeneration = 0;

  const applyPendingAuditFills = (): void => {
    if (factorsFill !== undefined) {
      for (const item of pendingFactorFills.splice(0)) factorsFill(item.key, item.fixture);
      if (factorsFail !== undefined) {
        for (const item of pendingFactorFails.splice(0)) factorsFail(item.key, item.message);
      }
    }
    if (casesFill !== undefined) {
      for (const item of pendingCaseFills.splice(0)) casesFill(item.key, item.fixture);
      if (casesFail !== undefined) {
        for (const item of pendingCaseFails.splice(0)) casesFail(item.key, item.message);
      }
    }
  };

  const revealAuditHash = (): void => {
    const factor = factorKeyFromHash(location.hash);
    const analysisCase = caseKeyFromHash(location.hash);
    if (factor === undefined && analysisCase === undefined) return;
    const requested = location.hash;
    void loaders.loadRenderAudit()
      .then((mod) => {
        if (location.hash !== requested) return;
        if (factor !== undefined) mod.revealFactorControl(factor);
        else if (analysisCase !== undefined) mod.revealCaseControl(analysisCase);
      })
      .catch(() => undefined);
  };

  const failAuditViews = (): void => {
    const retry = (): void => {
      auditViewsJob = undefined;
      void ensureAuditViews();
    };
    const nextFactors = failedShell("factors", "只改一项", AUDIT_VIEWS_FAILED_TEXT, "card-span-6", retry);
    const nextCases = failedShell("cases", "工况", AUDIT_VIEWS_FAILED_TEXT, "card-span-6", retry);
    replaceCompareChild(nodes.factorsNode, nextFactors);
    replaceCompareChild(nodes.casesNode, nextCases);
    nodes.factorsNode = nextFactors;
    nodes.casesNode = nextCases;
  };

  const ensureAuditViews = (): Promise<void> => {
    if (auditViewsReady) return Promise.resolve();
    if (auditViewsJob !== undefined) return auditViewsJob;
    nodes.factorsNode = replaceAuditPlaceholder(nodes.factorsNode, "factors", "只改一项", AUDIT_VIEWS_LOADING_TEXT, replaceCompareChild);
    nodes.casesNode = replaceAuditPlaceholder(nodes.casesNode, "cases", "工况", AUDIT_VIEWS_LOADING_TEXT, replaceCompareChild);
    auditViewsJob = loaders.loadAuditViews()
      .then((mod) => {
        const factors = mod.factorSection((key) => {
          host.request.factor(key);
        });
        const cases = mod.caseSection((key) => {
          host.request.case(key);
        });
        replaceCompareChild(nodes.factorsNode, factors.section);
        replaceCompareChild(nodes.casesNode, cases.section);
        nodes.factorsNode = factors.section;
        nodes.casesNode = cases.section;
        factorsFill = factors.fill;
        factorsFail = factors.fail;
        casesFill = cases.fill;
        casesFail = cases.fail;
        auditViewsReady = true;
        applyPendingAuditFills();
        revealAuditHash();
      })
      .catch(() => {
        auditViewsJob = undefined;
        failAuditViews();
      });
    return auditViewsJob;
  };

  const failAuditRecords = (): void => {
    const retry = (): void => {
      auditRecordsJob = undefined;
      void ensureAuditRecords();
    };
    const nextLedger = failedShell("ledger", "瓦特账本", AUDIT_RECORDS_FAILED_TEXT, "card-span-6", retry);
    const nextUnchanged = failedShell("unchanged", "不变的量", AUDIT_RECORDS_FAILED_TEXT, "card-span-6", retry);
    const nextDomains = failedShell("domains", "适用域", AUDIT_RECORDS_FAILED_TEXT, "card-span-6", retry);
    const nextRefinement = failedShell("refinement", "一轨采样与时间细化", AUDIT_RECORDS_FAILED_TEXT, "card-span-6", retry);
    const nextOther = failedShell("value-other", "对照量", AUDIT_RECORDS_FAILED_TEXT, "card-span-3", retry);
    const nextAuxiliary = failedShell("value-auxiliary", "辅助输出", AUDIT_RECORDS_FAILED_TEXT, "card-span-3", retry);
    replaceRecordsChild(nodes.ledgerNode, nextLedger);
    replaceRecordsChild(nodes.unchangedNode, nextUnchanged);
    replaceRecordsChild(nodes.domainsNode, nextDomains);
    replaceRecordsChild(nodes.refinementNode, nextRefinement);
    replaceRecordsChild(nodes.otherValueNode, nextOther);
    replaceRecordsChild(nodes.auxiliaryNode, nextAuxiliary);
    nodes.ledgerNode = nextLedger;
    nodes.unchangedNode = nextUnchanged;
    nodes.domainsNode = nextDomains;
    nodes.refinementNode = nextRefinement;
    nodes.otherValueNode = nextOther;
    nodes.auxiliaryNode = nextAuxiliary;
  };

  const ensureAuditRecords = (): Promise<void> => {
    if (auditRecordsReady) return Promise.resolve();
    if (auditRecordsJob !== undefined) return auditRecordsJob;
    const generation = ++auditRecordsGeneration;
    nodes.ledgerNode = replaceRecordsPlaceholder(nodes.ledgerNode, "ledger", "瓦特账本", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    nodes.unchangedNode = replaceRecordsPlaceholder(nodes.unchangedNode, "unchanged", "不变的量", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    nodes.domainsNode = replaceRecordsPlaceholder(nodes.domainsNode, "domains", "适用域", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    nodes.refinementNode = replaceRecordsPlaceholder(nodes.refinementNode, "refinement", "一轨采样与时间细化", AUDIT_RECORDS_LOADING_TEXT, "card-span-6", replaceRecordsChild);
    nodes.otherValueNode = replaceRecordsPlaceholder(nodes.otherValueNode, "value-other", "对照量", AUDIT_RECORDS_LOADING_TEXT, "card-span-3", replaceRecordsChild);
    nodes.auxiliaryNode = replaceRecordsPlaceholder(nodes.auxiliaryNode, "value-auxiliary", "辅助输出", AUDIT_RECORDS_LOADING_TEXT, "card-span-3", replaceRecordsChild);
    auditRecordsJob = Promise.all([loaders.loadRenderAudit(), loaders.loadPartition()])
      .then(([mod, partition]) => {
        if (generation !== auditRecordsGeneration) return;
        const nextLedger = mod.ledgerCard(compare);
        const supporting = mod.supportingCards(compare);
        const nextUnchanged = supporting[0];
        const nextDomains = supporting[1];
        const nextRefinement = supporting[2];
        if (nextUnchanged === undefined || nextDomains === undefined || nextRefinement === undefined) {
          throw new Error(AUDIT_RECORDS_FAILED_TEXT);
        }
        const nextOther = h("section", { className: "card card-span-3" }, [
          mod.quantitySheet(
            "对照量",
            "命令行 value 段里除温度包络以外的行。温度在温度包络卡片。列入 unchanged_quantities 的差值写成不变。标记列是命令行原文。",
            partition.otherValueRows(compare.rows),
            compare,
            "h2",
          ),
        ]);
        const nextAuxiliary = h("section", { className: "card card-span-3" }, [
          mod.quantitySheet(
            "辅助输出",
            "命令行 auxiliary 段。差值仍是方案 B 减方案 A。辅助输出不加入账本合计。列入 unchanged_quantities 的差值写成不变。",
            compare.auxiliary,
            compare,
            "h2",
          ),
        ]);
        replaceRecordsChild(nodes.ledgerNode, nextLedger);
        replaceRecordsChild(nodes.unchangedNode, nextUnchanged);
        replaceRecordsChild(nodes.domainsNode, nextDomains);
        replaceRecordsChild(nodes.refinementNode, nextRefinement);
        replaceRecordsChild(nodes.otherValueNode, nextOther);
        replaceRecordsChild(nodes.auxiliaryNode, nextAuxiliary);
        nodes.ledgerNode = nextLedger;
        nodes.unchangedNode = nextUnchanged;
        nodes.domainsNode = nextDomains;
        nodes.refinementNode = nextRefinement;
        nodes.otherValueNode = nextOther;
        nodes.auxiliaryNode = nextAuxiliary;
        auditRecordsReady = true;
      })
      .catch(() => {
        if (generation !== auditRecordsGeneration) return;
        auditRecordsJob = undefined;
        failAuditRecords();
      });
    return auditRecordsJob;
  };

  return {
    ensureAuditViews,
    auditViewsMounted: () => auditViewsReady,
    ensureAuditRecords,
    auditRecordsMounted: () => auditRecordsReady,
    fillFactor: (key, fixture) => {
      if (factorsFill !== undefined) factorsFill(key, fixture);
      else pendingFactorFills.push({ key, fixture });
    },
    failFactor: (key, message) => {
      if (factorsFail !== undefined) factorsFail(key, message);
      else pendingFactorFails.push({ key, message });
    },
    fillCase: (key, fixture) => {
      if (casesFill !== undefined) casesFill(key, fixture);
      else pendingCaseFills.push({ key, fixture });
    },
    failCase: (key, message) => {
      if (casesFail !== undefined) casesFail(key, message);
      else pendingCaseFails.push({ key, message });
    },
  };
}
