/* eslint-disable */
// @ts-nocheck
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { BATCH_COMPARE_CSV_FILENAME, formatBatchCompareCsv, formatBatchCompareMarkdown } from "./batch-compare-export.ts";
import { COMPARE_BRIEF_FILENAME, COMPARE_BRIEF_KEY_NAMES, formatCompareBrief } from "./compare-export.ts";
import { FULL_BRIEF_FILENAME, formatFullEngineeringBriefMarkdown } from "./ui/full-brief.ts";
import {
  AUTHORIZED_FACTOR_COUNT,
  PROVENANCE_SUMMARY_TITLE,
  buildProvenanceSummary,
  fixtureStatusText,
  identityPrefix,
} from "./ui/provenance-summary.ts";
import { parseBatchCompare } from "./parse-batch-compare.ts";
import { parseSweep } from "./parse-sweep.ts";
import { parseSweepGrid } from "./parse-sweep-grid.ts";
import {
  buildSweepGridMatrix,
  formatSweepGridCellDetail,
  formatSweepGridCsv,
  formatSweepGridMetricMarkdown,
  moveSweepGridSelection,
  publishedSweepGridCell,
  sweepGridCrosshairKind,
  sweepGridExtremaIndexes,
  sweepGridExtremaLabel,
  sweepGridExtremaMarks,
  sweepGridHeaderCrosshair,
  sweepGridMetricUnit,
  sweepGridMetricValue,
  sweepGridNormalize,
  SWEEP_GRID_CSV_FILENAME,
  SWEEP_GRID_CSV_HEADER,
  SWEEP_GRID_DETAIL_HONESTY,
  SWEEP_GRID_METRICS,
} from "./sweep-grid-export.ts";
import {
  SWEEP_GRID_MARKDOWN_HONESTY,
  SWEEP_GRID_MARKDOWN_MISSING,
  buildSweepGridSelectedCellSummary,
  formatSweepGridCopyMarkdown,
  formatSweepGridSelectedCellDetail,
  sweepGridBaselineRef,
} from "./ui/sweep-grid-markdown.ts";
import {
  formatSweepCsv,
  formatSweepMarkdown,
  publishedSweepCell,
  SWEEP_ALTITUDE_CSV_FILENAME,
  SWEEP_CSV_HEADER,
  SWEEP_LTAN_CSV_FILENAME,
  sweepCsvFilename,
} from "./sweep-export.ts";
import {
  formatSweepFocusMarkdown,
  formatSweepPointDetail,
  isSweepPointNavKey,
  moveSweepPointSelection,
  sweepPointShownValue,
  SWEEP_POINT_DETAIL_HONESTY,
  SWEEP_POINT_DETAIL_IDLE,
} from "./ui/sweep-point-focus.ts";
import {
  FACTOR_FILTER_ALL,
  FACTOR_FILTER_TOTAL,
  factorFilterCatalog,
  factorFilterDomains,
  factorFilterIsActive,
  factorHitCounter,
  filterFactors,
} from "./factor-filter.ts";
import { FACTOR_GROUPS, FACTOR_VIEWS } from "./partition.ts";
import { parseCompare } from "./parse-compare.ts";
import {
  buildSweepTrendChartModel,
  parsePublishedFinite,
  renderSweepTrendCharts,
  renderSweepTrendSvg,
  svgHasNonFinite,
  sweepTrendChartsFromReport,
  SWEEP_TREND_EMPTY_TEXT,
} from "./ui/sweep-trend-chart.ts";
import {
  createLoadGate,
  hashNeedsThree,
  treeViewNeedsAccess,
  treeViewNeedsGltf,
  VIEWPORT_LOAD_FAILED_TEXT,
  VIEWPORT_LOADING_TEXT,
  WEBGL_CONTEXT_LOST_TEXT,
  WEBGL_UNAVAILABLE_TEXT,
} from "./viewport-load.ts";
import {
  ACCESS_DEFAULT_CAMERA_PRESET,
  VIEWPORT_RESET_ANNOUNCEMENT,
  cameraPosesEqual,
  defaultGeometryCameraPose,
  geometryFitRadius,
  resetAccessCameraPreset,
  resetCameraPose,
  shouldResetViewportOnKey,
} from "./viewport-camera.ts";
import {
  GEOMETRY_VIEWPORT_HONESTY_NOTE,
  ORBIT_VIEWPORT_HONESTY_NOTE,
} from "./labels.ts";
import { reduceGpuPhase } from "./webgl-guard.ts";
import {
  COMPARE_FOCUS_ALL,
  COMPARE_FOCUS_ENERGY,
  COMPARE_FOCUS_OPTIONS,
  COMPARE_FOCUS_ORBIT,
  COMPARE_FOCUS_THERMAL,
  COMPARE_TABLE_METRICS,
  compareFocusMetrics,
  compareMetricDimension,
  compareMetricVisible,
} from "./ui/compare-focus.ts";
import {
  COMPARE_DELTA_FOCUS_ATTITUDE,
  COMPARE_DELTA_MARKDOWN_HONESTY,
  COMPARE_DELTA_MARKDOWN_MISSING,
  compareDeltaKeyNames,
  formatCompareDeltaMarkdown,
} from "./ui/compare-delta-markdown.ts";
import {
  BATCH_COMPARE_SORT_ASCENDING,
  BATCH_COMPARE_SORT_DEFAULT,
  BATCH_COMPARE_SORT_DESCENDING,
  BATCH_COMPARE_SORT_NONE,
  batchCompareAriaSort,
  batchCompareSortAnnouncement,
  isBatchCompareDefaultOrder,
  nextBatchCompareSort,
  parseBatchComparePublishedNumber,
  restoreBatchCompareSort,
  sortBatchCompareRows,
  toggleBatchCompareRowFocus,
} from "./ui/batch-compare-sort.ts";
import {
  BATCH_COMPARE_COLUMN_VIEW_ALL,
  BATCH_COMPARE_COLUMN_VIEW_CORE,
  BATCH_COMPARE_COLUMN_VIEW_OPTIONS,
  BATCH_COMPARE_CORE_METRICS,
  batchCompareColumnViewAnnouncement,
  batchCompareColumnVisible,
  batchCompareExtremaByScheme,
  batchCompareExtremaIndexes,
  batchCompareExtremaLabel,
  batchCompareExtremaMarks,
  batchCompareExtremaMarksForMetric,
  batchCompareExtremaTitle,
  batchCompareVisibleMetrics,
  parseBatchCompareExtremaNumber,
  reconcileBatchCompareSortForColumnView,
} from "./ui/batch-compare-view.ts";
import {
  SHORTCUT_BINDINGS,
  decideShortcutHelpAction,
  isEditableShortcutTarget,
  isHelpToggleKey,
  nextShortcutHelpOpen,
} from "./ui/shortcut-help.ts";
import {
  METRIC_COPY_HONESTY,
  formatCompareMetricCopyFromParsed,
  formatCompareMetricCopyLine,
} from "./ui/metric-copy.ts";
import {
  TABLE_SCROLL_CLASS,
  TABLE_SCROLL_FALLBACK_LABEL,
  tableScrollAttrs,
  tableScrollLabel,
} from "./ui/table-scroll.ts";
import { formatFactorFilterSummaryMarkdown } from "./ui/factor-filter-summary.ts";
import {
  FACTORS_EXPORT_CSV_FILENAME,
  FACTORS_EXPORT_CSV_HEADER,
  FACTORS_EXPORT_HONESTY,
  FACTORS_EXPORT_KIND_ALL,
  FACTORS_EXPORT_MARKDOWN_FILENAME,
  FACTORS_EXPORT_PUBLISHED_KIND,
  factorsExportCatalog,
  factorsExportCsvFilename,
  factorsExportMarkdownFilename,
  filterFactorsExport,
  formatFactorsExportCsv,
  formatFactorsExportMarkdown,
  type FactorsExportRow,
} from "./ui/factors-export.ts";
import {
  ACCESS_EXPORT_CSV_FILENAME,
  ACCESS_EXPORT_CSV_HEADER,
  ACCESS_EXPORT_FRAME_NOTE,
  ACCESS_EXPORT_HONESTY,
  ACCESS_EXPORT_MARKDOWN_FILENAME,
  ACCESS_EXPORT_MISSING,
  accessExportCsvFilename,
  accessExportMarkdownFilename,
  formatAccessExportCsv,
  formatAccessExportMarkdown,
} from "./ui/access-export.ts";
import {
  CASES_EXPORT_CLASS_NOTE,
  CASES_EXPORT_CSV_FILENAME,
  CASES_EXPORT_CSV_HEADER,
  CASES_EXPORT_DIFFERENCE_CLASS,
  CASES_EXPORT_HONESTY,
  CASES_EXPORT_MARKDOWN_FILENAME,
  CASES_EXPORT_MISSING,
  casesExportCsvFilename,
  casesExportMarkdownFilename,
  formatCasesExportCsv,
  formatCasesExportMarkdown,
} from "./ui/cases-export.ts";
import {
  GEOMETRY_EXPORT_AUTHORITY_NOTE,
  GEOMETRY_EXPORT_CSV_FILENAME,
  GEOMETRY_EXPORT_CSV_HEADER,
  GEOMETRY_EXPORT_HONESTY,
  GEOMETRY_EXPORT_MARKDOWN_FILENAME,
  GEOMETRY_EXPORT_MISSING,
  formatGeometryExportCsv,
  formatGeometryExportMarkdown,
  geometryExportCsvFilename,
  geometryExportMarkdownFilename,
} from "./ui/geometry-export.ts";
import { buildProvenance, geometryRelation } from "./provenance.ts";
import {
  frozenState,
  numberText,
  readQuantity,
  vectorText,
} from "./provenance-parse.ts";
import { collectParts, partCaption } from "./gltf-view-scene.ts";
import { gltfReadyStatusLines } from "./gltf-view-status.ts";
import {
  treeViewNeedsAccess as mainTreeViewNeedsAccess,
  treeViewNeedsGltf as mainTreeViewNeedsGltf,
} from "./main-view-state.ts";
import {
  accessViewportStatusState,
  accessViewportStatusText,
} from "./access-view-scene.ts";
import { createAccessClock, createAccessPlayback } from "./access-view-playback.ts";
import * as THREE from "three";
import type { ScreenFixture } from "./types.ts";
import {
  PROVENANCE_EXPORT_CSV_FILENAME,
  PROVENANCE_EXPORT_CSV_HEADER,
  PROVENANCE_EXPORT_HONESTY,
  PROVENANCE_EXPORT_ITEM_COUNT,
  PROVENANCE_EXPORT_MARKDOWN_FILENAME,
  PROVENANCE_EXPORT_MISSING,
  PROVENANCE_EXPORT_SCOPE_NOTE,
  formatProvenanceExportCsv,
  formatProvenanceExportMarkdown,
  provenanceExportCsvFilename,
  provenanceExportMarkdownFilename,
} from "./ui/provenance-export.ts";
import {
  LAUNCH_EXPORT_CSV_FILENAME,
  LAUNCH_EXPORT_CSV_HEADER,
  LAUNCH_EXPORT_HONESTY,
  LAUNCH_EXPORT_MARKDOWN_FILENAME,
  LAUNCH_EXPORT_MISSING,
  LAUNCH_EXPORT_SCOPE_NOTE,
  formatLaunchExportCsv,
  formatLaunchExportMarkdown,
  launchExportCsvFilename,
  launchExportMarkdownFilename,
} from "./ui/launch-export.ts";
import {
  COVERAGE_EXPORT_CSV_FILENAME,
  COVERAGE_EXPORT_CSV_HEADER,
  COVERAGE_EXPORT_HONESTY,
  COVERAGE_EXPORT_MARKDOWN_FILENAME,
  COVERAGE_EXPORT_MISSING,
  COVERAGE_EXPORT_SCOPE_NOTE,
  coverageExportCsvFilename,
  coverageExportMarkdownFilename,
  formatCoverageExportCsv,
  formatCoverageExportMarkdown,
} from "./ui/coverage-export.ts";
import {
  ISL_EXPORT_CSV_FILENAME,
  ISL_EXPORT_CSV_HEADER,
  ISL_EXPORT_HONESTY,
  ISL_EXPORT_MARKDOWN_FILENAME,
  ISL_EXPORT_MISSING,
  ISL_EXPORT_SCOPE_NOTE,
  formatISLExportCsv,
  formatISLExportMarkdown,
  islExportCsvFilename,
  islExportMarkdownFilename,
} from "./ui/isl-export.ts";
import {
  REFERENCE_ECLIPSE_EXPORT_CSV_FILENAME,
  REFERENCE_ECLIPSE_EXPORT_CSV_HEADER,
  REFERENCE_ECLIPSE_EXPORT_HONESTY,
  REFERENCE_ECLIPSE_EXPORT_MARKDOWN_FILENAME,
  REFERENCE_ECLIPSE_EXPORT_MISSING,
  REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE,
  formatReferenceEclipseExportCsv,
  formatReferenceEclipseExportMarkdown,
  referenceEclipseExportCsvFilename,
  referenceEclipseExportMarkdownFilename,
} from "./ui/reference-eclipse-export.ts";
import {
  VALIDATION_EXPORT_CSV_FILENAME,
  VALIDATION_EXPORT_CSV_HEADER,
  VALIDATION_EXPORT_HONESTY,
  VALIDATION_EXPORT_MARKDOWN_FILENAME,
  VALIDATION_EXPORT_MISSING,
  VALIDATION_EXPORT_SCOPE_NOTE,
  formatValidationExportCsv,
  formatValidationExportMarkdown,
  validationExportCsvFilename,
  validationExportMarkdownFilename,
} from "./ui/validation-export.ts";
import {
  publishedReport as islPublishedReport,
  ISL_EXPORT_MISSING as ISL_PARSE_MISSING,
} from "./ui/isl-export-parse.ts";
import {
  publishedRecord as validationPublishedRecord,
  VALIDATION_EXPORT_MISSING as VALIDATION_PARSE_MISSING,
} from "./ui/validation-export-parse.ts";
import {
  geometryExportPublishedValue,
  geometryExportSideIdentity,
  GEOMETRY_EXPORT_MISSING as GEOMETRY_PARSE_MISSING,
} from "./ui/geometry-export-parse.ts";
import {
  publishedReport as coveragePublishedReport,
  COVERAGE_EXPORT_MISSING as COVERAGE_PARSE_MISSING,
} from "./ui/coverage-export-parse.ts";
import {
  caseSlots as casesPublishedSlots,
  CASES_EXPORT_MISSING as CASES_PARSE_MISSING,
} from "./ui/cases-export-parse.ts";
import {
  CONDUCTANCE_NETWORK_EXPORT_CSV_FILENAME,
  CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER,
  CONDUCTANCE_NETWORK_EXPORT_HONESTY,
  CONDUCTANCE_NETWORK_EXPORT_MARKDOWN_FILENAME,
  CONDUCTANCE_NETWORK_EXPORT_MISSING,
  CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE,
  conductanceNetworkExportCsvFilename,
  conductanceNetworkExportMarkdownFilename,
  formatConductanceNetworkExportCsv,
  formatConductanceNetworkExportMarkdown,
} from "./ui/conductance-network-export.ts";
import {
  SUMMARY_EXPORT_MISSING,
  SUMMARY_EXPORT_QUE_SHI,
  asArray,
  asRecord,
  markdownCell,
  markdownMissingCell,
  publishedMarking,
  publishedMissingText,
  publishedSatReq,
  publishedStageF,
  publishedStatus,
  publishedText,
} from "./ui/summary-export-format.ts";
import {
  SCHEME_INPUT_DIFF_HONESTY,
  SCHEME_INPUT_DIFF_IDENTICAL_NOTE,
  SCHEME_INPUT_DIFF_MISSING,
  SCHEME_INPUT_DIFF_VIEW_ALL,
  SCHEME_INPUT_DIFF_VIEW_DIFF,
  buildSchemeInputDiff,
  filterSchemeInputDiffRows,
  formatSchemeInputDiffMarkdown,
} from "./ui/scheme-input-diff.ts";
import {
  BATCH_PAIR_DIFF_DEFAULT_BASE,
  BATCH_PAIR_DIFF_DEFAULT_COMPARE,
  BATCH_PAIR_DIFF_HONESTY,
  BATCH_PAIR_DIFF_MISSING,
  BATCH_PAIR_DIFF_SAME_NOTE,
  batchPairDiffSchemeOptions,
  buildBatchPairDiff,
  formatBatchPairDiffMarkdown,
  swapBatchPairDiffSelection,
} from "./ui/batch-pair-diff.ts";
import { hashRouteId, hashRouteSelector, parseViewHash, serializeViewHash } from "./ui/hash-route.ts";
import {
  parseCompareViewState,
  parseFactorsViewState,
  serializeCompareViewHash,
  serializeFactorsViewHash,
} from "./ui/view-hash.ts";
import { exportViewFromHash, FACTOR_EXPORT_FILES } from "./export-view.ts";
import { hashNeedsCompareLead, treeViewFromHash } from "./tree.ts";
import { factorKeyFromHash } from "./partition.ts";
import { createOnceLazyMount, lazyImport, mountTextExportIfCurrent } from "./lazy-export-bind.ts";
import { parseAccessDocument } from "./parse-access.ts";
import {
  beatIndexForTime,
  frameToThree,
  readoutLines,
  samplesAround,
  stepSample,
} from "./access-view-math.ts";
import { caseSection, factorSection } from "./render-audit-views.ts";
import {
  compareQuantityMeta,
  compareScanValue,
  currentCompareDeltaFocus,
  isSchemeInputDiffViewId,
  schemeInputDiffEmptyState,
  schemeInputDiffFilterStatus,
} from "./render-compare-scan.ts";
import {
  batchCompareMetricLabel,
  batchPairDiffStatusText,
  defaultBatchPairDiffIds,
} from "./render-compare-batch-logic.ts";

import {
  expect,
  fixtures,
  workbench,
  splitCsvLine,
  SCHEME_A_ID,
  SCHEME_B_ID,
  type CheckUnitContext,
} from "./check-unit-shared.ts";

export function runCheckUnitFactorsExport(ctx: CheckUnitContext): void {
const batchScroll = tableScrollAttrs("多方案权衡表，可横向滚动");
expect(batchScroll.role === "region" && batchScroll.tabindex === "0" && batchScroll["aria-label"] === "多方案权衡表，可横向滚动", "多方案权衡表滚动容器属性不对");
const sweepScroll = tableScrollAttrs("参数扫频表，可横向滚动");
expect(sweepScroll.role === "region" && sweepScroll.tabindex === "0" && sweepScroll["aria-label"] === "参数扫频表，可横向滚动", "扫频表滚动容器属性不对");
const factorScroll = tableScrollAttrs("工况因素表，可横向滚动");
expect(factorScroll.role === "region" && factorScroll["aria-label"]?.includes("因素表") === true, "因素表滚动容器没有中文名称");
const emptyScroll = tableScrollAttrs("");
expect(emptyScroll.role === "region" && emptyScroll.tabindex === "0" && emptyScroll["aria-label"] === TABLE_SCROLL_FALLBACK_LABEL, "空标签滚动容器没有保住区域语义");

const unfilteredSummary = formatFactorFilterSummaryMarkdown({
  query: { domain: FACTOR_FILTER_ALL, keyword: "" },
  hits: ctx.catalog,
});
expect(unfilteredSummary.startsWith("# 只改一项筛选摘要\n"), "筛选摘要标题不是中文只改一项筛选摘要");
expect(unfilteredSummary.includes("- 筛选词: missing"), "空筛选词没有保持 missing");
expect(unfilteredSummary.includes("- 分组: 全部"), "未分组筛选摘要没有写下全部");
expect(unfilteredSummary.includes("- 命中: 30 / 30 项"), "未筛选摘要没有写下 30 / 30");
expect(unfilteredSummary.includes("`altitude`") && unfilteredSummary.includes("轨道高度") && unfilteredSummary.includes("只改轨道高度"), "筛选摘要没有抄下已发表的轨道高度字段");
expect(unfilteredSummary.includes("`array_body_conductance`") && unfilteredSummary.includes("热控"), "筛选摘要没有抄下已发表的末项因素");
expect(unfilteredSummary.includes("`simulated`") && unfilteredSummary.includes("`unverified`"), "筛选摘要丢掉了 simulated 或 unverified");
expect(unfilteredSummary.includes("SAT-REQ-007: not_satisfied") && unfilteredSummary.includes("Stage F: not_met"), "筛选摘要没有写下阶段边界");
expect(!unfilteredSummary.includes("measured") && !unfilteredSummary.includes("已验证"), "筛选摘要把仿真写成了测量或已验证");
expect(!unfilteredSummary.includes("go run") && !unfilteredSummary.includes("compare-factor"), "筛选摘要路径调用了 sat");

const altitudeHits = filterFactors(ctx.catalog, { domain: FACTOR_FILTER_ALL, keyword: "高度" });
const altitudeSummary = formatFactorFilterSummaryMarkdown({
  query: { domain: FACTOR_FILTER_ALL, keyword: "高度" },
  hits: altitudeHits,
});
expect(altitudeSummary.includes("- 筛选词: 高度") && altitudeSummary.includes("- 命中: 1 / 30 项"), "关键词筛选摘要没有写下筛选词或命中条数");
expect(altitudeSummary.includes("`altitude`") && !altitudeSummary.includes("`ltan`"), "关键词筛选摘要没有只列出命中因素");
expect(altitudeSummary.includes("SAT-REQ-007: not_satisfied") && altitudeSummary.includes("Stage F: not_met"), "关键词筛选摘要丢掉了阶段边界");

const emptyHits = filterFactors(ctx.catalog, { domain: "姿态与指向", keyword: "高度" });
const emptySummary = formatFactorFilterSummaryMarkdown({
  query: { domain: "姿态与指向", keyword: "高度" },
  hits: emptyHits,
});
expect(emptyHits.length === 0 && emptySummary.includes("- 命中: 0 / 30 项") && emptySummary.includes("当前筛选没有命中因素。"), "零命中摘要没有诚实写出空结果");
expect(emptySummary.includes("`simulated`") && emptySummary.includes("- 筛选词: 高度") && emptySummary.includes("- 分组: 姿态与指向"), "零命中摘要丢掉了筛选词、分组或诚实边界");
expect(emptySummary.includes("SAT-REQ-007: not_satisfied") && emptySummary.includes("Stage F: not_met"), "零命中摘要没有写下阶段边界");

const missingFieldSummary = formatFactorFilterSummaryMarkdown({
  query: { domain: "", keyword: "   " },
  hits: [{ key: "altitude", label: "", title: "只改轨道高度", domain: "轨道与光照" }],
});
expect(missingFieldSummary.includes("- 筛选词: missing") && missingFieldSummary.includes("- 分组: 全部"), "空筛选词没有保持 missing，或空分组没有回到全部");
expect(missingFieldSummary.includes("| `altitude` | missing | 只改轨道高度 | 轨道与光照 |"), "缺名称没有保持 missing");
expect(formatFactorFilterSummaryMarkdown({
  query: { domain: FACTOR_FILTER_ALL, keyword: "" },
  hits: ctx.catalog,
}) === unfilteredSummary, "同一份筛选摘要两次格式化结果不一致");

ctx.exportCatalog = factorsExportCatalog();
expect(ctx.exportCatalog.length === 30, "授权因素工程表目录不是三十项");
expect(ctx.exportCatalog.map((item) => item.key).join(",") === ctx.catalog.map((item) => item.key).join(","), "工程表目录顺序与筛选目录不一致");
expect(factorsExportMarkdownFilename() === FACTORS_EXPORT_MARKDOWN_FILENAME && FACTORS_EXPORT_MARKDOWN_FILENAME === "indigit-sat-factors.md", "Markdown 下载文件名不是 indigit-sat-factors.md");
expect(factorsExportCsvFilename() === FACTORS_EXPORT_CSV_FILENAME && FACTORS_EXPORT_CSV_FILENAME === "indigit-sat-factors.csv", "CSV 下载文件名不是 indigit-sat-factors.csv");

for (const item of ctx.exportCatalog) {
  const fixture = readFileSync(join(fixtures, FACTOR_EXPORT_FILES[item.key as keyof typeof FACTOR_EXPORT_FILES]), "utf8");
  expect(fixture.includes(`single_factor: ${item.path}`), `工程表没有抄下 ${item.key} 已发表的 single_factor 路径`);
  expect(fixture.includes("difference_class: single_factor") && item.kind === FACTORS_EXPORT_PUBLISHED_KIND, `工程表没有把 ${item.key} 的类别保持为 single_factor`);
  expect(fixture.includes("scientific_status: unverified") && item.status === "unverified", `工程表改写了 ${item.key} 的科学状态`);
  expect(fixture.includes("output_marking: simulated") && item.marking === "simulated", `工程表改写了 ${item.key} 的输出标记`);
}

const publishedUnitChecks: Array<[string, string, string]> = [
  ["altitude", "orbit_altitude_m", "m"],
  ["ltan", "nodal_local_time_h", "h"],
  ["battery_capacity", "battery_energy_capacity_j", "J"],
  ["battery_usable_fraction", "battery_usable_fraction", "1"],
  ["battery_charge_discharge_efficiency", "battery_charge_discharge_efficiency", "1"],
  ["eclipse_load", "eclipse_load_w", "W"],
  ["sunlit_load", "sunlit_load_w", "W"],
];
for (const [key, quantity, unit] of publishedUnitChecks) {
  const row = ctx.exportCatalog.find((item) => item.key === key);
  const fixture = readFileSync(join(fixtures, FACTOR_EXPORT_FILES[key as keyof typeof FACTOR_EXPORT_FILES]), "utf8");
  expect(row?.unit === unit && fixture.includes(`\t${quantity}\t${unit}\t`), `工程表没有抄下 ${key} 夹具已发表单位 ${unit}`);
}
expect(ctx.exportCatalog.find((item) => item.key === "attitude")?.unit === "missing", "姿态模式夹具没有单独发表单位时没有保持 missing");
expect(ctx.exportCatalog.find((item) => item.key === "array_cell_efficiency")?.unit === "missing", "电池效率夹具没有单独发表单位时没有保持 missing");

const allExportQuery = { group: FACTOR_FILTER_ALL, kind: FACTORS_EXPORT_KIND_ALL, keyword: "" };
const allExportHits = filterFactorsExport(ctx.exportCatalog, allExportQuery);
const factorsExportAllMarkdown = formatFactorsExportMarkdown({ query: allExportQuery, hits: allExportHits });
const factorsExportAllCsv = formatFactorsExportCsv({ query: allExportQuery, hits: allExportHits });
expect(allExportHits.length === 30, "全量工程表没有保持三十项");
expect(factorsExportAllMarkdown.startsWith("# 只改一项授权因素工程表\n"), "全量 Markdown 标题不对");
expect(factorsExportAllMarkdown.includes("- 命中: 30 / 30") && factorsExportAllMarkdown.includes("`altitude`") && factorsExportAllMarkdown.includes("`array_body_conductance`"), "全量 Markdown 没有写下 30 / 30 或首末因素");
expect(factorsExportAllMarkdown.includes("| 编号 | 名称 | 分组 | 类别 | 参数 | 单位 | 状态 | 说明 |"), "全量 Markdown 没有完整表头");
expect(factorsExportAllMarkdown.includes("`simulated`") && factorsExportAllMarkdown.includes("`unverified`"), "全量 Markdown 丢掉了 simulated 或 unverified");
expect(factorsExportAllMarkdown.includes("SAT-REQ-007: not_satisfied") && factorsExportAllMarkdown.includes("Stage F: not_met"), "全量 Markdown 没有写下阶段边界");
expect(factorsExportAllMarkdown.includes(FACTORS_EXPORT_HONESTY), "全量 Markdown 丢掉了诚实边界句");
expect(!factorsExportAllMarkdown.includes("measured") && !factorsExportAllMarkdown.includes("已验证") && !factorsExportAllMarkdown.includes("权重") && !factorsExportAllMarkdown.includes("排序分"), "全量 Markdown 写成了测量、已验证或编造权重");
expect(!/\d{4}-\d{2}-\d{2}/.test(factorsExportAllMarkdown) && !factorsExportAllMarkdown.includes("/agent") && !factorsExportAllMarkdown.includes("workbench/public"), "全量 Markdown 写入了时间戳或绝对路径");
expect(factorsExportAllCsv.startsWith(`${FACTORS_EXPORT_CSV_HEADER.join(",")}\n`), "全量 CSV 表头不对");
expect(factorsExportAllCsv.includes("altitude,轨道高度,轨道与光照,single_factor,orbit.altitude_m.value,m,unverified,只改轨道高度,simulated,unverified,not_satisfied,not_met"), "全量 CSV 没有抄下轨道高度已发表字段");
expect(factorsExportAllCsv.includes("honesty,只读工程表,全部,全部,missing,missing,unverified,命中 30 / 30；筛选词 missing；只读工程表，不排名。simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。,simulated,unverified,not_satisfied,not_met"), "全量 CSV 没有把命中计数或诚实说明写进对齐列");
expect(factorsExportAllCsv.includes("SAT-REQ-007: not_satisfied") && factorsExportAllCsv.includes("Stage F: not_met"), "全量 CSV 没有写下阶段边界");
expect(factorsExportAllCsv.trimEnd().split("\n").every((line) => line.split(",").length === FACTORS_EXPORT_CSV_HEADER.length), "全量 CSV 有行列数与表头不一致");
expect(formatFactorsExportMarkdown({ query: allExportQuery, hits: allExportHits }) === factorsExportAllMarkdown, "同一份 Markdown 工程表两次格式化结果不一致");
expect(formatFactorsExportCsv({ query: allExportQuery, hits: allExportHits }) === factorsExportAllCsv, "同一份 CSV 工程表两次格式化结果不一致");

const orbitExportQuery = { group: "轨道与光照", kind: FACTORS_EXPORT_KIND_ALL, keyword: "" };
const orbitExportHits = filterFactorsExport(ctx.exportCatalog, orbitExportQuery);
const orbitMarkdown = formatFactorsExportMarkdown({ query: orbitExportQuery, hits: orbitExportHits });
expect(orbitExportHits.map((item) => item.key).join(",") === "altitude,ltan,solar_declination", "按分组筛选工程表结果不对");
expect(orbitMarkdown.includes("- 分组: 轨道与光照") && orbitMarkdown.includes("- 命中: 3 / 30") && orbitMarkdown.includes("`solar_declination`") && !orbitMarkdown.includes("`iam`"), "分组筛选 Markdown 没有只列出该组因素");

const kindExportQuery = { group: FACTOR_FILTER_ALL, kind: FACTORS_EXPORT_PUBLISHED_KIND, keyword: "" };
const kindExportHits = filterFactorsExport(ctx.exportCatalog, kindExportQuery);
expect(kindExportHits.length === 30, "按类别 single_factor 筛选没有保持三十项");
const otherKindHits = filterFactorsExport(ctx.exportCatalog, { group: FACTOR_FILTER_ALL, kind: "named_case", keyword: "" });
expect(otherKindHits.length === 0, "未知类别筛选仍返回了授权因素");

const keywordExportQuery = { group: FACTOR_FILTER_ALL, kind: FACTORS_EXPORT_KIND_ALL, keyword: "高度" };
const keywordExportHits = filterFactorsExport(ctx.exportCatalog, keywordExportQuery);
const keywordMarkdown = formatFactorsExportMarkdown({ query: keywordExportQuery, hits: keywordExportHits });
const keywordCsv = formatFactorsExportCsv({ query: keywordExportQuery, hits: keywordExportHits });
expect(keywordExportHits.length === 1 && keywordExportHits[0]?.key === "altitude", "按关键字筛选工程表没有只命中轨道高度");
expect(keywordMarkdown.includes("- 筛选词: 高度") && keywordMarkdown.includes("- 命中: 1 / 30") && keywordMarkdown.includes("`altitude`") && !keywordMarkdown.includes("`ltan`"), "关键字筛选 Markdown 没有写下筛选词或只列出命中因素");
expect(keywordCsv.includes("honesty,只读工程表,全部,全部,missing,missing,unverified,命中 1 / 30；筛选词 高度；只读工程表，不排名。simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。,simulated,unverified,not_satisfied,not_met"), "关键字筛选 CSV 没有写下筛选词或命中计数");

const emptyExportQuery = { group: "姿态与指向", kind: FACTORS_EXPORT_KIND_ALL, keyword: "高度" };
const emptyExportHits = filterFactorsExport(ctx.exportCatalog, emptyExportQuery);
const emptyMarkdown = formatFactorsExportMarkdown({ query: emptyExportQuery, hits: emptyExportHits });
const emptyCsv = formatFactorsExportCsv({ query: emptyExportQuery, hits: emptyExportHits });
expect(emptyExportHits.length === 0, "互斥筛选仍返回了工程表行");
expect(emptyMarkdown.includes("- 命中: 0 / 30") && emptyMarkdown.includes("| 编号 | 名称 | 分组 | 类别 | 参数 | 单位 | 状态 | 说明 |") && emptyMarkdown.includes("当前筛选没有命中授权因素。"), "零命中 Markdown 没有保留表头或诚实空结果");
expect(emptyMarkdown.includes("`simulated`") && emptyMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyMarkdown.includes("Stage F: not_met"), "零命中 Markdown 丢掉了诚实边界");
expect(emptyCsv.startsWith(`${FACTORS_EXPORT_CSV_HEADER.join(",")}\n`) && emptyCsv.includes("honesty,只读工程表,姿态与指向,全部,missing,missing,unverified,命中 0 / 30；筛选词 高度；当前筛选没有命中授权因素。simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。,simulated,unverified,not_satisfied,not_met") && emptyCsv.includes("当前筛选没有命中授权因素。"), "零命中 CSV 没有保留表头或诚实说明");

const escapedRow: FactorsExportRow = {
  key: "altitude",
  label: "轨道,高度",
  group: "轨道与光照",
  kind: "single_factor",
  path: "orbit.altitude_m.value",
  unit: "m",
  status: "unverified",
  note: "只改\"轨道\"高度\n第二行",
  marking: "simulated",
};
const escapedCsv = formatFactorsExportCsv({
  query: { group: FACTOR_FILTER_ALL, kind: FACTORS_EXPORT_KIND_ALL, keyword: "a,b\"c" },
  hits: [escapedRow],
});
expect(escapedCsv.includes("\"轨道,高度\""), "CSV 没有按 RFC 4180 转义逗号");
expect(escapedCsv.includes("\"只改\"\"轨道\"\"高度\n第二行\""), "CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedCsv.includes("\"命中 1 / 30；筛选词 a,b\"\"c；只读工程表，不排名。simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。\""), "CSV 没有转义筛选词里的逗号或双引号");

const pipeMarkdown = formatFactorsExportMarkdown({
  query: allExportQuery,
  hits: [{ ...escapedRow, label: "轨道|高度", note: "只改|轨道高度" }],
});
expect(pipeMarkdown.includes("轨道\\|高度") && pipeMarkdown.includes("只改\\|轨道高度"), "Markdown 没有转义管道符");
expect(!pipeMarkdown.includes("| 轨道|高度 |"), "Markdown 管道符把表格列拆开了");

const accessPublished = JSON.parse(readFileSync(join(fixtures, "imaging-access.json"), "utf8")) as {
  scheme_id: string;
  access_id: string;
  frozen_identity: string;
  lighting: { label: string; verdict: string; geometry_reachable: boolean };
  summary: { settle_time_s: number; sample_generation_w: number };
  beats: unknown[];
  samples: Array<{ time_s: number; phase: string }>;
  orbit: { semi_major_axis_m: number };
};
expect(accessExportMarkdownFilename() === ACCESS_EXPORT_MARKDOWN_FILENAME && ACCESS_EXPORT_MARKDOWN_FILENAME === "indigit-sat-access.md", "过境 Markdown 下载文件名不是 indigit-sat-access.md");
expect(accessExportCsvFilename() === ACCESS_EXPORT_CSV_FILENAME && ACCESS_EXPORT_CSV_FILENAME === "indigit-sat-access.csv", "过境 CSV 下载文件名不是 indigit-sat-access.csv");
const accessMarkdown = formatAccessExportMarkdown(accessPublished);
const accessCsv = formatAccessExportCsv(accessPublished);
expect(accessMarkdown.startsWith("# 成像过境只读摘要\n"), "过境 Markdown 标题不对");
expect(accessMarkdown.includes(`- 方案: ${accessPublished.scheme_id}`) && accessMarkdown.includes(`- 访问: ${accessPublished.access_id}`), "过境 Markdown 没有抄下已发表方案或访问标识");
expect(accessMarkdown.includes(accessPublished.frozen_identity) && accessMarkdown.includes(JSON.stringify(accessPublished.orbit.semi_major_axis_m)), "过境 Markdown 没有抄下冻结身份或已发表半长轴");
expect(accessMarkdown.includes(JSON.stringify(accessPublished.summary.settle_time_s)) && accessMarkdown.includes(accessPublished.lighting.label), "过境 Markdown 没有抄下稳住时刻或光照结论");
expect(accessMarkdown.includes("| wide |") && accessMarkdown.includes("| cruise_before |") && accessMarkdown.includes(JSON.stringify(accessPublished.samples[0]?.time_s ?? Number.NaN)), "过境 Markdown 没有抄下播放窗口或采样明细");
expect(accessMarkdown.includes(ACCESS_EXPORT_FRAME_NOTE) && accessMarkdown.includes("不冒充 ECEF") && accessMarkdown.includes("不虚构历元"), "过境 Markdown 没有写下轨道系诚实说明");
expect(accessMarkdown.includes("`simulated`") && accessMarkdown.includes("`unverified`") && accessMarkdown.includes("SAT-REQ-007: not_satisfied") && accessMarkdown.includes("Stage F: not_met"), "过境 Markdown 丢掉了诚实边界");
expect(accessMarkdown.includes(ACCESS_EXPORT_HONESTY) && accessMarkdown.includes("- 历元: missing"), "过境 Markdown 丢掉了诚实边界句或把历元写成了已发表值");
expect(!accessMarkdown.includes("measured") && !accessMarkdown.includes("已验证") && !accessMarkdown.includes("ECEF坐标"), "过境 Markdown 写成了测量、已验证或 ECEF");
expect(!/\d{4}-\d{2}-\d{2}/.test(accessMarkdown) && !accessMarkdown.includes("/agent") && !accessMarkdown.includes("workbench/public"), "过境 Markdown 写入了时间戳或绝对路径");
expect(accessCsv.startsWith(`${ACCESS_EXPORT_CSV_HEADER.join(",")}\n`), "过境 CSV 表头不对");
expect(accessCsv.includes(`summary,settle,稳住中点摘要,${JSON.stringify(accessPublished.summary.settle_time_s)}`), "过境 CSV 没有抄下稳住中点摘要");
expect(accessCsv.includes("beat,wide,") && accessCsv.includes(`sample,1,`) && accessCsv.includes(accessPublished.lighting.verdict), "过境 CSV 没有抄下窗口、采样或光照判定");
expect(accessCsv.includes("honesty,只读摘要,") && accessCsv.includes(ACCESS_EXPORT_FRAME_NOTE) && accessCsv.includes("SAT-REQ-007: not_satisfied") && accessCsv.includes("Stage F: not_met"), "过境 CSV 没有诚实说明行或轨道系说明");
expect(accessCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === ACCESS_EXPORT_CSV_HEADER.length), "过境 CSV 有行列数与表头不一致");
expect(formatAccessExportMarkdown(accessPublished) === accessMarkdown, "同一份过境 Markdown 两次格式化结果不一致");
expect(formatAccessExportCsv(accessPublished) === accessCsv, "同一份过境 CSV 两次格式化结果不一致");

const emptyAccessMarkdown = formatAccessExportMarkdown(null);
const emptyAccessCsv = formatAccessExportCsv({});
expect(emptyAccessMarkdown.includes(`- 方案: ${ACCESS_EXPORT_MISSING}`) && emptyAccessMarkdown.includes(`| \`semi_major_axis_m\` | ${ACCESS_EXPORT_MISSING} |`), "空过境 Markdown 没有把缺值保持 missing");
expect(emptyAccessMarkdown.includes("| missing | missing | missing | missing | missing | missing | missing | missing |") && emptyAccessMarkdown.includes(ACCESS_EXPORT_HONESTY), "空过境 Markdown 没有保留窗口表头或诚实边界");
expect(emptyAccessMarkdown.includes(ACCESS_EXPORT_FRAME_NOTE) && emptyAccessMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyAccessMarkdown.includes("Stage F: not_met"), "空过境 Markdown 丢掉了轨道系说明或阶段边界");
expect(!emptyAccessMarkdown.includes("6978137") && !emptyAccessMarkdown.includes("scheme-b"), "空过境 Markdown 编造了未发表轨道根数或方案标识");
expect(emptyAccessCsv.startsWith(`${ACCESS_EXPORT_CSV_HEADER.join(",")}\n`) && emptyAccessCsv.includes("honesty,只读摘要,"), "空过境 CSV 没有保留表头或诚实说明");
expect(emptyAccessCsv.includes("历元 missing") && emptyAccessCsv.includes("simulated") && emptyAccessCsv.includes("unverified") && emptyAccessCsv.includes("not_satisfied") && emptyAccessCsv.includes("not_met"), "空过境 CSV 丢掉了历元缺失或诚实列");
expect(emptyAccessCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === ACCESS_EXPORT_CSV_HEADER.length), "空过境 CSV 行列数与表头不一致");

const missingAccess = {
  scheme_id: "scheme-b",
  lighting: { label: "几何可达" },
  summary: { off_nadir_rad: 0.5 },
  beats: [{ id: "wide" }],
  samples: [{ time_s: 0, phase: "cruise_before" }],
};
const missingAccessMarkdown = formatAccessExportMarkdown(missingAccess);
const missingAccessCsv = formatAccessExportCsv(missingAccess);
expect(missingAccessMarkdown.includes("- 访问: missing") && missingAccessMarkdown.includes("| `settle_time_s` | missing |") && missingAccessMarkdown.includes("| `sample_generation_w` | missing |"), "缺值过境 Markdown 没有保持 missing");
expect(missingAccessMarkdown.includes("| wide | missing | missing | missing | missing | missing | missing | missing |"), "缺值窗口没有把未发表字段保持 missing");
expect(missingAccessCsv.includes("summary,settle,稳住中点摘要,missing,missing,missing,missing,missing,missing,missing,missing,0.5"), "缺值过境 CSV 没有保持 missing 或抄下已发表离底角");
expect(!missingAccessMarkdown.includes("4531.5904944846025") && !missingAccessCsv.includes("imaging-access-b"), "缺值过境导出编造了未发表时刻或访问标识");

const pipeAccessMarkdown = formatAccessExportMarkdown({
  lighting: { label: "几何|可达" },
  beats: [{ id: "wide", label: "远景|窗口" }],
  samples: [{ phase_label: "巡航|过境前" }],
});
expect(pipeAccessMarkdown.includes("几何\\|可达") && pipeAccessMarkdown.includes("远景\\|窗口") && pipeAccessMarkdown.includes("巡航\\|过境前"), "过境 Markdown 没有转义管道符");
expect(!pipeAccessMarkdown.includes("| 几何|可达 |") && !pipeAccessMarkdown.includes("| 远景|窗口 |"), "过境 Markdown 管道符把表格列拆开了");

ctx.accessDoc = parseAccessDocument(JSON.parse(readFileSync(join(fixtures, "imaging-access.json"), "utf8")));
const mapped = frameToThree([1_000_000, 2_000_000, 3_000_000]);
expect(mapped.x === 1_000_000 && mapped.y === 3_000_000 && mapped.z === -2_000_000, "frameToThree 没有按 frame→Three 轴映射");
const midSample = ctx.accessDoc.samples[Math.min(3, ctx.accessDoc.samples.length - 1)];
expect(midSample !== undefined, "成像过境夹具没有足够样本做插值边界单测");
if (midSample) {
  const midTime = midSample.time_s;
  const bracket = samplesAround(ctx.accessDoc.samples, midTime);
  expect(bracket.a.time_s <= midTime && midTime <= bracket.b.time_s, "samplesAround 没有把目标时刻括在相邻样本之间");
  const beatIdx = beatIndexForTime(ctx.accessDoc, midTime, 0);
  expect(beatIdx >= 0 && beatIdx < ctx.accessDoc.beats.length, "beatIndexForTime 没有落到已发表拍索引");
  const readout = readoutLines(midSample);
  expect(readout.length >= 2 && readout.some((line) => line.includes("不是轨道平均账本")), "readoutLines 丢掉了样本读数或诚实说明");
  const clock = { beat: beatIdx, elapsed: 0 };
  const stepped = stepSample(ctx.accessDoc, clock, 1);
  expect(typeof stepped === "boolean", "stepSample 没有返回是否移动");
}
expect(typeof caseSection === "function" && typeof factorSection === "function", "render-audit-views 门面没有导出 caseSection 或 factorSection");
const accessMathSource = readFileSync(join(workbench, "src/access-view-math.ts"), "utf8");
expect(
  accessMathSource.includes("export function samplesAround") &&
    accessMathSource.includes("export function readoutLines") &&
    !accessMathSource.includes("document") &&
    !accessMathSource.includes("HTMLElement"),
  "access-view-math 没有导出纯数学助手或仍依赖 DOM",
);
const mainExportsSource = readFileSync(join(workbench, "src/main-exports.ts"), "utf8");
const secondaryLoadersSource = readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8");
expect(
  mainExportsSource.includes("export function bindLaunchExport") &&
    mainExportsSource.includes("lazyImport") &&
    mainExportsSource.includes("remountLaunchExportBar") &&
    !mainExportsSource.includes("loadLaunchInto"),
  "main-exports 没有把导出条绑定与次级夹具加载拆开",
);
expect(
  secondaryLoadersSource.includes("export async function loadLaunchInto") &&
    secondaryLoadersSource.includes("export async function loadReferenceInto") &&
    secondaryLoadersSource.includes("remountLaunchExportBar") &&
    secondaryLoadersSource.includes("fetchFixtureText"),
  "main-secondary-loaders 没有导出次级夹具懒加载或复用导出条重挂",
);
const conductanceNetworkParseSource = readFileSync(join(workbench, "src/ui/conductance-network-export-parse.ts"), "utf8");
const conductanceNetworkExportSource = readFileSync(join(workbench, "src/ui/conductance-network-export.ts"), "utf8");
expect(
  conductanceNetworkParseSource.includes("export function publishedRecord") &&
    conductanceNetworkParseSource.includes("parseCompare") &&
    conductanceNetworkParseSource.includes("export interface ConductanceNetworkExportRecord") &&
    !conductanceNetworkParseSource.includes("document") &&
    !conductanceNetworkParseSource.includes("formatConductanceNetworkExportMarkdown"),
  "conductance-network-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  conductanceNetworkExportSource.includes("formatConductanceNetworkExportMarkdown") &&
    conductanceNetworkExportSource.includes('from "./conductance-network-export-parse.ts"') &&
    !conductanceNetworkExportSource.includes("parseCompare"),
  "conductance-network-export 没有拆出格式化门面，或仍内联 parseCompare",
);
const validationParseSource = readFileSync(join(workbench, "src/ui/validation-export-parse.ts"), "utf8");
const validationExportSource = readFileSync(join(workbench, "src/ui/validation-export.ts"), "utf8");
expect(
  validationParseSource.includes("export function publishedRecord") &&
    validationParseSource.includes("parseValidationRecord") &&
    validationParseSource.includes("export interface ValidationExportRecord") &&
    !validationParseSource.includes("document") &&
    !validationParseSource.includes("formatValidationExportMarkdown"),
  "validation-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  validationExportSource.includes("formatValidationExportMarkdown") &&
    validationExportSource.includes('from "./validation-export-parse.ts"') &&
    !validationExportSource.includes("parseValidationRecord"),
  "validation-export 没有拆出格式化门面，或仍内联 parseValidationRecord",
);
const geometryParseSource = readFileSync(join(workbench, "src/ui/geometry-export-parse.ts"), "utf8");
ctx.geometryExportGateSource = readFileSync(join(workbench, "src/ui/geometry-export.ts"), "utf8");
expect(
  geometryParseSource.includes("export function geometryExportSideIdentity") &&
    geometryParseSource.includes("export function geometryExportPublishedValue") &&
    geometryParseSource.includes("export function geometrySchemeCsvRecords") &&
    !geometryParseSource.includes("document") &&
    !geometryParseSource.includes("formatGeometryExportMarkdown") &&
    !geometryParseSource.includes("csvField"),
  "geometry-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
}
