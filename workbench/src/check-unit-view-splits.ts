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

export function runCheckUnitViewSplits(ctx: CheckUnitContext): void {
const compareScanSource = readFileSync(join(workbench, "src/render-compare-scan.ts"), "utf8");
const compareLeadSource = readFileSync(join(workbench, "src/render-compare-lead.ts"), "utf8");
const compareInputDiffSource = readFileSync(join(workbench, "src/render-compare-input-diff.ts"), "utf8");
const compareFacadeSource = readFileSync(join(workbench, "src/render-compare.ts"), "utf8");
const batchLogicSource = readFileSync(join(workbench, "src/render-compare-batch-logic.ts"), "utf8");
const batchPairSource = readFileSync(join(workbench, "src/render-compare-batch-pair.ts"), "utf8");
const batchTableSource = readFileSync(join(workbench, "src/render-compare-batch-table.ts"), "utf8");
const batchFacadeSource = readFileSync(join(workbench, "src/render-compare-batch.ts"), "utf8");
expect(
  compareScanSource.includes("export function compareScanValue") &&
    compareScanSource.includes("export function compareQuantityMeta") &&
    compareScanSource.includes("export function schemeInputDiffEmptyState") &&
    !compareScanSource.includes("document") &&
    !compareScanSource.includes("HTMLElement") &&
    !compareScanSource.includes('from "./render-compare.ts"') &&
    !compareScanSource.includes('from "./render-compare-lead.ts"'),
  "render-compare-scan 没有导出纯扫描助手，或形成了回指门面的循环依赖",
);
expect(
  batchLogicSource.includes("export function batchCompareMetricLabel") &&
    batchLogicSource.includes("export function defaultBatchPairDiffIds") &&
    batchLogicSource.includes("export function batchPairDiffStatusText") &&
    !batchLogicSource.includes("document") &&
    !batchLogicSource.includes("HTMLElement") &&
    !batchLogicSource.includes('from "./render-compare-batch.ts"') &&
    !batchLogicSource.includes('from "./render-compare.ts"'),
  "render-compare-batch-logic 没有导出纯列名或配对助手，或形成了回指门面的循环依赖",
);
expect(
  compareFacadeSource.includes('from "./render-compare-lead.ts"') &&
    compareFacadeSource.includes('from "./render-compare-input-diff.ts"') &&
    compareFacadeSource.includes('from "./render-compare-scan.ts"') &&
    compareFacadeSource.includes("export function mountCompareLead") &&
    !compareFacadeSource.includes("function schemeInputDiffCard") &&
    !compareFacadeSource.includes("function leadQuantityCard"),
  "render-compare 门面没有接到拆出的主卡或参数差异子模块",
);
expect(
  batchFacadeSource.includes('from "./render-compare-batch-pair.ts"') &&
    batchFacadeSource.includes('from "./render-compare-batch-table.ts"') &&
    batchFacadeSource.includes("export function batchCompareLoaded") &&
    !batchFacadeSource.includes("function batchPairDiffHost") &&
    !batchFacadeSource.includes("function batchCompareTable"),
  "render-compare-batch 门面没有接到拆出的配对差值或表渲染子模块",
);
expect(
  compareLeadSource.includes("export function leadQuantityCard") &&
    compareLeadSource.includes("metricCopyButton") &&
    compareInputDiffSource.includes("export function schemeInputDiffCard") &&
    batchPairSource.includes("export function batchPairDiffHost") &&
    batchTableSource.includes("export function batchCompareTable") &&
    batchTableSource.includes("batchCompareColumnViewBar"),
  "拆出的 #compare 子模块丢掉了主卡、参数差异、配对差值或表渲染入口",
);
expect(
  !compareLeadSource.includes('from "./render-compare.ts"') &&
    !compareInputDiffSource.includes('from "./render-compare.ts"') &&
    !batchPairSource.includes('from "./render-compare-batch.ts"') &&
    !batchTableSource.includes('from "./render-compare-batch.ts"') &&
    !batchPairSource.includes('from "./render-compare.ts"') &&
    !batchTableSource.includes('from "./render-compare.ts"'),
  "拆出的 #compare 子模块回指了门面，形成循环依赖",
);
const compareSplitFiles = [
  "render-compare.ts",
  "render-compare-batch.ts",
  "render-compare-scan.ts",
  "render-compare-input-diff.ts",
  "render-compare-lead.ts",
  "render-compare-batch-logic.ts",
  "render-compare-batch-pair.ts",
  "render-compare-batch-table.ts",
] as const;
for (const file of compareSplitFiles) {
  const lines = readFileSync(join(workbench, "src", file), "utf8").split("\n").length;
  expect(lines <= 400, `${file} 有 ${String(lines)} 行，超过 400 行上限`);
}
expect(
  !ctx.firstPaintSource.includes('from "./render-compare.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-compare-lead.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-compare-batch.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-compare-scan.ts"') &&
    !ctx.mainSource.includes('from "./render-compare.ts"') &&
    !ctx.mainSource.includes('from "./render-compare-lead.ts"') &&
    !ctx.mainSource.includes('from "./render-compare-batch-table.ts"') &&
    ctx.mainSource.includes('import("./render-compare.ts")'),
  "首屏或主入口仍静态拉入 #compare 渲染子模块",
);

expect(mainTreeViewNeedsGltf("geometry") && !mainTreeViewNeedsGltf("root") && !mainTreeViewNeedsGltf("playback") && !mainTreeViewNeedsGltf("compare"), "方案几何树视图没有单独要求 glTF 视口");
expect(mainTreeViewNeedsAccess("playback") && !mainTreeViewNeedsAccess("root") && !mainTreeViewNeedsAccess("geometry") && !mainTreeViewNeedsAccess("compare"), "成像过境树视图没有单独要求 #access 视口");
expect(mainTreeViewNeedsGltf("geometry") === treeViewNeedsGltf("geometry") && mainTreeViewNeedsAccess("playback") === treeViewNeedsAccess("playback"), "主入口树视图判定与视口加载助手不一致");
const mainViewStateSource = readFileSync(join(workbench, "src/main-view-state.ts"), "utf8");
const mainThreeSource = readFileSync(join(workbench, "src/main-three-viewports.ts"), "utf8");
expect(
  mainViewStateSource.includes("export function treeViewNeedsGltf") &&
    mainViewStateSource.includes("export function treeViewNeedsAccess") &&
    mainViewStateSource.includes("export function mountFirstPaintProgress") &&
    !mainViewStateSource.includes('from "./main.ts"') &&
    !mainViewStateSource.includes("three"),
  "main-view-state 没有导出树视图或首屏进度助手，或回指了主入口",
);
expect(
  mainThreeSource.includes("export function bindThreeViewports") &&
    mainThreeSource.includes('import("./gltf-view.ts")') &&
    mainThreeSource.includes('import("./access-view.ts")') &&
    mainThreeSource.includes('import("./viewport-load.ts")') &&
    !mainThreeSource.includes('from "./gltf-view.ts"') &&
    !mainThreeSource.includes('from "./access-view.ts"') &&
    !mainThreeSource.includes('from "./main.ts"') &&
    !mainThreeSource.includes('from "three"'),
  "main-three-viewports 没有按需动态加载三维视口，或回指了主入口",
);

const schemeARecord = ctx.provenanceSchemeA as { orbit?: { altitude_m?: unknown }; body?: { size_m?: { x?: unknown } } };
const altitudeQuantity = readQuantity(schemeARecord.orbit?.altitude_m);
expect(altitudeQuantity !== null && altitudeQuantity.value === "500000" && altitudeQuantity.unit === "m" && altitudeQuantity.source === "assumed", "provenance-parse 没有从方案 A 已发表高度读出数值、单位或来源");
expect(readQuantity(null) === null && readQuantity({ value: 1, unit: "m" }) === null && readQuantity({ value: "500000", unit: "m", source: "assumed" }) === null, "provenance-parse 没有把缺字段或非数字高度保持缺失");
expect(numberText(6) === "6" && numberText("6") === "缺失" && numberText(undefined) === "缺失", "provenance-parse 没有把非数字保持缺失");
expect(vectorText([0, 1, 0]) === "[0, 1, 0]" && vectorText([0, "1", 0]) === "缺失" && vectorText("0,1,0") === "缺失", "provenance-parse 没有按已发表向量格式化，或把非数字向量写成了数");
expect(frozenState(ctx.compare.schemeA.frozenIdentity) === "已冻结" && frozenState("sha256:") === "未冻结" && frozenState("missing") === "未冻结", "provenance-parse 没有按 sha256 冻结身份判断已冻结");
expect(geometryRelation(ctx.provenanceSchemeA, ctx.provenanceSchemeB).includes("本体、帆板和散热面参数相同") && geometryRelation(null, ctx.provenanceSchemeB) === "几何参数缺失。", "geometryRelation 没有保持方案 A/B 几何相同说明或缺失边界");
const provenanceParseSource = readFileSync(join(workbench, "src/provenance-parse.ts"), "utf8");
const provenanceFacadeSource = readFileSync(join(workbench, "src/provenance.ts"), "utf8");
expect(
  provenanceParseSource.includes("export function readQuantity") &&
    provenanceParseSource.includes("export function frozenState") &&
    provenanceParseSource.includes("export function vectorText") &&
    !provenanceParseSource.includes("document") &&
    !provenanceParseSource.includes("HTMLElement") &&
    !provenanceParseSource.includes('from "./provenance.ts"') &&
    provenanceFacadeSource.includes('from "./provenance-parse.ts"') &&
    provenanceFacadeSource.includes("export function buildProvenance"),
  "provenance-parse 没有导出纯解析助手，或 provenance 门面没有接到拆出的解析模块",
);

expect(partCaption("body") === "本体 · body" && partCaption("wing_pos_y") === "帆板 · wing_pos_y" && partCaption("wing_neg_y") === "帆板 · wing_neg_y" && partCaption("zenith_radiator") === "散热面 · zenith_radiator" && partCaption("custom_node") === "custom_node", "gltf-view-scene 没有给已发表节点名配中文角色，或改写了未知名字");
const partRoot = new THREE.Group();
const bodyMeshA = new THREE.Mesh();
bodyMeshA.name = "body";
const bodyMeshB = new THREE.Mesh();
bodyMeshB.name = "body";
const wingMesh = new THREE.Mesh();
wingMesh.name = "wing_pos_y";
const unnamedMesh = new THREE.Mesh();
unnamedMesh.name = "";
partRoot.add(bodyMeshA, wingMesh, unnamedMesh, bodyMeshB);
const collectedParts = collectParts(partRoot);
expect(collectedParts.length === 2 && collectedParts[0]?.name === "body" && collectedParts[0]?.meshes.length === 2 && collectedParts[1]?.name === "wing_pos_y" && collectedParts[1]?.meshes.length === 1, "collectParts 没有按已发表节点名归并网格，或把空名网格算进去了");
const readyMeta = {
  scientificStatus: "unverified",
  outputMarking: "simulated",
  geometryAuthority: "parametric_scheme",
  schemeId: "scheme-a",
  frozenIdentity: ctx.compare.schemeA.frozenIdentity,
  units: "m",
  bodyFrame: "nadir_body_axes",
  axisMap: "gltf_xyz = (body_x, -body_z, body_y)",
  colorNote: "颜色只用于区分零件",
  modelId: "sso-trade-estimate/v0",
  nodeNames: ["body"],
  materialNames: ["body_material"],
};
const readyLines = gltfReadyStatusLines(readyMeta);
expect(readyLines.includes("scientific_status unverified") && readyLines.includes("output_marking simulated") && readyLines.includes("geometry_authority parametric_scheme") && readyLines.includes(`frozen_identity ${ctx.compare.schemeA.frozenIdentity}`), "gltf-view-status 没有抄下已发表科学状态、仿真标记或冻结身份");
const gltfSceneSource = readFileSync(join(workbench, "src/gltf-view-scene.ts"), "utf8");
const gltfStatusSource = readFileSync(join(workbench, "src/gltf-view-status.ts"), "utf8");
const gltfFacadeSource = readFileSync(join(workbench, "src/gltf-view.ts"), "utf8");
expect(
  gltfSceneSource.includes("export function collectParts") &&
    gltfSceneSource.includes("export function partCaption") &&
    gltfSceneSource.includes("export function frame") &&
    !gltfSceneSource.includes('from "./gltf-view.ts"') &&
    gltfStatusSource.includes("export function gltfReadyStatusLines") &&
    gltfStatusSource.includes("export function showReady") &&
    !gltfStatusSource.includes('from "./gltf-view.ts"') &&
    gltfFacadeSource.includes('from "./gltf-view-scene.ts"') &&
    gltfFacadeSource.includes('from "./gltf-view-status.ts"') &&
    gltfFacadeSource.includes("export async function mountGltf"),
  "gltf-view 门面没有接到场景或状态子模块，或子模块回指了门面",
);

expect(accessViewportStatusState("自然色影像是示意，simulated，未验证。") === "ready" && accessViewportStatusState("自然色影像没有载入。网络失败 地球仍是纯色") === "error", "access-view-scene 没有按影像是否载入区分视口状态");
const accessStatus = accessViewportStatusText(ctx.accessDoc, "自然色影像是示意，simulated，未验证。");
expect(accessStatus.includes(`scientific_status ${ctx.accessDoc.scientific_status}`) && accessStatus.includes(`output_marking ${ctx.accessDoc.output_marking}`) && accessStatus.includes("读数用不晚于该时刻的 Go 样本") && accessStatus.includes("simulated"), "access-view-scene 没有抄下已发表科学状态、仿真标记或插值说明");
const playbackClock = createAccessClock();
let playbackDraws = 0;
const playback = createAccessPlayback({
  doc: ctx.accessDoc,
  clock: playbackClock,
  draw: () => {
    playbackDraws += 1;
  },
  reduceMotion: () => true,
  halted: () => false,
});
playback.seekBySample(1);
expect(playbackClock.beat >= 0 && playbackDraws >= 1 && playbackClock.playing === false, "access-view-playback 没有按已发表样本前进一步，或步进后仍保持播放");
const startBeat = playbackClock.beat;
const startElapsed = playbackClock.elapsed;
playback.seekBySample(-1);
expect(playbackClock.beat !== startBeat || playbackClock.elapsed !== startElapsed || ctx.accessDoc.samples.length < 2, "access-view-playback 没有按已发表样本后退一步");
const accessSceneSource = readFileSync(join(workbench, "src/access-view-scene.ts"), "utf8");
const accessPlaybackSource = readFileSync(join(workbench, "src/access-view-playback.ts"), "utf8");
const accessFacadeSource = readFileSync(join(workbench, "src/access-view.ts"), "utf8");
expect(
  accessSceneSource.includes("export function addAccessLights") &&
    accessSceneSource.includes("export async function loadAccessEarth") &&
    accessSceneSource.includes("EARTH_TEXTURE_PATH") &&
    accessSceneSource.includes("fill.position.copy(sunDirection)") &&
    !accessSceneSource.includes('from "./access-view.ts"') &&
    accessPlaybackSource.includes("export function createAccessPlayback") &&
    accessPlaybackSource.includes("stepSample") &&
    !accessPlaybackSource.includes("document") &&
    !accessPlaybackSource.includes('from "./access-view.ts"') &&
    accessFacadeSource.includes('from "./access-view-scene.ts"') &&
    accessFacadeSource.includes('from "./access-view-playback.ts"') &&
    accessFacadeSource.includes("export async function mountAccess"),
  "access-view 门面没有接到场景或播放子模块，或子模块回指了门面",
);
const round53Stage2SplitFiles = [
  "main.ts",
  "main-view-state.ts",
  "main-three-viewports.ts",
  "gltf-view.ts",
  "gltf-view-scene.ts",
  "gltf-view-status.ts",
  "provenance.ts",
  "provenance-parse.ts",
  "access-view.ts",
  "access-view-scene.ts",
  "access-view-playback.ts",
  "access-view-math.ts",
] as const;
for (const file of round53Stage2SplitFiles) {
  const lines = readFileSync(join(workbench, "src", file), "utf8").split("\n").length;
  expect(lines <= 360, `${file} 有 ${String(lines)} 行，超过 360 行上限`);
}

}
