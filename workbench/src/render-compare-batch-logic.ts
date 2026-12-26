/**
 * `#compare` 四方案表列名、默认配对与差值状态文案。
 * 只读取已发表方案标识，不求解，不排名。
 */

import {
  BATCH_PAIR_DIFF_DEFAULT_BASE,
  BATCH_PAIR_DIFF_DEFAULT_COMPARE,
  BATCH_PAIR_DIFF_SAME_NOTE,
  type BatchPairDiffReport,
} from "./ui/batch-pair-diff.ts";
import type { CompareTableMetric } from "./ui/compare-focus.ts";

export const BATCH_COMPARE_METRIC_LABELS: Record<CompareTableMetric, string> = {
  scheme: "方案",
  altitude_m: "高度 m",
  ltan_hours: "LTAN h",
  illumination_sunlit_fraction: "日照分数",
  eclipse_duration_s: "地影时长 s",
  array_generation_w: "发电 W",
  bus_load_w: "母线负载 W",
  power_margin_w: "功率裕度 W",
  eclipse_verdict: "地影结论",
  body_temperature_envelope_low_k: "本体低 K",
  body_temperature_envelope_high_k: "本体高 K",
  array_temperature_envelope_low_k: "帆板低 K",
  array_temperature_envelope_high_k: "帆板高 K",
};

export function batchCompareMetricLabel(metric: CompareTableMetric): string {
  return BATCH_COMPARE_METRIC_LABELS[metric];
}

export function defaultBatchPairDiffIds(
  options: readonly { schemeId: string }[],
): { baseId: string; compareId: string } {
  const baseId = options.some((item) => item.schemeId === BATCH_PAIR_DIFF_DEFAULT_BASE)
    ? BATCH_PAIR_DIFF_DEFAULT_BASE
    : (options[0]?.schemeId ?? BATCH_PAIR_DIFF_DEFAULT_BASE);
  const compareId = options.some((item) => item.schemeId === BATCH_PAIR_DIFF_DEFAULT_COMPARE)
    ? BATCH_PAIR_DIFF_DEFAULT_COMPARE
    : (options[1]?.schemeId ?? options[0]?.schemeId ?? BATCH_PAIR_DIFF_DEFAULT_COMPARE);
  return { baseId, compareId };
}

export function batchPairDiffStatusText(pair: BatchPairDiffReport): string {
  return pair.sameScheme
    ? BATCH_PAIR_DIFF_SAME_NOTE
    : `当前对照 ${pair.base.schemeName} 与 ${pair.compare.schemeName}。差值是中立的对比 − 基准。`;
}
