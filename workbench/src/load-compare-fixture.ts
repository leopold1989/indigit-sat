import { fetchFixtureText } from "./load-fixture.ts";
import { parseBatchCompare } from "./parse-batch-compare.ts";
import { parseSweep } from "./parse-sweep.ts";
import { parseSweepGrid } from "./parse-sweep-grid.ts";
import type { BatchCompareReport, SweepGridReport, SweepReport } from "./types.ts";

/**
 * `#compare` 打开后才读取的预计算夹具。
 * 只解析已经发表的字段，不重算光照、地影、功率或温度。
 * 首屏 `#access` 不加载本模块。
 */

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
