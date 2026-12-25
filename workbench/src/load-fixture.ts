import { DISPLAY_FIXTURE_NOTICE, FIXTURE_COMMANDS } from "./labels.ts";
import { parseAccessDocument, type AccessDocument } from "./parse-access.ts";
import { parseBatchCompare } from "./parse-batch-compare.ts";
import { parseCompare } from "./parse-compare.ts";
import { parseSweep } from "./parse-sweep.ts";
import { parseSweepGrid } from "./parse-sweep-grid.ts";
import type { BatchCompareReport, ScreenFixture, SweepGridReport, SweepReport } from "./types.ts";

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

/** 首屏并行读取的已知份数。进度只按已经完成的份数增加，不按时间填充。 */
export const FIRST_PAINT_STEPS = 6;

export async function loadFirstScreen(onStep?: (done: number, total: number) => void): Promise<FirstPaint> {
  let done = 0;
  const track = async <T>(job: Promise<T>): Promise<T> => {
    const value = await job;
    done += 1;
    onStep?.(done, FIRST_PAINT_STEPS);
    return value;
  };
  const [cliText, schemeAText, schemeBText, exportA, exportB, access] = await Promise.all([
    track(fetchFixtureText("fixtures/compare.txt")),
    track(fetchFixtureText("fixtures/scheme-a.json")),
    track(fetchFixtureText("fixtures/scheme-b.json")),
    track(fetchFixtureText("fixtures/export-a.txt")),
    track(fetchFixtureText("fixtures/export-b.txt")),
    track(loadAccessText()),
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

export const BATCH_COMPARE_FIXTURE = "fixtures/batch-compare.json";

/**
 * 读取 Go 预计算的多方案权衡 JSON。只解析已发表字段，不重算光照、地影、功率或温度。
 * 调用方导出时使用解析后的原文格子，不重新求解。
 */
export async function loadBatchCompare(): Promise<{ text: string; report: BatchCompareReport }> {
  const text = await fetchFixtureText(BATCH_COMPARE_FIXTURE);
  return { text, report: parseBatchCompare(text) };
}

export const SWEEP_ALTITUDE_FIXTURE = "fixtures/sweep-altitude.json";
export const SWEEP_LTAN_FIXTURE = "fixtures/sweep-ltan.json";

/**
 * 读取 Go 预计算的方案 A 扫频 JSON。只解析已发表字段，不重算光照、地影、功率或温度。
 * 调用方导出时使用解析后的原文格子，不重新求解。
 */
export async function loadSweepReports(): Promise<{ altitude: SweepReport; ltan: SweepReport }> {
  const [altitudeText, ltanText] = await Promise.all([
    fetchFixtureText(SWEEP_ALTITUDE_FIXTURE),
    fetchFixtureText(SWEEP_LTAN_FIXTURE),
  ]);
  const altitude = parseSweep(altitudeText);
  const ltan = parseSweep(ltanText);
  if (altitude.param !== "altitude_m") throw new Error("高度扫频夹具的参数不是 altitude_m");
  if (ltan.param !== "ltan_hours") throw new Error("LTAN 扫频夹具的参数不是 ltan_hours");
  return { altitude, ltan };
}

export const SWEEP_GRID_FIXTURE = "fixtures/sweep-grid-altitude-ltan.json";

/**
 * 读取 Go 预计算的方案 A 二维网格 JSON。只解析已发表字段，不重算光照、地影、功率或温度。
 * 调用方导出时使用解析后的原文格子，不重新求解。
 */
export async function loadSweepGrid(): Promise<{ text: string; report: SweepGridReport }> {
  const text = await fetchFixtureText(SWEEP_GRID_FIXTURE);
  const report = parseSweepGrid(text);
  if (report.x_param !== "altitude_m" || report.y_param !== "ltan_hours") {
    throw new Error("二维网格夹具的两轴不是 altitude_m 与 ltan_hours");
  }
  return { text, report };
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

/**
 * 把 public/ 下的相对路径接到 Vite 的 base。
 * 生产构建使用 `base: "./"`，因此夹具、glTF 和地球贴图相对当前页面目录解析，
 * 根路径 `/` 与子路径 `/demo/` 都能取到。BASE_URL 必须按原样读取，构建时才会被替换。
 */
export function publicUrl(path: string): string {
  const base = import.meta.env.BASE_URL;
  const prefix = base.endsWith("/") ? base : `${base}/`;
  return `${prefix}${path.replace(/^\//, "")}`;
}
