import type { ParsedCompare } from "./types.ts";

export const DISPLAY_FIXTURE_NOTICE =
  "模拟/未验证显示夹具。光照、地影、功率裕度、温度包络、能量/功率账本、地影焦耳收支和 glTF 标记为 simulated。scientific_status 为 unverified。这些文件不是测量数据，也不是验证参考。浏览器不重新计算这些量，也不把焦耳加进功率裕度。";

export const GEOMETRY_AUTHORITY_NOTE =
  "几何权威是参数化方案。Three.js 场景图不是几何权威，glTF 只是显示副本。";

export const VIEWPORT_LIGHT_NOTE = "视口光照只用于看清网格，不是轨道光照估算。";

export function differenceIntro(parsed: ParsedCompare): string {
  if (parsed.differenceClass === "scheme") {
    return "这一列是方案差值，不是单因素结论。变化了哪些输入，以命令行的 changed_inputs 为准。";
  }
  if (parsed.differenceClass === "single_factor") {
    return `单因素对照。命令行给出的授权参数是 ${parsed.singleFactor}。`;
  }
  if (parsed.differenceClass === "named_case") {
    return `命名工况 ${parsed.analysisCaseLabel}（${parsed.analysisCase}）。初态是 ${parsed.caseBase}。因素和假定值来自命令行 case_factors。这不是单因素结论。`;
  }
  if (parsed.differenceClass === "none") {
    return "没有可比较的物理输入差。";
  }
  return `difference_class: ${parsed.differenceClass}`;
}

export function showsSimulatedBadge(parsed: ParsedCompare): boolean {
  if (parsed.outputMarking === "simulated") return true;
  return [...parsed.rows, ...parsed.auxiliary].some((row) => row.marking === "simulated");
}
