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

export function runCheckUnitProvenanceLaunch(ctx: CheckUnitContext): void {
ctx.provenanceSchemeA = JSON.parse(readFileSync(join(fixtures, "scheme-a.json"), "utf8")) as unknown;
ctx.provenanceSchemeB = JSON.parse(readFileSync(join(fixtures, "scheme-b.json"), "utf8")) as unknown;
const provenanceItems = buildProvenance({
  compare: ctx.compare,
  scheme_a: ctx.provenanceSchemeA,
  scheme_b: ctx.provenanceSchemeB,
} as ScreenFixture);
const provenancePublished = {
  items: provenanceItems,
  scheme_a: {
    id: ctx.compare.schemeA.id,
    frozen_identity: ctx.compare.schemeA.frozenIdentity,
    source_sha256: ctx.compare.schemeA.sourceSha256,
  },
  scheme_b: {
    id: ctx.compare.schemeB.id,
    frozen_identity: ctx.compare.schemeB.frozenIdentity,
    source_sha256: ctx.compare.schemeB.sourceSha256,
  },
  output_marking: ctx.compare.outputMarking,
  scientific_status: ctx.compare.scientificStatus,
};
expect(provenanceItems.length === PROVENANCE_EXPORT_ITEM_COUNT && PROVENANCE_EXPORT_ITEM_COUNT === 30, "已发表来源账本不是 30 项");
expect(provenanceExportMarkdownFilename() === PROVENANCE_EXPORT_MARKDOWN_FILENAME && PROVENANCE_EXPORT_MARKDOWN_FILENAME === "indigit-sat-provenance.md", "来源 Markdown 下载文件名不是 indigit-sat-provenance.md");
expect(provenanceExportCsvFilename() === PROVENANCE_EXPORT_CSV_FILENAME && PROVENANCE_EXPORT_CSV_FILENAME === "indigit-sat-provenance.csv", "来源 CSV 下载文件名不是 indigit-sat-provenance.csv");
const provenanceMarkdown = formatProvenanceExportMarkdown(provenancePublished);
const provenanceCsv = formatProvenanceExportCsv(provenancePublished);
expect(provenanceMarkdown.startsWith("# 来源账本只读摘要\n"), "来源 Markdown 标题不对");
expect(provenanceMarkdown.includes("- scheme_id: scheme-a") && provenanceMarkdown.includes("- scheme_id: scheme-b"), "来源 Markdown 没有抄下已发表方案标识");
expect(provenanceMarkdown.includes(ctx.compare.schemeA.frozenIdentity) && provenanceMarkdown.includes(ctx.compare.schemeB.frozenIdentity), "来源 Markdown 没有抄下已发表冻结身份");
expect(provenanceMarkdown.includes("| 1 | 轨道高度 | scheme-a |") && provenanceMarkdown.includes("升交点地方时 LTAN") && provenanceMarkdown.includes("蓄电池能量容量"), "来源 Markdown 没有抄下已发表来源条目");
expect(provenanceMarkdown.includes("| missing |") || provenanceMarkdown.includes(" | missing | "), "来源 Markdown 没有把不确定度缺值保持 missing");
expect(provenanceItems.every((item) => item.uncertainty === "缺失") && provenanceMarkdown.includes("missing") && !provenanceMarkdown.includes("| 缺失 |"), "来源 Markdown 没有把已发表缺失改写成 missing");
expect(provenanceMarkdown.includes("`simulated`") && provenanceMarkdown.includes("`unverified`") && provenanceMarkdown.includes("SAT-REQ-007: not_satisfied") && provenanceMarkdown.includes("Stage F: not_met"), "来源 Markdown 丢掉了诚实边界");
expect(provenanceMarkdown.includes(PROVENANCE_EXPORT_SCOPE_NOTE) && provenanceMarkdown.includes(PROVENANCE_EXPORT_HONESTY) && provenanceMarkdown.includes("不构成科学验收或实测认证"), "来源 Markdown 丢掉了离线夹具说明");
expect(!provenanceMarkdown.includes("measured") && !provenanceMarkdown.includes("已验证"), "来源 Markdown 写成了测量或已验证");
expect(!/\d{4}-\d{2}-\d{2}/.test(provenanceMarkdown) && !provenanceMarkdown.includes("/agent") && !provenanceMarkdown.includes("workbench/public"), "来源 Markdown 写入了时间戳或绝对路径");
expect(provenanceCsv.startsWith(`${PROVENANCE_EXPORT_CSV_HEADER.join(",")}\n`), "来源 CSV 表头不对");
expect(provenanceCsv.includes("scheme,missing,方案 A,scheme-a,") && provenanceCsv.includes(ctx.compare.schemeA.frozenIdentity), "来源 CSV 没有抄下方案 A 冻结身份");
expect(provenanceCsv.includes("item,1,轨道高度,scheme-a,") && provenanceCsv.includes("item,30,"), "来源 CSV 没有按 30 项抄下来源条目");
expect(provenanceCsv.includes(",missing,") && provenanceCsv.includes("honesty,只读摘要,"), "来源 CSV 没有把缺值保持 missing 或没有诚实说明行");
expect(provenanceCsv.includes(PROVENANCE_EXPORT_SCOPE_NOTE) && provenanceCsv.includes("SAT-REQ-007: not_satisfied") && provenanceCsv.includes("Stage F: not_met"), "来源 CSV 没有诚实说明行");
expect(provenanceCsv.includes(",simulated,unverified,not_satisfied,not_met"), "来源 CSV 没有诚实列");
expect(provenanceCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === PROVENANCE_EXPORT_CSV_HEADER.length), "来源 CSV 有行列数与表头不一致");
expect(formatProvenanceExportMarkdown(provenancePublished) === provenanceMarkdown, "同一份来源 Markdown 两次格式化结果不一致");
expect(formatProvenanceExportCsv(provenancePublished) === provenanceCsv, "同一份来源 CSV 两次格式化结果不一致");

const emptyProvenanceMarkdown = formatProvenanceExportMarkdown(null);
const emptyProvenanceCsv = formatProvenanceExportCsv({});
expect(emptyProvenanceMarkdown.includes(`- scheme_id: ${PROVENANCE_EXPORT_MISSING}`) && emptyProvenanceMarkdown.includes(`| ${PROVENANCE_EXPORT_MISSING} | ${PROVENANCE_EXPORT_MISSING} |`), "空来源 Markdown 没有把缺值保持 missing");
expect(emptyProvenanceMarkdown.includes(PROVENANCE_EXPORT_HONESTY) && emptyProvenanceMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyProvenanceMarkdown.includes("Stage F: not_met"), "空来源 Markdown 丢掉了诚实边界");
expect(!emptyProvenanceMarkdown.includes("scheme-a") && !emptyProvenanceMarkdown.includes("54000") && !emptyProvenanceMarkdown.includes(ctx.compare.schemeA.frozenIdentity), "空来源 Markdown 编造了未发表方案标识或冻结身份");
expect(emptyProvenanceCsv.startsWith(`${PROVENANCE_EXPORT_CSV_HEADER.join(",")}\n`) && emptyProvenanceCsv.includes("honesty,只读摘要,"), "空来源 CSV 没有保留表头或诚实说明");
expect(emptyProvenanceCsv.includes("scheme,missing,方案 A,missing,missing"), "空来源 CSV 没有把未发表身份保持 missing");
expect(emptyProvenanceCsv.includes("simulated") && emptyProvenanceCsv.includes("unverified") && emptyProvenanceCsv.includes("not_satisfied") && emptyProvenanceCsv.includes("not_met"), "空来源 CSV 丢掉了诚实列");
expect(emptyProvenanceCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === PROVENANCE_EXPORT_CSV_HEADER.length), "空来源 CSV 行列数与表头不一致");

const missingProvenance = {
  items: [{ label: "轨道高度", scheme: "scheme-b", valueText: "缺失", unit: "缺失", source: "assumed", uncertainty: "缺失" }],
  scheme_a: { id: "scheme-b" },
};
const missingProvenanceMarkdown = formatProvenanceExportMarkdown(missingProvenance);
const missingProvenanceCsv = formatProvenanceExportCsv(missingProvenance);
expect(missingProvenanceMarkdown.includes("- 冻结身份: missing") && missingProvenanceMarkdown.includes("| 1 | 轨道高度 | scheme-b | missing | missing | assumed |"), "缺值来源 Markdown 没有保持 missing 或抄下已发表来源");
expect(missingProvenanceCsv.includes("item,1,轨道高度,scheme-b,missing,missing,assumed"), "缺值来源 CSV 没有保持 missing 或抄下已发表来源");
expect(!missingProvenanceMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && !missingProvenanceCsv.includes("500000"), "缺值来源导出编造了未发表冻结身份或高度");

const pipeProvenanceMarkdown = formatProvenanceExportMarkdown({
  items: [{ label: "高度|项", valueText: "500|km", frame: "球|地球" }],
});
expect(pipeProvenanceMarkdown.includes("高度\\|项") && pipeProvenanceMarkdown.includes("500\\|km") && pipeProvenanceMarkdown.includes("球\\|地球"), "来源 Markdown 没有转义管道符");
expect(!pipeProvenanceMarkdown.includes("| 高度|项 |") && !pipeProvenanceMarkdown.includes("| 500|km |"), "来源 Markdown 管道符把表格列拆开了");

const escapedProvenanceCsv = formatProvenanceExportCsv({
  items: [{ label: "高度,项", valueText: "500\"km\n第二行", origin: "configs/schemes/scheme,a.json" }],
  scheme_a: { id: "scheme,a" },
});
expect(escapedProvenanceCsv.includes("\"scheme,a\"") && escapedProvenanceCsv.includes("\"高度,项\""), "来源 CSV 没有按 RFC 4180 转义逗号");
expect(escapedProvenanceCsv.includes("\"500\"\"km\n第二行\""), "来源 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedProvenanceCsv.includes("honesty,只读摘要,"), "来源 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedProvenanceCsv.split("\n")[0] ?? "").length === PROVENANCE_EXPORT_CSV_HEADER.length, "来源 CSV 转义表头列数不对");

const launchPublished = readFileSync(join(fixtures, "launch-constraint.txt"), "utf8");
expect(launchExportMarkdownFilename() === LAUNCH_EXPORT_MARKDOWN_FILENAME && LAUNCH_EXPORT_MARKDOWN_FILENAME === "indigit-sat-launch-constraint.md", "发射约束 Markdown 下载文件名不是 indigit-sat-launch-constraint.md");
expect(launchExportCsvFilename() === LAUNCH_EXPORT_CSV_FILENAME && LAUNCH_EXPORT_CSV_FILENAME === "indigit-sat-launch-constraint.csv", "发射约束 CSV 下载文件名不是 indigit-sat-launch-constraint.csv");
const launchMarkdown = formatLaunchExportMarkdown(launchPublished);
const launchCsv = formatLaunchExportCsv(launchPublished);
expect(launchMarkdown.startsWith("# 发射约束只读摘要\n"), "发射约束 Markdown 标题不对");
expect(launchMarkdown.includes("## scheme-launch-match") && launchMarkdown.includes("## scheme-launch-mismatch"), "发射约束 Markdown 没有抄下已发表方案标识");
expect(launchMarkdown.includes("sha256:cacfcff9213c214ff4b42531b34858a13be06e1fd4c22438d69aaefcbb8f0958") && launchMarkdown.includes("sha256:1256e16d4d707d8f010e9b29cea0011b76fefbe86fe19450934fc20e0ab395e4"), "发射约束 Markdown 没有抄下已发表冻结身份");
expect(launchMarkdown.includes("| `mass_kg` | 8.000000 | kg | assumed |") && launchMarkdown.includes("| `envelope_x_m` | 0.300000 | m | assumed |") && launchMarkdown.includes("| `envelope_z_m` | 0.400000 | m | assumed |"), "发射约束 Markdown 没有抄下已发表质量或包络");
expect(launchMarkdown.includes("| `injection_consistency` | consistent |") && launchMarkdown.includes("| `injection_consistency` | inconsistent |") && launchMarkdown.includes("| `disagreement` | altitude_m,ltan |"), "发射约束 Markdown 没有抄下已发表一致性结论");
expect(launchMarkdown.includes("| `energy_ledger` | not_entered |") && launchMarkdown.includes("| `authorized_factors` | not_added |") && launchMarkdown.includes("| `mass_properties` | missing |"), "发射约束 Markdown 没有保持能量账、授权因素或质量属性原文");
expect(launchMarkdown.includes("`simulated`") && launchMarkdown.includes("`unverified`") && launchMarkdown.includes("SAT-REQ-007: not_satisfied") && launchMarkdown.includes("Stage F: not_met"), "发射约束 Markdown 丢掉了诚实边界");
expect(launchMarkdown.includes(LAUNCH_EXPORT_SCOPE_NOTE) && launchMarkdown.includes(LAUNCH_EXPORT_HONESTY) && launchMarkdown.includes("不进入能量账") && launchMarkdown.includes("不是授权单因素") && launchMarkdown.includes("不是火箭飞行") && launchMarkdown.includes("不是运载选型"), "发射约束 Markdown 丢掉了质量/包络范围说明");
expect(!launchMarkdown.includes("measured") && !launchMarkdown.includes("已验证"), "发射约束 Markdown 写成了测量或已验证");
expect(!/\d{4}-\d{2}-\d{2}/.test(launchMarkdown) && !launchMarkdown.includes("/agent") && !launchMarkdown.includes("workbench/public"), "发射约束 Markdown 写入了时间戳或绝对路径");
expect(launchCsv.startsWith(`${LAUNCH_EXPORT_CSV_HEADER.join(",")}\n`), "发射约束 CSV 表头不对");
expect(launchCsv.includes("scheme,scheme-launch-match,sha256:cacfcff9213c214ff4b42531b34858a13be06e1fd4c22438d69aaefcbb8f0958,") && launchCsv.includes("scheme,scheme-launch-mismatch,sha256:1256e16d4d707d8f010e9b29cea0011b76fefbe86fe19450934fc20e0ab395e4,"), "发射约束 CSV 没有抄下方案标识或冻结身份");
expect(launchCsv.includes(",8.000000,kg,assumed,0.300000,0.200000,0.400000,m,assumed,") && launchCsv.includes("\"altitude_m,ltan\""), "发射约束 CSV 没有抄下质量包络，或没有按 RFC 4180 转义 disagreement");
expect(launchCsv.includes(",not_entered,not_added,missing,") && launchCsv.includes("honesty,只读摘要,"), "发射约束 CSV 没有保持能量账原文或诚实说明行");
expect(launchCsv.includes(LAUNCH_EXPORT_SCOPE_NOTE) && launchCsv.includes("SAT-REQ-007: not_satisfied") && launchCsv.includes("Stage F: not_met"), "发射约束 CSV 没有诚实说明行");
expect(launchCsv.includes(",simulated,unverified,not_satisfied,not_met"), "发射约束 CSV 没有诚实列");
expect(launchCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === LAUNCH_EXPORT_CSV_HEADER.length), "发射约束 CSV 有行列数与表头不一致");
expect(formatLaunchExportMarkdown(launchPublished) === launchMarkdown, "同一份发射约束 Markdown 两次格式化结果不一致");
expect(formatLaunchExportCsv(launchPublished) === launchCsv, "同一份发射约束 CSV 两次格式化结果不一致");
expect(formatLaunchExportMarkdown({ text: launchPublished }) === launchMarkdown, "发射约束 Markdown 没有从已发表原文转写");

const emptyLaunchMarkdown = formatLaunchExportMarkdown(null);
const emptyLaunchCsv = formatLaunchExportCsv({});
expect(emptyLaunchMarkdown.includes(`## ${LAUNCH_EXPORT_MISSING}`) && emptyLaunchMarkdown.includes(`- scheme_id: ${LAUNCH_EXPORT_MISSING}`) && emptyLaunchMarkdown.includes(`| \`mass_kg\` | ${LAUNCH_EXPORT_MISSING} |`), "空发射约束 Markdown 没有把缺值保持 missing");
expect(emptyLaunchMarkdown.includes(LAUNCH_EXPORT_HONESTY) && emptyLaunchMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyLaunchMarkdown.includes("Stage F: not_met"), "空发射约束 Markdown 丢掉了诚实边界");
expect(!emptyLaunchMarkdown.includes("scheme-launch-match") && !emptyLaunchMarkdown.includes("8.000000") && !emptyLaunchMarkdown.includes("sha256:cacfcff9213c214ff4b42531b34858a13be06e1fd4c22438d69aaefcbb8f0958"), "空发射约束 Markdown 编造了未发表方案标识、质量或冻结身份");
expect(emptyLaunchCsv.startsWith(`${LAUNCH_EXPORT_CSV_HEADER.join(",")}\n`) && emptyLaunchCsv.includes("honesty,只读摘要,"), "空发射约束 CSV 没有保留表头或诚实说明");
expect(emptyLaunchCsv.includes(`scheme,${LAUNCH_EXPORT_MISSING},${LAUNCH_EXPORT_MISSING},${LAUNCH_EXPORT_MISSING},`), "空发射约束 CSV 没有把未发表身份保持 missing");
expect(emptyLaunchCsv.includes("simulated") && emptyLaunchCsv.includes("unverified") && emptyLaunchCsv.includes("not_satisfied") && emptyLaunchCsv.includes("not_met"), "空发射约束 CSV 丢掉了诚实列");
expect(emptyLaunchCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === LAUNCH_EXPORT_CSV_HEADER.length), "空发射约束 CSV 行列数与表头不一致");

const missingLaunch = {
  reports: [{ scheme_id: "scheme-launch-gap", mass_kg: "缺失", mass_source: "assumed", injection_consistency: "consistent" }],
};
const missingLaunchMarkdown = formatLaunchExportMarkdown(missingLaunch);
const missingLaunchCsv = formatLaunchExportCsv(missingLaunch);
expect(missingLaunchMarkdown.includes("- scheme_id: scheme-launch-gap") && missingLaunchMarkdown.includes("- 冻结身份: missing") && missingLaunchMarkdown.includes("| `mass_kg` | missing | missing | assumed |") && missingLaunchMarkdown.includes("| `injection_consistency` | consistent |"), "缺值发射约束 Markdown 没有保持 missing 或抄下已发表来源");
expect(missingLaunchCsv.includes("scheme,scheme-launch-gap,missing,missing,missing,missing,assumed,"), "缺值发射约束 CSV 没有保持 missing 或抄下已发表来源");
expect(!missingLaunchMarkdown.includes("8.000000") && !missingLaunchCsv.includes("0.300000") && !missingLaunchMarkdown.includes("sha256:cacfcff9213c214ff4b42531b34858a13be06e1fd4c22438d69aaefcbb8f0958"), "缺值发射约束导出编造了未发表质量、包络或冻结身份");

const pipeLaunchMarkdown = formatLaunchExportMarkdown({
  reports: [{ scheme_id: "scheme|gap", mass_kg: "8|kg", disagreement: "altitude|ltan" }],
});
expect(pipeLaunchMarkdown.includes("scheme\\|gap") && pipeLaunchMarkdown.includes("8\\|kg") && pipeLaunchMarkdown.includes("altitude\\|ltan"), "发射约束 Markdown 没有转义管道符");
expect(!pipeLaunchMarkdown.includes("| `mass_kg` | 8|kg |"), "发射约束 Markdown 管道符把表格列拆开了");

const escapedLaunchCsv = formatLaunchExportCsv({
  reports: [{ scheme_id: "scheme,gap", mass_kg: "8\"kg\n第二行", disagreement: "altitude_m,ltan" }],
});
expect(escapedLaunchCsv.includes("\"scheme,gap\"") && escapedLaunchCsv.includes("\"altitude_m,ltan\""), "发射约束 CSV 没有按 RFC 4180 转义逗号");
expect(escapedLaunchCsv.includes("\"8\"\"kg\n第二行\""), "发射约束 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedLaunchCsv.includes("honesty,只读摘要,"), "发射约束 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedLaunchCsv.split("\n")[0] ?? "").length === LAUNCH_EXPORT_CSV_HEADER.length, "发射约束 CSV 转义表头列数不对");

const coveragePublished = readFileSync(join(fixtures, "coverage.txt"), "utf8");
const coverageParsed = coveragePublishedReport(coveragePublished);
expect(
  coverageParsed.same_target !== COVERAGE_PARSE_MISSING &&
    coverageParsed.schemes.length === 2 &&
    coverageParsed.schemes.some((scheme) => scheme.scheme_id === "scheme-a"),
  "coverage-export-parse 没有从已发表原文抄下区域或方案字段",
);
const emptyCoverageParsed = coveragePublishedReport(null);
const brokenCoverageParsed = coveragePublishedReport("not a coverage-report");
expect(
  emptyCoverageParsed.schemes.length === 0 &&
    emptyCoverageParsed.revisit_interval_s === COVERAGE_PARSE_MISSING &&
    brokenCoverageParsed.schemes.length === 0 &&
    brokenCoverageParsed.place_name === COVERAGE_PARSE_MISSING,
  "coverage-export-parse 没有把空输入或非法原文收成 missing",
);
const missingCoverageParsed = coveragePublishedReport({
  place_name: "缺失",
  schemes: [{ scheme_id: "scheme-gap", coverage: "缺失" }],
});
expect(
  missingCoverageParsed.place_name === COVERAGE_PARSE_MISSING &&
    missingCoverageParsed.schemes[0]?.scheme_id === "scheme-gap" &&
    missingCoverageParsed.schemes[0]?.coverage === COVERAGE_PARSE_MISSING,
  "coverage-export-parse 没有把「缺失」收成 missing 或保留已发表标识",
);
expect(coverageExportMarkdownFilename() === COVERAGE_EXPORT_MARKDOWN_FILENAME && COVERAGE_EXPORT_MARKDOWN_FILENAME === "indigit-sat-coverage.md", "覆盖与重访 Markdown 下载文件名不是 indigit-sat-coverage.md");
expect(coverageExportCsvFilename() === COVERAGE_EXPORT_CSV_FILENAME && COVERAGE_EXPORT_CSV_FILENAME === "indigit-sat-coverage.csv", "覆盖与重访 CSV 下载文件名不是 indigit-sat-coverage.csv");
const coverageMarkdown = formatCoverageExportMarkdown(coveragePublished);
const coverageCsv = formatCoverageExportCsv(coveragePublished);
expect(coverageMarkdown.startsWith("# 覆盖与重访只读摘要\n"), "覆盖与重访 Markdown 标题不对");
expect(coverageMarkdown.includes("## scheme-a") && coverageMarkdown.includes("## scheme-b"), "覆盖与重访 Markdown 没有抄下已发表方案标识");
expect(coverageMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && coverageMarkdown.includes("sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"), "覆盖与重访 Markdown 没有抄下已发表冻结身份");
expect(coverageMarkdown.includes("| `revisit_interval_s` | missing | s | missing |") && coverageMarkdown.includes("| `place_name` | missing |") && coverageMarkdown.includes("| `epoch` | missing |"), "覆盖与重访 Markdown 没有把未发表重访间隔、地名或历元保持 missing");
expect(coverageMarkdown.includes("| `sun_elevation_rad` | -0.090086 | rad | simulated |") && coverageMarkdown.includes("| `sun_elevation_rad` | -0.279079 | rad | simulated |"), "覆盖与重访 Markdown 没有抄下已发表目标太阳高度");
expect(coverageMarkdown.includes("| `coverage` | covered |") && coverageMarkdown.includes("| `lighting_verdict` | target_eclipse |") && coverageMarkdown.includes("| `geometry_reachable` | true |"), "覆盖与重访 Markdown 没有抄下已发表几何可达或光照结论");
expect(coverageMarkdown.includes("`simulated`") && coverageMarkdown.includes("`unverified`") && coverageMarkdown.includes("SAT-REQ-007: not_satisfied") && coverageMarkdown.includes("Stage F: not_met"), "覆盖与重访 Markdown 丢掉了诚实边界");
expect(coverageMarkdown.includes(COVERAGE_EXPORT_SCOPE_NOTE) && coverageMarkdown.includes(COVERAGE_EXPORT_HONESTY) && coverageMarkdown.includes("高度和 LTAN 仍是方案输入") && coverageMarkdown.includes("覆盖不进入能量账") && coverageMarkdown.includes("不是授权因素") && coverageMarkdown.includes("不是星座运行台") && coverageMarkdown.includes("不是星历预报") && coverageMarkdown.includes("不是星间链路"), "覆盖与重访 Markdown 丢掉了范围说明");
expect(!coverageMarkdown.includes("measured") && !coverageMarkdown.includes("已验证"), "覆盖与重访 Markdown 写成了测量或已验证");
expect(coverageMarkdown.includes("不从轨道周期或 TLE 推算") && !coverageMarkdown.includes("period_s"), "覆盖与重访 Markdown 从轨道周期或 TLE 推算了重访");
expect(!/\d{4}-\d{2}-\d{2}/.test(coverageMarkdown) && !coverageMarkdown.includes("/agent") && !coverageMarkdown.includes("workbench/public"), "覆盖与重访 Markdown 写入了时间戳或绝对路径");
expect(coverageCsv.startsWith(`${COVERAGE_EXPORT_CSV_HEADER.join(",")}\n`), "覆盖与重访 CSV 表头不对");
expect(coverageCsv.includes("scheme,scheme-a,imaging-access-a,sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92,") && coverageCsv.includes("scheme,scheme-b,imaging-access-b,sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f,"), "覆盖与重访 CSV 没有抄下方案标识或冻结身份");
expect(coverageCsv.includes(",missing,s,missing,") && coverageCsv.includes("-0.090086,rad,simulated,covered,assumed,") && coverageCsv.includes("-0.279079,rad,simulated,covered,assumed,"), "覆盖与重访 CSV 没有保持重访 missing 或抄下太阳高度");
expect(coverageCsv.includes("region,missing,missing,missing,missing,true,missing,missing,1.850000,rad,assumed,0.055000,rad,assumed,2,2,missing,s,missing,"), "覆盖与重访 CSV 没有抄下已发表区域角或覆盖份数");
expect(coverageCsv.includes("honesty,只读摘要,"), "覆盖与重访 CSV 没有诚实说明行");
expect(coverageCsv.includes(COVERAGE_EXPORT_SCOPE_NOTE) && coverageCsv.includes("SAT-REQ-007: not_satisfied") && coverageCsv.includes("Stage F: not_met"), "覆盖与重访 CSV 没有诚实说明行");
expect(coverageCsv.includes(",simulated,unverified,not_satisfied,not_met"), "覆盖与重访 CSV 没有诚实列");
expect(coverageCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === COVERAGE_EXPORT_CSV_HEADER.length), "覆盖与重访 CSV 有行列数与表头不一致");
expect(formatCoverageExportMarkdown(coveragePublished) === coverageMarkdown, "同一份覆盖与重访 Markdown 两次格式化结果不一致");
expect(formatCoverageExportCsv(coveragePublished) === coverageCsv, "同一份覆盖与重访 CSV 两次格式化结果不一致");
expect(formatCoverageExportMarkdown({ text: coveragePublished }) === coverageMarkdown, "覆盖与重访 Markdown 没有从已发表原文转写");

const emptyCoverageMarkdown = formatCoverageExportMarkdown(null);
const emptyCoverageCsv = formatCoverageExportCsv({});
expect(emptyCoverageMarkdown.includes(`## ${COVERAGE_EXPORT_MISSING}`) && emptyCoverageMarkdown.includes(`- scheme_id: ${COVERAGE_EXPORT_MISSING}`) && emptyCoverageMarkdown.includes(`| \`revisit_interval_s\` | ${COVERAGE_EXPORT_MISSING} |`), "空覆盖与重访 Markdown 没有把缺值保持 missing");
expect(emptyCoverageMarkdown.includes(COVERAGE_EXPORT_HONESTY) && emptyCoverageMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyCoverageMarkdown.includes("Stage F: not_met"), "空覆盖与重访 Markdown 丢掉了诚实边界");
expect(!emptyCoverageMarkdown.includes("scheme-a") && !emptyCoverageMarkdown.includes("-0.090086") && !emptyCoverageMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "空覆盖与重访 Markdown 编造了未发表方案标识、太阳高度或冻结身份");
expect(emptyCoverageCsv.startsWith(`${COVERAGE_EXPORT_CSV_HEADER.join(",")}\n`) && emptyCoverageCsv.includes("honesty,只读摘要,"), "空覆盖与重访 CSV 没有保留表头或诚实说明");
expect(emptyCoverageCsv.includes(`scheme,${COVERAGE_EXPORT_MISSING},${COVERAGE_EXPORT_MISSING},${COVERAGE_EXPORT_MISSING},${COVERAGE_EXPORT_MISSING},`), "空覆盖与重访 CSV 没有把未发表身份保持 missing");
expect(emptyCoverageCsv.includes("simulated") && emptyCoverageCsv.includes("unverified") && emptyCoverageCsv.includes("not_satisfied") && emptyCoverageCsv.includes("not_met"), "空覆盖与重访 CSV 丢掉了诚实列");
expect(emptyCoverageCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === COVERAGE_EXPORT_CSV_HEADER.length), "空覆盖与重访 CSV 行列数与表头不一致");

const missingCoverage = {
  revisit_interval_s: "缺失",
  coverage_count: "2",
  schemes: [{ scheme_id: "scheme-gap", coverage: "covered", sun_elevation_rad: "缺失" }],
};
const missingCoverageMarkdown = formatCoverageExportMarkdown(missingCoverage);
const missingCoverageCsv = formatCoverageExportCsv(missingCoverage);
expect(missingCoverageMarkdown.includes("- scheme_id: scheme-gap") && missingCoverageMarkdown.includes("- 冻结身份: missing") && missingCoverageMarkdown.includes("| `revisit_interval_s` | missing | missing | missing |") && missingCoverageMarkdown.includes("| `coverage` | covered |") && missingCoverageMarkdown.includes("| `sun_elevation_rad` | missing | missing | missing |"), "缺值覆盖与重访 Markdown 没有保持 missing 或抄下已发表覆盖结论");
expect(missingCoverageCsv.includes("scheme,scheme-gap,missing,missing,missing,") && missingCoverageCsv.includes(",missing,missing,missing,missing,missing,missing,missing,missing,missing,missing,missing,covered,missing,"), "缺值覆盖与重访 CSV 没有保持 missing 或抄下已发表覆盖结论");
expect(!missingCoverageMarkdown.includes("-0.090086") && !missingCoverageCsv.includes("500000") && !missingCoverageMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "缺值覆盖与重访导出编造了未发表太阳高度、轨道高度或冻结身份");

const pipeCoverageMarkdown = formatCoverageExportMarkdown({
  schemes: [{ scheme_id: "scheme|gap", lighting_label: "几何可达|光照差", coverage: "covered|maybe" }],
});
expect(pipeCoverageMarkdown.includes("scheme\\|gap") && pipeCoverageMarkdown.includes("几何可达\\|光照差") && pipeCoverageMarkdown.includes("covered\\|maybe"), "覆盖与重访 Markdown 没有转义管道符");
expect(!pipeCoverageMarkdown.includes("| `coverage` | covered|maybe |"), "覆盖与重访 Markdown 管道符把表格列拆开了");

const escapedCoverageCsv = formatCoverageExportCsv({
  schemes: [{ scheme_id: "scheme,gap", lighting_label: "几何可达,\"光照差\"\n第二行", coverage: "covered" }],
});
expect(escapedCoverageCsv.includes("\"scheme,gap\""), "覆盖与重访 CSV 没有按 RFC 4180 转义逗号");
expect(escapedCoverageCsv.includes("\"几何可达,\"\"光照差\"\"\n第二行\""), "覆盖与重访 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedCoverageCsv.includes("honesty,只读摘要,"), "覆盖与重访 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedCoverageCsv.split("\n")[0] ?? "").length === COVERAGE_EXPORT_CSV_HEADER.length, "覆盖与重访 CSV 转义表头列数不对");

const islPublished = readFileSync(join(fixtures, "isl.txt"), "utf8");
const islParsed = islPublishedReport(islPublished);
expect(islParsed.craft.length === 2 && islParsed.links.length === 1, "星间视线解析器没有抄下已发表两颗星或一条链路");
expect(islParsed.craft[0]?.scheme_id === "scheme-a" && islParsed.links[0]?.range_m === "8903637.954640", "星间视线解析器没有按原文抄下 scheme-a 或链路距离");
const emptyIslParsed = islPublishedReport(null);
const brokenIslParsed = islPublishedReport("not an isl-report");
expect(
  emptyIslParsed.craft.length === 0 &&
    emptyIslParsed.links.length === 0 &&
    emptyIslParsed.place_name === ISL_PARSE_MISSING &&
    brokenIslParsed.craft.length === 0 &&
    brokenIslParsed.psi_rad === ISL_PARSE_MISSING,
  "星间视线解析器没有把空输入或非法原文收成 missing",
);
const missingIslParsed = islPublishedReport({
  place_name: "缺失",
  craft: [{ scheme_id: "scheme-gap", altitude_m: "缺失" }],
  links: [{ from_scheme_id: "scheme-gap", range_m: "缺失" }],
});
expect(
  missingIslParsed.place_name === ISL_PARSE_MISSING &&
    missingIslParsed.craft[0]?.scheme_id === "scheme-gap" &&
    missingIslParsed.craft[0]?.altitude_m === ISL_PARSE_MISSING &&
    missingIslParsed.links[0]?.range_m === ISL_PARSE_MISSING,
  "星间视线解析器没有把「缺失」收成 missing 或保留已发表标识",
);
expect(islExportMarkdownFilename() === ISL_EXPORT_MARKDOWN_FILENAME && ISL_EXPORT_MARKDOWN_FILENAME === "indigit-sat-isl.md", "星间视线 Markdown 下载文件名不是 indigit-sat-isl.md");
expect(islExportCsvFilename() === ISL_EXPORT_CSV_FILENAME && ISL_EXPORT_CSV_FILENAME === "indigit-sat-isl.csv", "星间视线 CSV 下载文件名不是 indigit-sat-isl.csv");
const islMarkdown = formatISLExportMarkdown(islPublished);
const islCsv = formatISLExportCsv(islPublished);
expect(islMarkdown.startsWith("# 星间视线只读摘要\n"), "星间视线 Markdown 标题不对");
expect(islMarkdown.includes("## scheme-a") && islMarkdown.includes("## scheme-b") && islMarkdown.includes("## scheme-a → scheme-b"), "星间视线 Markdown 没有抄下已发表方案标识或链路两端");
expect(islMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && islMarkdown.includes("sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"), "星间视线 Markdown 没有抄下已发表冻结身份");
expect(islMarkdown.includes("sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47") && islMarkdown.includes("sha256:4e5c0a7a09aa48d6632bb6b0e312519d7f2c2028baf05913d6f791354fe19d73"), "星间视线 Markdown 没有抄下已发表源 SHA-256");
expect(islMarkdown.includes("| `place_name` | missing |") && islMarkdown.includes("| `epoch` | missing |"), "星间视线 Markdown 没有把未发表地名或历元保持 missing");
expect(islMarkdown.includes("| `catalog` | not_ingested |") && islMarkdown.includes("| `next_pass` | not_predicted |") && islMarkdown.includes("| `sample` | orbit_noon |") && islMarkdown.includes("| `psi_rad` | 0.000000 | rad | assumed |"), "星间视线 Markdown 没有抄下已发表目录、预报、样本或 ψ 来源");
expect(islMarkdown.includes("| `altitude_m` | 500000.000000 | m | assumed |") && islMarkdown.includes("| `altitude_m` | 600000.000000 | m | assumed |") && islMarkdown.includes("| `ltan_h` | 6.000000 | h | assumed |") && islMarkdown.includes("| `ltan_h` | 10.500000 | h | assumed |"), "星间视线 Markdown 没有抄下已发表高度或 LTAN");
expect(islMarkdown.includes("| `semi_major_axis_m` | 6878137.000000 | m | simulated |") && islMarkdown.includes("| `inclination_rad` | 1.699982 | rad | simulated |") && islMarkdown.includes("| `semi_major_axis_m` | 6978137.000000 | m | simulated |") && islMarkdown.includes("| `inclination_rad` | 1.706716 | rad | simulated |"), "星间视线 Markdown 没有抄下已发表半长轴或倾角");
expect(islMarkdown.includes("| `range_m` | 8903637.954640 | m | simulated |") && islMarkdown.includes("| `earth_occulted` | true |") && islMarkdown.includes("| `geometric_los` | occulted |"), "星间视线 Markdown 没有抄下已发表距离、地球遮挡或几何视线");
expect(islMarkdown.includes("`simulated`") && islMarkdown.includes("`unverified`") && islMarkdown.includes("SAT-REQ-007: not_satisfied") && islMarkdown.includes("Stage F: not_met"), "星间视线 Markdown 丢掉了诚实边界");
expect(islMarkdown.includes(ISL_EXPORT_SCOPE_NOTE) && islMarkdown.includes(ISL_EXPORT_HONESTY) && islMarkdown.includes("高度和 LTAN 仍是方案输入") && islMarkdown.includes("视线不进入能量账") && islMarkdown.includes("不是授权因素") && islMarkdown.includes("不是星座运行台") && islMarkdown.includes("不是路由或调度") && islMarkdown.includes("浏览器不求解距离或地球遮挡"), "星间视线 Markdown 丢掉了范围说明");
expect(!islMarkdown.includes("measured") && !islMarkdown.includes("已验证"), "星间视线 Markdown 写成了测量或已验证");
expect(!/\d{4}-\d{2}-\d{2}/.test(islMarkdown) && !islMarkdown.includes("/agent") && !islMarkdown.includes("workbench/public"), "星间视线 Markdown 写入了时间戳或绝对路径");
expect(islCsv.startsWith(`${ISL_EXPORT_CSV_HEADER.join(",")}\n`), "星间视线 CSV 表头不对");
expect(islCsv.includes("spacecraft,scheme-a,sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92,sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47,") && islCsv.includes("spacecraft,scheme-b,sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f,sha256:4e5c0a7a09aa48d6632bb6b0e312519d7f2c2028baf05913d6f791354fe19d73,"), "星间视线 CSV 没有抄下方案标识、冻结身份或源 SHA-256");
expect(islCsv.includes("report,missing,missing,missing,missing,missing,missing,missing,orbit_noon,0.000000,rad,assumed,2,1,") && islCsv.includes(",not_ingested,not_predicted,"), "星间视线 CSV 没有抄下已发表样本、ψ 来源、目录或预报");
expect(islCsv.includes(",500000.000000,m,assumed,6.000000,h,ltan,assumed,6878137.000000,m,simulated,1.699982,rad,simulated,") && islCsv.includes(",600000.000000,m,assumed,10.500000,h,ltan,assumed,6978137.000000,m,simulated,1.706716,rad,simulated,"), "星间视线 CSV 没有抄下已发表高度、LTAN、半长轴或倾角");
expect(islCsv.includes("link,missing,missing,missing,scheme-a,scheme-b,") && islCsv.includes(",8903637.954640,m,simulated,true,occulted,simulated,"), "星间视线 CSV 没有抄下已发表链路两端、距离、地球遮挡或几何视线");
expect(islCsv.includes("honesty,只读摘要,"), "星间视线 CSV 没有诚实说明行");
expect(islCsv.includes(ISL_EXPORT_SCOPE_NOTE) && islCsv.includes("SAT-REQ-007: not_satisfied") && islCsv.includes("Stage F: not_met"), "星间视线 CSV 没有诚实说明行");
expect(islCsv.includes(",simulated,unverified,not_satisfied,not_met"), "星间视线 CSV 没有诚实列");
expect(islCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === ISL_EXPORT_CSV_HEADER.length), "星间视线 CSV 有行列数与表头不一致");
expect(formatISLExportMarkdown(islPublished) === islMarkdown, "同一份星间视线 Markdown 两次格式化结果不一致");
expect(formatISLExportCsv(islPublished) === islCsv, "同一份星间视线 CSV 两次格式化结果不一致");
expect(formatISLExportMarkdown({ text: islPublished }) === islMarkdown, "星间视线 Markdown 没有从已发表原文转写");

const emptyISLMarkdown = formatISLExportMarkdown(null);
const emptyISLCsv = formatISLExportCsv({});
expect(emptyISLMarkdown.includes(`## ${ISL_EXPORT_MISSING}`) && emptyISLMarkdown.includes(`- scheme_id: ${ISL_EXPORT_MISSING}`) && emptyISLMarkdown.includes(`| \`range_m\` | ${ISL_EXPORT_MISSING} |`) && emptyISLMarkdown.includes(`| \`place_name\` | ${ISL_EXPORT_MISSING} |`) && emptyISLMarkdown.includes(`| \`epoch\` | ${ISL_EXPORT_MISSING} |`), "空星间视线 Markdown 没有把缺值保持 missing");
expect(emptyISLMarkdown.includes(ISL_EXPORT_HONESTY) && emptyISLMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyISLMarkdown.includes("Stage F: not_met"), "空星间视线 Markdown 丢掉了诚实边界");
expect(!emptyISLMarkdown.includes("scheme-a") && !emptyISLMarkdown.includes("8903637.954640") && !emptyISLMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "空星间视线 Markdown 编造了未发表方案标识、距离或冻结身份");
expect(emptyISLCsv.startsWith(`${ISL_EXPORT_CSV_HEADER.join(",")}\n`) && emptyISLCsv.includes("honesty,只读摘要,"), "空星间视线 CSV 没有保留表头或诚实说明");
expect(emptyISLCsv.includes(`spacecraft,${ISL_EXPORT_MISSING},${ISL_EXPORT_MISSING},${ISL_EXPORT_MISSING},`) && emptyISLCsv.includes(`link,${ISL_EXPORT_MISSING},${ISL_EXPORT_MISSING},${ISL_EXPORT_MISSING},${ISL_EXPORT_MISSING},${ISL_EXPORT_MISSING},`), "空星间视线 CSV 没有把未发表身份保持 missing");
expect(emptyISLCsv.includes("simulated") && emptyISLCsv.includes("unverified") && emptyISLCsv.includes("not_satisfied") && emptyISLCsv.includes("not_met"), "空星间视线 CSV 丢掉了诚实列");
expect(emptyISLCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === ISL_EXPORT_CSV_HEADER.length), "空星间视线 CSV 行列数与表头不一致");

const missingISL = {
  place_name: "缺失",
  epoch: "缺失",
  catalog: "not_ingested",
  next_pass: "not_predicted",
  sample: "orbit_noon",
  psi_source: "assumed",
  craft: [{ scheme_id: "scheme-gap", altitude_m: "缺失", ltan_h: "6.000000" }],
  links: [{ from_scheme_id: "scheme-gap", to_scheme_id: "scheme-b", range_m: "缺失", earth_occulted: "true", geometric_los: "occulted" }],
};
const missingISLMarkdown = formatISLExportMarkdown(missingISL);
const missingISLCsv = formatISLExportCsv(missingISL);
expect(missingISLMarkdown.includes("- scheme_id: scheme-gap") && missingISLMarkdown.includes("- 冻结身份: missing") && missingISLMarkdown.includes("- 源 SHA-256: missing") && missingISLMarkdown.includes("| `altitude_m` | missing | missing | missing |") && missingISLMarkdown.includes("| `ltan_h` | 6.000000 | missing | missing |") && missingISLMarkdown.includes("| `place_name` | missing |") && missingISLMarkdown.includes("| `epoch` | missing |") && missingISLMarkdown.includes("| `range_m` | missing |"), "缺值星间视线 Markdown 没有保持 missing 或抄下已发表 LTAN");
expect(missingISLCsv.includes("spacecraft,scheme-gap,missing,missing,") && missingISLCsv.includes("link,missing,missing,missing,scheme-gap,scheme-b,") && missingISLCsv.includes(",missing,missing,missing,missing,missing,missing,missing,missing,missing,missing,missing,missing,missing,missing,true,occulted,missing,"), "缺值星间视线 CSV 没有保持 missing 或抄下已发表遮挡结论");
expect(!missingISLMarkdown.includes("500000") && !missingISLCsv.includes("8903637.954640") && !missingISLMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "缺值星间视线导出编造了未发表高度、距离或冻结身份");

const pipeISLMarkdown = formatISLExportMarkdown({
  craft: [{ scheme_id: "scheme|gap", altitude_m: "500|m" }],
  links: [{ from_scheme_id: "scheme|gap", to_scheme_id: "scheme-b", geometric_los: "occulted|maybe" }],
});
expect(pipeISLMarkdown.includes("scheme\\|gap") && pipeISLMarkdown.includes("500\\|m") && pipeISLMarkdown.includes("occulted\\|maybe"), "星间视线 Markdown 没有转义管道符");
expect(!pipeISLMarkdown.includes("| `geometric_los` | occulted|maybe |"), "星间视线 Markdown 管道符把表格列拆开了");

const escapedISLCsv = formatISLExportCsv({
  craft: [{ scheme_id: "scheme,gap", frozen_identity: "sha256:gap,\"id\"\n第二行" }],
  links: [{ from_scheme_id: "scheme,gap", to_scheme_id: "scheme-b", range_m: "1,2" }],
});
expect(escapedISLCsv.includes("\"scheme,gap\"") && escapedISLCsv.includes("\"1,2\""), "星间视线 CSV 没有按 RFC 4180 转义逗号");
expect(escapedISLCsv.includes("\"sha256:gap,\"\"id\"\"\n第二行\""), "星间视线 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedISLCsv.includes("honesty,只读摘要,"), "星间视线 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedISLCsv.split("\n")[0] ?? "").length === ISL_EXPORT_CSV_HEADER.length, "星间视线 CSV 转义表头列数不对");

const referenceEclipsePublished = readFileSync(join(fixtures, "reference-eclipse.txt"), "utf8");
expect(referenceEclipseExportMarkdownFilename() === REFERENCE_ECLIPSE_EXPORT_MARKDOWN_FILENAME && REFERENCE_ECLIPSE_EXPORT_MARKDOWN_FILENAME === "indigit-sat-reference-eclipse.md", "地影参考 Markdown 下载文件名不是 indigit-sat-reference-eclipse.md");
expect(referenceEclipseExportCsvFilename() === REFERENCE_ECLIPSE_EXPORT_CSV_FILENAME && REFERENCE_ECLIPSE_EXPORT_CSV_FILENAME === "indigit-sat-reference-eclipse.csv", "地影参考 CSV 下载文件名不是 indigit-sat-reference-eclipse.csv");
const referenceEclipseMarkdown = formatReferenceEclipseExportMarkdown(referenceEclipsePublished);
const referenceEclipseCsv = formatReferenceEclipseExportCsv(referenceEclipsePublished);
expect(referenceEclipseMarkdown.startsWith("# 地影参考只读摘要\n"), "地影参考 Markdown 标题不对");
expect(referenceEclipseMarkdown.includes("## scheme-a") && referenceEclipseMarkdown.includes("## scheme-b"), "地影参考 Markdown 没有抄下已发表方案标识");
expect(!referenceEclipseMarkdown.includes("scheme-6u") && !referenceEclipseCsv.includes("scheme-6u"), "地影参考摘要补造了未发表的 6U 记录");
expect(referenceEclipseMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && referenceEclipseMarkdown.includes("sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"), "地影参考 Markdown 没有抄下已发表冻结身份");
expect(referenceEclipseMarkdown.includes("sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47") && referenceEclipseMarkdown.includes("sha256:4e5c0a7a09aa48d6632bb6b0e312519d7f2c2028baf05913d6f791354fe19d73"), "地影参考 Markdown 没有抄下已发表源 SHA-256");
expect(referenceEclipseMarkdown.includes("sha256:5d80fcdb72c9518023d700be350b50e47d1b46728c1d341f3fc971653d13be64"), "地影参考 Markdown 没有抄下已发表参考夹具 SHA-256");
expect(referenceEclipseMarkdown.includes("| `published_eclipse_duration_s` | 0.000000 |") && referenceEclipseMarkdown.includes("| `reference_eclipse_duration_s` | 0.000000 |") && referenceEclipseMarkdown.includes("| `difference_reference_minus_published_s` | 0.000000 |") && referenceEclipseMarkdown.includes("| `reference_events` | 0 |"), "地影参考 Markdown 没有抄下方案 A 已发表时长、差值或事件数");
expect(referenceEclipseMarkdown.includes("| `published_eclipse_duration_s` | 2062.580341 |") && referenceEclipseMarkdown.includes("| `reference_eclipse_duration_s` | 2053.227009 |") && referenceEclipseMarkdown.includes("| `difference_reference_minus_published_s` | -9.353332 |") && referenceEclipseMarkdown.includes("| `reference_events` | 2 |"), "地影参考 Markdown 没有抄下方案 B 已发表时长、差值或事件数");
expect(referenceEclipseMarkdown.includes("| `setup_check_cylindrical_detector_s` | 0.000000 |") && referenceEclipseMarkdown.includes("| `setup_check_cylindrical_detector_s` | 2062.580341 |") && referenceEclipseMarkdown.includes("| `setup_check_role` | not_published |"), "地影参考 Markdown 没有抄下已发表 setup_check");
expect(referenceEclipseMarkdown.includes("| `role` |") === false && referenceEclipseMarkdown.includes("- 角色: reference_only") && referenceEclipseMarkdown.includes("- 权威: published_cylindrical_umbra") && referenceEclipseMarkdown.includes("| `replaces_published_output` | false |"), "地影参考 Markdown 没有抄下已发表角色、权威或写回标记");
expect(referenceEclipseMarkdown.includes("| `tool` | orekit |") && referenceEclipseMarkdown.includes("| `tool_version` | 13.1.10 |") && referenceEclipseMarkdown.includes("| `detector` | org.orekit.propagation.events.EclipseDetector |") && referenceEclipseMarkdown.includes("| `detector_mode` | withUmbra |") && referenceEclipseMarkdown.includes("| `reference_shadow` | conical_umbra |") && referenceEclipseMarkdown.includes("| `published_model` | cylindrical_umbra |"), "地影参考 Markdown 没有抄下已发表工具或影子模型");
expect(referenceEclipseMarkdown.includes("| `unchanged_quantities` | none |") && referenceEclipseMarkdown.includes("| `illumination_sunlit_fraction` | not_rewritten |") && referenceEclipseMarkdown.includes("| `orbit_altitude_m` | not_rewritten |") && referenceEclipseMarkdown.includes("| `bus_load_w` | not_rewritten |") && referenceEclipseMarkdown.includes("| `energy_ledger` | not_rewritten |") && referenceEclipseMarkdown.includes("| `temperature` | not_in_this_report |"), "地影参考 Markdown 没有保持 unchanged_quantities、not_rewritten 或温度缺席");
expect(!referenceEclipseMarkdown.includes("| `temperature` | 0 K |") && !referenceEclipseMarkdown.includes("temperature: 0") && !referenceEclipseCsv.includes(",0 K,"), "地影参考摘要把缺失温度写成了 0 K");
expect(referenceEclipseMarkdown.includes("`simulated`") && referenceEclipseMarkdown.includes("`unverified`") && referenceEclipseMarkdown.includes("SAT-REQ-007: not_satisfied") && referenceEclipseMarkdown.includes("Stage F: not_met"), "地影参考 Markdown 丢掉了诚实边界");
expect(referenceEclipseMarkdown.includes(REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE) && referenceEclipseMarkdown.includes(REFERENCE_ECLIPSE_EXPORT_HONESTY) && referenceEclipseMarkdown.includes("权威地影时长仍是已发表的圆柱本影") && referenceEclipseMarkdown.includes("参考圆锥本影单独标记") && referenceEclipseMarkdown.includes("不写回光照、地影或能量账") && referenceEclipseMarkdown.includes("这不是阶段 F") && referenceEclipseMarkdown.includes("也不是飞行预测") && referenceEclipseMarkdown.includes("浏览器不重算"), "地影参考 Markdown 丢掉了范围说明");
expect(!referenceEclipseMarkdown.includes("measured") && !referenceEclipseMarkdown.includes("已验证") && !referenceEclipseMarkdown.includes("SAT-REQ-007: satisfied") && !referenceEclipseMarkdown.includes("Stage F: met"), "地影参考 Markdown 写成了测量、已验证或阶段通过");
expect(!/\d{4}-\d{2}-\d{2}/.test(referenceEclipseMarkdown) && !referenceEclipseMarkdown.includes("/agent") && !referenceEclipseMarkdown.includes("workbench/public"), "地影参考 Markdown 写入了时间戳或绝对路径");
expect(referenceEclipseCsv.startsWith(`${REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.join(",")}\n`), "地影参考 CSV 表头不对");
expect(referenceEclipseCsv.includes("scheme,scheme-a,sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92,sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47,sha256:5d80fcdb72c9518023d700be350b50e47d1b46728c1d341f3fc971653d13be64,scheme-a,reference_only,published_cylindrical_umbra,false,orekit,13.1.10,") && referenceEclipseCsv.includes(",0.000000,0.000000,0.000000,0,0.000000,not_published,none,not_rewritten,not_rewritten,not_rewritten,not_rewritten,not_in_this_report,"), "地影参考 CSV 没有抄下方案 A 已发表身份、时长或温度缺席");
expect(referenceEclipseCsv.includes("scheme,scheme-b,sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f,sha256:4e5c0a7a09aa48d6632bb6b0e312519d7f2c2028baf05913d6f791354fe19d73,sha256:5d80fcdb72c9518023d700be350b50e47d1b46728c1d341f3fc971653d13be64,scheme-b,reference_only,published_cylindrical_umbra,false,orekit,13.1.10,") && referenceEclipseCsv.includes(",2062.580341,2053.227009,-9.353332,2,2062.580341,not_published,none,not_rewritten,not_rewritten,not_rewritten,not_rewritten,not_in_this_report,"), "地影参考 CSV 没有抄下方案 B 已发表身份、时长或温度缺席");
expect(referenceEclipseCsv.includes("honesty,只读摘要,"), "地影参考 CSV 没有诚实说明行");
expect(referenceEclipseCsv.includes(REFERENCE_ECLIPSE_EXPORT_SCOPE_NOTE) && referenceEclipseCsv.includes("SAT-REQ-007: not_satisfied") && referenceEclipseCsv.includes("Stage F: not_met"), "地影参考 CSV 没有诚实说明行");
expect(referenceEclipseCsv.includes(",simulated,unverified,not_satisfied,not_met"), "地影参考 CSV 没有诚实列");
expect(referenceEclipseCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.length), "地影参考 CSV 有行列数与表头不一致");
expect(formatReferenceEclipseExportMarkdown(referenceEclipsePublished) === referenceEclipseMarkdown, "同一份地影参考 Markdown 两次格式化结果不一致");
expect(formatReferenceEclipseExportCsv(referenceEclipsePublished) === referenceEclipseCsv, "同一份地影参考 CSV 两次格式化结果不一致");
expect(formatReferenceEclipseExportMarkdown({ text: referenceEclipsePublished }) === referenceEclipseMarkdown, "地影参考 Markdown 没有从已发表原文转写");

const emptyReferenceEclipseMarkdown = formatReferenceEclipseExportMarkdown(null);
const emptyReferenceEclipseCsv = formatReferenceEclipseExportCsv({});
expect(emptyReferenceEclipseMarkdown.includes(`## ${REFERENCE_ECLIPSE_EXPORT_MISSING}`) && emptyReferenceEclipseMarkdown.includes(`- scheme_id: ${REFERENCE_ECLIPSE_EXPORT_MISSING}`) && emptyReferenceEclipseMarkdown.includes(`| \`published_eclipse_duration_s\` | ${REFERENCE_ECLIPSE_EXPORT_MISSING} |`) && emptyReferenceEclipseMarkdown.includes(`| \`temperature\` | ${REFERENCE_ECLIPSE_EXPORT_MISSING} |`), "空地影参考 Markdown 没有把缺值保持 missing");
expect(emptyReferenceEclipseMarkdown.includes(REFERENCE_ECLIPSE_EXPORT_HONESTY) && emptyReferenceEclipseMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyReferenceEclipseMarkdown.includes("Stage F: not_met"), "空地影参考 Markdown 丢掉了诚实边界");
expect(!emptyReferenceEclipseMarkdown.includes("scheme-a") && !emptyReferenceEclipseMarkdown.includes("2062.580341") && !emptyReferenceEclipseMarkdown.includes("2053.227009") && !emptyReferenceEclipseMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && !emptyReferenceEclipseMarkdown.includes("scheme-6u"), "空地影参考 Markdown 编造了未发表方案标识、时长或冻结身份");
expect(emptyReferenceEclipseCsv.startsWith(`${REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.join(",")}\n`) && emptyReferenceEclipseCsv.includes("honesty,只读摘要,"), "空地影参考 CSV 没有保留表头或诚实说明");
expect(emptyReferenceEclipseCsv.includes(`scheme,${REFERENCE_ECLIPSE_EXPORT_MISSING},${REFERENCE_ECLIPSE_EXPORT_MISSING},${REFERENCE_ECLIPSE_EXPORT_MISSING},`), "空地影参考 CSV 没有把未发表身份保持 missing");
expect(emptyReferenceEclipseCsv.includes("simulated") && emptyReferenceEclipseCsv.includes("unverified") && emptyReferenceEclipseCsv.includes("not_satisfied") && emptyReferenceEclipseCsv.includes("not_met"), "空地影参考 CSV 丢掉了诚实列");
expect(emptyReferenceEclipseCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.length), "空地影参考 CSV 行列数与表头不一致");
expect(!emptyReferenceEclipseCsv.includes("2062.580341") && !emptyReferenceEclipseCsv.includes("scheme-a") && !emptyReferenceEclipseCsv.includes("scheme-6u"), "空地影参考 CSV 编造了未发表方案或时长");

const missingReferenceEclipse = {
  reports: [{ scheme_id: "scheme-gap", published_eclipse_duration_s: "缺失", temperature: "缺失", unchanged_quantities: "none" }],
};
const missingReferenceEclipseMarkdown = formatReferenceEclipseExportMarkdown(missingReferenceEclipse);
const missingReferenceEclipseCsv = formatReferenceEclipseExportCsv(missingReferenceEclipse);
expect(missingReferenceEclipseMarkdown.includes("- scheme_id: scheme-gap") && missingReferenceEclipseMarkdown.includes("- 冻结身份: missing") && missingReferenceEclipseMarkdown.includes("| `published_eclipse_duration_s` | missing |") && missingReferenceEclipseMarkdown.includes("| `temperature` | missing |") && missingReferenceEclipseMarkdown.includes("| `unchanged_quantities` | none |"), "缺值地影参考 Markdown 没有保持 missing 或抄下已发表不变标记");
expect(missingReferenceEclipseCsv.includes("scheme,scheme-gap,missing,missing,") && missingReferenceEclipseCsv.includes(",missing,") && missingReferenceEclipseCsv.includes(",none,"), "缺值地影参考 CSV 没有保持 missing 或抄下已发表不变标记");
expect(!missingReferenceEclipseMarkdown.includes("2062.580341") && !missingReferenceEclipseCsv.includes("2053.227009") && !missingReferenceEclipseMarkdown.includes("| `temperature` | 0 K |") && !missingReferenceEclipseMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "缺值地影参考导出编造了未发表时长、0 K 或冻结身份");

const pipeReferenceEclipseMarkdown = formatReferenceEclipseExportMarkdown({
  reports: [{ scheme_id: "scheme|gap", published_eclipse_duration_s: "0|000000", note: "参考|非权威" }],
});
expect(pipeReferenceEclipseMarkdown.includes("scheme\\|gap") && pipeReferenceEclipseMarkdown.includes("0\\|000000") && pipeReferenceEclipseMarkdown.includes("参考\\|非权威"), "地影参考 Markdown 没有转义管道符");
expect(!pipeReferenceEclipseMarkdown.includes("| `note` | 参考|非权威 |"), "地影参考 Markdown 管道符把表格列拆开了");

const escapedReferenceEclipseCsv = formatReferenceEclipseExportCsv({
  reports: [{ scheme_id: "scheme,gap", frozen_identity: "sha256:gap,\"id\"\n第二行", note: "参考,非权威" }],
});
expect(escapedReferenceEclipseCsv.includes("\"scheme,gap\"") && escapedReferenceEclipseCsv.includes("\"参考,非权威\""), "地影参考 CSV 没有按 RFC 4180 转义逗号");
expect(escapedReferenceEclipseCsv.includes("\"sha256:gap,\"\"id\"\"\n第二行\""), "地影参考 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedReferenceEclipseCsv.includes("honesty,只读摘要,"), "地影参考 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedReferenceEclipseCsv.split("\n")[0] ?? "").length === REFERENCE_ECLIPSE_EXPORT_CSV_HEADER.length, "地影参考 CSV 转义表头列数不对");

}
