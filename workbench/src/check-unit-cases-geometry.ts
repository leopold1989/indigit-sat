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

export function runCheckUnitCasesGeometry(ctx: CheckUnitContext): void {
const geometrySchemeA = JSON.parse(readFileSync(join(fixtures, "scheme-a.json"), "utf8")) as unknown;
const geometrySchemeB = JSON.parse(readFileSync(join(fixtures, "scheme-b.json"), "utf8")) as unknown;
const geometryPublished = {
  scheme_a: {
    scheme: geometrySchemeA,
    gltf: JSON.parse(readFileSync(join(fixtures, "scheme-a.gltf"), "utf8")) as unknown,
    id: ctx.compare.schemeA.id,
    frozen_identity: ctx.compare.schemeA.frozenIdentity,
    source_sha256: ctx.compare.schemeA.sourceSha256,
  },
  scheme_b: {
    scheme: geometrySchemeB,
    gltf: JSON.parse(readFileSync(join(fixtures, "scheme-b.gltf"), "utf8")) as unknown,
    id: ctx.compare.schemeB.id,
    frozen_identity: ctx.compare.schemeB.frozenIdentity,
    source_sha256: ctx.compare.schemeB.sourceSha256,
  },
};
expect(geometryExportMarkdownFilename() === GEOMETRY_EXPORT_MARKDOWN_FILENAME && GEOMETRY_EXPORT_MARKDOWN_FILENAME === "indigit-sat-geometry.md", "几何 Markdown 下载文件名不是 indigit-sat-geometry.md");
expect(geometryExportCsvFilename() === GEOMETRY_EXPORT_CSV_FILENAME && GEOMETRY_EXPORT_CSV_FILENAME === "indigit-sat-geometry.csv", "几何 CSV 下载文件名不是 indigit-sat-geometry.csv");
const geometryMarkdown = formatGeometryExportMarkdown(geometryPublished);
const geometryCsv = formatGeometryExportCsv(geometryPublished);
expect(geometryMarkdown.startsWith("# 方案几何只读摘要\n"), "几何 Markdown 标题不对");
expect(geometryMarkdown.includes("- scheme_id: scheme-a") && geometryMarkdown.includes("- scheme_id: scheme-b"), "几何 Markdown 没有抄下已发表方案标识");
expect(geometryMarkdown.includes(ctx.compare.schemeA.frozenIdentity) && geometryMarkdown.includes(ctx.compare.schemeB.frozenIdentity), "几何 Markdown 没有抄下已发表冻结身份");
expect(geometryMarkdown.includes("| `size_m.x` | 0.2 | m | assumed |") && geometryMarkdown.includes("| `size_m.z` | 0.3 | m | assumed |"), "几何 Markdown 没有抄下已发表本体尺寸");
expect(geometryMarkdown.includes("| wing_pos_y | 0.4 | 0.3 | 0.01 |") && geometryMarkdown.includes("| zenith_radiator | 0.5 | 0.4 | 0.008 |"), "几何 Markdown 没有抄下已发表帆板或散热面尺寸");
expect(geometryMarkdown.includes("| `envelope_m.x` | missing | missing | missing |"), "几何 Markdown 没有把未发表包络保持 missing");
expect(geometryMarkdown.includes("| 2 | body |") && geometryMarkdown.includes("| 3 | wing_pos_y |") && geometryMarkdown.includes("| zenith_radiator | radiator | 0.2 |"), "几何 Markdown 没有抄下已发表 glTF 节点或网格面积");
expect(geometryMarkdown.includes("`parametric_scheme`") && geometryMarkdown.includes("`simulated`") && geometryMarkdown.includes("`unverified`") && geometryMarkdown.includes("SAT-REQ-007: not_satisfied") && geometryMarkdown.includes("Stage F: not_met"), "几何 Markdown 丢掉了诚实边界");
expect(geometryMarkdown.includes(GEOMETRY_EXPORT_AUTHORITY_NOTE) && geometryMarkdown.includes("非 CAD/FreeCAD 详细结构件") && geometryMarkdown.includes(GEOMETRY_EXPORT_HONESTY), "几何 Markdown 丢掉了参数化几何预览说明");
expect(!geometryMarkdown.includes("measured") && !geometryMarkdown.includes("已验证"), "几何 Markdown 写成了测量或已验证");
expect(!/\d{4}-\d{2}-\d{2}/.test(geometryMarkdown) && !geometryMarkdown.includes("/agent") && !geometryMarkdown.includes("workbench/public"), "几何 Markdown 写入了时间戳或绝对路径");
expect(geometryCsv.startsWith(`${GEOMETRY_EXPORT_CSV_HEADER.join(",")}\n`), "几何 CSV 表头不对");
expect(geometryCsv.includes("body,scheme_a,scheme-a,") && geometryCsv.includes("size_m.x,0.2,m,assumed"), "几何 CSV 没有抄下方案 A 已发表本体尺寸");
expect(geometryCsv.includes("solar_array,scheme_a,scheme-a,") && geometryCsv.includes("width_m,0.4,m,assumed"), "几何 CSV 没有抄下已发表帆板宽度");
expect(geometryCsv.includes("envelope,scheme_a,scheme-a,") && geometryCsv.includes("envelope_m.x,missing,missing,missing"), "几何 CSV 没有把未发表包络保持 missing");
expect(geometryCsv.includes("gltf_node,scheme_a,scheme-a,") && geometryCsv.includes(",body,name,body,"), "几何 CSV 没有抄下已发表 glTF 节点");
expect(geometryCsv.includes("honesty,只读摘要,") && geometryCsv.includes(GEOMETRY_EXPORT_AUTHORITY_NOTE) && geometryCsv.includes("SAT-REQ-007: not_satisfied") && geometryCsv.includes("Stage F: not_met"), "几何 CSV 没有诚实说明行");
expect(geometryCsv.includes(",parametric_scheme,simulated,unverified,not_satisfied,not_met"), "几何 CSV 没有诚实列");
expect(geometryCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === GEOMETRY_EXPORT_CSV_HEADER.length), "几何 CSV 有行列数与表头不一致");
expect(formatGeometryExportMarkdown(geometryPublished) === geometryMarkdown, "同一份几何 Markdown 两次格式化结果不一致");
expect(formatGeometryExportCsv(geometryPublished) === geometryCsv, "同一份几何 CSV 两次格式化结果不一致");

const emptyGeometryMarkdown = formatGeometryExportMarkdown(null);
const emptyGeometryCsv = formatGeometryExportCsv({});
expect(emptyGeometryMarkdown.includes(`- scheme_id: ${GEOMETRY_EXPORT_MISSING}`) && emptyGeometryMarkdown.includes(`| \`size_m.x\` | ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_EXPORT_MISSING} | ${GEOMETRY_EXPORT_MISSING} |`), "空几何 Markdown 没有把缺值保持 missing");
expect(emptyGeometryMarkdown.includes("| missing | missing | missing |") && emptyGeometryMarkdown.includes(GEOMETRY_EXPORT_HONESTY), "空几何 Markdown 没有保留本体面表头或诚实边界");
expect(emptyGeometryMarkdown.includes(GEOMETRY_EXPORT_AUTHORITY_NOTE) && emptyGeometryMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyGeometryMarkdown.includes("Stage F: not_met"), "空几何 Markdown 丢掉了预览说明或阶段边界");
expect(!emptyGeometryMarkdown.includes("0.2") && !emptyGeometryMarkdown.includes("wing_pos_y") && !emptyGeometryMarkdown.includes("scheme-a"), "空几何 Markdown 编造了未发表尺寸或方案标识");
expect(emptyGeometryCsv.startsWith(`${GEOMETRY_EXPORT_CSV_HEADER.join(",")}\n`) && emptyGeometryCsv.includes("honesty,只读摘要,"), "空几何 CSV 没有保留表头或诚实说明");
expect(emptyGeometryCsv.includes("scheme,scheme_a,missing,missing,missing,scheme,missing,scheme_id,missing"), "空几何 CSV 没有把未发表身份保持 missing");
expect(emptyGeometryCsv.includes("simulated") && emptyGeometryCsv.includes("unverified") && emptyGeometryCsv.includes("not_satisfied") && emptyGeometryCsv.includes("not_met"), "空几何 CSV 丢掉了诚实列");
expect(emptyGeometryCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === GEOMETRY_EXPORT_CSV_HEADER.length), "空几何 CSV 行列数与表头不一致");

const missingGeometry = {
  scheme_a: {
    scheme: { id: "scheme-b", body: { size_m: { x: 0.2 } }, solar_arrays: [{ name: "wing_pos_y", width_m: 0.4 }] },
    id: "scheme-b",
  },
};
const missingGeometryMarkdown = formatGeometryExportMarkdown(missingGeometry);
const missingGeometryCsv = formatGeometryExportCsv(missingGeometry);
expect(missingGeometryMarkdown.includes("- 冻结身份: missing") && missingGeometryMarkdown.includes("| `size_m.y` | missing | missing | missing |") && missingGeometryMarkdown.includes("| `size_m.x` | 0.2 | missing | missing |"), "缺值几何 Markdown 没有保持 missing 或抄下已发表本体 x");
expect(missingGeometryMarkdown.includes("| wing_pos_y | 0.4 | missing | missing | missing | missing | missing | missing |"), "缺值帆板没有把未发表字段保持 missing");
expect(missingGeometryMarkdown.includes("| `envelope_m.x` | missing | missing | missing |") && missingGeometryMarkdown.includes("| missing | missing |"), "缺值几何 Markdown 没有把未发表包络或 glTF 节点保持 missing");
expect(missingGeometryCsv.includes("size_m.x,0.2,missing,missing") && missingGeometryCsv.includes("width_m,0.4,missing,missing"), "缺值几何 CSV 没有保持 missing 或抄下已发表宽度");
expect(!missingGeometryMarkdown.includes("0.055") && !missingGeometryCsv.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "缺值几何导出编造了未发表中心或冻结身份");

const launchScheme = JSON.parse(readFileSync(join(workbench, "..", "configs", "schemes", "scheme-launch-match.json"), "utf8")) as {
  launch: { envelope_m: { x: number; y: number; z: number; unit: string; source: string } };
};
const envelopeMarkdown = formatGeometryExportMarkdown({
  scheme_a: { scheme: launchScheme, id: "scheme-launch-match" },
});
expect(envelopeMarkdown.includes(`| \`envelope_m.x\` | ${JSON.stringify(launchScheme.launch.envelope_m.x)} | ${launchScheme.launch.envelope_m.unit} | ${launchScheme.launch.envelope_m.source} |`), "已发表包络没有按原文抄下");
expect(!envelopeMarkdown.includes("| `envelope_m.x` | 0.2 |"), "包络被本体尺寸替换了");

const pipeGeometryMarkdown = formatGeometryExportMarkdown({
  scheme_a: {
    scheme: { body: { faces: [{ name: "+X|面", thermal_role: "exposed|role" }] }, solar_arrays: [{ name: "wing|pos" }] },
    gltf: { nodes: [{ name: "body|node" }], meshes: [{ name: "mesh|a", primitives: [{ extras: { role: "body|role", area_m2: 0.1 } }] }] },
  },
});
expect(pipeGeometryMarkdown.includes("+X\\|面") && pipeGeometryMarkdown.includes("wing\\|pos") && pipeGeometryMarkdown.includes("body\\|node") && pipeGeometryMarkdown.includes("mesh\\|a"), "几何 Markdown 没有转义管道符");
expect(!pipeGeometryMarkdown.includes("| +X|面 |") && !pipeGeometryMarkdown.includes("| wing|pos |"), "几何 Markdown 管道符把表格列拆开了");

const escapedGeometryCsv = formatGeometryExportCsv({
  scheme_a: {
    scheme: { solar_arrays: [{ name: "wing,pos", width_m: 0.4 }] },
    gltf: { nodes: [{ name: "body\"node\n第二行" }] },
    id: "scheme,a",
  },
});
expect(escapedGeometryCsv.includes("\"scheme,a\"") && escapedGeometryCsv.includes("\"wing,pos\""), "几何 CSV 没有按 RFC 4180 转义逗号");
expect(escapedGeometryCsv.includes("\"body\"\"node\n第二行\""), "几何 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedGeometryCsv.includes("honesty,只读摘要,"), "几何 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedGeometryCsv.split("\n")[0] ?? "").length === GEOMETRY_EXPORT_CSV_HEADER.length, "几何 CSV 转义表头列数不对");

}
