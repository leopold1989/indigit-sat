import { DISPLAY_FIXTURE_NOTICE, FIXTURE_COMMANDS } from "./labels.ts";
import { parseAccessDocument, type AccessDocument } from "./parse-access.ts";
import { parseCompare } from "./parse-compare.ts";
import type { ScreenFixture } from "./types.ts";

/**
 * 首屏并行读取主对照原文、两份方案原文、两份 export 原文，以及成像访问原文。
 * 过境读失败时只记下错误，不挡主对照。构建用的完整显示副本不是这次读取的门禁。
 * 这里只解析已经发表的文本，不重算光照、地影、功率或温度。
 */
export interface AccessFirstPaint {
  ok: true;
  text: string;
  doc: AccessDocument;
}

export interface AccessFirstPaintFailure {
  ok: false;
  message: string;
}

export type AccessFirstResult = AccessFirstPaint | AccessFirstPaintFailure;

export interface FirstPaint {
  screen: ScreenFixture;
  access: AccessFirstResult;
}

export async function loadFirstScreen(): Promise<FirstPaint> {
  const [cliText, schemeAText, schemeBText, exportA, exportB, access] = await Promise.all([
    fetchFixtureText("fixtures/compare.txt"),
    fetchFixtureText("fixtures/scheme-a.json"),
    fetchFixtureText("fixtures/scheme-b.json"),
    fetchFixtureText("fixtures/export-a.txt"),
    fetchFixtureText("fixtures/export-b.txt"),
    loadAccessText(),
  ]);
  return {
    screen: {
      fixture: {
        role: "display_fixture",
        label: "模拟/未验证显示夹具",
        not_measured_data: true,
        not_validation_reference: true,
        scientific_status: "unverified",
        notice: DISPLAY_FIXTURE_NOTICE,
      },
      commands: [...FIXTURE_COMMANDS],
      cli_text: cliText,
      export_gltf: { scheme_a: exportA, scheme_b: exportB },
      gltf: { scheme_a: "fixtures/scheme-a.gltf", scheme_b: "fixtures/scheme-b.gltf" },
      compare: parseCompare(cliText),
      scheme_a: JSON.parse(schemeAText) as unknown,
      scheme_b: JSON.parse(schemeBText) as unknown,
      scheme_a_text: schemeAText,
      scheme_b_text: schemeBText,
    },
    access,
  };
}

/**
 * 成像访问单独捕获错误。失败时不编造数字，主对照的 Promise 仍可完成。
 * 导出使用这里读到的原文，不重新序列化。
 */
async function loadAccessText(): Promise<AccessFirstResult> {
  try {
    const text = await fetchFixtureText("fixtures/imaging-access.json");
    const parsed: unknown = JSON.parse(text);
    return { ok: true, text, doc: parseAccessDocument(parsed) };
  } catch (error) {
    const message = error instanceof Error ? error.message : "无法读取成像访问序列";
    return { ok: false, message };
  }
}

/** 取回夹具原文。调用方导出时使用这个字符串，不重新序列化。 */
export async function fetchFixtureText(path: string): Promise<string> {
  const url = publicUrl(path);
  let response: Response;
  try {
    response = await fetch(url);
  } catch {
    throw new Error(`无法读取 ${url}`);
  }
  if (!response.ok) throw new Error(`无法读取 ${url}（${String(response.status)}）`);
  return response.text();
}

export function publicUrl(path: string): string {
  const base = import.meta.env.BASE_URL;
  return `${base}${path.replace(/^\//, "")}`;
}
