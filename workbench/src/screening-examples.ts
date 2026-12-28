/** 渲染器与离线发布检查共用示例清单。文件路径相对 fixtures/screening/，不含 .json。 */
export const screeningExamples = [
  ["pair-ltan", "3U 与 6U · 地方时对照", ["pair/sweep-3u-ltan", "pair/sweep-6u-ltan"]],
  ["pair-grid", "3U 与 6U · 高度与地方时对照", ["pair/sweep-grid-3u", "pair/sweep-grid-6u"]],
  ["pair-checks", "3U 与 6U · 单项判定差异", ["pair/checks-3u", "pair/checks-6u"]],
  ["scheme-3u-dd", "3U · 地方时扫频", ["scheme-3u-dd"]],
  ["grid-3u", "3U · 高度与地方时网格", ["grid-3u"]],
  ["scheme-6u-dd", "6U · 地方时扫频", ["scheme-6u-dd"]],
  ["scheme-a", "方案 A · 地方时扫频", ["scheme-a"]],
] as const;
