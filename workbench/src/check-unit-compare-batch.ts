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

export function runCheckUnitCompareBatch(ctx: CheckUnitContext): void {
ctx.compare = parseCompare(readFileSync(join(fixtures, "compare.txt"), "utf8"));
const markdown = formatCompareBrief(ctx.compare);

expect(COMPARE_BRIEF_FILENAME === "indigit-sat-compare.md", "简报文件名不是 indigit-sat-compare.md");
expect(markdown.startsWith("# 方案对比简报\n"), "简报标题不是中文方案对比简报");
expect(markdown.includes(SCHEME_A_ID) && markdown.includes(SCHEME_B_ID), "简报丢掉了方案 A 或方案 B 的冻结身份");
expect(markdown.includes("`orbit.altitude_m.value`") && markdown.includes("`orbit.nodal_local_time_h.value`"), "简报没有列出已发表的关键输入");
expect(markdown.includes("1.000000") && markdown.includes("0.644458") && markdown.includes("-0.355542"), "简报没有抄下已发表的日照分数");
expect(markdown.includes("2062.580341"), "简报没有抄下已发表的地影时长");
expect(markdown.includes("43.728951") && markdown.includes("10.774676"), "简报没有抄下已发表的发电");
expect(markdown.includes("13.728951") && markdown.includes("-19.225324") && markdown.includes("-32.954275"), "简报没有抄下已发表的功率裕度");
expect(markdown.includes("255.729250") && markdown.includes("205.973620"), "简报没有抄下已发表的本体温度");
expect(markdown.includes("| missing | missing |") || markdown.includes("305.188877 | missing | missing"), "简报没有把帆板温度低值保持为 missing");
expect(markdown.includes("`array_temperature_envelope_low_k`") && markdown.includes("missing"), "简报没有保留缺失原文");
expect(!markdown.includes("array_temperature_envelope_low_k") || !/array_temperature_envelope_low_k[^\n]*0 K/.test(markdown), "简报把缺失温度写成了 0 K");
expect(markdown.includes("方案 B 低于方案 A") && markdown.includes("方案 B 高于方案 A"), "简报没有按已发表差值原文写出方向");
expect(markdown.includes("`simulated`") && markdown.includes("`unverified`"), "简报丢掉了 simulated 或 unverified");
expect(markdown.includes("SAT-REQ-007: not_satisfied"), "简报没有写下 SAT-REQ-007: not_satisfied");
expect(markdown.includes("Stage F: not_met"), "简报没有写下 Stage F: not_met");
expect(markdown.includes("carries") && markdown.includes("deficit"), "简报没有保留已发表的地影结论");
expect(markdown.includes("0.000000"), "简报没有保留命令行写下的 0 差值原文");
expect(COMPARE_BRIEF_KEY_NAMES.join(",") === "illumination_sunlit_fraction,eclipse_duration_s,array_generation_w,power_margin_w,body_temperature_envelope_low_k,body_temperature_envelope_high_k,array_temperature_envelope_low_k,array_temperature_envelope_high_k", "关键差值名单与方案对照不一致");
expect(!markdown.includes("go run") && !markdown.includes("compare-factor"), "简报路径调用了 sat");

const again = formatCompareBrief(ctx.compare);
expect(again === markdown, "同一份对照两次格式化结果不一致");

ctx.catalog = factorFilterCatalog();
expect(ctx.catalog.length === 30 && FACTOR_FILTER_TOTAL === 30 && FACTOR_VIEWS.length === 30, "筛选目录不是三十项");
expect(ctx.catalog.map((item) => item.key).join(",") === FACTOR_GROUPS.flatMap((group) => group.keys).join(","), "筛选目录顺序与分组基线不一致");
expect(FACTOR_VIEWS.map((view) => view.key).join(",") === "altitude,ltan,attitude,array_pointing,battery_capacity,battery_usable_fraction,battery_charge_discharge_efficiency,radiator_area,array_area,array_cell_efficiency,array_efficiency_temperature_coeff,array_packing_factor,iam,eol,line_loss,design_margin,array_solar_absorptance,array_substrate_solar_absorptance,eclipse_load,radiator_emissivity,radiator_solar_absorptance,albedo,earth_ir,sunlit_load,solar_declination,array_ir_emissivity,body_solar_absorptance,body_ir_emissivity,body_radiator_conductance,array_body_conductance", "授权因素登记顺序被改了");
expect(factorFilterDomains().join(",") === "全部,轨道与光照,姿态与指向,负载与蓄电池,帆板发电,热控", "领域筛选没有沿用现有分组");

const all = filterFactors(ctx.catalog, { domain: FACTOR_FILTER_ALL, keyword: "" });
expect(all.length === 30 && all.map((item) => item.key).join(",") === ctx.catalog.map((item) => item.key).join(","), "全部筛选没有恢复三十项基线顺序");

const orbit = filterFactors(ctx.catalog, { domain: "轨道与光照", keyword: "" });
expect(orbit.map((item) => item.key).join(",") === "altitude,ltan,solar_declination", "轨道与光照筛选结果不对");

const thermal = filterFactors(ctx.catalog, { domain: "热控", keyword: "" });
expect(thermal.length === 10 && thermal[0]?.key === "radiator_area" && thermal[9]?.key === "array_body_conductance", "热控筛选没有保持组内顺序");

const byName = filterFactors(ctx.catalog, { domain: FACTOR_FILTER_ALL, keyword: "高度" });
expect(byName.length === 1 && byName[0]?.key === "altitude", "按因素名检索没有命中轨道高度");

const byKey = filterFactors(ctx.catalog, { domain: FACTOR_FILTER_ALL, keyword: "LTAN" });
expect(byKey.some((item) => item.key === "ltan"), "按编号或说明检索没有命中 LTAN");

const byTitle = filterFactors(ctx.catalog, { domain: FACTOR_FILTER_ALL, keyword: "只改升交点" });
expect(byTitle.length === 1 && byTitle[0]?.key === "ltan", "按说明检索没有命中 LTAN");

const mixed = filterFactors(ctx.catalog, { domain: "帆板发电", keyword: "IAM" });
expect(mixed.length === 1 && mixed[0]?.key === "iam", "领域加关键词没有按大小写不敏感命中 iam");

const none = filterFactors(ctx.catalog, { domain: "姿态与指向", keyword: "高度" });
expect(none.length === 0, "互斥的领域和关键词仍返回了因素");

expect(factorHitCounter(30) === "显示 30 / 30 项" && factorHitCounter(3) === "显示 3 / 30 项", "命中计数文案不对");
expect(factorFilterIsActive({ domain: FACTOR_FILTER_ALL, keyword: "" }) === false, "未筛选时被当成已筛选");
expect(factorFilterIsActive({ domain: "热控", keyword: "" }) === true, "领域筛选没有记为已筛选");
expect(factorFilterIsActive({ domain: FACTOR_FILTER_ALL, keyword: " 高度 " }) === true, "关键词筛选没有记为已筛选");

const catalogAfter = factorFilterCatalog();
expect(catalogAfter.map((item) => item.key).join(",") === ctx.catalog.map((item) => item.key).join(","), "筛选改写了目录顺序");
expect(FACTOR_VIEWS.length === 30, "筛选改写了授权因素登记");

ctx.batchText = readFileSync(join(fixtures, "batch-compare.json"), "utf8");
ctx.batch = parseBatchCompare(ctx.batchText);
const batchMarkdown = formatBatchCompareMarkdown(ctx.batch);
const batchCsv = formatBatchCompareCsv(ctx.batch);

expect(BATCH_COMPARE_CSV_FILENAME === "indigit-sat-batch-compare.csv", "多方案 CSV 文件名不是 indigit-sat-batch-compare.csv");
expect(ctx.batch.scheme_count === 4 && ctx.batch.rows.length === 4, "多方案权衡不是四套预设");
expect(ctx.batch.rows.map((row) => row.scheme_id).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "多方案权衡没有按固定顺序保留四套预设");
expect(ctx.batch.rows[0]?.frozen_identity === SCHEME_A_ID && ctx.batch.rows[1]?.frozen_identity === SCHEME_B_ID, "多方案权衡丢掉了方案 A 或方案 B 的冻结身份");
expect(ctx.batch.rows[0]?.array_generation_w === "43.728951" && ctx.batch.rows[0]?.power_margin_w === "13.728951", "多方案权衡没有抄下方案 A 已发表发电或功率裕度");
expect(ctx.batch.rows[1]?.array_temperature_envelope_low_k === "missing", "方案 B 帆板温度低值没有保持 missing");
expect(ctx.batch.honesty.output_marking === "simulated" && ctx.batch.honesty.scientific_status === "unverified", "多方案权衡丢掉了 simulated 或 unverified");
expect(ctx.batch.honesty.sat_req_007 === "not_satisfied" && ctx.batch.honesty.stage_f === "not_met", "多方案权衡改写了 SAT-REQ-007 或 Stage F");

expect(batchMarkdown.startsWith("# 多方案权衡汇总\n"), "多方案 Markdown 标题不对");
expect(batchMarkdown.includes(SCHEME_A_ID) && batchMarkdown.includes(SCHEME_B_ID), "多方案 Markdown 丢掉了方案 A 或方案 B 的冻结身份");
expect(batchMarkdown.includes("43.728951") && batchMarkdown.includes("13.728951") && batchMarkdown.includes("2062.580341"), "多方案 Markdown 没有抄下已发表数值");
expect(batchMarkdown.includes("| missing | 239.983356 |"), "多方案 Markdown 没有把方案 B 帆板低值保持为 missing");
expect(batchMarkdown.includes("output_marking: simulated") && batchMarkdown.includes("scientific_status: unverified"), "多方案 Markdown 丢掉了 simulated 或 unverified");
expect(batchMarkdown.includes("SAT-REQ-007: not_satisfied") && batchMarkdown.includes("Stage F: not_met"), "多方案 Markdown 没有写下阶段边界");
expect(batchMarkdown.includes("不排名") && !batchMarkdown.includes("最佳方案") && !batchMarkdown.includes("评分"), "多方案 Markdown 写成了主观排名");
expect(!batchMarkdown.includes("go run") && !batchMarkdown.includes("batch-compare --scheme"), "多方案 Markdown 路径调用了 sat");

const csvLines = batchCsv.trimEnd().split("\n");
expect(csvLines.length === 5, "多方案 CSV 行数不是表头加四行");
expect(csvLines[0] === "index,label,scheme_id,scheme_name,source_sha256,frozen_identity,altitude_m,ltan_hours,illumination_sunlit_fraction,eclipse_duration_s,array_generation_w,bus_load_w,power_margin_w,eclipse_verdict,body_temperature_envelope_low_k,body_temperature_envelope_high_k,array_temperature_envelope_low_k,array_temperature_envelope_high_k,output_marking,scientific_status,sat_req_007,stage_f", "多方案 CSV 表头与 sat batch-compare --format csv 不一致");
expect(csvLines[1]?.includes("scheme-a") === true && csvLines[1]?.includes(SCHEME_A_ID) === true, "多方案 CSV 没有方案 A");
expect(csvLines[2]?.includes(",missing,239.983356,simulated,unverified,not_satisfied,not_met") === true, "多方案 CSV 没有把方案 B 帆板低值保持为 missing，或丢掉了诚实列");
expect(csvLines.slice(1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "多方案 CSV 没有在每一行写下诚实列");
expect(!batchCsv.includes("go run"), "多方案 CSV 路径调用了 sat");

const missingReport = parseBatchCompare(JSON.stringify({
  ...JSON.parse(ctx.batchText) as Record<string, unknown>,
  rows: ctx.batch.rows.map((row, index) => index === 0 ? { ...row, power_margin_w: "missing" } : row),
}));
const missingMarkdown = formatBatchCompareMarkdown(missingReport);
const missingCsv = formatBatchCompareCsv(missingReport);
expect(missingMarkdown.includes("| 43.728951 | 30.000000 | missing | carries |"), "Markdown 没有把缺失功率裕度保持为 missing");
expect(!missingMarkdown.includes("| 43.728951 | 30.000000 | 0.000000 |"), "缺失功率裕度被填成了 0");
expect(missingCsv.split("\n")[1]?.includes(",missing,carries,") === true, "CSV 没有把缺失功率裕度保持为 missing");

const againMarkdown = formatBatchCompareMarkdown(ctx.batch);
const againCsv = formatBatchCompareCsv(ctx.batch);
expect(againMarkdown === batchMarkdown && againCsv === batchCsv, "同一份多方案权衡两次格式化结果不一致");

expect(parseBatchComparePublishedNumber("13.728951") === 13.728951 && parseBatchComparePublishedNumber("-19.225324") === -19.225324, "权衡表排序没有按已发表数字原文解析");
expect(parseBatchComparePublishedNumber("missing") === null && parseBatchComparePublishedNumber("") === null && parseBatchComparePublishedNumber("NaN") === null && parseBatchComparePublishedNumber("Infinity") === null && parseBatchComparePublishedNumber("carries") === null, "missing 或非有限值没有保持为空");

let sortState = BATCH_COMPARE_SORT_DEFAULT;
expect(isBatchCompareDefaultOrder(sortState) && batchCompareAriaSort(sortState, "altitude_m") === BATCH_COMPARE_SORT_NONE, "默认顺序没有保持 aria-sort none");
sortState = nextBatchCompareSort(sortState, "altitude_m");
expect(sortState.metric === "altitude_m" && sortState.direction === BATCH_COMPARE_SORT_ASCENDING && batchCompareAriaSort(sortState, "altitude_m") === BATCH_COMPARE_SORT_ASCENDING && batchCompareAriaSort(sortState, "ltan_hours") === BATCH_COMPARE_SORT_NONE, "第一次点击高度列没有进入升序");
sortState = nextBatchCompareSort(sortState, "altitude_m");
expect(sortState.direction === BATCH_COMPARE_SORT_DESCENDING && batchCompareAriaSort(sortState, "altitude_m") === BATCH_COMPARE_SORT_DESCENDING, "第二次点击高度列没有进入降序");
sortState = nextBatchCompareSort(sortState, "altitude_m");
expect(isBatchCompareDefaultOrder(sortState) && sortState.metric === null, "第三次点击高度列没有回到默认预设顺序");
sortState = nextBatchCompareSort(sortState, "power_margin_w");
expect(sortState.metric === "power_margin_w" && sortState.direction === BATCH_COMPARE_SORT_ASCENDING, "改点功率裕度列没有从升序开始");
sortState = nextBatchCompareSort(sortState, "eclipse_verdict");
expect(sortState.metric === "power_margin_w" && sortState.direction === BATCH_COMPARE_SORT_ASCENDING, "非数值列改变了当前排序");
sortState = restoreBatchCompareSort();
expect(isBatchCompareDefaultOrder(sortState) && batchCompareAriaSort(sortState, "power_margin_w") === BATCH_COMPARE_SORT_NONE, "恢复默认顺序没有回到预设排列");

const defaultIds = ctx.batch.rows.map((row) => row.scheme_id).join(",");
expect(sortBatchCompareRows(ctx.batch.rows, BATCH_COMPARE_SORT_DEFAULT).map((row) => row.scheme_id).join(",") === defaultIds, "默认顺序没有保持四套预设发表顺序");
expect(sortBatchCompareRows(ctx.batch.rows, { metric: "altitude_m", direction: BATCH_COMPARE_SORT_ASCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-6u-dd,scheme-6u-am,scheme-b", "高度升序没有按已发表数字排列，或相等高度没有保持原始顺序");
expect(sortBatchCompareRows(ctx.batch.rows, { metric: "altitude_m", direction: BATCH_COMPARE_SORT_DESCENDING }).map((row) => row.scheme_id).join(",") === "scheme-b,scheme-6u-dd,scheme-6u-am,scheme-a", "高度降序没有按已发表数字排列，或相等高度没有保持原始顺序");
expect(sortBatchCompareRows(ctx.batch.rows, { metric: "ltan_hours", direction: BATCH_COMPARE_SORT_ASCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-6u-dd,scheme-b,scheme-6u-am", "LTAN 升序没有在相等值上保持原始预设顺序");
expect(sortBatchCompareRows(ctx.batch.rows, { metric: "array_temperature_envelope_low_k", direction: BATCH_COMPARE_SORT_ASCENDING }).map((row) => row.scheme_id).join(",") === "scheme-6u-dd,scheme-a,scheme-b,scheme-6u-am", "帆板低值升序没有把 missing 放在末位，或 missing 之间没有保持原始顺序");
expect(sortBatchCompareRows(ctx.batch.rows, { metric: "array_temperature_envelope_low_k", direction: BATCH_COMPARE_SORT_DESCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-6u-dd,scheme-b,scheme-6u-am", "帆板低值降序没有把 missing 放在末位，或 missing 之间没有保持原始顺序");

const missingLowRows = ctx.batch.rows.map((row, index) => index === 2 ? { ...row, array_temperature_envelope_low_k: "NaN" } : row);
expect(sortBatchCompareRows(missingLowRows, { metric: "array_temperature_envelope_low_k", direction: BATCH_COMPARE_SORT_ASCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "非有限帆板低值在升序下没有排在末位");
expect(sortBatchCompareRows(missingLowRows, { metric: "array_temperature_envelope_low_k", direction: BATCH_COMPARE_SORT_DESCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "非有限帆板低值在降序下没有排在末位");

const sortedMarkdown = formatBatchCompareMarkdown({ ...ctx.batch, rows: sortBatchCompareRows(ctx.batch.rows, { metric: "altitude_m", direction: BATCH_COMPARE_SORT_DESCENDING }) });
expect(formatBatchCompareMarkdown(ctx.batch) === batchMarkdown && formatBatchCompareCsv(ctx.batch) === batchCsv, "展示层排序改写了原始发表顺序的导出");
expect(sortedMarkdown !== batchMarkdown, "对照用的降序行序没有改变 Markdown，无法核对接出契约");
expect(batchMarkdown.indexOf("scheme-a") < batchMarkdown.indexOf("scheme-b") && batchCsv.split("\n")[1]?.includes("scheme-a") === true, "导出没有保持方案 A 在方案 B 之前的发表顺序");
expect(!batchCompareSortAnnouncement({ metric: "altitude_m", direction: BATCH_COMPARE_SORT_ASCENDING }, "高度 m").includes("最优") && !batchCompareSortAnnouncement({ metric: "altitude_m", direction: BATCH_COMPARE_SORT_ASCENDING }, "高度 m").includes("推荐") && batchCompareSortAnnouncement(BATCH_COMPARE_SORT_DEFAULT, "").includes("默认预设顺序"), "排序播报写成了主观排名，或没有恢复默认顺序");

expect(toggleBatchCompareRowFocus(null, "scheme-a") === "scheme-a", "首次参照高亮没有选中该行");
expect(toggleBatchCompareRowFocus("scheme-a", "scheme-b") === "scheme-b", "切换参照高亮没有改到另一行");
expect(toggleBatchCompareRowFocus("scheme-b", "scheme-b") === null, "再次触发同一行没有取消参照高亮");
expect(toggleBatchCompareRowFocus("scheme-a", "") === "scheme-a", "空方案编号改写了当前参照高亮");

expect(BATCH_COMPARE_COLUMN_VIEW_OPTIONS.map((item) => item.label).join(",") === "全部指标,核心指标", "列视图按钮文案不对");
expect(batchCompareVisibleMetrics(BATCH_COMPARE_COLUMN_VIEW_ALL).length === COMPARE_TABLE_METRICS.length, "全部指标没有覆盖全部列");
expect(BATCH_COMPARE_CORE_METRICS.includes("scheme") && BATCH_COMPARE_CORE_METRICS.includes("altitude_m") && BATCH_COMPARE_CORE_METRICS.includes("ltan_hours") && BATCH_COMPARE_CORE_METRICS.includes("power_margin_w") && BATCH_COMPARE_CORE_METRICS.includes("body_temperature_envelope_low_k"), "核心指标没有保住方案列与轨道–能源–热主线");
expect(!batchCompareColumnVisible("array_generation_w", BATCH_COMPARE_COLUMN_VIEW_CORE) && !batchCompareColumnVisible("bus_load_w", BATCH_COMPARE_COLUMN_VIEW_CORE) && !batchCompareColumnVisible("eclipse_verdict", BATCH_COMPARE_COLUMN_VIEW_CORE), "核心指标没有收起发电、母线负载或地影结论");
expect(batchCompareColumnVisible("scheme", BATCH_COMPARE_COLUMN_VIEW_CORE) && batchCompareColumnVisible("eclipse_duration_s", BATCH_COMPARE_COLUMN_VIEW_CORE) && batchCompareColumnVisible("array_temperature_envelope_high_k", BATCH_COMPARE_COLUMN_VIEW_CORE), "核心指标没有保留方案列、地影时长或温度包络");
expect(batchCompareVisibleMetrics(BATCH_COMPARE_COLUMN_VIEW_CORE).join(",") === BATCH_COMPARE_CORE_METRICS.join(","), "核心指标可见列顺序与主线清单不一致");
expect(batchCompareColumnVisible("array_generation_w", BATCH_COMPARE_COLUMN_VIEW_ALL), "全部指标隐藏了发电列");

const hiddenSort = reconcileBatchCompareSortForColumnView({ metric: "array_generation_w", direction: BATCH_COMPARE_SORT_ASCENDING }, BATCH_COMPARE_COLUMN_VIEW_CORE);
expect(hiddenSort.restored && isBatchCompareDefaultOrder(hiddenSort.state), "核心指标隐藏当前排序列后没有回到默认预设顺序");
const keptSort = reconcileBatchCompareSortForColumnView({ metric: "power_margin_w", direction: BATCH_COMPARE_SORT_DESCENDING }, BATCH_COMPARE_COLUMN_VIEW_CORE);
expect(!keptSort.restored && keptSort.state.metric === "power_margin_w" && keptSort.state.direction === BATCH_COMPARE_SORT_DESCENDING, "核心指标仍可见的排序列被误恢复");
const allSort = reconcileBatchCompareSortForColumnView({ metric: "bus_load_w", direction: BATCH_COMPARE_SORT_ASCENDING }, BATCH_COMPARE_COLUMN_VIEW_ALL);
expect(!allSort.restored && allSort.state.metric === "bus_load_w", "全部指标误恢复了仍可见的排序列");
expect(batchCompareColumnViewAnnouncement(BATCH_COMPARE_COLUMN_VIEW_CORE, true).includes("核心指标") && batchCompareColumnViewAnnouncement(BATCH_COMPARE_COLUMN_VIEW_CORE, true).includes("默认预设顺序") && !batchCompareColumnViewAnnouncement(BATCH_COMPARE_COLUMN_VIEW_CORE, false).includes("最优") && !batchCompareColumnViewAnnouncement(BATCH_COMPARE_COLUMN_VIEW_ALL, false).includes("推荐"), "列视图播报写成了主观排名，或隐藏排序列时没有说明恢复默认顺序");

expect(parseBatchCompareExtremaNumber("13.728951") === 13.728951 && parseBatchCompareExtremaNumber("missing") === null && parseBatchCompareExtremaNumber("") === null && parseBatchCompareExtremaNumber("NaN") === null, "极值解析没有把 missing 或非有限值排除");
expect(batchCompareExtremaMarks(["0.000000", "1.000000", "2.000000", "missing"]).join(",") === "min,,max,", "正常极值没有标出最小与最大，或 missing 被标了极值");
expect(batchCompareExtremaIndexes(["0.000000", "1.000000", "2.000000", "missing"]).minIndexes.join(",") === "0" && batchCompareExtremaIndexes(["0.000000", "1.000000", "2.000000", "missing"]).maxIndexes.join(",") === "2", "正常极值索引不对");
expect(batchCompareExtremaMarks(["1.000000", "3.000000", "1.000000", "3.000000"]).join(",") === "min,max,min,max", "并列最小或最大没有全部标注");
expect(batchCompareExtremaIndexes(["1.000000", "1.000000", "1.000000"]).labeled === false && batchCompareExtremaMarks(["1.000000", "1.000000"]).every((mark) => mark === null), "全同值仍标注了最小或最大");
expect(batchCompareExtremaIndexes(["missing", "2.000000", "missing"]).labeled === false && batchCompareExtremaMarks(["missing", "2.000000", "missing"]).every((mark) => mark === null), "仅 1 个有效数值时仍标注了极值");
expect(batchCompareExtremaIndexes(["missing", "missing"]).labeled === false, "全 missing 时仍标注了极值");
expect(batchCompareExtremaMarks(["missing", "4.000000", "1.000000", "missing"]).join(",") === ",max,min,", "含 missing 的列没有只在有效数值上标注极值");
expect(batchCompareExtremaLabel("min") === "最小" && batchCompareExtremaLabel("max") === "最大" && batchCompareExtremaLabel(null) === "", "极值标注没有使用中立的最小或最大");
expect(batchCompareExtremaTitle("min") === "本列最小（中立数值极值，非优劣排名）" && batchCompareExtremaTitle("max") === "本列最大（中立数值极值，非优劣排名）", "极值 title 没有写明中立数值极值");
expect(!["最优", "推荐", "最佳"].some((word) => batchCompareExtremaLabel("min").includes(word) || batchCompareExtremaTitle("max").includes(word)), "极值标注使用了主观排名词");
expect(batchCompareExtremaMarksForMetric(ctx.batch.rows, "eclipse_verdict").every((mark) => mark === null), "非数值列被标了极值");
expect(batchCompareExtremaMarksForMetric(ctx.batch.rows, "altitude_m").join(",") === "min,max,,", "四方案高度列没有按已发表数字标出最小与最大");
expect(batchCompareExtremaMarksForMetric(ctx.batch.rows, "ltan_hours").join(",") === "min,max,min,max", "四方案 LTAN 列没有把并列最小与最大全部标出");
expect(batchCompareExtremaMarksForMetric(ctx.batch.rows, "array_temperature_envelope_low_k").join(",") === "max,,min,", "帆板低值列没有跳过 missing，或没有标出有效最小与最大");
const fixtureExtrema = batchCompareExtremaByScheme(ctx.batch.rows);
expect(fixtureExtrema.power_margin_w.get("scheme-a") === "max" && fixtureExtrema.power_margin_w.get("scheme-b") === "min", "功率裕度列没有按已发表数字标出最小与最大");
expect(fixtureExtrema.array_temperature_envelope_low_k.get("scheme-b") === undefined && fixtureExtrema.array_temperature_envelope_low_k.get("scheme-6u-am") === undefined, "missing 帆板低值被标了极值");
expect(formatBatchCompareMarkdown(ctx.batch) === batchMarkdown && formatBatchCompareCsv(ctx.batch) === batchCsv, "极值或列视图改写了原始发表顺序的导出");

}
