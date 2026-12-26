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

export function runCheckUnitSweepGrid(ctx: CheckUnitContext): void {
ctx.altitudeSweep = parseSweep(readFileSync(join(fixtures, "sweep-altitude.json"), "utf8"));
ctx.ltanSweep = parseSweep(readFileSync(join(fixtures, "sweep-ltan.json"), "utf8"));
const altitudeCsv = formatSweepCsv(ctx.altitudeSweep);
const ltanCsv = formatSweepCsv(ctx.ltanSweep);
const sweepHeader = SWEEP_CSV_HEADER.join(",");

expect(SWEEP_ALTITUDE_CSV_FILENAME === "indigit-sat-sweep-altitude.csv" && SWEEP_LTAN_CSV_FILENAME === "indigit-sat-sweep-ltan.csv", "扫频 CSV 文件名不对");
expect(sweepCsvFilename("altitude_m") === SWEEP_ALTITUDE_CSV_FILENAME && sweepCsvFilename("ltan_hours") === SWEEP_LTAN_CSV_FILENAME, "扫频 CSV 文件名没有按当前参数选择");
expect(SWEEP_CSV_HEADER.length === 17, "扫频 CSV 不是 17 列");
expect(ctx.altitudeSweep.point_count === 9 && ctx.ltanSweep.point_count === 7, "扫频夹具点数不对");
expect(ctx.altitudeSweep.baseline_frozen_identity === SCHEME_A_ID && ctx.ltanSweep.baseline_frozen_identity === SCHEME_A_ID, "扫频夹具丢掉了方案 A 冻结身份");
expect(publishedSweepCell("missing") === "missing" && publishedSweepCell("") === "missing" && publishedSweepCell("13.728951") === "13.728951", "扫频格子没有把缺失保持为 missing");

const altitudeLines = altitudeCsv.trimEnd().split("\n");
const ltanLines = ltanCsv.trimEnd().split("\n");
expect(altitudeLines.length === 10 && ltanLines.length === 8, "扫频 CSV 行数不是表头加采样点");
expect(altitudeLines[0] === sweepHeader && ltanLines[0] === sweepHeader, "扫频 CSV 表头与 sat sweep --format csv 不一致");
expect(sweepHeader === "param_name,param_value,frozen_identity,illumination_sunlit_fraction,eclipse_duration_s,array_generation_w,bus_load_w,power_margin_w,eclipse_verdict,body_temperature_envelope_low_k,body_temperature_envelope_high_k,array_temperature_envelope_low_k,array_temperature_envelope_high_k,output_marking,scientific_status,sat_req_007,stage_f", "扫频 CSV 表头列名不对");
expect(altitudeLines[3]?.includes("altitude_m,500000.000000") === true && altitudeLines[3]?.includes("43.728951") === true, "高度扫频 CSV 没有抄下方案 A 已发表发电");
expect(ltanLines[3]?.includes("ltan_hours,8.000000") === true && ltanLines[3]?.includes(",missing,294.409187,simulated,unverified,not_satisfied,not_met") === true, "LTAN 扫频 CSV 没有把帆板低值保持为 missing，或丢掉了诚实列");
expect(ltanLines[7]?.includes(",missing,missing,simulated,unverified,not_satisfied,not_met") === true, "LTAN 扫频 CSV 没有把 12 h 帆板两端保持为 missing");
expect(altitudeLines.slice(1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "高度扫频 CSV 没有在每一行写下诚实列");
expect(ltanLines.slice(1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "LTAN 扫频 CSV 没有在每一行写下诚实列");
expect(ctx.altitudeSweep.honesty.output_marking === "simulated" && ctx.altitudeSweep.honesty.scientific_status === "unverified", "扫频导出丢掉了 simulated 或 unverified");
expect(ctx.altitudeSweep.honesty.sat_req_007 === "not_satisfied" && ctx.altitudeSweep.honesty.stage_f === "not_met", "扫频导出改写了 SAT-REQ-007 或 Stage F");
expect(!altitudeCsv.includes("go run") && !ltanCsv.includes("go run"), "扫频 CSV 路径调用了 sat");

ctx.missingSweep = parseSweep(JSON.stringify({
  ...JSON.parse(readFileSync(join(fixtures, "sweep-altitude.json"), "utf8")) as Record<string, unknown>,
  points: ctx.altitudeSweep.points.map((point, index) => index === 0 ? { ...point, power_margin_w: "missing" } : point),
}));
const missingSweepCsv = formatSweepCsv(ctx.missingSweep);
expect(missingSweepCsv.split("\n")[1]?.includes(",missing,carries,") === true, "扫频 CSV 没有把缺失功率裕度保持为 missing");
expect(!missingSweepCsv.split("\n")[1]?.includes(",0.000000,carries,"), "缺失功率裕度被填成了 0");

const againAltitudeCsv = formatSweepCsv(ctx.altitudeSweep);
const againLtanCsv = formatSweepCsv(ctx.ltanSweep);
expect(againAltitudeCsv === altitudeCsv && againLtanCsv === ltanCsv, "同一份扫频两次格式化结果不一致");

const altitudeMarkdown = formatSweepMarkdown(ctx.altitudeSweep);
const ltanMarkdown = formatSweepMarkdown(ctx.ltanSweep);
expect(altitudeMarkdown.startsWith("# 参数扫频报告\n") && ltanMarkdown.startsWith("# 参数扫频报告\n"), "扫频 Markdown 标题不对");
expect(altitudeMarkdown.includes(SCHEME_A_ID) && altitudeMarkdown.includes("43.728951") && altitudeMarkdown.includes("13.728951"), "高度扫频 Markdown 没有抄下方案 A 已发表发电或功率裕度");
expect(ltanMarkdown.includes("| missing |") && ltanMarkdown.includes("missing"), "LTAN 扫频 Markdown 没有把缺失格子保持为 missing");
expect(altitudeMarkdown.includes("不排名") && !altitudeMarkdown.includes("最佳方案") && !ltanMarkdown.includes("评分"), "扫频 Markdown 写成了主观排名");
expect(altitudeMarkdown.includes("SAT-REQ-007: not_satisfied") && ltanMarkdown.includes("Stage F: not_met"), "扫频 Markdown 没有写下阶段边界");
expect(!altitudeMarkdown.includes("go run") && !ltanMarkdown.includes("go run"), "扫频 Markdown 路径调用了 sat");
expect(formatSweepMarkdown(ctx.altitudeSweep) === altitudeMarkdown && formatSweepMarkdown(ctx.ltanSweep) === ltanMarkdown, "同一份扫频两次 Markdown 格式化结果不一致");

expect(sweepPointShownValue("missing") === "缺失" && sweepPointShownValue("") === "缺失" && sweepPointShownValue("13.728951") === "13.728951", "扫频详情没有把 missing 显示为缺失");
expect(moveSweepPointSelection(null, "ArrowRight", 9) === 0 && moveSweepPointSelection(null, "Home", 9) === 0, "尚未选中时右方向键或 Home 没有落到首点");
expect(moveSweepPointSelection(null, "ArrowLeft", 9) === 8 && moveSweepPointSelection(null, "End", 7) === 6, "尚未选中时左方向键或 End 没有落到末点");
expect(moveSweepPointSelection(0, "ArrowLeft", 9) === 0 && moveSweepPointSelection(8, "ArrowRight", 9) === 8, "扫频方向键在边缘没有停住");
expect(moveSweepPointSelection(2, "ArrowRight", 9) === 3 && moveSweepPointSelection(2, "ArrowLeft", 9) === 1, "扫频方向键没有切换选中点");
expect(moveSweepPointSelection(4, "Home", 9) === 0 && moveSweepPointSelection(4, "End", 9) === 8, "扫频 Home 或 End 没有落到首末点");
expect(moveSweepPointSelection(3, "Escape", 9) === null && moveSweepPointSelection(null, "Escape", 9) === null, "Escape 没有清除扫频选中");
expect(moveSweepPointSelection(0, "ArrowRight", 0) === null && moveSweepPointSelection(1, "Home", -1) === null, "空扫频仍给出了选中索引");
expect(isSweepPointNavKey("ArrowLeft") && isSweepPointNavKey("Home") && isSweepPointNavKey("Escape") && !isSweepPointNavKey("Enter"), "扫频导航键判定不对");
const altitudeDetail = formatSweepPointDetail(ctx.altitudeSweep, 2);
expect(altitudeDetail.includes("轨道高度 500000.000000 m") && altitudeDetail.includes("功率裕度 W 13.728951") && altitudeDetail.includes("发电 W 43.728951"), "高度扫频详情没有抄下方案 A 已发表工况");
expect(altitudeDetail.includes("simulated") && altitudeDetail.includes("unverified") && altitudeDetail.includes("SAT-REQ-007: not_satisfied") && altitudeDetail.includes("Stage F: not_met"), "扫频详情没有写下诚实边界");
expect(altitudeDetail.includes(SWEEP_POINT_DETAIL_HONESTY) && !altitudeDetail.includes("最优") && !altitudeDetail.includes("推荐") && !altitudeDetail.includes("最佳"), "扫频详情丢掉了诚实说明或写成了主观排名");
const ltanMissingDetail = formatSweepPointDetail(ctx.ltanSweep, 2);
expect(ltanMissingDetail.includes("升交点地方时 LTAN 8.000000 h") && ltanMissingDetail.includes("帆板低 K 缺失") && ltanMissingDetail.includes("温度低值 °C 缺失"), "LTAN 扫频详情没有把缺失帆板低值或温度低值显示为缺失");
expect(!ltanMissingDetail.includes("帆板低 K 0") && !ltanMissingDetail.includes("missing"), "缺失点被填成了 0，或详情条没有把 missing 写成缺失");
expect(formatSweepPointDetail(ctx.altitudeSweep, null) === SWEEP_POINT_DETAIL_IDLE, "未选中时详情条没有给出只读说明");
expect(formatSweepPointDetail(ctx.altitudeSweep, 99).includes("缺失"), "越界选中点没有保持缺失");
expect(formatSweepPointDetail(ctx.altitudeSweep, -1).includes("缺失"), "负索引选中点没有保持缺失");
const altitudeFocusMarkdown = formatSweepFocusMarkdown(ctx.altitudeSweep);
const ltanFocusMarkdown = formatSweepFocusMarkdown(ctx.ltanSweep);
expect(altitudeFocusMarkdown === altitudeMarkdown && ltanFocusMarkdown === ltanMarkdown, "扫频聚焦 Markdown 没有复用已发表扫频摘要");
expect(ltanFocusMarkdown.includes("| missing |") && ltanFocusMarkdown.includes("missing"), "扫频聚焦 Markdown 没有把缺失格子保持为 missing");
expect(altitudeFocusMarkdown.includes("simulated") && altitudeFocusMarkdown.includes("unverified") && altitudeFocusMarkdown.includes("SAT-REQ-007: not_satisfied") && altitudeFocusMarkdown.includes("Stage F: not_met"), "扫频聚焦 Markdown 没有写下诚实声明");
expect(formatSweepFocusMarkdown(ctx.altitudeSweep) === altitudeFocusMarkdown, "同一份扫频两次聚焦 Markdown 格式化结果不一致");

const gridText = readFileSync(join(fixtures, "sweep-grid-altitude-ltan.json"), "utf8");
const grid = parseSweepGrid(gridText);
const gridCsv = formatSweepGridCsv(grid);
const gridHeader = SWEEP_GRID_CSV_HEADER.join(",");
expect(SWEEP_GRID_CSV_FILENAME === "indigit-sat-sweep-grid-altitude-ltan.csv", "二维网格 CSV 文件名不对");
expect(SWEEP_GRID_CSV_HEADER.length === 19, "二维网格 CSV 不是 19 列");
expect(grid.point_count === 25 && grid.points.length === 25 && grid.x_steps === 5 && grid.y_steps === 5, "二维网格夹具点数不对");
expect(grid.baseline_frozen_identity === SCHEME_A_ID && grid.baseline_source_sha256 === "sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47", "二维网格夹具丢掉了方案 A 冻结身份或源 SHA-256");
expect(publishedSweepGridCell("missing") === "missing" && publishedSweepGridCell("") === "missing" && publishedSweepGridCell("13.728951") === "13.728951", "二维网格格子没有把缺失保持为 missing");
expect(SWEEP_GRID_METRICS.map((metric) => metric.id).join(",") === "illumination_sunlit_fraction,eclipse_duration_s,power_margin_w,body_temperature_envelope_low_k,array_temperature_envelope_low_k", "二维网格指标清单不对");
expect(sweepGridMetricValue(grid.points[0]!, "power_margin_w") === "13.728951", "二维网格没有抄下方案 A 已发表功率裕度");
expect(sweepGridMetricValue(grid.points[5]!, "array_temperature_envelope_low_k") === "missing", "二维网格没有把帆板低值保持为 missing");

const sunlitMatrix = buildSweepGridMatrix(grid, "illumination_sunlit_fraction");
expect(sunlitMatrix.xValues.length === 5 && sunlitMatrix.yValues.length === 5, "二维网格矩阵轴长不对");
expect(sunlitMatrix.cells[0]?.[0] === "1.000000" && sunlitMatrix.cells[4]?.[4] === "0.632964", "二维网格矩阵没有按 y 行 x 列抄下已发表日照分数");
expect(sunlitMatrix.cells.every((row) => row.length === 5) && sunlitMatrix.intensities.every((row) => row.length === 5) && sunlitMatrix.extrema.every((row) => row.length === 5), "二维网格矩阵行列不齐");
const arrayLowMatrix = buildSweepGridMatrix(grid, "array_temperature_envelope_low_k");
expect(arrayLowMatrix.cells[1]?.[0] === "missing" && arrayLowMatrix.intensities[1]?.[0] === null && arrayLowMatrix.extrema[1]?.[0] === null, "二维网格矩阵没有把 missing 保持为 missing，或给缺失上了层次");
expect(arrayLowMatrix.cells[0]?.[0] === "305.188877", "二维网格矩阵没有抄下方案 A 已发表帆板低值");
expect(sweepGridNormalize(["missing", "", "missing"]).every((value) => value === null), "全缺失指标没有保持无层次");
expect(sweepGridNormalize(["1.000000", "1.000000"]).every((value) => value === 0), "全部相等的已发表值没有落到统一低强度");
expect(sweepGridNormalize(["1.000000", "1.000000"]).every((value) => value !== null && Number.isFinite(value)), "全部相等时归一化出现了 NaN");
const ranged = sweepGridNormalize(["0.000000", "1.000000", "2.000000", "missing"]);
expect(ranged[0] === 0 && ranged[1] === 0.5 && ranged[2] === 1 && ranged[3] === null, "二维网格归一化没有按已发表有限值线性映射");
expect(ranged.every((value) => value === null || Number.isFinite(value)), "二维网格归一化出现了 NaN");
expect(sweepGridExtremaMarks(["0.000000", "1.000000", "2.000000", "missing"]).join(",") === "min,,max,", "二维网格没有按当前指标标出最小与最大");
expect(sweepGridExtremaIndexes(["0.000000", "1.000000", "2.000000", "missing"]).minIndexes.join(",") === "0" && sweepGridExtremaIndexes(["0.000000", "1.000000", "2.000000", "missing"]).maxIndexes.join(",") === "2", "二维网格极值索引不对");
expect(sweepGridExtremaIndexes(["1.000000", "1.000000"]).labeled === false && sweepGridExtremaMarks(["1.000000", "1.000000"]).every((mark) => mark === null), "全相等时仍标注了最小或最大");
expect(sweepGridExtremaIndexes(["missing", "missing"]).labeled === false, "无有效格时仍标注了极值");
expect(sweepGridExtremaLabel("min") === "最小" && sweepGridExtremaLabel("max") === "最大" && sweepGridExtremaLabel(null) === "", "极值标注没有使用中立的最小或最大");
expect(!["最优", "推荐", "最佳"].some((word) => sweepGridExtremaLabel("min").includes(word) || sweepGridExtremaLabel("max").includes(word)), "极值标注使用了主观排名词");
expect(sunlitMatrix.extrema.flat().includes("min") && sunlitMatrix.extrema.flat().includes("max"), "日照分数矩阵没有标出最小或最大");
const firstDetail = formatSweepGridCellDetail(grid, 0, 0);
expect(firstDetail.includes("轨道高度 500000.000000 m") && firstDetail.includes("升交点地方时 LTAN 6.000000 h"), "详情条没有抄下选中格的高度或 LTAN");
expect(firstDetail.includes("日照分数 1.000000") && firstDetail.includes("地影时长 s 0.000000") && firstDetail.includes("功率裕度 W 13.728951") && firstDetail.includes("本体低 K 255.729250") && firstDetail.includes("帆板低 K 305.188877"), "详情条没有列出五项已发表关键指标原文");
expect(firstDetail.includes("simulated") && firstDetail.includes("unverified") && firstDetail.includes("SAT-REQ-007: not_satisfied") && firstDetail.includes("Stage F: not_met"), "详情条没有写下诚实边界");
expect(firstDetail.includes(SWEEP_GRID_DETAIL_HONESTY) && !firstDetail.includes("最优") && !firstDetail.includes("推荐") && !firstDetail.includes("最佳"), "详情条丢掉了诚实说明或写成了主观排名");
const missingArrayDetail = formatSweepGridCellDetail(grid, 0, 1);
expect(missingArrayDetail.includes("帆板低 K missing"), "详情条没有把缺失帆板低值保持为 missing");
expect(formatSweepGridCellDetail(grid, 9, 9).includes("missing"), "越界选中格没有保持 missing");
expect(moveSweepGridSelection(0, 0, "ArrowLeft", 5, 5).xIndex === 0 && moveSweepGridSelection(0, 0, "ArrowUp", 5, 5).yIndex === 0, "矩阵方向键在边缘没有停住");
expect(moveSweepGridSelection(0, 0, "ArrowRight", 5, 5).xIndex === 1 && moveSweepGridSelection(0, 0, "ArrowDown", 5, 5).yIndex === 1, "矩阵方向键没有切换选中格");
expect(sweepGridCrosshairKind(2, 3, 2, 3) === "selected", "十字引导没有把选中格单独标出");
expect(sweepGridCrosshairKind(0, 3, 2, 3) === "row" && sweepGridCrosshairKind(4, 3, 2, 3) === "row", "十字引导没有标出同行单元格");
expect(sweepGridCrosshairKind(2, 0, 2, 3) === "column" && sweepGridCrosshairKind(2, 4, 2, 3) === "column", "十字引导没有标出同列单元格");
expect(sweepGridCrosshairKind(0, 0, 2, 3) === "none" && sweepGridCrosshairKind(4, 1, 2, 3) === "none", "十字引导把无关格也标上了");
expect(sweepGridHeaderCrosshair("row", 3, 2, 3) && !sweepGridHeaderCrosshair("row", 1, 2, 3), "十字引导没有判定行首");
expect(sweepGridHeaderCrosshair("column", 2, 2, 3) && !sweepGridHeaderCrosshair("column", 0, 2, 3), "十字引导没有判定列首");
expect(sweepGridMetricUnit("illumination_sunlit_fraction") === "1" && sweepGridMetricUnit("eclipse_duration_s") === "s" && sweepGridMetricUnit("power_margin_w") === "W" && sweepGridMetricUnit("body_temperature_envelope_low_k") === "K", "二维网格指标单位不对");

const sunlitMarkdown = formatSweepGridMetricMarkdown(grid, "illumination_sunlit_fraction");
expect(sunlitMarkdown.startsWith("# 二维权衡矩阵 · 日照分数\n"), "二维网格 Markdown 标题不对");
expect(sunlitMarkdown.includes("指标: 日照分数（`illumination_sunlit_fraction`）") && sunlitMarkdown.includes("单位: 1"), "二维网格 Markdown 没有写下指标名称或单位");
expect(sunlitMarkdown.includes("| `ltan_hours` \\ `altitude_m` | 500000.000000 | 525000.000000 | 550000.000000 | 575000.000000 | 600000.000000 |"), "二维网格 Markdown 没有写下高度列坐标");
expect(sunlitMarkdown.includes("| 6.000000 | 1.000000 |") && sunlitMarkdown.includes("| 12.000000 |") && sunlitMarkdown.includes("0.632964"), "二维网格 Markdown 没有按行列坐标抄下已发表日照分数");
expect(sunlitMarkdown.includes("simulated") && sunlitMarkdown.includes("unverified") && sunlitMarkdown.includes("SAT-REQ-007: not_satisfied") && sunlitMarkdown.includes("Stage F: not_met"), "二维网格 Markdown 没有写下诚实声明");
expect(sunlitMarkdown.includes("不重算") && sunlitMarkdown.includes("不排名") && !sunlitMarkdown.includes("最佳方案") && !sunlitMarkdown.includes("评分"), "二维网格 Markdown 写成了主观排名或重算");
expect(!sunlitMarkdown.includes("go run"), "二维网格 Markdown 路径调用了 sat");
const arrayLowMarkdown = formatSweepGridMetricMarkdown(grid, "array_temperature_envelope_low_k");
expect(arrayLowMarkdown.includes("指标: 帆板低 K（`array_temperature_envelope_low_k`）") && arrayLowMarkdown.includes("单位: K"), "帆板低值 Markdown 没有写下指标名称或单位");
expect(arrayLowMarkdown.includes("| 7.500000 | missing |"), "二维网格 Markdown 没有把缺失帆板低值保持为 missing");
expect(!arrayLowMarkdown.includes("| 7.500000 | 0.000000 |"), "缺失帆板低值被填成了 0");
expect(formatSweepGridMetricMarkdown(grid, "illumination_sunlit_fraction") === sunlitMarkdown, "同一份二维网格两次 Markdown 格式化结果不一致");

const gridLines = gridCsv.trimEnd().split("\n");
expect(gridLines.length === 26, "二维网格 CSV 行数不是表头加 25 点");
expect(gridLines[0] === gridHeader, "二维网格 CSV 表头与 sat sweep-grid --format csv 不一致");
expect(gridHeader === "x_param,x_value,y_param,y_value,frozen_identity,illumination_sunlit_fraction,eclipse_duration_s,array_generation_w,bus_load_w,power_margin_w,eclipse_verdict,body_temperature_envelope_low_k,body_temperature_envelope_high_k,array_temperature_envelope_low_k,array_temperature_envelope_high_k,output_marking,scientific_status,sat_req_007,stage_f", "二维网格 CSV 表头列名不对");
expect(gridLines[1]?.includes("altitude_m,500000.000000,ltan_hours,6.000000") === true && gridLines[1]?.includes("43.728951") === true, "二维网格 CSV 没有抄下方案 A 已发表发电");
expect(gridLines[6]?.includes(",missing,299.207543,simulated,unverified,not_satisfied,not_met") === true, "二维网格 CSV 没有把帆板低值保持为 missing，或丢掉了诚实列");
expect(gridLines.slice(1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "二维网格 CSV 没有在每一行写下诚实列");
expect(grid.honesty.output_marking === "simulated" && grid.honesty.scientific_status === "unverified", "二维网格导出丢掉了 simulated 或 unverified");
expect(grid.honesty.sat_req_007 === "not_satisfied" && grid.honesty.stage_f === "not_met", "二维网格导出改写了 SAT-REQ-007 或 Stage F");
expect(!gridCsv.includes("go run"), "二维网格 CSV 路径调用了 sat");

const missingGrid = parseSweepGrid(JSON.stringify({
  ...JSON.parse(gridText) as Record<string, unknown>,
  points: grid.points.map((point, index) => index === 0 ? { ...point, power_margin_w: "missing" } : point),
}));
const missingPowerMarkdown = formatSweepGridMetricMarkdown(missingGrid, "power_margin_w");
expect(missingPowerMarkdown.includes("| 6.000000 | missing |"), "二维网格 Markdown 没有把缺失功率裕度保持为 missing");
const missingGridCsv = formatSweepGridCsv(missingGrid);
expect(missingGridCsv.split("\n")[1]?.includes(",missing,carries,") === true, "二维网格 CSV 没有把缺失功率裕度保持为 missing");
expect(!missingGridCsv.split("\n")[1]?.includes(",0.000000,carries,"), "缺失功率裕度被填成了 0");
expect(formatSweepGridCsv(grid) === gridCsv && buildSweepGridMatrix(grid, "power_margin_w").cells[0]?.[0] === "13.728951", "同一份二维网格两次格式化结果不一致");

const baselineRef = sweepGridBaselineRef(grid);
expect(baselineRef.present && baselineRef.point?.x_value === "500000.000000" && baselineRef.point.y_value === "6.000000" && baselineRef.point.frozen_identity === grid.baseline_frozen_identity, "二维网格没有用夹具基线冻结身份定位方案 A 参照格");
const baselineSummary = buildSweepGridSelectedCellSummary(grid, "power_margin_w", 0, 0);
expect(baselineSummary.found && baselineSummary.cellValue === "13.728951" && baselineSummary.baselineValue === "13.728951" && baselineSummary.delta === "0.000000", "基线格没有给出中立的零差值");
const otherSummary = buildSweepGridSelectedCellSummary(grid, "power_margin_w", 0, 1);
expect(otherSummary.cellValue === "5.686917" && otherSummary.delta === "-8.042034", "选中格没有按格子 − 基线写出中立功率裕度差值");
const missingArraySummary = buildSweepGridSelectedCellSummary(grid, "array_temperature_envelope_low_k", 0, 1);
expect(missingArraySummary.cellValue === SWEEP_GRID_MARKDOWN_MISSING && missingArraySummary.delta === SWEEP_GRID_MARKDOWN_MISSING, "缺失帆板低值没有保持缺失，或缺失值参与了减法");
expect(missingArraySummary.baselineValue === "305.188877", "缺失选中格没有保留方案 A 基线已发表帆板低值");
const missingPowerSummary = buildSweepGridSelectedCellSummary(missingGrid, "power_margin_w", 0, 0);
expect(missingPowerSummary.cellValue === SWEEP_GRID_MARKDOWN_MISSING && missingPowerSummary.delta === SWEEP_GRID_MARKDOWN_MISSING, "缺失功率裕度没有保持缺失，或缺失值参与了减法");
const outOfRangeSummary = buildSweepGridSelectedCellSummary(grid, "power_margin_w", 9, 9);
expect(!outOfRangeSummary.found && outOfRangeSummary.cellValue === SWEEP_GRID_MARKDOWN_MISSING && outOfRangeSummary.delta === SWEEP_GRID_MARKDOWN_MISSING, "越界选中格没有保持缺失");

const selectedDetail = formatSweepGridSelectedCellDetail(grid, "power_margin_w", 0, 1);
expect(selectedDetail.includes("轨道高度 500000.000000 m") && selectedDetail.includes("升交点地方时 LTAN 7.500000 h"), "选中格详情没有抄下高度或 LTAN");
expect(selectedDetail.includes("功率裕度 W 5.686917") && selectedDetail.includes("格子 − 基线 -8.042034"), "选中格详情没有列出已发表功率裕度或中立基线差值");
expect(selectedDetail.includes("simulated") && selectedDetail.includes("unverified") && selectedDetail.includes("SAT-REQ-007: not_satisfied") && selectedDetail.includes("Stage F: not_met"), "选中格详情没有写下诚实声明");
expect(!selectedDetail.includes("最优") && !selectedDetail.includes("推荐") && !selectedDetail.includes("最佳") && !selectedDetail.includes("评分"), "选中格详情写成了主观排名");
const missingArrayDetailCopy = formatSweepGridSelectedCellDetail(grid, "array_temperature_envelope_low_k", 0, 1);
expect(missingArrayDetailCopy.includes("帆板低 K missing") && missingArrayDetailCopy.includes("格子 − 基线 缺失"), "选中格详情没有把缺失帆板低值保持为 missing，或缺失差值没有写成缺失");
expect(!missingArrayDetailCopy.includes("格子 − 基线 0"), "缺失帆板低值被减成了 0");
expect(formatSweepGridSelectedCellDetail(grid, "power_margin_w", 9, 9).includes("missing"), "越界选中格详情没有保持 missing");

const copyMarkdown = formatSweepGridCopyMarkdown(grid, "illumination_sunlit_fraction", 4, 4);
expect(copyMarkdown.startsWith("# 二维权衡矩阵 · 日照分数\n"), "矩阵复制 Markdown 标题不对");
expect(copyMarkdown.includes("源夹具: `sweep-grid-altitude-ltan.json`") && copyMarkdown.includes("单位: 1"), "矩阵复制 Markdown 没有写下源标识或单位");
expect(copyMarkdown.includes(grid.baseline_frozen_identity) && copyMarkdown.includes(grid.baseline_source_sha256), "矩阵复制 Markdown 丢掉了基线冻结身份或源 SHA-256");
expect(copyMarkdown.includes("| `ltan_hours` \\ `altitude_m` | 500000.000000 | 525000.000000 | 550000.000000 | 575000.000000 | 600000.000000 |"), "矩阵复制 Markdown 没有写下高度列坐标");
expect(copyMarkdown.includes("1.000000（最大）") || copyMarkdown.includes("1.000000（最小）") || copyMarkdown.includes("0.632964（最小）") || copyMarkdown.includes("0.632964（最大）"), "矩阵复制 Markdown 没有标出中立极值");
expect(copyMarkdown.includes("## 当前选中格") && copyMarkdown.includes("轨道高度: 600000.000000 m") && copyMarkdown.includes("升交点地方时 LTAN: 12.000000 h") && copyMarkdown.includes("0.632964"), "矩阵复制 Markdown 没有写下当前选中格摘要");
expect(copyMarkdown.includes("## 相对方案 A 冻结基线") && copyMarkdown.includes("差值: 格子 − 基线"), "矩阵复制 Markdown 没有写下相对方案 A 基线的中立差值");
expect(copyMarkdown.includes("simulated") && copyMarkdown.includes("unverified") && copyMarkdown.includes("SAT-REQ-007: not_satisfied") && copyMarkdown.includes("Stage F: not_met") && copyMarkdown.includes(SWEEP_GRID_MARKDOWN_HONESTY), "矩阵复制 Markdown 没有写下诚实声明");
expect(copyMarkdown.includes("不重算") && copyMarkdown.includes("不排名") && copyMarkdown.includes("不打分") && !copyMarkdown.includes("最佳方案") && !copyMarkdown.includes("评分"), "矩阵复制 Markdown 写成了主观排名或重算");
expect(!copyMarkdown.includes("go run"), "矩阵复制 Markdown 路径调用了 sat");
const missingCopyMarkdown = formatSweepGridCopyMarkdown(grid, "array_temperature_envelope_low_k", 0, 1);
expect(missingCopyMarkdown.includes("| 7.500000 | missing |") && missingCopyMarkdown.includes("格子 − 基线: 缺失"), "矩阵复制 Markdown 没有把缺失帆板低值保持为 missing，或缺失差值没有写成缺失");
expect(!missingCopyMarkdown.includes("| 7.500000 | 0.000000 |") && !missingCopyMarkdown.includes("格子 − 基线: 0"), "缺失帆板低值被填成了 0，或缺失值参与了减法");
const missingPowerCopyMarkdown = formatSweepGridCopyMarkdown(missingGrid, "power_margin_w", 0, 0);
expect(missingPowerCopyMarkdown.includes("| 6.000000 | missing |") && missingPowerCopyMarkdown.includes("格子 − 基线: 缺失"), "矩阵复制 Markdown 没有把缺失功率裕度保持为 missing");
expect(formatSweepGridCopyMarkdown(grid, "illumination_sunlit_fraction", 4, 4) === copyMarkdown, "同一份二维网格两次矩阵复制 Markdown 格式化结果不一致");
expect(formatSweepGridCopyMarkdown(grid, "power_margin_w", 0, 0) !== formatSweepGridCopyMarkdown(grid, "power_margin_w", 0, 1), "切换选中格后矩阵复制 Markdown 没有同步");
expect(formatSweepGridCopyMarkdown(grid, "power_margin_w", 0, 0) !== formatSweepGridCopyMarkdown(grid, "eclipse_duration_s", 0, 0), "切换指标后矩阵复制 Markdown 没有同步");

let badGrid = false;
try {
  parseSweepGrid("{");
} catch {
  badGrid = true;
}
expect(badGrid, "畸形二维网格 JSON 没有被拒绝");

expect(FULL_BRIEF_FILENAME === "indigit-sat-full-brief.md", "完整简报文件名不是 indigit-sat-full-brief.md");

}
