import { mountAccess } from "./access-view.ts";
import { CASE_EXPORT_FILES, FACTOR_EXPORT_FILES } from "./export-view.ts";
import type { AccessMount } from "./render-access.ts";
import { mountGltf } from "./gltf-view.ts";
import { fetchFixtureText, loadFirstScreen, publicUrl } from "./load-fixture.ts";
import { parseAccessDocument } from "./parse-access.ts";
import { parseCompare } from "./parse-compare.ts";
import { caseKeyFromHash, factorKeyFromHash } from "./partition.ts";
import type { CaseKey, FactorKey } from "./partition.ts";
import { revealCaseControl, revealFactorControl } from "./render-audit.ts";
import { renderLoadError, renderWorkbench } from "./render.ts";
import type { DeferredRequest, WorkbenchView } from "./render.ts";
import type { CaseFixture, FactorFixture } from "./types.ts";
import "./styles.css";

const root = document.querySelector("#app");
if (!(root instanceof HTMLElement)) {
  throw new Error("缺少 #app");
}

const queuedFactors: FactorKey[] = [];
const queuedCases: CaseKey[] = [];
const factorJobs = new Map<FactorKey, Promise<string>>();
const caseJobs = new Map<CaseKey, Promise<string>>();
let accessJob: Promise<void> | undefined;
let referenceJob: Promise<void> | undefined;
const request: DeferredRequest = {
  factor(key) {
    queuedFactors.push(key);
  },
  case(key) {
    queuedCases.push(key);
  },
};

try {
  const screen = await loadFirstScreen();
  const view = renderWorkbench(root, screen, request);
  for (const mount of view.gltf) {
    void mountGltf(mount);
  }
  request.factor = (key) => {
    void loadFactor(view, key);
  };
  request.case = (key) => {
    void loadCase(view, key);
  };
  for (const key of queuedFactors.splice(0)) request.factor(key);
  for (const key of queuedCases.splice(0)) request.case(key);
  const hash = window.location.hash;
  openDeferred(view, hash);
  const factor = factorKeyFromHash(hash);
  const analysisCase = caseKeyFromHash(hash);
  if (factor !== undefined) {
    revealFactorControl(factor);
  } else if (analysisCase !== undefined) {
    revealCaseControl(analysisCase);
  } else if (hash.length > 1) {
    document.querySelector(hash)?.scrollIntoView();
  }
  window.addEventListener("hashchange", () => {
    openDeferred(view, location.hash);
  });
} catch (error) {
  const message = error instanceof Error ? error.message : "无法读取显示夹具";
  renderLoadError(root, message);
}

function openDeferred(view: WorkbenchView, hash: string): void {
  const id = hash.startsWith("#") ? hash.slice(1) : hash;
  if (id === "access") void loadAccessInto(view);
  if (id === "reference-eclipse") void loadReferenceInto(view);
}

async function loadFactor(view: WorkbenchView, key: FactorKey): Promise<void> {
  try {
    const text = await loadFactorText(key);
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

async function loadCase(view: WorkbenchView, key: CaseKey): Promise<void> {
  try {
    const text = await loadCaseText(key);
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

async function loadAccessInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.accessText !== undefined) return;
  if (accessJob !== undefined) return accessJob;
  view.armAccess();
  accessJob = loadAccess()
    .then((access) => {
      view.loaded.accessText = access.text;
      const mount: AccessMount | null = view.fillAccess(access.doc, access.gltfUrl);
      if (mount) void mountAccess(mount, access.doc);
      view.syncExport();
    })
    .catch((error: unknown) => {
      accessJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取成像访问序列";
      view.failAccess(message);
      view.syncExport();
    });
  return accessJob;
}

async function loadReferenceInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.referenceText !== undefined) return;
  if (referenceJob !== undefined) return referenceJob;
  view.armReference();
  referenceJob = loadReferenceEclipse()
    .then((reference) => {
      view.loaded.referenceText = reference.text;
      view.fillReference(reference.text);
      view.syncExport();
    })
    .catch((error: unknown) => {
      referenceJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取地影参考";
      view.failReference(message);
      view.syncExport();
    });
  return referenceJob;
}

async function loadReferenceEclipse(): Promise<{ text: string }> {
  const url = publicUrl("fixtures/reference-eclipse.txt");
  const response = await fetch(url);
  if (!response.ok) throw new Error(`无法读取 ${url}（${String(response.status)}）`);
  return { text: await response.text() };
}

async function loadAccess(): Promise<{ doc: ReturnType<typeof parseAccessDocument>; text: string; gltfUrl: string }> {
  const url = publicUrl("fixtures/imaging-access.json");
  const response = await fetch(url);
  if (!response.ok) throw new Error(`无法读取 ${url}（${String(response.status)}）`);
  const text = await response.text();
  const parsed: unknown = JSON.parse(text);
  const doc = parseAccessDocument(parsed);
  return { doc, text, gltfUrl: publicUrl(`fixtures/${doc.scheme_id}.gltf`) };
}
