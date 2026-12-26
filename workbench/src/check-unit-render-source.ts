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

export async function runCheckUnitRenderSource(ctx: CheckUnitContext): Promise<void> {
expect(!ctx.summaryExportFormatSource.includes("document") && !ctx.summaryExportFormatSource.includes("window") && !ctx.summaryExportFormatSource.includes("HTMLElement") && !ctx.summaryExportFormatSource.includes("three") && !ctx.summaryExportFormatSource.includes("gltf-view") && !ctx.summaryExportFormatSource.includes("parseFloat") && !ctx.summaryExportFormatSource.includes("Number(") && !ctx.summaryExportFormatSource.includes("Math."), "共享摘要格式模块碰到了 DOM、三维库或浮点再解析");
const summaryExportModules = [
  "access-export-parse.ts",
  "access-export.ts",
  "cases-export-parse.ts",
  "cases-export.ts",
  "conductance-network-export-parse.ts",
  "conductance-network-export.ts",
  "coverage-export-parse.ts",
  "coverage-export.ts",
  "factors-export.ts",
  "geometry-export-parse.ts",
  "geometry-export.ts",
  "isl-export-parse.ts",
  "isl-export.ts",
  "launch-export.ts",
  "provenance-export.ts",
  "reference-eclipse-export.ts",
  "validation-export-parse.ts",
  "validation-export.ts",
] as const;
for (const file of summaryExportModules) {
  const source = readFileSync(join(workbench, "src/ui", file), "utf8");
  expect(source.includes('from "./summary-export-format.ts"'), `${file} 没有引用共享摘要格式模块`);
  expect(!source.includes("function asRecord") && !source.includes("function asArray") && !source.includes("function publishedText") && !source.includes("function publishedMarking") && !source.includes("function publishedStatus") && !source.includes("function publishedSatReq") && !source.includes("function publishedStageF") && !source.includes("function markdownCell"), `${file} 仍保留了重复的摘要格式助手`);
}

const summaryExportBarSource = readFileSync(join(workbench, "src/ui/summary-export-bar.ts"), "utf8");
expect(summaryExportBarSource.includes("复制摘要 Markdown") && summaryExportBarSource.includes("下载 Markdown") && summaryExportBarSource.includes("下载 CSV") && summaryExportBarSource.includes("bindCopyButton") && summaryExportBarSource.includes("downloadFixtureFile") && summaryExportBarSource.includes('role: "status"') && summaryExportBarSource.includes('"aria-live": "polite"') && summaryExportBarSource.includes("已复制摘要 Markdown"), "共享只读摘要导出条丢掉了按钮、状态反馈或下载路径");
const lazyExportBars = [
  ["geometry-export-bar.ts", "geometry-copy-markdown", "复制方案几何摘要 Markdown", "geometry-export"],
  ["provenance-export-bar.ts", "provenance-copy-markdown", "复制来源账本摘要 Markdown", "provenance-export"],
  ["launch-export-bar.ts", "launch-copy-markdown", "复制发射约束摘要 Markdown", "launch-export"],
  ["coverage-export-bar.ts", "coverage-copy-markdown", "复制覆盖与重访摘要 Markdown", "coverage-export"],
  ["isl-export-bar.ts", "isl-copy-markdown", "复制星间视线摘要 Markdown", "isl-export"],
  ["reference-eclipse-export-bar.ts", "reference-eclipse-copy-markdown", "复制地影参考摘要 Markdown", "reference-eclipse-export"],
  ["validation-export-bar.ts", "validation-copy-markdown", "复制验证清单摘要 Markdown", "validation-export"],
  ["conductance-network-export-bar.ts", "conductance-network-copy-markdown", "复制导热网络摘要 Markdown", "conductance-network-export"],
] as const;
for (const [file, copyId, copyAria, sectionClass] of lazyExportBars) {
  const source = readFileSync(join(workbench, "src/ui", file), "utf8");
  expect(source.includes("mountSummaryExportBar") && source.includes(copyId) && source.includes(copyAria) && source.includes(`sectionClass: "${sectionClass}"`), `${file} 没有复用共享导出条，或改了按钮 id、可访问名称或分区 class`);
}

ctx.mainSource = `${readFileSync(join(workbench, "src/main.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-exports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-three-viewports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-view-state.ts"), "utf8")}`;
const lazyExportBindSource = readFileSync(join(workbench, "src/lazy-export-bind.ts"), "utf8");
expect(ctx.mainSource.includes('from "./lazy-export-bind.ts"') && ctx.mainSource.includes("lazyImport") && ctx.mainSource.includes("mountTextExportIfCurrent") && ctx.mainSource.includes("createOnceLazyMount"), "主入口没有复用共享懒加载绑定");
expect(lazyExportBindSource.includes("pending = undefined") && lazyExportBindSource.includes("不写出替代摘要") && !lazyExportBindSource.includes("export-bar") && !lazyExportBindSource.includes("import(") && !lazyExportBindSource.includes("summary-export-bar"), "共享懒加载绑定丢掉了失败重试或失败不写替代摘要，或把导出模块拉进了共享绑定");
expect(ctx.mainSource.includes('import("./ui/geometry-export-bar.ts")') && ctx.mainSource.includes("treeViewNeedsGltf") && ctx.mainSource.includes("createOnceLazyMount"), "方案几何摘要没有在需要 glTF 的视图按需加载");
expect(ctx.mainSource.includes('import("./ui/provenance-export-bar.ts")') && ctx.mainSource.includes('tree === "basis"') && ctx.mainSource.includes("bindProvenanceExport"), "来源账本摘要没有在依据视图按需加载");
expect(ctx.mainSource.includes('import("./ui/launch-export-bar.ts")') && ctx.mainSource.includes('tree === "launch"') && ctx.mainSource.includes("bindLaunchExport"), "发射约束摘要没有在发射约束视图按需加载");
expect(ctx.mainSource.includes('import("./ui/coverage-export-bar.ts")') && ctx.mainSource.includes('tree === "coverage"') && ctx.mainSource.includes("bindCoverageExport"), "覆盖与重访摘要没有在覆盖视图按需加载");
expect(ctx.mainSource.includes('import("./ui/isl-export-bar.ts")') && ctx.mainSource.includes('tree === "isl"') && ctx.mainSource.includes("bindISLExport"), "星间视线摘要没有在星间视线视图按需加载");
expect(ctx.mainSource.includes('import("./ui/reference-eclipse-export-bar.ts")') && ctx.mainSource.includes('tree === "records"') && ctx.mainSource.includes("bindReferenceEclipseExport"), "地影参考摘要没有在账本与记录视图按需加载");
expect(ctx.mainSource.includes('import("./ui/validation-export-bar.ts")') && ctx.mainSource.includes('tree === "validation"') && ctx.mainSource.includes("bindValidationExport"), "验证清单摘要没有在验证清单视图按需加载");
expect(ctx.mainSource.includes('import("./ui/conductance-network-export-bar.ts")') && ctx.mainSource.includes('tree === "conductance-network"') && ctx.mainSource.includes("bindConductanceNetworkExport"), "导热网络摘要没有在导热网络视图按需加载");
const renderSource = readFileSync(join(workbench, "src/render.ts"), "utf8");
const branchSource = `${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}`;
const headerSource = readFileSync(join(workbench, "src/render-header.ts"), "utf8");
const nodesSource = readFileSync(join(workbench, "src/render-nodes.ts"), "utf8");
const provenancePaintSource = readFileSync(join(workbench, "src/render-provenance.ts"), "utf8");
ctx.firstPaintSource = `${renderSource}\n${headerSource}\n${nodesSource}\n${provenancePaintSource}\n${readFileSync(join(workbench, "src/render-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-tree.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-texts.ts"), "utf8")}`;
const dispatchSource = `${ctx.firstPaintSource}\n${branchSource}`;
const secondaryFacadeSource = readFileSync(join(workbench, "src/render-secondary.ts"), "utf8");
const secondaryLaunchSource = readFileSync(join(workbench, "src/render-secondary-launch.ts"), "utf8");
const secondaryCoverageSource = readFileSync(join(workbench, "src/render-secondary-coverage.ts"), "utf8");
const secondaryIslSource = readFileSync(join(workbench, "src/render-secondary-isl.ts"), "utf8");
const secondaryValidationSource = readFileSync(join(workbench, "src/render-secondary-validation.ts"), "utf8");
const secondaryNetworkSource = readFileSync(join(workbench, "src/render-secondary-network.ts"), "utf8");
const secondarySharedSource = readFileSync(join(workbench, "src/render-secondary-shared.ts"), "utf8");
const secondarySource = `${secondaryFacadeSource}\n${secondaryLaunchSource}\n${secondaryCoverageSource}\n${secondaryIslSource}\n${secondaryValidationSource}\n${secondaryNetworkSource}\n${secondarySharedSource}`;
const loadFixtureSource = readFileSync(join(workbench, "src/load-fixture.ts"), "utf8");
expect(renderSource.includes('import("./render-branch.ts")') && renderSource.includes("lazyImport") && !renderSource.includes('import { createWorkbenchBranch } from "./render-branch.ts"') && (renderSource.includes('import type { AccessMount } from "./render-access.ts"') || nodesSource.includes('import type { AccessMount } from "./render-access.ts"')) && !ctx.firstPaintSource.includes("renderAccessSection") && !ctx.firstPaintSource.includes("renderAccessError") && renderSource.includes("ensureBranch") && renderSource.includes("ensureAccessViews"), "非首屏装配或成像过境没有用字符串字面量按需动态加载，或首屏渲染仍静态依赖 #access");
expect(branchSource.includes('import("./render-access.ts")') && branchSource.includes("lazyImport") && !branchSource.includes('from "./render-access.ts"') && branchSource.includes("ensureAccessViews") && branchSource.includes("ACCESS_VIEWS_FAILED_TEXT"), "成像过境没有在非首屏装配里按需动态加载，或加载失败没有诚实降级");
expect(dispatchSource.includes('import("./render-secondary.ts")') && dispatchSource.includes("lazyImport") && !dispatchSource.includes('from "./render-secondary.ts"'), "次级审计视图没有用字符串字面量按需动态加载");
expect(!renderSource.includes('from "./parse-launch.ts"') && !renderSource.includes('from "./parse-coverage.ts"') && !renderSource.includes('from "./parse-isl.ts"') && !renderSource.includes('from "./parse-validation.ts"') && !branchSource.includes('from "./parse-launch.ts"') && !branchSource.includes('from "./parse-coverage.ts"') && !branchSource.includes('from "./parse-isl.ts"') && !branchSource.includes('from "./parse-validation.ts"'), "首屏渲染仍静态依赖次级审计解析器");
expect(!ctx.mainSource.includes('from "./parse-launch.ts"') && !ctx.mainSource.includes('from "./parse-coverage.ts"') && !ctx.mainSource.includes('from "./parse-isl.ts"') && !ctx.mainSource.includes('from "./parse-validation.ts"') && !ctx.mainSource.includes('from "./render-secondary.ts"'), "主入口仍静态依赖次级审计解析器或渲染");
expect(!loadFixtureSource.includes("parse-launch") && !loadFixtureSource.includes("parse-coverage") && !loadFixtureSource.includes("parse-isl") && !loadFixtureSource.includes("parse-validation") && !loadFixtureSource.includes("render-secondary"), "首屏夹具读取拉入了次级审计解析器或渲染");
expect(!loadFixtureSource.includes("parse-batch-compare") && !loadFixtureSource.includes("parse-sweep") && !loadFixtureSource.includes("parse-sweep-grid") && !loadFixtureSource.includes("loadBatchCompare") && loadFixtureSource.includes('import("./parse-compare.ts")') && !loadFixtureSource.includes('from "./parse-compare.ts"'), "首屏夹具读取仍静态拉入对照解析或次级夹具加载");
expect(!ctx.mainSource.includes('from "./parse-compare.ts"') && ctx.mainSource.includes('import("./parse-compare.ts")') && !ctx.mainSource.includes('from "./partition.ts"') && ctx.mainSource.includes('import("./load-compare-fixture.ts")') && !ctx.mainSource.includes('from "./load-compare-fixture.ts"'), "主入口仍静态依赖主对照解析、对照分区或对照夹具加载");
expect(dispatchSource.includes('import("./partition.ts")') && !renderSource.includes('from "./partition.ts"') && !branchSource.includes('from "./partition.ts"') && renderSource.includes('import("./ui/provenance-summary.ts")') && provenancePaintSource.includes('import type { ProvenanceSummary } from "./ui/provenance-summary.ts"') && !renderSource.includes('from "./ui/provenance-summary.ts"'), "首屏渲染仍静态依赖对照分区或冻结基线摘要");
expect(ctx.mainSource.includes('import("./viewport-load.ts")') && ctx.mainSource.includes('import type { ViewportHandle } from "./viewport-load.ts"') && ctx.mainSource.split('from "./viewport-load.ts"').length === 2 && ctx.mainSource.includes('from "./load-gate.ts"'), "主入口仍静态依赖三维视口加载助手，或丢掉了加载代次");
expect(headerSource.includes('import("./ui/shortcut-help.ts")') && headerSource.includes('import type { ShortcutHelp } from "./ui/shortcut-help.ts"') && headerSource.split('from "./ui/shortcut-help.ts"').length === 2 && headerSource.includes("createShortcutHelpTrigger") && headerSource.includes("mountShortcutHelp"), "首屏渲染仍静态依赖快捷键帮助表，或丢掉了顶栏入口");
expect(secondarySource.includes('from "./parse-launch.ts"') && secondarySource.includes('from "./parse-coverage.ts"') && secondarySource.includes('from "./parse-isl.ts"') && secondarySource.includes('from "./parse-validation.ts"') && secondarySource.includes("launchLoaded") && secondarySource.includes("coverageLoaded") && secondarySource.includes("islLoaded") && secondarySource.includes("validationLoaded") && secondarySource.includes("networkLoaded"), "次级审计懒块没有接上解析器或五张视图");
expect(dispatchSource.includes("SECONDARY_AUDIT_LOADING_TEXT") && dispatchSource.includes("SECONDARY_AUDIT_FAILED_TEXT") && ctx.mainSource.includes("failLaunch") && ctx.mainSource.includes("void loadLaunchInto(view)"), "次级审计加载失败没有诚实降级或重试入口");
const auditViewsSource = readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8");
const auditCasesSource = readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8");
const auditFactorsSource = readFileSync(join(workbench, "src/render-factors-view.ts"), "utf8");
const auditViewsBundle = `${auditViewsSource}\n${auditCasesSource}\n${auditFactorsSource}\n${readFileSync(join(workbench, "src/render-audit-shared.ts"), "utf8")}`;
const auditSharedSource = readFileSync(join(workbench, "src/render-audit.ts"), "utf8");
expect(dispatchSource.includes('import("./render-audit-views.ts")') && dispatchSource.includes("lazyImport") && !renderSource.includes('from "./render-audit-views.ts"') && !branchSource.includes('from "./render-audit-views.ts"') && !renderSource.includes("caseSection,") && !renderSource.includes("factorSection,") && !ctx.firstPaintSource.includes('from "./render-cases-view.ts"') && !ctx.firstPaintSource.includes('from "./render-factors-view.ts"') && !ctx.firstPaintSource.includes('from "./render-audit-shared.ts"'), "工况与只改一项没有用字符串字面量按需动态加载");
expect(!ctx.mainSource.includes('from "./render-audit-views.ts"') && !ctx.mainSource.includes('from "./render-cases-view.ts"') && !ctx.mainSource.includes('from "./render-factors-view.ts"') && !ctx.mainSource.includes('from "./render-audit-shared.ts"') && ctx.mainSource.includes("ensureAuditViews") && ctx.mainSource.includes('tree === "compare"'), "主入口仍静态依赖工况或只改一项，或没有在对照层按需加载");
const mainOnlySource = readFileSync(join(workbench, "src/main.ts"), "utf8");
expect(mainOnlySource.includes('from "./main-exports.ts"') && mainOnlySource.includes('from "./main-secondary-loaders.ts"') && mainOnlySource.includes('from "./main-three-viewports.ts"') && mainOnlySource.includes('from "./main-view-state.ts"') && !mainOnlySource.includes("export async function loadLaunchInto") && !mainOnlySource.includes("function bindThreeViewports"), "主入口没有拆出 main-exports、main-secondary-loaders、main-three-viewports 或 main-view-state，或仍内联次级夹具加载");
expect(auditViewsSource.includes('export { caseSection } from "./render-cases-view.ts"') && auditViewsSource.includes('export { factorSection } from "./render-factors-view.ts"') && auditCasesSource.includes("export function caseSection") && auditFactorsSource.includes("export function factorSection") && auditViewsBundle.includes("factor-filter") && auditViewsBundle.includes("formatCasesExportMarkdown") && auditViewsBundle.includes("formatFactorsExportMarkdown"), "审计视图懒块没有接上工况、只改一项、筛选或导出");
expect(!auditSharedSource.includes("export function caseSection") && !auditSharedSource.includes("export function factorSection") && auditSharedSource.includes("export function quantitySheet") && auditSharedSource.includes("export function ledgerCard") && auditSharedSource.includes("export function supportingCards"), "共享审计辅助仍夹带工况或只改一项，或丢掉了对照与账本共用的表辅助");
expect(dispatchSource.includes("AUDIT_VIEWS_LOADING_TEXT") && dispatchSource.includes("AUDIT_VIEWS_FAILED_TEXT") && renderSource.includes("ensureAuditViews"), "工况与只改一项加载失败没有诚实降级或重试入口");
expect(dispatchSource.includes('import("./render-audit.ts")') && dispatchSource.includes("lazyImport") && !renderSource.includes('from "./render-audit.ts"') && !branchSource.includes('from "./render-audit.ts"') && renderSource.includes("ensureAuditRecords") && dispatchSource.includes("AUDIT_RECORDS_LOADING_TEXT") && dispatchSource.includes("AUDIT_RECORDS_FAILED_TEXT"), "账本审计没有用字符串字面量按需动态加载，或加载失败没有诚实降级");
expect(!ctx.mainSource.includes('from "./render-audit.ts"') && ctx.mainSource.includes('import("./render-audit.ts")') && ctx.mainSource.includes("ensureAuditRecords") && ctx.mainSource.includes('tree === "records"') && ctx.mainSource.includes("lazyImport"), "主入口仍静态依赖账本审计，或没有在账本与记录层按需加载");
const accessRenderSource = readFileSync(join(workbench, "src/render-access.ts"), "utf8");
expect(accessRenderSource.includes('import("./ui/access-export.ts")') && accessRenderSource.includes("lazyImport") && !accessRenderSource.includes('from "./ui/access-export.ts"') && !accessRenderSource.includes('from "../csv.ts"') && !accessRenderSource.includes("summary-export-format"), "过境摘要没有按需动态加载，或首屏渲染仍静态依赖 CSV / 共享摘要格式");
expect(accessRenderSource.includes("过境摘要没有载入") && accessRenderSource.includes("不写出替代内容"), "过境摘要加载失败没有可读中文提示");
const detailViewsFacadeSource = readFileSync(join(workbench, "src/render-detail-views.ts"), "utf8");
const detailGeometrySource = readFileSync(join(workbench, "src/render-detail-geometry.ts"), "utf8");
const detailBasisSource = readFileSync(join(workbench, "src/render-detail-basis.ts"), "utf8");
const detailImagingSource = readFileSync(join(workbench, "src/render-detail-imaging.ts"), "utf8");
const detailSchemesSource = readFileSync(join(workbench, "src/render-detail-schemes.ts"), "utf8");
const detailChromeSource = readFileSync(join(workbench, "src/render-detail-chrome.ts"), "utf8");
const detailViewsSource = `${detailViewsFacadeSource}\n${detailGeometrySource}\n${detailBasisSource}\n${detailImagingSource}\n${detailSchemesSource}\n${detailChromeSource}`;
expect(ctx.mainSource.includes('import("./trade-inspect.ts")') && !ctx.mainSource.includes('from "./trade-inspect.ts"') && detailViewsSource.includes('import("./trade-inspect.ts")') && !detailViewsSource.includes('from "./trade-inspect.ts"') && !renderSource.includes('from "./trade-inspect.ts"'), "对照悬停没有按需动态加载");
expect(dispatchSource.includes('import("./render-detail-views.ts")') && dispatchSource.includes("lazyImport") && !renderSource.includes('from "./render-detail-views.ts"') && !branchSource.includes('from "./render-detail-views.ts"') && renderSource.includes("ensureDetailViews") && dispatchSource.includes("DETAIL_VIEWS_LOADING_TEXT") && dispatchSource.includes("DETAIL_VIEWS_FAILED_TEXT"), "非首屏视图没有用字符串字面量按需动态加载，或加载失败没有诚实降级");
expect(!ctx.mainSource.includes('from "./render-detail-views.ts"') && ctx.mainSource.includes("ensureDetailViews") && ctx.mainSource.includes('tree === "geometry"'), "主入口仍静态依赖非首屏视图，或没有在方案几何等层按需加载");
expect(detailViewsSource.includes("export function buildDetailViews") && detailViewsSource.includes("export function buildImagingTrades") && detailViewsSource.includes("export function referenceLoaded") && detailViewsSource.includes("export function referenceFailed") && detailViewsSource.includes('id: "geometry"') && detailViewsSource.includes('id: "provenance"') && detailViewsSource.includes('id: "evidence"'), "非首屏视图懒块没有接上方案几何、来源、证据、区域成像或地影参考");
expect(
  secondaryFacadeSource.includes('export { launchLoaded, launchFailed } from "./render-secondary-launch.ts"') &&
    secondaryFacadeSource.includes('export { coverageLoaded, coverageFailed } from "./render-secondary-coverage.ts"') &&
    secondaryFacadeSource.includes('export { islLoaded, islFailed } from "./render-secondary-isl.ts"') &&
    secondaryFacadeSource.includes('export { validationLoaded, validationFailed } from "./render-secondary-validation.ts"') &&
    secondaryFacadeSource.includes('export { networkLoaded, networkFailed } from "./render-secondary-network.ts"') &&
    secondaryLaunchSource.includes("export function launchLoaded") &&
    secondaryCoverageSource.includes("export function coverageLoaded") &&
    secondaryIslSource.includes("export function islLoaded") &&
    secondaryValidationSource.includes("export function validationLoaded") &&
    secondaryNetworkSource.includes("export function networkLoaded") &&
    !secondaryLaunchSource.includes('from "./render-secondary.ts"') &&
    !secondaryCoverageSource.includes('from "./render-secondary.ts"') &&
    !secondaryIslSource.includes('from "./render-secondary.ts"') &&
    !secondaryValidationSource.includes('from "./render-secondary.ts"') &&
    !secondaryNetworkSource.includes('from "./render-secondary.ts"') &&
    !secondarySharedSource.includes('from "./render-secondary.ts"'),
  "次级审计门面没有接到拆出的视图子模块，或子模块回指了门面",
);
expect(
  detailViewsFacadeSource.includes("export function buildDetailViews") &&
    detailViewsFacadeSource.includes('export { buildImagingTrades } from "./render-detail-imaging.ts"') &&
    detailViewsFacadeSource.includes('export { referenceLoaded, referenceFailed } from "./render-detail-chrome.ts"') &&
    detailGeometrySource.includes("export function buildGeometryViews") &&
    detailBasisSource.includes("export function buildEvidenceSection") &&
    detailBasisSource.includes("export function buildProvenanceSection") &&
    detailSchemesSource.includes("export function buildSchemesSection") &&
    detailChromeSource.includes("export function buildWorkspace") &&
    detailImagingSource.includes("export function buildImagingTrades") &&
    !detailGeometrySource.includes('from "./render-detail-views.ts"') &&
    !detailBasisSource.includes('from "./render-detail-views.ts"') &&
    !detailImagingSource.includes('from "./render-detail-views.ts"') &&
    !detailSchemesSource.includes('from "./render-detail-views.ts"') &&
    !detailChromeSource.includes('from "./render-detail-views.ts"'),
  "详情视图门面没有接到拆出的子模块，或子模块回指了门面",
);
const round52SplitFiles = [
  "render-secondary.ts",
  "render-secondary-launch.ts",
  "render-secondary-coverage.ts",
  "render-secondary-isl.ts",
  "render-secondary-validation.ts",
  "render-secondary-network.ts",
  "render-secondary-shared.ts",
  "render-detail-views.ts",
  "render-detail-geometry.ts",
  "render-detail-basis.ts",
  "render-detail-imaging.ts",
  "render-detail-schemes.ts",
  "render-detail-chrome.ts",
] as const;
for (const file of round52SplitFiles) {
  const lines = readFileSync(join(workbench, "src", file), "utf8").split("\n").length;
  expect(lines <= 360, `${file} 有 ${String(lines)} 行，超过 360 行上限`);
}
expect(
  !ctx.firstPaintSource.includes('from "./render-secondary.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-secondary-launch.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-secondary-coverage.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-secondary-isl.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-secondary-validation.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-secondary-network.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-secondary-shared.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-detail-views.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-detail-geometry.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-detail-basis.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-detail-imaging.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-detail-schemes.ts"') &&
    !ctx.firstPaintSource.includes('from "./render-detail-chrome.ts"') &&
    !ctx.mainSource.includes('from "./render-secondary-launch.ts"') &&
    !ctx.mainSource.includes('from "./render-detail-geometry.ts"') &&
    dispatchSource.includes('import("./render-secondary.ts")') &&
    dispatchSource.includes('import("./render-detail-views.ts")'),
  "首屏或主入口仍静态拉入次级或详情视图子模块，或懒加载入口被改掉",
);

await (async () => {
  let loads = 0;
  const cached = lazyImport(async () => {
    loads += 1;
    return { n: loads };
  });
  const first = await cached();
  const second = await cached();
  expect(first === second && loads === 1, "懒加载没有缓存成功的动态导入");

  let retryLoads = 0;
  const retryable = lazyImport(async () => {
    retryLoads += 1;
    if (retryLoads === 1) throw new Error("first load failed");
    return "ok";
  });
  let failed = false;
  try {
    await retryable();
  } catch {
    failed = true;
  }
  const retry = await retryable();
  expect(failed && retry === "ok" && retryLoads === 2, "懒加载失败后没有允许重试");

  let mounted = 0;
  const host = { id: "host" };
  let currentHost: typeof host | undefined = host;
  let currentText: string | undefined = "published";
  const mount = (): void => {
    mounted += 1;
  };
  await mountTextExportIfCurrent(async () => ({ ok: true }), () => currentHost, () => currentText, mount);
  expect(mounted === 1, "宿主和原文齐全时没有挂上导出条");

  currentHost = undefined;
  await mountTextExportIfCurrent(async () => ({ ok: true }), () => currentHost, () => currentText, mount);
  expect(mounted === 1, "宿主缺失时仍挂了导出条");

  currentHost = host;
  currentText = undefined;
  await mountTextExportIfCurrent(async () => ({ ok: true }), () => currentHost, () => currentText, mount);
  expect(mounted === 1, "原文缺失时仍挂了导出条");

  currentHost = host;
  currentText = "published";
  await mountTextExportIfCurrent(async () => {
    currentHost = { id: "stale-host" };
    return { ok: true };
  }, () => currentHost, () => currentText, mount);
  expect(mounted === 1, "加载期间宿主变化后仍挂到了过期节点");

  currentHost = host;
  currentText = "published";
  await mountTextExportIfCurrent(async () => {
    currentText = "changed";
    return { ok: true };
  }, () => currentHost, () => currentText, mount);
  expect(mounted === 1, "加载期间原文变化后仍挂了导出条");

  currentHost = host;
  currentText = "published";
  await mountTextExportIfCurrent(async () => {
    throw new Error("export bar load failed");
  }, () => currentHost, () => currentText, mount);
  expect(mounted === 1, "导出栏加载失败时仍挂了导出条或写出了替代摘要");

  let onceMounts = 0;
  const ensureOnce = createOnceLazyMount(async () => {
    onceMounts += 1;
  });
  await ensureOnce();
  await ensureOnce();
  expect(onceMounts === 1, "几何或来源导出没有只挂一次");

  let onceAttempts = 0;
  const retryOnce = createOnceLazyMount(async () => {
    onceAttempts += 1;
    if (onceAttempts === 1) throw new Error("once failed");
  });
  await retryOnce();
  await retryOnce();
  expect(onceAttempts === 2, "一次挂载失败后没有允许重试");
})();

expect(compareScanValue("缺失", "W") === "缺失" && compareScanValue("不变", "K") === "不变", "扫描行把缺失或不变跟上了单位");
expect(compareScanValue("1.000000", "1") === "1.000000" && compareScanValue("13.728951", "") === "13.728951", "无量纲或空单位仍被重复写在数字后面");
expect(compareScanValue("13.728951", "W") === "13.728951 W" && compareScanValue("-19.225324", "W") === "-19.225324 W", "扫描行没有把已发表数字与单位拼在一起");
const marginMeta = compareQuantityMeta(ctx.compare, "power_margin_w");
const eclipseMeta = compareQuantityMeta(ctx.compare, "eclipse_energy_margin_j");
expect(marginMeta.role === "system_total" && typeof marginMeta.sign === "string" && typeof marginMeta.owner === "string", "功率裕度没有从已发表账本取出角色、符号或所有者");
expect(typeof eclipseMeta.role === "string" && eclipseMeta.role.length > 0 && typeof eclipseMeta.owner === "string", "地影能量余量没有从已发表焦耳账取出角色或所有者");
expect(Object.keys(compareQuantityMeta(ctx.compare, "not_a_published_quantity")).length === 0, "未知对照量被编造了角色或所有者");
expect(currentCompareDeltaFocus() === COMPARE_FOCUS_ALL, "无 location 时关键差值聚焦没有回到全部");
expect(schemeInputDiffFilterStatus(SCHEME_INPUT_DIFF_VIEW_ALL) === "当前显示全部参数" && schemeInputDiffFilterStatus(SCHEME_INPUT_DIFF_VIEW_DIFF) === "当前显示仅差异", "输入差异筛选状态文案不对");
expect(isSchemeInputDiffViewId("diff") && isSchemeInputDiffViewId("all") && !isSchemeInputDiffViewId("rank") && !isSchemeInputDiffViewId(""), "输入差异视图标识没有拒绝未知值");
const identicalEmpty = schemeInputDiffEmptyState(ctx.identicalDiff, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(identicalEmpty.hidden === false && identicalEmpty.text === SCHEME_INPUT_DIFF_IDENTICAL_NOTE, "完全一致时空状态没有给出中立说明");
const changedEmpty = schemeInputDiffEmptyState(ctx.schemeInputDiff, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(changedEmpty.hidden === true && changedEmpty.text === "", "有差异时输入差异空状态没有收起");
expect(COMPARE_TABLE_METRICS.every((metric) => batchCompareMetricLabel(metric).length > 0), "四方案表列名有空标签");
expect(batchCompareMetricLabel("scheme") === "方案" && batchCompareMetricLabel("altitude_m") === "高度 m" && batchCompareMetricLabel("ltan_hours") === "LTAN h" && batchCompareMetricLabel("power_margin_w") === "功率裕度 W", "四方案表列名没有保持已发表中文标签");
const defaultPairIds = defaultBatchPairDiffIds(ctx.pairOptions);
expect(defaultPairIds.baseId === "scheme-a" && defaultPairIds.compareId === "scheme-6u-dd", "两两差值默认配对不是 scheme-a 对 scheme-6u-dd");
expect(defaultBatchPairDiffIds([]).baseId === BATCH_PAIR_DIFF_DEFAULT_BASE && defaultBatchPairDiffIds([]).compareId === BATCH_PAIR_DIFF_DEFAULT_COMPARE, "空方案列表没有回退默认配对标识");
expect(defaultBatchPairDiffIds([{ schemeId: "scheme-b" }]).baseId === "scheme-b" && defaultBatchPairDiffIds([{ schemeId: "scheme-b" }]).compareId === "scheme-b", "只有一套方案时没有用该方案作为两侧回退");
expect(batchPairDiffStatusText(ctx.pairAto6u).includes("方案") && batchPairDiffStatusText(ctx.pairAto6u).includes("对比 − 基准") && !batchPairDiffStatusText(ctx.pairAto6u).includes("排名"), "两两差值状态没有写明中立对照");
expect(batchPairDiffStatusText(ctx.samePair) === BATCH_PAIR_DIFF_SAME_NOTE, "同一方案对照没有给出中立相同说明");

}
