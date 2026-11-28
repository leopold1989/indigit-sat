import { DISPLAY_FIXTURE_NOTICE, FIXTURE_COMMANDS } from "./labels.ts";
import { parseCompare } from "./parse-compare.ts";
import type { ScreenFixture } from "./types.ts";

/**
 * 首屏只读主对照原文和两份方案原文。
 * 构建与测试用的完整显示副本仍由 write-fixture 生成；浏览器不把它当作绘制门禁。
 * 这里只解析已经发表的命令行文本，不重算光照、地影、功率或温度。
 */
export async function loadFirstScreen(): Promise<ScreenFixture> {
  const [cliText, schemeAText, schemeBText, exportA, exportB] = await Promise.all([
    fetchFixtureText("fixtures/compare.txt"),
    fetchFixtureText("fixtures/scheme-a.json"),
    fetchFixtureText("fixtures/scheme-b.json"),
    fetchFixtureText("fixtures/export-a.txt"),
    fetchFixtureText("fixtures/export-b.txt"),
  ]);
  return {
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
  };
}

/** 取回夹具原文。调用方导出时使用这个字符串，不重新序列化。 */
export async function fetchFixtureText(path: string): Promise<string> {
  const url = publicUrl(path);
  const response = await fetch(url);
  if (!response.ok) throw new Error(`无法读取 ${url}（${String(response.status)}）`);
  return response.text();
}

export function publicUrl(path: string): string {
  const base = import.meta.env.BASE_URL;
  return `${base}${path.replace(/^\//, "")}`;
}
