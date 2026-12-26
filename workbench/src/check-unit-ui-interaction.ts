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

export function runCheckUnitUiInteraction(ctx: CheckUnitContext): void {
expect(ORBIT_VIEWPORT_HONESTY_NOTE.includes("非 ECEF") && ORBIT_VIEWPORT_HONESTY_NOTE.includes("不编造历元"), "轨道视口说明没有写明非 ECEF 或不编造历元");
expect(ORBIT_VIEWPORT_HONESTY_NOTE.includes("只读仿真示意") && ORBIT_VIEWPORT_HONESTY_NOTE.includes("simulated") && ORBIT_VIEWPORT_HONESTY_NOTE.includes("unverified"), "轨道视口说明没有保持只读仿真与未验证");
expect(ORBIT_VIEWPORT_HONESTY_NOTE.includes("SAT-REQ-007: not_satisfied") && ORBIT_VIEWPORT_HONESTY_NOTE.includes("Stage F: not_met"), "轨道视口说明没有写下阶段边界");
expect(!ORBIT_VIEWPORT_HONESTY_NOTE.includes("measured") && !ORBIT_VIEWPORT_HONESTY_NOTE.includes("已验证"), "轨道视口说明把仿真写成了测量或已验证");
expect(GEOMETRY_VIEWPORT_HONESTY_NOTE.includes("不是轨道光照估算") && GEOMETRY_VIEWPORT_HONESTY_NOTE.includes("SAT-REQ-007: not_satisfied"), "方案几何视口说明没有保持显示光与阶段边界");

const schemeAFixture = JSON.parse(readFileSync(join(fixtures, "scheme-a.json"), "utf8")) as unknown;
const schemeBFixture = JSON.parse(readFileSync(join(fixtures, "scheme-b.json"), "utf8")) as unknown;
ctx.schemeInputDiff = buildSchemeInputDiff({
  schemeA: schemeAFixture,
  schemeB: schemeBFixture,
  schemeAId: ctx.compare.schemeA.id,
  schemeBId: ctx.compare.schemeB.id,
  schemeASourceSha256: ctx.compare.schemeA.sourceSha256,
  schemeBSourceSha256: ctx.compare.schemeB.sourceSha256,
  schemeAFrozenIdentity: ctx.compare.schemeA.frozenIdentity,
  schemeBFrozenIdentity: ctx.compare.schemeB.frozenIdentity,
});
const altitudeDiff = ctx.schemeInputDiff.rows.find((row) => row.key === "orbit.altitude_m");
const ltanDiff = ctx.schemeInputDiff.rows.find((row) => row.key === "orbit.nodal_local_time_h");
expect(altitudeDiff?.schemeA === "500000" && altitudeDiff.schemeB === "600000" && altitudeDiff.unit === "m" && altitudeDiff.delta === "100000" && altitudeDiff.same === false, "轨道高度没有按已加载夹具写出中立差值 B − A");
expect(ltanDiff?.schemeA === "6" && ltanDiff.schemeB === "10.5" && ltanDiff.unit === "h" && ltanDiff.delta === "4.5" && ltanDiff.same === false, "升交点地方时 LTAN 没有按已加载夹具写出中立差值 B − A");
expect(ctx.schemeInputDiff.rows.every((row) => row.key !== "assumptions.iam_b0" && row.key !== "assumptions.line_loss_fraction" && row.key !== "assumptions.design_margin_fraction"), "缺省未写入的可选字段被编造成差异行");
expect(!ctx.schemeInputDiff.rows.some((row) => row.schemeA === "0" && row.key.includes("iam_b0")), "入射角修正缺省被写成 0");
const onlyDiffRows = filterSchemeInputDiffRows(ctx.schemeInputDiff.rows, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(onlyDiffRows.length === 2 && onlyDiffRows.every((row) => row.same === false), "仅差异筛选没有只保留真实差异行");
expect(onlyDiffRows.map((row) => row.key).join(",") === "orbit.altitude_m,orbit.nodal_local_time_h", "仅差异筛选没有按已提取字段顺序列出高度与 LTAN");
const allParamRows = filterSchemeInputDiffRows(ctx.schemeInputDiff.rows, SCHEME_INPUT_DIFF_VIEW_ALL);
expect(allParamRows.length === ctx.schemeInputDiff.rows.length && allParamRows.length > onlyDiffRows.length, "全部参数筛选没有保留已提取字段");
expect(allParamRows.some((row) => row.key === "assumptions.battery.energy_capacity_j" && row.same === true && row.delta === "0"), "全部参数没有保留相同的蓄电池容量，或相同数值差值不是中立 0");
expect(ctx.schemeInputDiff.identical === false, "方案 A 与方案 B 被误判为输入完全一致");
expect(ctx.schemeInputDiff.identityA.frozenIdentity === SCHEME_A_ID && ctx.schemeInputDiff.identityB.frozenIdentity === SCHEME_B_ID, "输入差异报告丢掉了方案 A 或方案 B 冻结身份");
expect(ctx.schemeInputDiff.identityA.sourceSha256 === ctx.compare.schemeA.sourceSha256 && ctx.schemeInputDiff.identityB.sourceSha256 === ctx.compare.schemeB.sourceSha256, "输入差异报告丢掉了方案源 SHA-256");

const missingSideDiff = buildSchemeInputDiff({
  schemeA: { id: "scheme-a", orbit: { altitude_m: { value: 500000, unit: "m" } } },
  schemeB: { id: "scheme-b", orbit: {} },
});
const missingAltitude = missingSideDiff.rows.find((row) => row.key === "orbit.altitude_m");
expect(missingAltitude?.schemeA === "500000" && missingAltitude.schemeB === SCHEME_INPUT_DIFF_MISSING && missingAltitude.delta === SCHEME_INPUT_DIFF_MISSING && missingAltitude.same === false, "一侧缺失的轨道高度没有保持缺失，或被填了默认值");
expect(!missingSideDiff.rows.some((row) => row.key === "orbit.nodal_local_time_h"), "两侧都没有的 LTAN 被编造成字段");

ctx.identicalDiff = buildSchemeInputDiff({
  schemeA: schemeAFixture,
  schemeB: schemeAFixture,
  schemeAId: "scheme-a",
  schemeBId: "scheme-a",
  schemeAFrozenIdentity: SCHEME_A_ID,
  schemeBFrozenIdentity: SCHEME_A_ID,
});
expect(ctx.identicalDiff.identical === true && filterSchemeInputDiffRows(ctx.identicalDiff.rows, SCHEME_INPUT_DIFF_VIEW_DIFF).length === 0, "相同方案没有给出完全一致空状态所需的零差异行");
const identicalMarkdown = formatSchemeInputDiffMarkdown(ctx.identicalDiff, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(identicalMarkdown.includes(SCHEME_INPUT_DIFF_IDENTICAL_NOTE), "完全一致时 Markdown 没有中立空状态说明");

const diffMarkdown = formatSchemeInputDiffMarkdown(ctx.schemeInputDiff, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(diffMarkdown.startsWith("# 方案 A / B 输入参数差异\n"), "输入差异 Markdown 标题不对");
expect(diffMarkdown.includes("`scheme-a`") && diffMarkdown.includes("`scheme-b`"), "输入差异 Markdown 没有方案 A / B 标识");
expect(diffMarkdown.includes(SCHEME_A_ID) && diffMarkdown.includes(SCHEME_B_ID), "输入差异 Markdown 丢掉了冻结身份");
expect(diffMarkdown.includes(ctx.compare.schemeA.sourceSha256) && diffMarkdown.includes(ctx.compare.schemeB.sourceSha256), "输入差异 Markdown 丢掉了源 SHA-256");
expect(diffMarkdown.includes("| 轨道高度 | m | 500000 | 600000 | 100000 | 否 |"), "输入差异 Markdown 没有抄下高度差值");
expect(diffMarkdown.includes("| 升交点地方时 LTAN | h | 6 | 10.5 | 4.5 | 否 |"), "输入差异 Markdown 没有抄下 LTAN 差值");
expect(!diffMarkdown.includes("蓄电池容量"), "仅差异 Markdown 列出了相同参数");
expect(diffMarkdown.includes("`simulated`") && diffMarkdown.includes("`unverified`"), "输入差异 Markdown 丢掉了 simulated 或 unverified");
expect(diffMarkdown.includes("SAT-REQ-007: not_satisfied") && diffMarkdown.includes("Stage F: not_met"), "输入差异 Markdown 没有写下阶段边界");
expect(diffMarkdown.includes(SCHEME_INPUT_DIFF_HONESTY), "输入差异 Markdown 丢掉了诚实声明");
expect(!diffMarkdown.includes("measured") && !diffMarkdown.includes("已验证"), "输入差异 Markdown 把仿真写成了测量或已验证");
const allMarkdown = formatSchemeInputDiffMarkdown(ctx.schemeInputDiff, SCHEME_INPUT_DIFF_VIEW_ALL);
expect(allMarkdown.includes("蓄电池容量") && allMarkdown.includes("- 筛选: 全部参数"), "全部参数 Markdown 没有列出相同字段或筛选说明");
expect(formatSchemeInputDiffMarkdown(ctx.schemeInputDiff, SCHEME_INPUT_DIFF_VIEW_DIFF) === diffMarkdown, "同一份输入差异 Markdown 两次格式化结果不一致");

ctx.pairOptions = batchPairDiffSchemeOptions(ctx.batch);
expect(ctx.pairOptions.map((item) => item.schemeId).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "两两差值没有列出四套已加载预设");
expect(BATCH_PAIR_DIFF_DEFAULT_BASE === "scheme-a" && BATCH_PAIR_DIFF_DEFAULT_COMPARE === "scheme-6u-dd", "两两差值默认方案不是 scheme-a 对 scheme-6u-dd");

ctx.pairAto6u = buildBatchPairDiff(ctx.batch, "scheme-a", "scheme-6u-dd");
const pairAltitude = ctx.pairAto6u.rows.find((row) => row.key === "altitude_m");
const pairLtan = ctx.pairAto6u.rows.find((row) => row.key === "ltan_hours");
const pairMargin = ctx.pairAto6u.rows.find((row) => row.key === "power_margin_w");
expect(ctx.pairAto6u.sameScheme === false, "方案 A 对 6U 晨昏轨被误判为同一方案");
expect(ctx.pairAto6u.base.schemeId === "scheme-a" && ctx.pairAto6u.compare.schemeId === "scheme-6u-dd", "两两差值丢掉了默认方案标识");
expect(ctx.pairAto6u.base.frozenIdentity === SCHEME_A_ID && ctx.pairAto6u.compare.frozenIdentity === ctx.batch.rows[2]?.frozen_identity, "两两差值丢掉了冻结身份");
expect(ctx.pairAto6u.base.sourceSha256 === ctx.batch.rows[0]?.source_sha256 && ctx.pairAto6u.compare.sourceSha256 === ctx.batch.rows[2]?.source_sha256, "两两差值丢掉了源 SHA-256");
expect(pairAltitude?.base === "500000.000000" && pairAltitude.compare === "520000.000000" && pairAltitude.delta === "20000.000000" && pairAltitude.unit === "m", "轨道高度没有按已发表原文写出中立差值 对比 − 基准");
expect(pairLtan?.base === "6.000000" && pairLtan.compare === "6.000000" && pairLtan.delta === "0.000000", "相同 LTAN 没有保持中立零差值");
expect(pairMargin?.base === "13.728951" && pairMargin.compare === "10.646204" && pairMargin.delta === "-3.082747", "功率裕度没有按已发表原文写出中立差值 对比 − 基准");
expect(ctx.pairAto6u.rows.map((row) => row.key).join(",") === "altitude_m,ltan_hours,illumination_sunlit_fraction,eclipse_duration_s,array_generation_w,bus_load_w,power_margin_w,body_temperature_envelope_low_k,body_temperature_envelope_high_k,array_temperature_envelope_low_k,array_temperature_envelope_high_k", "两两差值没有只列出夹具里的数值指标");

const swappedIds = swapBatchPairDiffSelection({ baseId: "scheme-a", compareId: "scheme-6u-dd" });
expect(swappedIds.baseId === "scheme-6u-dd" && swappedIds.compareId === "scheme-a", "互换没有交换基准方案与对比方案");
const pair6uToA = buildBatchPairDiff(ctx.batch, swappedIds.baseId, swappedIds.compareId);
const swappedAltitude = pair6uToA.rows.find((row) => row.key === "altitude_m");
const swappedMargin = pair6uToA.rows.find((row) => row.key === "power_margin_w");
expect(swappedAltitude?.delta === "-20000.000000" && swappedMargin?.delta === "3.082747", "互换后差值没有改成相反符号");

const pairAtoB = buildBatchPairDiff(ctx.batch, "scheme-a", "scheme-b");
const pairArrayLow = pairAtoB.rows.find((row) => row.key === "array_temperature_envelope_low_k");
expect(pairArrayLow?.base === "305.188877" && pairArrayLow.compare === BATCH_PAIR_DIFF_MISSING && pairArrayLow.delta === BATCH_PAIR_DIFF_MISSING, "方案 B 帆板温度低值缺失没有保持缺失，或仍参与了减法");
expect(pairAtoB.rows.find((row) => row.key === "array_temperature_envelope_high_k")?.delta === "-65.205521", "方案 B 帆板温度高值没有按已发表原文写出差值");

const missingPairReport = parseBatchCompare(JSON.stringify({
  ...JSON.parse(ctx.batchText) as Record<string, unknown>,
  rows: ctx.batch.rows.map((row, index) => index === 0 ? { ...row, power_margin_w: "missing" } : row),
}));
const missingPair = buildBatchPairDiff(missingPairReport, "scheme-a", "scheme-b");
const missingMargin = missingPair.rows.find((row) => row.key === "power_margin_w");
expect(missingMargin?.base === BATCH_PAIR_DIFF_MISSING && missingMargin.compare === "-19.225324" && missingMargin.delta === BATCH_PAIR_DIFF_MISSING, "一侧缺失的功率裕度没有保持缺失，或被填了默认值");

ctx.samePair = buildBatchPairDiff(ctx.batch, "scheme-a", "scheme-a");
expect(ctx.samePair.sameScheme === true, "同一方案没有给出同方案标记");
expect(ctx.samePair.rows.every((row) => row.delta === BATCH_PAIR_DIFF_MISSING), "同一方案仍计算了差值");
const sameMarkdown = formatBatchPairDiffMarkdown(ctx.samePair);
expect(sameMarkdown.includes(BATCH_PAIR_DIFF_SAME_NOTE), "同一方案 Markdown 没有中立提示");

const pairMarkdown = formatBatchPairDiffMarkdown(ctx.pairAto6u);
expect(pairMarkdown.startsWith("# 预设方案只读差值对照\n"), "两两差值 Markdown 标题不对");
expect(pairMarkdown.includes("`scheme-a`") && pairMarkdown.includes("`scheme-6u-dd`"), "两两差值 Markdown 没有方案标识");
expect(pairMarkdown.includes(SCHEME_A_ID) && pairMarkdown.includes(ctx.batch.rows[2]?.frozen_identity ?? ""), "两两差值 Markdown 丢掉了冻结身份");
expect(pairMarkdown.includes(ctx.batch.rows[0]?.source_sha256 ?? "") && pairMarkdown.includes(ctx.batch.rows[2]?.source_sha256 ?? ""), "两两差值 Markdown 丢掉了源 SHA-256");
expect(pairMarkdown.includes("| 轨道高度 | m | 500000.000000 | 520000.000000 | 20000.000000 |"), "两两差值 Markdown 没有抄下高度差值");
expect(pairMarkdown.includes("`simulated`") && pairMarkdown.includes("`unverified`"), "两两差值 Markdown 丢掉了 simulated 或 unverified");
expect(pairMarkdown.includes("SAT-REQ-007: not_satisfied") && pairMarkdown.includes("Stage F: not_met"), "两两差值 Markdown 没有写下阶段边界");
expect(pairMarkdown.includes(BATCH_PAIR_DIFF_HONESTY), "两两差值 Markdown 丢掉了诚实声明");
expect(!pairMarkdown.includes("measured") && !pairMarkdown.includes("已验证") && !pairMarkdown.includes("最佳方案") && !pairMarkdown.includes("评分"), "两两差值 Markdown 把仿真写成了测量、已验证或排名");
expect(formatBatchPairDiffMarkdown(ctx.pairAto6u) === pairMarkdown, "同一份两两差值 Markdown 两次格式化结果不一致");
const missingPairMarkdown = formatBatchPairDiffMarkdown(pairAtoB);
expect(missingPairMarkdown.includes("| 帆板温度包络低值 | K | 305.188877 | 缺失 | 缺失 |"), "两两差值 Markdown 没有把缺失帆板温度低值保持为缺失");

const deltaAll = formatCompareDeltaMarkdown(ctx.compare, COMPARE_FOCUS_ALL);
expect(deltaAll.startsWith("# 关键差值摘要 · 全部\n"), "关键差值摘要标题没有写明全部范围");
expect(deltaAll.includes("- 维度范围: 全部"), "关键差值摘要没有写明全部维度范围");
expect(deltaAll.includes(identityPrefix(SCHEME_A_ID)) && deltaAll.includes(identityPrefix(SCHEME_B_ID)), "关键差值摘要丢掉了方案 A 或方案 B 冻结身份前缀");
expect(compareDeltaKeyNames(COMPARE_FOCUS_ALL).join(",") === COMPARE_BRIEF_KEY_NAMES.join(","), "全部范围没有覆盖全部 8 项关键差值");
expect(COMPARE_BRIEF_KEY_NAMES.every((name) => deltaAll.includes(`\`${name}\``)), "全部范围摘要没有列出全部 8 项关键差值");
expect(deltaAll.includes("1.000000") && deltaAll.includes("0.644458") && deltaAll.includes("-0.355542"), "全部范围摘要没有抄下已发表日照分数");
expect(deltaAll.includes("2062.580341") && deltaAll.includes("43.728951") && deltaAll.includes("10.774676"), "全部范围摘要没有抄下已发表地影时长或发电");
expect(deltaAll.includes("13.728951") && deltaAll.includes("-19.225324") && deltaAll.includes("-32.954275"), "全部范围摘要没有抄下已发表功率裕度");
expect(deltaAll.includes("305.188877 | missing | missing"), "全部范围摘要没有把帆板温度低值保持为 missing");
expect(deltaAll.includes("方案 B 低于方案 A") && deltaAll.includes("方案 B 高于方案 A"), "全部范围摘要没有沿用既有差值方向文案");
expect(deltaAll.includes("`simulated`") && deltaAll.includes("`unverified`"), "关键差值摘要丢掉了 simulated 或 unverified");
expect(deltaAll.includes("SAT-REQ-007: not_satisfied") && deltaAll.includes("Stage F: not_met") && deltaAll.includes("不是科学验收"), "关键差值摘要没有写下阶段边界或不是科学验收");
expect(deltaAll.includes(COMPARE_DELTA_MARKDOWN_HONESTY), "关键差值摘要丢掉了诚实声明");
expect(!deltaAll.includes("measured") && !deltaAll.includes("已验证") && !deltaAll.includes("最佳方案") && !deltaAll.includes("评分"), "关键差值摘要把仿真写成了测量、已验证或排名");
expect(formatCompareDeltaMarkdown(ctx.compare, COMPARE_FOCUS_ALL) === deltaAll, "同一份关键差值摘要两次格式化结果不一致");

const deltaOrbit = formatCompareDeltaMarkdown(ctx.compare, COMPARE_FOCUS_ORBIT);
expect(deltaOrbit.includes("- 维度范围: 轨道") && deltaOrbit.startsWith("# 关键差值摘要 · 轨道\n"), "轨道聚焦摘要没有写明轨道范围");
expect(deltaOrbit.includes("`illumination_sunlit_fraction`") && deltaOrbit.includes("`eclipse_duration_s`"), "轨道聚焦摘要没有列出日照分数或地影时长");
expect(!deltaOrbit.includes("`power_margin_w`") && !deltaOrbit.includes("`array_generation_w`") && !deltaOrbit.includes("`body_temperature_envelope_low_k`"), "轨道聚焦摘要列出了其他维度的直读项");
expect(compareDeltaKeyNames(COMPARE_FOCUS_ORBIT).join(",") === "illumination_sunlit_fraction,eclipse_duration_s", "轨道聚焦没有只保留轨道直读项");

const deltaEnergy = formatCompareDeltaMarkdown(ctx.compare, COMPARE_FOCUS_ENERGY);
expect(deltaEnergy.includes("- 维度范围: 能源") && deltaEnergy.includes("`array_generation_w`") && deltaEnergy.includes("`power_margin_w`"), "能源聚焦摘要没有列出发电或功率裕度");
expect(!deltaEnergy.includes("`illumination_sunlit_fraction`") && !deltaEnergy.includes("`body_temperature_envelope_low_k`"), "能源聚焦摘要列出了其他维度的直读项");

const deltaThermal = formatCompareDeltaMarkdown(ctx.compare, COMPARE_FOCUS_THERMAL);
expect(deltaThermal.includes("- 维度范围: 热") && deltaThermal.includes("`body_temperature_envelope_low_k`") && deltaThermal.includes("`array_temperature_envelope_high_k`"), "热聚焦摘要没有列出温度包络");
expect(!deltaThermal.includes("`illumination_sunlit_fraction`") && !deltaThermal.includes("`power_margin_w`"), "热聚焦摘要列出了其他维度的直读项");
expect(deltaThermal.includes("missing"), "热聚焦摘要没有把缺值保持为 missing");

const deltaAttitude = formatCompareDeltaMarkdown(ctx.compare, COMPARE_DELTA_FOCUS_ATTITUDE);
expect(deltaAttitude.includes("- 维度范围: 姿态") && deltaAttitude.startsWith("# 关键差值摘要 · 姿态\n"), "姿态聚焦摘要没有写明姿态范围");
expect(compareDeltaKeyNames(COMPARE_DELTA_FOCUS_ATTITUDE).length === 0, "姿态聚焦仍列出了关键差值直读项");
expect(deltaAttitude.includes("当前维度范围没有关键差值直读项。"), "姿态聚焦摘要没有给出当前范围空状态");
expect(!COMPARE_BRIEF_KEY_NAMES.some((name) => deltaAttitude.includes(`\`${name}\``)), "姿态聚焦摘要列出了轨道、能源或热的直读项");
expect(deltaAttitude.includes(identityPrefix(SCHEME_A_ID)) && deltaAttitude.includes("不是科学验收"), "姿态聚焦摘要丢掉了冻结身份前缀或诚实边界");

const missingDeltaCompare = parseCompare(readFileSync(join(fixtures, "compare.txt"), "utf8"));
const missingMarginRow = missingDeltaCompare.rows.find((row) => row.name === "power_margin_w");
if (missingMarginRow !== undefined) {
  missingMarginRow.schemeA = { raw: "missing", present: false };
  missingMarginRow.schemeB = { raw: "missing", present: false };
  missingMarginRow.difference = { raw: "missing", present: false };
}
const missingDeltaMarkdown = formatCompareDeltaMarkdown(missingDeltaCompare, COMPARE_FOCUS_ENERGY);
expect(missingDeltaMarkdown.includes(`| 功率裕度 \`power_margin_w\` | W | ${COMPARE_DELTA_MARKDOWN_MISSING} | ${COMPARE_DELTA_MARKDOWN_MISSING} | ${COMPARE_DELTA_MARKDOWN_MISSING} | 缺失 |`), "缺值功率裕度没有保持 missing");
expect(!missingDeltaMarkdown.includes("0.000000 | 缺失 |") && !/power_margin_w[^\n]*0 W/.test(missingDeltaMarkdown), "缺值功率裕度被写成了 0");

expect(SUMMARY_EXPORT_MISSING === "missing" && SUMMARY_EXPORT_QUE_SHI === "缺失", "共享摘要格式缺值占位不是 missing，或中文缺失标记变了");
expect(asRecord({ a: 1 })?.a === 1 && asRecord(null) === undefined && asRecord([]) === undefined && asRecord("x") === undefined, "asRecord 没有只接受普通对象");
expect(asArray([1, 2]).length === 2 && asArray(null).length === 0 && asArray({}).length === 0, "asArray 没有把非数组收成空数组");
expect(publishedText("  scheme-a  ") === "scheme-a" && publishedText("") === SUMMARY_EXPORT_MISSING && publishedText("   ") === SUMMARY_EXPORT_MISSING && publishedText(null) === SUMMARY_EXPORT_MISSING && publishedText(1) === SUMMARY_EXPORT_MISSING, "publishedText 没有把空串、空白或非字符串收成 missing");
expect(publishedText(SUMMARY_EXPORT_QUE_SHI) === SUMMARY_EXPORT_QUE_SHI && publishedText("  缺失  ") === SUMMARY_EXPORT_QUE_SHI, "publishedText 把「缺失」收成了 missing");
expect(publishedMissingText("") === SUMMARY_EXPORT_MISSING && publishedMissingText(" \t") === SUMMARY_EXPORT_MISSING && publishedMissingText(SUMMARY_EXPORT_QUE_SHI) === SUMMARY_EXPORT_MISSING && publishedMissingText("  缺失  ") === SUMMARY_EXPORT_MISSING && publishedMissingText("scheme-a") === "scheme-a", "publishedMissingText 没有把空串、空白或「缺失」收成 missing");
expect(publishedMarking(null) === "simulated" && publishedMarking("") === "simulated" && publishedMarking(SUMMARY_EXPORT_QUE_SHI) === "simulated" && publishedMarking("simulated") === "simulated" && publishedMarking("assumed") === "assumed", "publishedMarking 缺省没有落到 simulated");
expect(publishedStatus(undefined) === "unverified" && publishedStatus("  ") === "unverified" && publishedStatus(SUMMARY_EXPORT_QUE_SHI) === "unverified" && publishedStatus("unverified") === "unverified", "publishedStatus 缺省没有落到 unverified");
expect(publishedSatReq(null) === "not_satisfied" && publishedSatReq(SUMMARY_EXPORT_QUE_SHI) === "not_satisfied" && publishedSatReq("not_satisfied") === "not_satisfied", "publishedSatReq 缺省没有落到 not_satisfied");
expect(publishedStageF("") === "not_met" && publishedStageF(SUMMARY_EXPORT_QUE_SHI) === "not_met" && publishedStageF("not_met") === "not_met", "publishedStageF 缺省没有落到 not_met");
expect(markdownCell("  几何|可达\n第二行  ") === "几何\\|可达 第二行" && markdownCell("a\r\nb") === "a b" && markdownCell("a\rb") === "a b" && markdownCell("") === SUMMARY_EXPORT_MISSING, "markdownCell 没有转义管道符或换行，或没有把空串收成 missing");
expect(markdownCell(SUMMARY_EXPORT_QUE_SHI) === SUMMARY_EXPORT_QUE_SHI && markdownMissingCell(SUMMARY_EXPORT_QUE_SHI) === SUMMARY_EXPORT_MISSING && markdownMissingCell("覆盖|重访") === "覆盖\\|重访", "markdownCell 与 markdownMissingCell 对「缺失」的处理不一致");
expect(formatAccessExportMarkdown({ lighting: { label: SUMMARY_EXPORT_QUE_SHI } }).includes(SUMMARY_EXPORT_QUE_SHI), "过境摘要把「缺失」收成了 missing");
expect(formatGeometryExportMarkdown({ scheme_a: { id: SUMMARY_EXPORT_QUE_SHI } }).includes("- scheme_id: 缺失"), "几何摘要把「缺失」收成了 missing");
expect(formatLaunchExportMarkdown({ reports: [{ scheme_id: "scheme-launch-gap", mass_kg: SUMMARY_EXPORT_QUE_SHI }] }).includes("| `mass_kg` | missing |"), "发射约束摘要没有把「缺失」收成 missing");
expect(formatCoverageExportMarkdown({ schemes: [{ scheme_id: SUMMARY_EXPORT_QUE_SHI }] }).includes("## missing"), "覆盖与重访摘要没有把「缺失」收成 missing");

ctx.summaryExportFormatSource = readFileSync(join(workbench, "src/ui/summary-export-format.ts"), "utf8");
expect(ctx.summaryExportFormatSource.includes("export function publishedText") && ctx.summaryExportFormatSource.includes("export function publishedMissingText") && ctx.summaryExportFormatSource.includes("export function markdownCell") && ctx.summaryExportFormatSource.includes("export function asRecord") && ctx.summaryExportFormatSource.includes("export function asArray"), "共享摘要格式模块没有导出纯逻辑助手");
}
