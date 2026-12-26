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

export function runCheckUnitConductanceNetwork(ctx: CheckUnitContext): void {
const conductanceNetworkPublished = readFileSync(join(fixtures, "compare-conductance-network.txt"), "utf8");
expect(conductanceNetworkExportMarkdownFilename() === CONDUCTANCE_NETWORK_EXPORT_MARKDOWN_FILENAME && CONDUCTANCE_NETWORK_EXPORT_MARKDOWN_FILENAME === "indigit-sat-conductance-network.md", "导热网络 Markdown 下载文件名不是 indigit-sat-conductance-network.md");
expect(conductanceNetworkExportCsvFilename() === CONDUCTANCE_NETWORK_EXPORT_CSV_FILENAME && CONDUCTANCE_NETWORK_EXPORT_CSV_FILENAME === "indigit-sat-conductance-network.csv", "导热网络 CSV 下载文件名不是 indigit-sat-conductance-network.csv");
const conductanceNetworkMarkdown = formatConductanceNetworkExportMarkdown(conductanceNetworkPublished);
const conductanceNetworkCsv = formatConductanceNetworkExportCsv(conductanceNetworkPublished);
expect(conductanceNetworkMarkdown.startsWith("# 导热网络只读摘要\n"), "导热网络 Markdown 标题不对");
expect(conductanceNetworkMarkdown.includes("## 对照头") && conductanceNetworkMarkdown.includes("## scheme-conductance-paths") && conductanceNetworkMarkdown.includes("## scheme-conductance-network") && conductanceNetworkMarkdown.includes("## 对照表") && conductanceNetworkMarkdown.includes("## 辅助量") && conductanceNetworkMarkdown.includes("## 账本") && conductanceNetworkMarkdown.includes("## 地影能量") && conductanceNetworkMarkdown.includes("## 时间细化"), "导热网络 Markdown 没有对照头、两侧方案或已发表对照段");
expect(conductanceNetworkMarkdown.includes("| `scientific_status` | unverified |") && conductanceNetworkMarkdown.includes("| `output_marking` | simulated |") && conductanceNetworkMarkdown.includes("| `difference_class` | scheme |") && conductanceNetworkMarkdown.includes("| `single_factor` | none |"), "导热网络 Markdown 没有抄下对照头诚实字段");
expect(conductanceNetworkMarkdown.includes("| `changed_inputs` | assumptions.conductance_network.couplings[0].conductance_w_per_k assumptions.conductance_network.couplings[0].from assumptions.conductance_network.couplings[0].to |"), "导热网络 Markdown 没有抄下已发表 changed_inputs");
expect(conductanceNetworkMarkdown.includes("| `samples_per_orbit` | 360 |") && conductanceNetworkMarkdown.includes("| `sample_times_sha256` | sha256:9e19cbd96656b0ca238f63ff43fecb2b8b9accea7c778244706c775e49e2d2d9 |") && conductanceNetworkMarkdown.includes("| `sample_psi_formula` | psi=-pi+(i+0.5)*2*pi/360 |"), "导热网络 Markdown 没有抄下样本网格身份");
expect(conductanceNetworkMarkdown.includes("sha256:f652d99f3cb1ddad2b27153c3dd8d0f93c2d44bb79640cba45a5b8feae6fa9b9") && conductanceNetworkMarkdown.includes("sha256:7932f6446dc10f2dd83ab1d1f74a626b5168aecc681204b9b93ffa3b04a790fd"), "导热网络 Markdown 没有抄下已发表冻结身份");
expect(conductanceNetworkMarkdown.includes("sha256:4a7dafd3a0a3616e06e5740530cbe7bf686c2278f532bd73146b75dfce2cbbe0") && conductanceNetworkMarkdown.includes("sha256:aeaa28421802caf2c82efaa5579e17cdbd9331e930bdc50593c892193c36313a"), "导热网络 Markdown 没有抄下已发表源 SHA-256");
expect(conductanceNetworkMarkdown.includes("| body_temperature_envelope_low_k | K | simulated | 271.703093 | 273.031096 | 1.328003 |") && conductanceNetworkMarkdown.includes("| array_temperature_envelope_low_k | K | simulated | 304.195855 | 302.427273 | -1.768582 |") && conductanceNetworkMarkdown.includes("| radiator_temperature_envelope_low_k | K | simulated | 239.817996 | 242.243634 | 2.425638 |"), "导热网络 Markdown 没有抄下已发表温度对照");
expect(conductanceNetworkMarkdown.includes("| array_generation_w | W | power_port | positive_supply | solar_arrays | simulated | 43.728951 | 43.728951 | 0.000000 |") && conductanceNetworkMarkdown.includes("| eclipse_energy_margin_j | J | eclipse_joule | not_in_power_total | assumptions.battery | simulated | 43200.000000 | 43200.000000 | 0.000000 |"), "导热网络 Markdown 没有抄下已发表发电或地影焦耳");
expect(conductanceNetworkMarkdown.includes("| power_margin_w | W | simulated | 13.728951 | 13.728951 | 0.000000 |") && conductanceNetworkMarkdown.includes("- eclipse_verdict scheme_a: carries") && conductanceNetworkMarkdown.includes("- eclipse_verdict scheme_b: carries"), "导热网络 Markdown 没有抄下已发表功率裕度或地影结论");
expect((conductanceNetworkMarkdown.match(/^\| (?:orbit_altitude_m|nodal_local_time_h|illumination_sunlit_fraction|eclipse_duration_s|power_margin_w|body_temperature_envelope_low_k|body_temperature_envelope_high_k|array_temperature_envelope_low_k|array_temperature_envelope_high_k|radiator_temperature_envelope_low_k|radiator_temperature_envelope_high_k) \|/gm) ?? []).length >= 11, "导热网络 Markdown 没有保留对照表已发表行");
expect(conductanceNetworkMarkdown.includes("`simulated`") && conductanceNetworkMarkdown.includes("`unverified`") && conductanceNetworkMarkdown.includes("SAT-REQ-007: not_satisfied") && conductanceNetworkMarkdown.includes("Stage F: not_met"), "导热网络 Markdown 丢掉了诚实边界");
expect(conductanceNetworkMarkdown.includes(CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE) && conductanceNetworkMarkdown.includes(CONDUCTANCE_NETWORK_EXPORT_HONESTY) && conductanceNetworkMarkdown.includes("这不是科学验收") && conductanceNetworkMarkdown.includes("浏览器不解这个网络") && conductanceNetworkMarkdown.includes("不是第三十一个授权因素") && conductanceNetworkMarkdown.includes("不是一般 N 节点热网络") && conductanceNetworkMarkdown.includes("不声称 SAT-REQ-007 或 Stage F 通过"), "导热网络 Markdown 丢掉了范围说明");
expect(!conductanceNetworkMarkdown.includes("measured") && !conductanceNetworkMarkdown.includes("已验证") && !conductanceNetworkMarkdown.includes("SAT-REQ-007: satisfied") && !conductanceNetworkMarkdown.includes("Stage F: met"), "导热网络 Markdown 写成了测量、已验证或阶段通过");
expect(!/\d{4}-\d{2}-\d{2}/.test(conductanceNetworkMarkdown) && !conductanceNetworkMarkdown.includes("/agent") && !conductanceNetworkMarkdown.includes("workbench/public"), "导热网络 Markdown 写入了时间戳或绝对路径");
expect(conductanceNetworkCsv.startsWith(`${CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.join(",")}\n`), "导热网络 CSV 表头不对");
expect(conductanceNetworkCsv.includes("header,sso-trade-estimate/v0,unverified,simulated,ltan,ltan,scheme,none,scheme-conductance-paths,sha256:f652d99f3cb1ddad2b27153c3dd8d0f93c2d44bb79640cba45a5b8feae6fa9b9,sha256:4a7dafd3a0a3616e06e5740530cbe7bf686c2278f532bd73146b75dfce2cbbe0,scheme-conductance-network,sha256:7932f6446dc10f2dd83ab1d1f74a626b5168aecc681204b9b93ffa3b04a790fd,sha256:aeaa28421802caf2c82efaa5579e17cdbd9331e930bdc50593c892193c36313a,"), "导热网络 CSV 没有抄下对照头与两侧方案身份");
const conductanceNetworkCsvRows = conductanceNetworkCsv.trimEnd().split("\n").map((line) => splitCsvLine(line));
const conductanceNetworkCsvColumn = (name: (typeof CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER)[number]): number => CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.indexOf(name);
const conductanceNetworkSchemeRows = conductanceNetworkCsvRows.filter((row) => row[conductanceNetworkCsvColumn("record_type")] === "scheme");
const conductanceNetworkSchemeA = conductanceNetworkSchemeRows.find((row) => row[conductanceNetworkCsvColumn("scheme_a_id")] === "scheme-conductance-paths");
const conductanceNetworkSchemeB = conductanceNetworkSchemeRows.find((row) => row[conductanceNetworkCsvColumn("scheme_b_id")] === "scheme-conductance-network");
expect(conductanceNetworkSchemeRows.length === 2 && conductanceNetworkSchemeA !== undefined && conductanceNetworkSchemeB !== undefined, "导热网络 CSV 没有按列名找到两侧 scheme 行");
expect(conductanceNetworkSchemeA?.[conductanceNetworkCsvColumn("scheme_a_id")] === "scheme-conductance-paths" && conductanceNetworkSchemeA?.[conductanceNetworkCsvColumn("scheme_a_frozen_identity")] === "sha256:f652d99f3cb1ddad2b27153c3dd8d0f93c2d44bb79640cba45a5b8feae6fa9b9" && conductanceNetworkSchemeA?.[conductanceNetworkCsvColumn("scheme_a_source_sha256")] === "sha256:4a7dafd3a0a3616e06e5740530cbe7bf686c2278f532bd73146b75dfce2cbbe0", "导热网络 CSV 的 scheme_a 行没有按列名写入方案 id、冻结身份与源 SHA-256");
expect(conductanceNetworkSchemeB?.[conductanceNetworkCsvColumn("scheme_b_id")] === "scheme-conductance-network" && conductanceNetworkSchemeB?.[conductanceNetworkCsvColumn("scheme_b_frozen_identity")] === "sha256:7932f6446dc10f2dd83ab1d1f74a626b5168aecc681204b9b93ffa3b04a790fd" && conductanceNetworkSchemeB?.[conductanceNetworkCsvColumn("scheme_b_source_sha256")] === "sha256:aeaa28421802caf2c82efaa5579e17cdbd9331e930bdc50593c892193c36313a", "导热网络 CSV 的 scheme_b 行没有按列名写入方案 id、冻结身份与源 SHA-256");
expect(conductanceNetworkSchemeRows.every((row) => row[conductanceNetworkCsvColumn("single_factor")] !== "scheme-conductance-paths" && row[conductanceNetworkCsvColumn("single_factor")] !== "scheme-conductance-network"), "导热网络 CSV 的 scheme 行把方案 id 写进了 single_factor");
expect(conductanceNetworkSchemeA?.[conductanceNetworkCsvColumn("single_factor")] === CONDUCTANCE_NETWORK_EXPORT_MISSING && conductanceNetworkSchemeA?.[conductanceNetworkCsvColumn("scheme_b_id")] === CONDUCTANCE_NETWORK_EXPORT_MISSING && conductanceNetworkSchemeB?.[conductanceNetworkCsvColumn("scheme_a_id")] === CONDUCTANCE_NETWORK_EXPORT_MISSING, "导热网络 CSV 的 scheme 行把另一侧身份或 single_factor 填成了已发表方案");
expect(conductanceNetworkCsv.includes("assumptions.conductance_network.couplings[0].conductance_w_per_k assumptions.conductance_network.couplings[0].from assumptions.conductance_network.couplings[0].to") && conductanceNetworkCsv.includes(",360,one_nodal_orbit,psi,psi=-pi+(i+0.5)*2*pi/360,sha256:9e19cbd96656b0ca238f63ff43fecb2b8b9accea7c778244706c775e49e2d2d9,"), "导热网络 CSV 没有抄下 changed_inputs 或样本网格身份");
expect(conductanceNetworkCsv.includes("value,") && conductanceNetworkCsv.includes(",value,body_temperature_envelope_low_k,K,simulated,") && conductanceNetworkCsv.includes(",271.703093,273.031096,1.328003,"), "导热网络 CSV 没有抄下已发表本体低值对照");
expect(conductanceNetworkCsv.includes(",ledger,array_generation_w,W,simulated,missing,power_port,positive_supply,solar_arrays,43.728951,43.728951,0.000000,"), "导热网络 CSV 没有抄下已发表发电账本");
expect(conductanceNetworkCsv.includes(",eclipse_energy,eclipse_energy_margin_j,J,simulated,missing,eclipse_joule,not_in_power_total,assumptions.battery,43200.000000,43200.000000,0.000000,"), "导热网络 CSV 没有抄下已发表地影焦耳");
expect(conductanceNetworkCsv.trimEnd().split("\n").filter((line) => line.startsWith("value,")).length === 11, "导热网络 CSV 没有保留全部对照表行");
expect(conductanceNetworkCsv.trimEnd().split("\n").filter((line) => line.startsWith("auxiliary,")).length === 11, "导热网络 CSV 没有保留全部辅助量行");
expect(conductanceNetworkCsv.trimEnd().split("\n").filter((line) => line.startsWith("ledger,")).length === 11, "导热网络 CSV 没有保留全部账本行");
expect(conductanceNetworkCsv.trimEnd().split("\n").filter((line) => line.startsWith("eclipse_energy,")).length === 4, "导热网络 CSV 没有保留全部地影焦耳行");
expect(conductanceNetworkCsv.trimEnd().split("\n").filter((line) => line.startsWith("refinement,")).length === 18, "导热网络 CSV 没有保留全部时间细化行");
expect(conductanceNetworkCsv.includes("honesty,只读摘要,"), "导热网络 CSV 没有诚实说明行");
expect(conductanceNetworkCsv.includes(CONDUCTANCE_NETWORK_EXPORT_SCOPE_NOTE) && conductanceNetworkCsv.includes("SAT-REQ-007: not_satisfied") && conductanceNetworkCsv.includes("Stage F: not_met"), "导热网络 CSV 没有诚实说明行");
expect(conductanceNetworkCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length), "导热网络 CSV 有行列数与表头不一致");
expect(conductanceNetworkCsv.length < conductanceNetworkPublished.length, "导热网络 CSV 没有保持紧凑，体积不小于原文");
expect(!conductanceNetworkCsv.includes("circular SSO approximation") && (conductanceNetworkCsv.match(/已发表的线性导热网络发生变化/g) ?? []).length === 0, "导热网络 CSV 重复了适用域或原文长注释");
expect((conductanceNetworkCsv.match(/sha256:f652d99f3cb1ddad2b27153c3dd8d0f93c2d44bb79640cba45a5b8feae6fa9b9/g) ?? []).length === 2, "导热网络 CSV 把冻结身份重复写进了每一行");
expect(formatConductanceNetworkExportMarkdown(conductanceNetworkPublished) === conductanceNetworkMarkdown, "同一份导热网络 Markdown 两次格式化结果不一致");
expect(formatConductanceNetworkExportCsv(conductanceNetworkPublished) === conductanceNetworkCsv, "同一份导热网络 CSV 两次格式化结果不一致");
expect(formatConductanceNetworkExportMarkdown({ text: conductanceNetworkPublished }) === conductanceNetworkMarkdown, "导热网络 Markdown 没有从已发表原文转写");

const emptyConductanceNetworkMarkdown = formatConductanceNetworkExportMarkdown(null);
const emptyConductanceNetworkCsv = formatConductanceNetworkExportCsv({});
expect(emptyConductanceNetworkMarkdown.includes(`## ${CONDUCTANCE_NETWORK_EXPORT_MISSING}`) && emptyConductanceNetworkMarkdown.includes(`- scheme_id: ${CONDUCTANCE_NETWORK_EXPORT_MISSING}`) && emptyConductanceNetworkMarkdown.includes(`| \`model_id\` | ${CONDUCTANCE_NETWORK_EXPORT_MISSING} |`) && emptyConductanceNetworkMarkdown.includes(`| \`changed_inputs\` | ${CONDUCTANCE_NETWORK_EXPORT_MISSING} |`), "空导热网络 Markdown 没有把缺值保持 missing");
expect(emptyConductanceNetworkMarkdown.includes(CONDUCTANCE_NETWORK_EXPORT_HONESTY) && emptyConductanceNetworkMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyConductanceNetworkMarkdown.includes("Stage F: not_met"), "空导热网络 Markdown 丢掉了诚实边界");
expect(!emptyConductanceNetworkMarkdown.includes("scheme-conductance-paths") && !emptyConductanceNetworkMarkdown.includes("271.703093") && !emptyConductanceNetworkMarkdown.includes("43.728951") && !emptyConductanceNetworkMarkdown.includes("sha256:f652d99f3cb1ddad2b27153c3dd8d0f93c2d44bb79640cba45a5b8feae6fa9b9"), "空导热网络 Markdown 编造了未发表方案标识、数字或冻结身份");
expect(emptyConductanceNetworkCsv.startsWith(`${CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.join(",")}\n`) && emptyConductanceNetworkCsv.includes("honesty,只读摘要,"), "空导热网络 CSV 没有保留表头或诚实说明");
expect(emptyConductanceNetworkCsv.includes(`header,${CONDUCTANCE_NETWORK_EXPORT_MISSING},`) && emptyConductanceNetworkCsv.includes(`scheme,${CONDUCTANCE_NETWORK_EXPORT_MISSING},`), "空导热网络 CSV 没有把未发表身份保持 missing");
expect(emptyConductanceNetworkCsv.includes("simulated") && emptyConductanceNetworkCsv.includes("unverified") && emptyConductanceNetworkCsv.includes("not_satisfied") && emptyConductanceNetworkCsv.includes("not_met"), "空导热网络 CSV 丢掉了诚实列");
expect(emptyConductanceNetworkCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length), "空导热网络 CSV 行列数与表头不一致");
expect(!emptyConductanceNetworkCsv.includes("271.703093") && !emptyConductanceNetworkCsv.includes("scheme-conductance-paths") && !emptyConductanceNetworkCsv.includes("43.728951"), "空导热网络 CSV 编造了未发表方案或数字");

const failedConductanceNetworkMarkdown = formatConductanceNetworkExportMarkdown("not a compare");
const failedConductanceNetworkCsv = formatConductanceNetworkExportCsv("broken");
expect(!failedConductanceNetworkMarkdown.includes("scheme-conductance-paths") && !failedConductanceNetworkMarkdown.includes("271.703093") && !failedConductanceNetworkMarkdown.includes("43.728951") && !failedConductanceNetworkMarkdown.includes("sha256:f652d99f3cb1ddad2b27153c3dd8d0f93c2d44bb79640cba45a5b8feae6fa9b9"), "失败的导热网络 Markdown 写出了替代摘要");
expect(!failedConductanceNetworkCsv.includes("scheme-conductance-paths") && !failedConductanceNetworkCsv.includes("271.703093") && !failedConductanceNetworkCsv.includes("43.728951"), "失败的导热网络 CSV 写出了替代摘要");
expect(failedConductanceNetworkMarkdown.includes(CONDUCTANCE_NETWORK_EXPORT_HONESTY) && failedConductanceNetworkMarkdown.includes(`| \`model_id\` | ${CONDUCTANCE_NETWORK_EXPORT_MISSING} |`) && failedConductanceNetworkCsv.includes("honesty,只读摘要,"), "失败的导热网络导出没有保持 missing 或诚实边界");

const missingConductanceNetwork = {
  scheme_a_id: "scheme-gap",
  rows: [{ quantity: "body_temperature_envelope_low_k", unit: "K", marking: "simulated", scheme_a: "缺失", scheme_b: "273.031096", difference: "缺失" }],
  ledger: [{ quantity: "array_generation_w", unit: "W", scheme_a: "missing", scheme_b: "missing", difference: "missing" }],
};
const missingConductanceNetworkMarkdown = formatConductanceNetworkExportMarkdown(missingConductanceNetwork);
const missingConductanceNetworkCsv = formatConductanceNetworkExportCsv(missingConductanceNetwork);
expect(missingConductanceNetworkMarkdown.includes("- scheme_id: scheme-gap") && missingConductanceNetworkMarkdown.includes("- 冻结身份: missing") && missingConductanceNetworkMarkdown.includes("| body_temperature_envelope_low_k | K | simulated | missing | 273.031096 | missing |") && missingConductanceNetworkMarkdown.includes("| `samples_per_orbit` | missing |"), "缺值导热网络 Markdown 没有保持 missing");
expect(missingConductanceNetworkCsv.includes(",scheme-gap,missing,missing,") && missingConductanceNetworkCsv.includes(",value,body_temperature_envelope_low_k,K,simulated,") && missingConductanceNetworkCsv.includes(",missing,273.031096,missing,"), "缺值导热网络 CSV 没有保持 missing");
expect(!missingConductanceNetworkMarkdown.includes("| body_temperature_envelope_low_k | K | simulated | 0 |") && !missingConductanceNetworkMarkdown.includes("| body_temperature_envelope_low_k | K | simulated | 0.000000 |") && !missingConductanceNetworkCsv.includes(",body_temperature_envelope_low_k,K,simulated,,,missing,missing,missing,0,") && !missingConductanceNetworkMarkdown.includes("271.703093") && !missingConductanceNetworkCsv.includes("sha256:f652d99f3cb1ddad2b27153c3dd8d0f93c2d44bb79640cba45a5b8feae6fa9b9"), "缺值导热网络导出编造了未发表数字、0 或冻结身份");

const pipeConductanceNetworkMarkdown = formatConductanceNetworkExportMarkdown({
  scheme_a_id: "scheme|gap",
  rows: [{ quantity: "power_margin_w", unit: "W", marking: "simulated", scheme_a: "13|728951", scheme_b: "13.728951", difference: "0.000000" }],
});
expect(pipeConductanceNetworkMarkdown.includes("scheme\\|gap") && pipeConductanceNetworkMarkdown.includes("13\\|728951"), "导热网络 Markdown 没有转义管道符");
expect(!pipeConductanceNetworkMarkdown.includes("| power_margin_w | W | simulated | 13|728951 |"), "导热网络 Markdown 管道符把表格列拆开了");

const escapedConductanceNetworkCsv = formatConductanceNetworkExportCsv({
  changed_inputs: "assumptions.conductance_network.couplings[0].from,assumptions.x",
  scheme_a_id: "scheme,gap",
  scheme_a_frozen_identity: "sha256:gap,\"id\"\n第二行",
  rows: [{ quantity: "power_margin_w", unit: "W", scheme_a: "13,728951" }],
});
expect(escapedConductanceNetworkCsv.includes("\"scheme,gap\"") && escapedConductanceNetworkCsv.includes("\"assumptions.conductance_network.couplings[0].from,assumptions.x\"") && escapedConductanceNetworkCsv.includes("\"13,728951\""), "导热网络 CSV 没有按 RFC 4180 转义逗号");
expect(escapedConductanceNetworkCsv.includes("\"sha256:gap,\"\"id\"\"\n第二行\""), "导热网络 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedConductanceNetworkCsv.includes("honesty,只读摘要,"), "导热网络 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedConductanceNetworkCsv.split("\n")[0] ?? "").length === CONDUCTANCE_NETWORK_EXPORT_CSV_HEADER.length, "导热网络 CSV 转义表头列数不对");

expect(hashRouteId("#factors") === "factors" && hashRouteId("#compare") === "compare" && hashRouteId("#overview") === "overview", "纯 hash 路由 id 被改写");
expect(hashRouteId("#factors?q=高度&group=热控") === "factors", "带查询参数的 #factors 没有保住路由 id");
expect(hashRouteId("#compare?focus=thermal") === "compare", "带查询参数的 #compare 没有保住路由 id");
expect(hashRouteSelector("#factors?q=IAM") === "#factors", "带查询参数的 hash 没有收成可查询锚点");
expect(hashRouteId("") === "" && hashRouteId("#") === "", "空哈希没有保持空路由");
expect(parseViewHash("#factors").params.q === undefined && Object.keys(parseViewHash("#compare").params).length === 0, "纯 hash 路由被写入了查询参数");
expect(serializeViewHash("factors") === "#factors" && serializeViewHash("compare", { focus: "thermal" }) === "#compare?focus=thermal", "hash 序列化没有保持纯路由或对照聚焦");

expect(parseFactorsViewState("#factors").q === "" && parseFactorsViewState("#factors").group === FACTOR_FILTER_ALL, "#factors 默认视图没有回到全部");
expect(parseFactorsViewState("#factors?q=高度&group=轨道与光照").q === "高度" && parseFactorsViewState("#factors?q=高度&group=轨道与光照").group === "轨道与光照", "合法因素筛选参数没有恢复");
expect(parseFactorsViewState("#factors?q=IAM&group=array-power").group === "帆板发电", "分组别名没有还原到现有领域");
expect(parseFactorsViewState("#factors?group=未知分组").group === FACTOR_FILTER_ALL, "未知分组没有回退全部");
expect(parseFactorsViewState(`#factors?q=${"高".repeat(80)}`).q === "", "超长检索词没有被忽略");
expect(parseFactorsViewState("#factors?q=高度&foo=1&group=热控").q === "高度" && parseFactorsViewState("#factors?q=高度&foo=1&group=热控").group === "热控", "未知查询参数没有被安全忽略");
expect(parseFactorsViewState("#compare?q=高度").q === "" && parseFactorsViewState("").group === FACTOR_FILTER_ALL, "非因素路由没有回到默认筛选");
expect(parseFactorsViewState("#factors?q=%E9%AB%98%E5%BA%A6").q === "高度", "百分号编码的检索词没有还原");
expect(serializeFactorsViewHash({ q: "", group: FACTOR_FILTER_ALL }) === "#factors", "默认因素视图没有序列化成纯 #factors");
expect(serializeFactorsViewHash({ q: "高度", group: "热控" }) === "#factors?q=%E9%AB%98%E5%BA%A6&group=%E7%83%AD%E6%8E%A7", "因素筛选没有序列化成精简 hash 查询");
expect(serializeFactorsViewHash({ q: "高度", group: FACTOR_FILTER_ALL }, "factor-altitude") === "#factor-altitude?q=%E9%AB%98%E5%BA%A6", "已打开的单因素没有保住检索词");

expect(parseCompareViewState("#compare").focus === COMPARE_FOCUS_ALL, "#compare 默认聚焦不是全部");
expect(parseCompareViewState("#compare?focus=orbit-eclipse").focus === COMPARE_FOCUS_ORBIT, "轨道与地影聚焦没有从 hash 恢复");
expect(parseCompareViewState("#compare?focus=energy-power").focus === COMPARE_FOCUS_ENERGY, "能源与功率聚焦没有从 hash 恢复");
expect(parseCompareViewState("#compare?focus=thermal").focus === COMPARE_FOCUS_THERMAL, "热控包络聚焦没有从 hash 恢复");
expect(parseCompareViewState("#compare?focus=unknown").focus === COMPARE_FOCUS_ALL, "未知聚焦没有回退全部");
expect(parseCompareViewState("#compare?focus=thermalthermalthermalthermalthermal").focus === COMPARE_FOCUS_ALL, "超长聚焦没有回退全部");
expect(parseCompareViewState("#factors?focus=thermal").focus === COMPARE_FOCUS_ALL, "非对照路由没有回到默认聚焦");
expect(serializeCompareViewHash(COMPARE_FOCUS_ALL) === "#compare", "全部聚焦没有序列化成纯 #compare");
expect(serializeCompareViewHash(COMPARE_FOCUS_THERMAL) === "#compare?focus=thermal", "热控聚焦没有序列化成精简 hash 查询");

expect(hashRouteId("not a hash") === "" && hashRouteId("#???") === "" && parseViewHash("#factors?q=\u0000").id === "factors", "非法 hash 没有安全回退");
expect(parseFactorsViewState("#factors?q=\u0001高度").q === "", "含控制字符的检索词没有被忽略");
expect(hashRouteId(`#${"a".repeat(600)}`) === "", "超长纯路由没有回退空视图");
expect(treeViewFromHash("#factors?q=高度") === "compare" && treeViewFromHash("#compare?focus=thermal") === "compare", "带查询参数的因素或对照 hash 没有展到方案对照");
expect(treeViewFromHash("#validation") === "validation" && treeViewFromHash("#access") === "playback" && treeViewFromHash("#overview") === "root", "既有纯 hash 路由行为被改写");
expect(factorKeyFromHash("#factor-altitude?q=高度") === "altitude", "带查询参数的单因素锚点没有指向轨道高度");
expect(exportViewFromHash("#factors?q=高度").kind === "compare" && exportViewFromHash("#factor-ltan?q=LTAN").kind === "factor", "带查询参数的导出锚点不再指向主对照或单因素");
expect(!hashNeedsThree("#compare?focus=thermal") && !hashNeedsThree("#factors?q=高度") && hashNeedsThree("#access"), "带查询参数的纯表图视图被当成需要 Three.js");
expect(hashNeedsCompareLead("#compare") && hashNeedsCompareLead("#compare?focus=thermal") && hashNeedsCompareLead("#temperature") && hashNeedsCompareLead("#eclipse-energy"), "#compare 对照层没有标成需要对照懒块");
expect(!hashNeedsCompareLead("") && !hashNeedsCompareLead("#factors") && !hashNeedsCompareLead("#factors?q=高度") && !hashNeedsCompareLead("#cases") && !hashNeedsCompareLead("#geometry") && !hashNeedsCompareLead("#access"), "首屏、因素或三维视图仍被当成需要对照懒块");
expect(SHORTCUT_BINDINGS.some((item) => item.keys === "Enter" && item.label.includes("第一条命中")), "快捷键清单没有登记因素检索回车聚焦");

const fitRadius = geometryFitRadius({ x: 0.4, y: 0.2, z: 0.3 });
expect(fitRadius === 0.2, "方案几何默认取景半径没有按包围盒最长边的一半");
const defaultPose = defaultGeometryCameraPose({ x: 1, y: 2, z: 3 }, fitRadius);
expect(defaultPose.target.x === 1 && defaultPose.target.y === 2 && defaultPose.target.z === 3, "默认相机目标点没有落在包围盒中心");
expect(
  defaultPose.position.x === 1 + 0.2 * 3.2 &&
    defaultPose.position.y === 2 + 0.2 * 2.1 &&
    defaultPose.position.z === 3 + 0.2 * 3.5,
  "默认相机位置没有沿用既有取景偏移",
);
const movedPose = {
  position: { x: 9, y: 8, z: 7 },
  target: { x: 0, y: 0, z: 0 },
};
const resetOnce = resetCameraPose(movedPose, defaultPose);
const resetTwice = resetCameraPose(resetOnce, defaultPose);
expect(cameraPosesEqual(resetOnce, defaultPose), "重置没有恢复默认相机位置与目标点");
expect(cameraPosesEqual(resetTwice, resetOnce) && cameraPosesEqual(resetTwice, defaultPose), "重复重置默认视角不是幂等的");
expect(resetAccessCameraPreset("wide") === ACCESS_DEFAULT_CAMERA_PRESET, "成像过境重置没有回到当前拍默认视点");
expect(resetAccessCameraPreset("satellite") === "beat" && resetAccessCameraPreset("beat") === "beat", "成像过境重复重置不是幂等的");
expect(VIEWPORT_RESET_ANNOUNCEMENT === "已重置默认视角", "重置视角提示文案不对");

const viewportTarget = { tagName: "DIV", isContentEditable: false };
expect(shouldResetViewportOnKey({
  key: "R",
  target: viewportTarget,
  viewportFocused: true,
  shortcutDialogOpen: false,
  interactive: true,
}), "视口聚焦时按 R 没有允许重置");
expect(shouldResetViewportOnKey({
  key: "r",
  target: viewportTarget,
  viewportFocused: true,
  shortcutDialogOpen: false,
  interactive: true,
}), "视口聚焦时按 r 没有允许重置");
expect(!shouldResetViewportOnKey({
  key: "R",
  target: { tagName: "INPUT" },
  viewportFocused: true,
  shortcutDialogOpen: false,
  interactive: true,
}), "输入框内按 R 仍触发了重置");
expect(!shouldResetViewportOnKey({
  key: "R",
  target: { tagName: "TEXTAREA" },
  viewportFocused: true,
  shortcutDialogOpen: false,
  interactive: true,
}), "文本框内按 R 仍触发了重置");
expect(!shouldResetViewportOnKey({
  key: "R",
  target: viewportTarget,
  viewportFocused: false,
  shortcutDialogOpen: false,
  interactive: true,
}), "视口未聚焦时按 R 仍触发了重置");
expect(!shouldResetViewportOnKey({
  key: "R",
  ctrlKey: true,
  target: viewportTarget,
  viewportFocused: true,
  shortcutDialogOpen: false,
  interactive: true,
}), "Ctrl+R 仍触发了视口重置");
expect(!shouldResetViewportOnKey({
  key: "R",
  target: viewportTarget,
  viewportFocused: true,
  shortcutDialogOpen: true,
  interactive: true,
}), "快捷键帮助打开时按 R 仍触发了重置");
expect(!shouldResetViewportOnKey({
  key: "R",
  target: viewportTarget,
  viewportFocused: true,
  shortcutDialogOpen: false,
  interactive: false,
}), "WebGL 降级时按 R 仍触发了重置");

expect(ORBIT_VIEWPORT_HONESTY_NOTE.includes("轨道系示意"), "轨道视口说明没有写明轨道系示意");
expect(ORBIT_VIEWPORT_HONESTY_NOTE.includes("已发表太阳光照方向") && ORBIT_VIEWPORT_HONESTY_NOTE.includes("晨昏线"), "轨道视口说明没有写明已发表太阳方向与晨昏线");
}
