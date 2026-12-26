import { CASE_EXPORT_FILES, FACTOR_EXPORT_FILES } from "./export-view.ts";
import { lazyImport } from "./lazy-export-bind.ts";
import { fetchFixtureText } from "./load-fixture.ts";
import { caseKeyFromHash, factorKeyFromHash } from "./audit-keys.ts";
import { hashRouteSelector } from "./ui/hash-route.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import type { WorkbenchView } from "./render.ts";
import type { CaseFixture, FactorFixture } from "./types.ts";

const factorJobs = new Map<FactorKey, Promise<string>>();
const caseJobs = new Map<CaseKey, Promise<string>>();
const loadRenderAudit = lazyImport(() => import("./render-audit.ts"));
const loadParseCompare = lazyImport(() => import("./parse-compare.ts"));

export async function revealAuditHash(hash: string): Promise<void> {
  const factor = factorKeyFromHash(hash);
  const analysisCase = caseKeyFromHash(hash);
  if (factor !== undefined || analysisCase !== undefined) {
    try {
      const mod = await loadRenderAudit();
      if (location.hash !== hash) return;
      if (factor !== undefined) mod.revealFactorControl(factor);
      else if (analysisCase !== undefined) mod.revealCaseControl(analysisCase);
    } catch {
      // 账本滚动辅助没有载入。保留当前视图，不编造位置。
    }
    return;
  }
  if (hash.length > 1) {
    const selector = hashRouteSelector(hash);
    if (selector.length > 0) document.querySelector(selector)?.scrollIntoView();
  }
}

export async function loadFactor(view: WorkbenchView, key: FactorKey): Promise<void> {
  try {
    const text = await loadFactorText(key);
    const { parseCompare } = await loadParseCompare();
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

export async function loadCase(view: WorkbenchView, key: CaseKey): Promise<void> {
  try {
    const text = await loadCaseText(key);
    const { parseCompare } = await loadParseCompare();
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
