import { mountAccess } from "./access-view.ts";
import { mountGltf } from "./gltf-view.ts";
import { loadDisplayFixture, publicUrl } from "./load-fixture.ts";
import { parseAccessDocument } from "./parse-access.ts";
import { caseKeyFromHash, factorKeyFromHash } from "./partition.ts";
import { revealCaseControl, revealFactorControl } from "./render-audit.ts";
import { renderLoadError, renderWorkbench } from "./render.ts";
import "./styles.css";

const root = document.querySelector("#app");
if (!(root instanceof HTMLElement)) {
  throw new Error("缺少 #app");
}

try {
  const fixture = await loadDisplayFixture();
  const access = await loadAccess();
  const reference = await loadReferenceEclipse();
  const view = renderWorkbench(root, fixture, access, reference);
  for (const mount of view.gltf) {
    void mountGltf(mount);
  }
  if (view.access && "doc" in access) {
    void mountAccess(view.access, access.doc);
  }
  const hash = window.location.hash;
  const factor = factorKeyFromHash(hash);
  const analysisCase = caseKeyFromHash(hash);
  if (factor !== undefined) {
    revealFactorControl(factor);
  } else if (analysisCase !== undefined) {
    revealCaseControl(analysisCase);
  } else if (hash.length > 1) {
    document.querySelector(hash)?.scrollIntoView();
  }
} catch (error) {
  const message = error instanceof Error ? error.message : "无法读取显示夹具";
  renderLoadError(root, message);
}

async function loadReferenceEclipse(): Promise<{ text: string } | { error: string }> {
  try {
    const url = publicUrl("fixtures/reference-eclipse.txt");
    const response = await fetch(url);
    if (!response.ok) throw new Error(`无法读取 ${url}（${String(response.status)}）`);
    return { text: await response.text() };
  } catch (error) {
    const message = error instanceof Error ? error.message : "无法读取地影参考";
    return { error: message };
  }
}

async function loadAccess(): Promise<{ doc: ReturnType<typeof parseAccessDocument>; text: string; gltfUrl: string } | { error: string }> {
  try {
    const url = publicUrl("fixtures/imaging-access.json");
    const response = await fetch(url);
    if (!response.ok) throw new Error(`无法读取 ${url}（${String(response.status)}）`);
    const text = await response.text();
    const parsed: unknown = JSON.parse(text);
    const doc = parseAccessDocument(parsed);
    return { doc, text, gltfUrl: publicUrl(`fixtures/${doc.scheme_id}.gltf`) };
  } catch (error) {
    const message = error instanceof Error ? error.message : "无法读取成像访问序列";
    return { error: message };
  }
}
