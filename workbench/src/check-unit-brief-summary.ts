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

export function runCheckUnitBriefSummary(ctx: CheckUnitContext): void {
const fullBrief = formatFullEngineeringBriefMarkdown({
  compare: ctx.compare,
  batchCompare: { status: "loaded", value: ctx.batch },
  sweepAltitude: { status: "loaded", value: ctx.altitudeSweep },
  sweepLtan: { status: "loaded", value: ctx.ltanSweep },
});
expect(fullBrief.startsWith("# 完整离线工程简报\n"), "完整简报标题不是中文完整离线工程简报");
expect(fullBrief.includes("## 主方案对照") && fullBrief.includes("# 方案对比简报"), "完整简报没有复用主对照简报");
expect(fullBrief.includes("## 四套冻结预设方案权衡表") && fullBrief.includes("# 多方案权衡汇总"), "完整简报没有复用四方案权衡表 Markdown");
expect(fullBrief.includes("## 方案 A 轨道高度扫频") && fullBrief.includes("## 方案 A 升交点地方时扫频"), "完整简报没有列入两份方案 A 扫频摘要");
expect(fullBrief.includes(SCHEME_A_ID) && fullBrief.includes(SCHEME_B_ID), "完整简报丢掉了方案 A 或方案 B 的冻结身份");
expect(fullBrief.includes("43.728951") && fullBrief.includes("13.728951") && fullBrief.includes("2062.580341"), "完整简报没有抄下已发表数值");
expect(fullBrief.includes("missing"), "完整简报没有把缺失保持为 missing");
expect(fullBrief.includes("`simulated`") && fullBrief.includes("`unverified`"), "完整简报丢掉了 simulated 或 unverified");
expect(fullBrief.includes("SAT-REQ-007: not_satisfied") && fullBrief.includes("Stage F: not_met"), "完整简报没有写下阶段边界");
expect(fullBrief.includes("不排名") && !fullBrief.includes("最佳方案") && !fullBrief.includes("评分"), "完整简报写成了主观排名");
expect(!fullBrief.includes("go run") && !fullBrief.includes("batch-compare --scheme") && !fullBrief.includes("sweep --scheme"), "完整简报路径调用了 sat");
expect(!/\d{4}-\d{2}-\d{2}T\d{2}:\d{2}/.test(fullBrief) && !fullBrief.includes("生成时间") && !fullBrief.includes("导出时间"), "完整简报写入了时间戳");
expect(fullBrief.trimEnd().endsWith("浏览器只组装已经加载的 Go 预计算夹具，不重算、不插值、不排名。"), "完整简报尾部没有保留诚实口径");
expect(formatFullEngineeringBriefMarkdown({
  compare: ctx.compare,
  batchCompare: { status: "loaded", value: ctx.batch },
  sweepAltitude: { status: "loaded", value: ctx.altitudeSweep },
  sweepLtan: { status: "loaded", value: ctx.ltanSweep },
}) === fullBrief, "同一份完整简报两次格式化结果不一致");

const pendingBrief = formatFullEngineeringBriefMarkdown({
  compare: ctx.compare,
  batchCompare: { status: "pending" },
  sweepAltitude: { status: "pending" },
  sweepLtan: { status: "loaded", value: ctx.ltanSweep },
});
expect(pendingBrief.includes("## 四套冻结预设方案权衡表") && pendingBrief.includes("待读取") && pendingBrief.includes("`batch-compare.json` 尚未加载完成"), "多方案权衡待读取时完整简报没有诚实降级");
expect(pendingBrief.includes("## 方案 A 轨道高度扫频") && pendingBrief.includes("`sweep-altitude.json` 尚未加载完成"), "高度扫频待读取时完整简报没有诚实降级");
expect(pendingBrief.includes("# 方案对比简报") && pendingBrief.includes("43.728951"), "部分夹具待读取时完整简报丢掉了已加载的主对照");
expect(pendingBrief.includes("# 参数扫频报告") && pendingBrief.includes("`ltan_hours`"), "一份扫频已加载时完整简报没有保留该份摘要");
expect(!pendingBrief.includes("scheme-6u-dd") && !pendingBrief.includes("450000.000000"), "待读取小节编造了多方案或高度扫频数据");
expect(pendingBrief.includes("SAT-REQ-007: not_satisfied") && pendingBrief.includes("Stage F: not_met"), "待读取完整简报丢掉了阶段边界");

const failedBrief = formatFullEngineeringBriefMarkdown({
  compare: ctx.compare,
  batchCompare: { status: "failed", reason: "无法读取 fixtures/batch-compare.json（404）" },
  sweepAltitude: { status: "failed", reason: "无法读取 fixtures/sweep-altitude.json" },
  sweepLtan: { status: "pending" },
});
expect(failedBrief.includes("读取失败：无法读取 fixtures/batch-compare.json（404）"), "多方案权衡读取失败时完整简报没有写出原因");
expect(failedBrief.includes("读取失败：无法读取 fixtures/sweep-altitude.json"), "高度扫频读取失败时完整简报没有写出原因");
expect(failedBrief.includes("`sweep-ltan.json` 尚未加载完成") && failedBrief.includes("待读取"), "LTAN 扫频待读取时完整简报没有诚实降级");
expect(!failedBrief.includes("scheme-6u-am") && !failedBrief.includes("450000.000000") && !failedBrief.includes("`ltan_hours`"), "读取失败或待读取小节编造了权衡或扫频数据");
expect(failedBrief.includes("`simulated`") && failedBrief.includes("`unverified`"), "读取失败完整简报丢掉了 simulated 或 unverified");
expect(failedBrief.includes("# 方案对比简报") && failedBrief.includes("13.728951"), "夹具读取失败时完整简报丢掉了已加载的主对照");

expect(PROVENANCE_SUMMARY_TITLE === "冻结基线与已加载夹具", "来源摘要标题不对");
expect(AUTHORIZED_FACTOR_COUNT === 30, "来源摘要没有登记三十项授权因素");
expect(identityPrefix(SCHEME_A_ID) === "sha256:ddc56dd7…" && identityPrefix(SCHEME_B_ID) === "sha256:fef0b5fb…", "冻结身份前缀没有按 sha256 截取");
expect(identityPrefix("") === "未冻结", "空冻结身份没有记为未冻结");

const loadedSummary = buildProvenanceSummary({
  schemeAId: ctx.compare.schemeA.id,
  schemeAFrozenIdentity: ctx.compare.schemeA.frozenIdentity,
  schemeBId: ctx.compare.schemeB.id,
  schemeBFrozenIdentity: ctx.compare.schemeB.frozenIdentity,
  compare: { status: "loaded" },
  batchCompare: { status: "loaded" },
  sweepAltitude: { status: "loaded" },
  sweepLtan: { status: "loaded" },
  sweepGrid: { status: "loaded" },
});
expect(loadedSummary.title === PROVENANCE_SUMMARY_TITLE, "全加载摘要标题不对");
expect(loadedSummary.schemeA.frozenIdentity === SCHEME_A_ID && loadedSummary.schemeB.frozenIdentity === SCHEME_B_ID, "全加载摘要丢掉了方案 A 或方案 B 的完整冻结身份");
expect(loadedSummary.schemeA.prefix === "sha256:ddc56dd7…" && loadedSummary.schemeB.prefix === "sha256:fef0b5fb…", "全加载摘要没有展示冻结身份前缀");
expect(loadedSummary.authorizedFactorCount === 30, "全加载摘要没有写出三十项授权因素");
expect(loadedSummary.fixtures.length === 5 && loadedSummary.fixtures.every((item) => item.status === "loaded" && item.statusLabel === "已加载"), "全加载摘要没有把五份夹具标成已加载");
expect(loadedSummary.fixtures.map((item) => item.filename).join(",") === "compare.txt,batch-compare.json,sweep-altitude.json,sweep-ltan.json,sweep-grid-altitude-ltan.json", "全加载摘要没有按主对照与四份延后夹具列出文件名");
expect(loadedSummary.honesty.outputMarking === "simulated" && loadedSummary.honesty.scientificStatus === "unverified", "全加载摘要丢掉了 simulated 或 unverified");
expect(loadedSummary.honesty.satReq007 === "SAT-REQ-007: not_satisfied" && loadedSummary.honesty.stageF === "Stage F: not_met", "全加载摘要没有写下阶段边界");

const pendingSummary = buildProvenanceSummary({
  schemeAId: ctx.compare.schemeA.id,
  schemeAFrozenIdentity: ctx.compare.schemeA.frozenIdentity,
  schemeBId: ctx.compare.schemeB.id,
  schemeBFrozenIdentity: ctx.compare.schemeB.frozenIdentity,
  compare: { status: "loaded" },
  batchCompare: { status: "pending" },
  sweepAltitude: { status: "pending" },
  sweepLtan: { status: "pending" },
  sweepGrid: { status: "pending" },
});
expect(pendingSummary.fixtures[0]?.status === "loaded" && pendingSummary.fixtures[0]?.statusLabel === "已加载", "待读取摘要丢掉了已加载的主对照");
expect(pendingSummary.fixtures.slice(1).every((item) => item.status === "pending" && item.statusLabel === "待读取" && fixtureStatusText(item) === "待读取"), "待读取摘要没有把延后夹具标成待读取");
expect(pendingSummary.schemeA.frozenIdentity === SCHEME_A_ID && pendingSummary.honesty.satReq007 === "SAT-REQ-007: not_satisfied", "待读取摘要丢掉了冻结身份或阶段边界");
expect(pendingSummary.honesty.outputMarking === "simulated" && pendingSummary.honesty.stageF === "Stage F: not_met", "待读取摘要丢掉了 simulated 或 Stage F");

const failedSummary = buildProvenanceSummary({
  schemeAId: ctx.compare.schemeA.id,
  schemeAFrozenIdentity: ctx.compare.schemeA.frozenIdentity,
  schemeBId: ctx.compare.schemeB.id,
  schemeBFrozenIdentity: ctx.compare.schemeB.frozenIdentity,
  compare: { status: "loaded" },
  batchCompare: { status: "failed", reason: "无法读取 fixtures/batch-compare.json（404）" },
  sweepAltitude: { status: "failed", reason: "无法读取 fixtures/sweep-altitude.json" },
  sweepLtan: { status: "pending" },
  sweepGrid: { status: "failed", reason: "无法读取 fixtures/sweep-grid-altitude-ltan.json（404）" },
});
const failedBatch = failedSummary.fixtures[1];
const failedAltitude = failedSummary.fixtures[2];
expect(failedBatch?.status === "failed" && failedBatch !== undefined && fixtureStatusText(failedBatch) === "读取失败：无法读取 fixtures/batch-compare.json（404）", "读取失败摘要没有写出多方案权衡原因");
expect(failedAltitude?.status === "failed" && failedAltitude !== undefined && fixtureStatusText(failedAltitude) === "读取失败：无法读取 fixtures/sweep-altitude.json", "读取失败摘要没有写出高度扫频原因");
expect(failedSummary.fixtures[3]?.status === "pending" && failedSummary.fixtures[3]?.statusLabel === "待读取", "一份扫频仍待读取时摘要没有保持待读取");
expect(failedSummary.fixtures[4]?.status === "failed" && fixtureStatusText(failedSummary.fixtures[4]!) === "读取失败：无法读取 fixtures/sweep-grid-altitude-ltan.json（404）", "读取失败摘要没有写出二维网格原因");
expect(failedSummary.schemeB.frozenIdentity === SCHEME_B_ID && failedSummary.honesty.scientificStatus === "unverified", "读取失败摘要丢掉了方案 B 冻结身份或 unverified");
expect(failedSummary.authorizedFactorCount === 30 && failedSummary.honesty.stageF === "Stage F: not_met", "读取失败摘要丢掉了三十项授权因素或 Stage F");
expect(buildProvenanceSummary({
  schemeAId: ctx.compare.schemeA.id,
  schemeAFrozenIdentity: ctx.compare.schemeA.frozenIdentity,
  schemeBId: ctx.compare.schemeB.id,
  schemeBFrozenIdentity: ctx.compare.schemeB.frozenIdentity,
  compare: { status: "loaded" },
  batchCompare: { status: "loaded" },
  sweepAltitude: { status: "loaded" },
  sweepLtan: { status: "loaded" },
  sweepGrid: { status: "loaded" },
}).fixtures.every((item) => item.status === "loaded"), "同一份全加载摘要两次组装结果不一致");

expect(parsePublishedFinite("13.728951") === 13.728951 && parsePublishedFinite("-17.420750") === -17.42075, "已发表有限数字没有按原文解析");
expect(parsePublishedFinite("missing") === null && parsePublishedFinite("") === null && parsePublishedFinite("NaN") === null && parsePublishedFinite("Infinity") === null, "missing 或非有限值没有保持为空");

const altitudeCharts = sweepTrendChartsFromReport(ctx.altitudeSweep);
const ltanCharts = sweepTrendChartsFromReport(ctx.ltanSweep);
expect(altitudeCharts.length === 3 && ltanCharts.length === 3, "扫频趋势图不是三张并列小图");
expect(altitudeCharts[0]?.id === "sweep-trend-power-margin" && altitudeCharts[1]?.id === "sweep-trend-generation" && altitudeCharts[2]?.id === "sweep-trend-temperature", "扫频趋势图顺序不对");
expect(altitudeCharts.every((chart) => !chart.empty && chart.series.some((series) => series.validCount >= 1)), "高度扫频趋势图没有映射已发表点");
expect(altitudeCharts[0]?.series[0]?.points.length === 9 && altitudeCharts[0]?.series[0]?.segments.length === 1, "高度扫频功率裕度没有连成一段已发表折线");
expect(altitudeCharts[0]?.series[0]?.points[2]?.yRaw === "13.728951" && altitudeCharts[0]?.series[0]?.points[2]?.xRaw === "500000.000000", "高度扫频趋势图没有抄下方案 A 已发表功率裕度");
expect(ltanCharts[2]?.series[0]?.segments.length === 1 && ltanCharts[2]?.series[0]?.points.length === 2, "LTAN 温度低值没有在 missing 之后停止连线");
expect(ltanCharts[2]?.series[1]?.points.length === 6 && ltanCharts[2]?.series[1]?.segments.length === 1, "LTAN 温度高值没有按已发表有效点计数");
expect(ltanCharts[0]?.zeroBaselineY !== null, "LTAN 功率裕度跨过 0 时没有 0 基准线");
expect(altitudeCharts.every((chart) => chart.series.every((series) => series.points.every((point) => Number.isFinite(point.sx) && Number.isFinite(point.sy)))), "高度扫频趋势图坐标不是有限值");

const altitudeHtml = renderSweepTrendCharts(ctx.altitudeSweep);
const ltanHtml = renderSweepTrendCharts(ctx.ltanSweep);
expect(altitudeHtml.includes('role="img"') && altitudeHtml.includes("aria-label=") && altitudeHtml.includes("<title>"), "趋势图没有无障碍 role、aria-label 或 title");
expect(altitudeHtml.includes("13.747319") && altitudeHtml.includes("13.668758") && altitudeHtml.includes("13.728951") && altitudeHtml.includes("功率裕度") && altitudeHtml.includes("温度上下界包络"), "趋势图没有写出已发表功率裕度或温度包络");
expect(altitudeHtml.includes("<title>") && altitudeHtml.includes("sweep-trend-values"), "趋势图没有点位 title 或已发表数值行");
expect(ltanHtml.includes("sweep-trend-series-dash") && ltanHtml.includes("8.000000 missing") && !ltanHtml.includes(">missing<"), "温度高值没有用虚线，或数值行没有把缺失保持为 missing");
expect(ltanHtml.includes("折线断开") && ltanHtml.includes("Wh") && ltanHtml.includes("missing") && altitudeHtml.includes("SAT-REQ-007: not_satisfied"), "趋势图丢掉了断线说明或未发表量的 missing 边界");
expect(!svgHasNonFinite(altitudeHtml) && !svgHasNonFinite(ltanHtml), "已发表扫频趋势图输出含有 NaN 或 Infinity");
expect(altitudeHtml.includes("<polyline") && (ltanHtml.match(/<polyline /g) ?? []).length >= 3, "趋势图没有按段写出折线");
const selectedAltitudeHtml = renderSweepTrendCharts(ctx.altitudeSweep, 2);
expect(selectedAltitudeHtml.includes("sweep-trend-guide") && selectedAltitudeHtml.includes("is-selected") && selectedAltitudeHtml.includes("sweep-trend-dot-ring"), "选中工况点后趋势图没有辅助线或加粗描边圆环");
expect(selectedAltitudeHtml.includes('data-sweep-index="2"') && !svgHasNonFinite(selectedAltitudeHtml), "选中工况点后趋势图丢掉了点位索引或写出了非有限坐标");
const selectedLtanHtml = renderSweepTrendCharts(ctx.ltanSweep, 2);
expect(selectedLtanHtml.includes("sweep-trend-guide") && selectedLtanHtml.includes('data-sweep-index="2"'), "LTAN 缺失点选中后趋势图没有保留辅助线");
expect(!selectedLtanHtml.includes(">missing<"), "选中缺失点后趋势图把 missing 写进了可见 SVG 文本");

const equalModel = buildSweepTrendChartModel({
  id: "equal",
  title: "等值",
  xLabel: "x",
  yLabel: "y",
  points: [
    { index: 0, xRaw: "1.000000", values: { y: "4.000000" } },
    { index: 1, xRaw: "2.000000", values: { y: "4.000000" } },
    { index: 2, xRaw: "3.000000", values: { y: "4.000000" } },
  ],
  series: [{ key: "y", label: "等值", unit: "1" }],
});
expect(!equalModel.empty && equalModel.yZeroSpan && equalModel.series[0]?.points.every((point) => point.sy === equalModel.series[0]?.points[0]?.sy) === true, "等值序列没有走零跨度退化");
expect(!svgHasNonFinite(renderSweepTrendSvg(equalModel)), "等值序列 SVG 含有 NaN 或 Infinity");

const gapModel = buildSweepTrendChartModel({
  id: "gap",
  title: "断线",
  xLabel: "x",
  yLabel: "y",
  points: [
    { index: 0, xRaw: "1.000000", values: { y: "1.000000" } },
    { index: 1, xRaw: "2.000000", values: { y: "2.000000" } },
    { index: 2, xRaw: "3.000000", values: { y: "missing" } },
    { index: 3, xRaw: "4.000000", values: { y: "4.000000" } },
    { index: 4, xRaw: "5.000000", values: { y: "5.000000" } },
  ],
  series: [{ key: "y", label: "断线", unit: "1" }],
});
expect(gapModel.series[0]?.segments.length === 2 && gapModel.series[0]?.segments[0]?.points.length === 2 && gapModel.series[0]?.segments[1]?.points.length === 2, "中间 missing 没有把折线断成两段");
expect(gapModel.series[0]?.points.every((point) => point.yRaw !== "missing" && point.y !== 0) === true, "missing 点被连进折线或补成了 0");
const gapSvg = renderSweepTrendSvg(gapModel);
expect((gapSvg.match(/<polyline /g) ?? []).length === 2 && !gapSvg.includes("NaN") && !gapSvg.includes("Infinity"), "断线 SVG 没有两段折线，或写出了非有限坐标");

const singleModel = buildSweepTrendChartModel({
  id: "single",
  title: "单点",
  xLabel: "x",
  yLabel: "y",
  points: [{ index: 0, xRaw: "8.000000", values: { y: "-1.500000" } }],
  series: [{ key: "y", label: "单点", unit: "1" }],
  includeZeroBaseline: true,
});
expect(!singleModel.empty && singleModel.series[0]?.validCount === 1 && singleModel.series[0]?.segments[0]?.points.length === 1, "单点没有作为有效点保留");
expect((renderSweepTrendSvg(singleModel).match(/<polyline /g) ?? []).length === 0 && renderSweepTrendSvg(singleModel).includes("<circle"), "单点不应画出折线，但仍应有圆点");
expect(!svgHasNonFinite(renderSweepTrendSvg(singleModel)), "单点 SVG 含有 NaN 或 Infinity");

const emptyModel = buildSweepTrendChartModel({
  id: "empty",
  title: "全缺失",
  xLabel: "x",
  yLabel: "y",
  points: [
    { index: 0, xRaw: "1.000000", values: { y: "missing" } },
    { index: 1, xRaw: "2.000000", values: { y: "NaN" } },
    { index: 2, xRaw: "missing", values: { y: "3.000000" } },
  ],
  series: [{ key: "y", label: "全缺失", unit: "1" }],
});
expect(emptyModel.empty && emptyModel.emptyText === SWEEP_TREND_EMPTY_TEXT, "全缺失没有给出诚实空态");
const emptySvg = renderSweepTrendSvg(emptyModel);
expect(emptySvg.includes(SWEEP_TREND_EMPTY_TEXT) && !emptySvg.includes("<svg") && !svgHasNonFinite(emptySvg), "全缺失空态仍产出了 SVG 或非有限坐标");

const nonFiniteGap = buildSweepTrendChartModel({
  id: "nonfinite",
  title: "非有限",
  xLabel: "x",
  yLabel: "y",
  points: [
    { index: 0, xRaw: "1.000000", values: { y: "1.000000" } },
    { index: 1, xRaw: "2.000000", values: { y: "Infinity" } },
    { index: 2, xRaw: "3.000000", values: { y: "3.000000" } },
  ],
  series: [{ key: "y", label: "非有限", unit: "1" }],
});
expect(nonFiniteGap.series[0]?.segments.length === 2 && nonFiniteGap.series[0]?.points.length === 2, "非有限值没有按断线处理");
expect(!svgHasNonFinite(renderSweepTrendSvg(nonFiniteGap)), "非有限断线 SVG 含有 NaN 或 Infinity");

const missingSweepCharts = sweepTrendChartsFromReport(ctx.missingSweep);
expect(missingSweepCharts[0]?.series[0]?.points.length === 8 && missingSweepCharts[0]?.series[0]?.segments.length === 1, "夹具首点功率裕度改成 missing 后仍把缺失点连进折线");

expect(treeViewNeedsGltf("geometry") && !treeViewNeedsGltf("compare") && !treeViewNeedsGltf("root"), "方案几何没有单独标成需要 glTF 视口");
expect(treeViewNeedsAccess("playback") && !treeViewNeedsAccess("imaging") && !treeViewNeedsAccess("compare"), "过境播放没有单独标成需要轨道视口");
expect(!hashNeedsThree("") && !hashNeedsThree("#compare") && !hashNeedsThree("#factors") && !hashNeedsThree("#ledger") && !hashNeedsThree("#provenance") && !hashNeedsThree("#evidence"), "首屏或纯表图视图仍被当成需要 Three.js");
expect(hashNeedsThree("#geometry") && hashNeedsThree("#access"), "方案几何或过境播放没有标成需要 Three.js");
expect(VIEWPORT_LOADING_TEXT === "正在加载三维视口…", "三维加载占位文案不对");
expect(VIEWPORT_LOAD_FAILED_TEXT.includes("三维视口没有载入") && VIEWPORT_LOAD_FAILED_TEXT.includes("已保留文字、表格与 SVG 视图可供查阅"), "三维加载失败文案没有保留表图回退");
expect(WEBGL_UNAVAILABLE_TEXT.includes("当前环境无法创建 WebGL 渲染上下文") && WEBGL_UNAVAILABLE_TEXT.includes("已保留文字、表格与 SVG 视图可供查阅"), "WebGL 不可用文案没有写明上下文与表图回退");
expect(WEBGL_CONTEXT_LOST_TEXT.includes("WebGL 渲染上下文已丢失") && WEBGL_CONTEXT_LOST_TEXT.includes("已保留文字、表格与 SVG 视图可供查阅"), "上下文丢失文案没有写明暂停与表图回退");

const gate = createLoadGate();
const firstToken = gate.begin();
expect(gate.isCurrent(firstToken), "首次加载代次没有生效");
gate.cancel();
expect(!gate.isCurrent(firstToken), "取消后旧加载代次仍有效");
const secondToken = gate.begin();
expect(gate.isCurrent(secondToken) && !gate.isCurrent(firstToken), "新加载没有作废上一次切页前的代次");
const thirdToken = gate.begin();
expect(!gate.isCurrent(secondToken) && gate.isCurrent(thirdToken), "快速再次进入没有作废进行中的加载");

expect(reduceGpuPhase("idle", { type: "start-load" }) === "loading", "开始加载没有进入 loading");
expect(reduceGpuPhase("loading", { type: "cancel" }) === "idle", "切页取消没有回到 idle");
expect(reduceGpuPhase("idle", { type: "load-ok" }) === "idle", "取消后的过期 load-ok 仍挂上了视口");
expect(reduceGpuPhase("loading", { type: "load-ok" }) === "ready", "加载成功没有进入 ready");
expect(reduceGpuPhase("loading", { type: "load-failed" }) === "load-failed", "动态导入失败没有进入 load-failed");
expect(reduceGpuPhase("idle", { type: "load-failed" }) === "idle", "取消后的过期失败仍改写了状态");
expect(reduceGpuPhase("loading", { type: "webgl-unavailable" }) === "webgl-unavailable", "WebGL 不可用没有进入降级");
expect(reduceGpuPhase("ready", { type: "context-lost" }) === "context-lost", "上下文丢失没有暂停视口");
expect(reduceGpuPhase("context-lost", { type: "context-lost" }) === "context-lost", "重复丢失事件没有保持暂停");
expect(reduceGpuPhase("context-lost", { type: "context-restored" }) === "ready", "上下文恢复没有回到 ready");
expect(reduceGpuPhase("ready", { type: "context-restored" }) === "ready", "未丢失时的恢复事件改写了 ready");
expect(reduceGpuPhase("loading", { type: "context-lost" }) === "loading", "尚未就绪时的丢失事件打断了加载态");

expect(SHORTCUT_BINDINGS.some((item) => item.keys === "?" && item.label.includes("快捷键帮助")), "快捷键清单没有登记 ?");
expect(SHORTCUT_BINDINGS.some((item) => item.keys === "Escape" && item.label.includes("关闭快捷键帮助")), "快捷键清单没有登记 Escape 关闭帮助");
expect(SHORTCUT_BINDINGS.some((item) => item.label.includes("播放或暂停成像过境")), "快捷键清单没有登记成像过境播放");
expect(SHORTCUT_BINDINGS.some((item) => item.label.includes("按已发表样本前后各走一步")), "快捷键清单没有登记样本步进");
expect(!SHORTCUT_BINDINGS.some((item) => item.keys.includes("WASD")), "快捷键清单写入了未核对的 WASD 镜头键");
expect(SHORTCUT_BINDINGS.some((item) => item.keys === "R" && item.label.includes("重置默认视角")), "快捷键清单没有登记视口聚焦按 R 重置视角");
expect(isHelpToggleKey({ key: "?" }) && isHelpToggleKey({ key: "/", code: "Slash", shiftKey: true }), "? 或 Shift+/ 没有识别为帮助开关键");
expect(!isHelpToggleKey({ key: "/", code: "Slash", shiftKey: false }), "未按 Shift 的 / 被当成了帮助键");
expect(isEditableShortcutTarget({ tagName: "INPUT" }) && isEditableShortcutTarget({ tagName: "TEXTAREA" }) && isEditableShortcutTarget({ tagName: "SELECT" }), "输入控件没有被识别为可编辑目标");
expect(isEditableShortcutTarget({ tagName: "DIV", isContentEditable: true }), "contenteditable 没有被识别为可编辑目标");
expect(!isEditableShortcutTarget({ tagName: "BUTTON" }), "普通按钮被误判成可编辑目标");

const bodyTarget = { tagName: "BODY", isContentEditable: false };
const inputTarget = { tagName: "INPUT", isContentEditable: false };
expect(decideShortcutHelpAction({ event: { key: "?" }, target: bodyTarget, dialogOpen: false }) === "toggle", "页面上按 ? 没有切换帮助面板");
expect(decideShortcutHelpAction({ event: { key: "?", ctrlKey: true }, target: bodyTarget, dialogOpen: false }) === "ignore", "Ctrl+? 仍触发了帮助面板");
expect(decideShortcutHelpAction({ event: { key: "?", metaKey: true }, target: bodyTarget, dialogOpen: false }) === "ignore", "Meta+? 仍触发了帮助面板");
expect(decideShortcutHelpAction({ event: { key: "?", altKey: true }, target: bodyTarget, dialogOpen: false }) === "ignore", "Alt+? 仍触发了帮助面板");
expect(decideShortcutHelpAction({ event: { key: "?" }, target: inputTarget, dialogOpen: false }) === "ignore", "输入框内按 ? 仍打开了帮助面板");
expect(decideShortcutHelpAction({ event: { key: "?" }, target: { tagName: "TEXTAREA" }, dialogOpen: true }) === "ignore", "文本框内按 ? 仍切换了帮助面板");
expect(decideShortcutHelpAction({ event: { key: "/", code: "Slash", shiftKey: true }, target: bodyTarget, dialogOpen: false }) === "toggle", "Shift+/ 没有切换帮助面板");
expect(decideShortcutHelpAction({ event: { key: "Escape" }, target: bodyTarget, dialogOpen: true }) === "escape", "帮助面板打开时 Escape 没有关闭");
expect(decideShortcutHelpAction({ event: { key: "Escape" }, target: bodyTarget, dialogOpen: false }) === "ignore", "帮助面板关闭时 Escape 被帮助逻辑吃掉");
expect(nextShortcutHelpOpen(false, "toggle") && !nextShortcutHelpOpen(true, "toggle"), "? 切换没有按当前开关状态翻转");
expect(!nextShortcutHelpOpen(true, "escape") && !nextShortcutHelpOpen(true, "close"), "Escape 或关闭没有把帮助面板关掉");

expect(COMPARE_FOCUS_OPTIONS.map((item) => item.label).join(",") === "全部,轨道与地影,能源与功率,热控包络", "对照维度聚焦按钮文案不对");
expect(compareMetricDimension("scheme") === "identity", "方案列没有保持身份列");
expect(compareMetricDimension("altitude_m") === COMPARE_FOCUS_ORBIT && compareMetricDimension("eclipse_duration_s") === COMPARE_FOCUS_ORBIT, "高度或地影时长没有归入轨道与地影");
expect(compareMetricDimension("array_generation_w") === COMPARE_FOCUS_ENERGY && compareMetricDimension("power_margin_w") === COMPARE_FOCUS_ENERGY && compareMetricDimension("eclipse_verdict") === COMPARE_FOCUS_ENERGY, "发电、功率裕度或地影结论没有归入能源与功率");
expect(compareMetricDimension("body_temperature_envelope_low_k") === COMPARE_FOCUS_THERMAL && compareMetricDimension("array_temperature_envelope_high_k") === COMPARE_FOCUS_THERMAL, "温度包络没有归入热控包络");
expect(COMPARE_TABLE_METRICS.every((metric) => compareMetricVisible(metric, COMPARE_FOCUS_ALL)), "全部聚焦没有显示每一列");
expect(compareMetricVisible("scheme", COMPARE_FOCUS_ORBIT) && compareMetricVisible("ltan_hours", COMPARE_FOCUS_ORBIT) && !compareMetricVisible("power_margin_w", COMPARE_FOCUS_ORBIT), "轨道与地影聚焦没有保住方案列或淡化功率列");
expect(compareMetricVisible("bus_load_w", COMPARE_FOCUS_ENERGY) && !compareMetricVisible("altitude_m", COMPARE_FOCUS_ENERGY), "能源与功率聚焦分类不对");
expect(compareMetricVisible("body_temperature_envelope_high_k", COMPARE_FOCUS_THERMAL) && !compareMetricVisible("array_generation_w", COMPARE_FOCUS_THERMAL), "热控包络聚焦分类不对");
expect(compareFocusMetrics(COMPARE_FOCUS_ALL).length === COMPARE_TABLE_METRICS.length, "全部聚焦没有覆盖全部指标列");
expect(compareFocusMetrics(COMPARE_FOCUS_THERMAL).includes("scheme") && compareFocusMetrics(COMPARE_FOCUS_THERMAL).includes("array_temperature_envelope_low_k") && !compareFocusMetrics(COMPARE_FOCUS_THERMAL).includes("power_margin_w"), "热控包络聚焦没有只保留方案列与温度列");
expect(fullBrief.includes("高度") && fullBrief.includes("功率裕度") && fullBrief.includes("本体") && fullBrief.includes("帆板"), "完整简报没有保留全部对照维度");
expect(formatFullEngineeringBriefMarkdown({
  compare: ctx.compare,
  batchCompare: { status: "loaded", value: ctx.batch },
  sweepAltitude: { status: "loaded", value: ctx.altitudeSweep },
  sweepLtan: { status: "loaded", value: ctx.ltanSweep },
}) === fullBrief, "维度聚焦纯函数改动了完整简报格式化结果");

const powerCopy = formatCompareMetricCopyFromParsed(ctx.compare, "power_margin_w");
expect(powerCopy === "功率裕度 · 方案 A 13.728951 W · 方案 B -19.225324 W · 方案差值 -32.954275 W · simulated / unverified", "功率裕度单条复制摘要格式不对");
expect(powerCopy.includes(METRIC_COPY_HONESTY) && powerCopy.includes("simulated / unverified"), "单条复制没有强制附带 simulated / unverified");
expect(!powerCopy.includes("measured") && !powerCopy.includes("已验证"), "单条复制把仿真写成了测量或已验证");

const arrayLowCopy = formatCompareMetricCopyFromParsed(ctx.compare, "array_temperature_envelope_low_k");
expect(arrayLowCopy.includes("missing") && arrayLowCopy.endsWith("simulated / unverified"), "帆板温度低值单条复制没有保持 missing 或诚实边界");
expect(!arrayLowCopy.includes("0 K"), "帆板温度低值单条复制把缺失写成了 0 K");

const missingCopy = formatCompareMetricCopyFromParsed(ctx.compare, "not_a_published_quantity");
expect(missingCopy.includes("missing") && missingCopy.includes(METRIC_COPY_HONESTY), "找不到的指标没有写成 missing 并附带诚实边界");

const forcedHonesty = formatCompareMetricCopyLine({
  label: "功率裕度",
  unit: "W",
  sideA: "方案 A",
  sideB: "方案 B",
  differenceLabel: "方案差值",
  schemeA: "13.728951",
  schemeB: "-19.225324",
  difference: "-32.954275",
});
expect(forcedHonesty.endsWith(METRIC_COPY_HONESTY), "格式化函数没有把诚实边界放在单行末尾");
expect(forcedHonesty.split(" · ").length === 5, "单条复制摘要不是指标名、两侧、差值与诚实边界");

expect(TABLE_SCROLL_CLASS === "sheet-scroll", "表格滚动容器没有沿用 sheet-scroll");
expect(tableScrollLabel("  多方案权衡表，可横向滚动  ") === "多方案权衡表，可横向滚动", "表格滚动标签没有去掉空白");
expect(tableScrollLabel("   ") === TABLE_SCROLL_FALLBACK_LABEL, "空标签没有退回通用中文名称");
}
