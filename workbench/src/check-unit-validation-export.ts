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

export function runCheckUnitValidationExport(ctx: CheckUnitContext): void {
const validationPublished = readFileSync(join(fixtures, "validation-record.txt"), "utf8");
const validationParsed = validationPublishedRecord(validationPublished);
expect(
  validationParsed.role === "validation_inventory" &&
    validationParsed.scheme_count === "2" &&
    validationParsed.quantity_count === "68" &&
    validationParsed.schemes.length === 2,
  "验证清单解析器没有抄下台账头或两份已发表方案",
);
expect(
  validationParsed.schemes[0]?.scheme_id === "scheme-a" &&
    validationParsed.schemes.some((scheme) => scheme.rows.some((row) => row.quantity === "power_margin_w" && row.model_output === "13.728951")),
  "验证清单解析器没有按原文抄下 scheme-a 或功率裕度",
);
const emptyValidationParsed = validationPublishedRecord(null);
const brokenValidationParsed = validationPublishedRecord("not a validation-record");
expect(
  emptyValidationParsed.schemes.length === 0 &&
    emptyValidationParsed.role === VALIDATION_PARSE_MISSING &&
    brokenValidationParsed.schemes.length === 0 &&
    brokenValidationParsed.quantity_count === VALIDATION_PARSE_MISSING,
  "验证清单解析器没有把空输入或非法原文收成 missing",
);
const missingValidationParsed = validationPublishedRecord({
  role: "validation_inventory",
  scheme_count: "缺失",
  schemes: [{ scheme_id: "scheme-gap", rows: [{ quantity: "array_temperature_envelope_low_k", model_output: "缺失" }] }],
});
expect(
  missingValidationParsed.scheme_count === VALIDATION_PARSE_MISSING &&
    missingValidationParsed.schemes[0]?.scheme_id === "scheme-gap" &&
    missingValidationParsed.schemes[0]?.rows[0]?.model_output === VALIDATION_PARSE_MISSING,
  "验证清单解析器没有把「缺失」收成 missing 或保留已发表标识",
);
expect(validationExportMarkdownFilename() === VALIDATION_EXPORT_MARKDOWN_FILENAME && VALIDATION_EXPORT_MARKDOWN_FILENAME === "indigit-sat-validation.md", "验证清单 Markdown 下载文件名不是 indigit-sat-validation.md");
expect(validationExportCsvFilename() === VALIDATION_EXPORT_CSV_FILENAME && VALIDATION_EXPORT_CSV_FILENAME === "indigit-sat-validation.csv", "验证清单 CSV 下载文件名不是 indigit-sat-validation.csv");
const validationMarkdown = formatValidationExportMarkdown(validationPublished);
const validationCsv = formatValidationExportCsv(validationPublished);
expect(validationMarkdown.startsWith("# 验证清单只读摘要\n"), "验证清单 Markdown 标题不对");
expect(validationMarkdown.includes("## 台账") && validationMarkdown.includes("## scheme-a") && validationMarkdown.includes("## scheme-b"), "验证清单 Markdown 没有台账或两份已发表方案");
expect(!validationMarkdown.includes("scheme-6u") && !validationCsv.includes("scheme-6u"), "验证清单摘要补造了未发表的 6U 记录");
expect(validationMarkdown.includes("| `role` | validation_inventory |") && validationMarkdown.includes("| `scientific_status` | unverified |") && validationMarkdown.includes("| `output_marking` | simulated |") && validationMarkdown.includes("| `sat_req_007` | not_satisfied |") && validationMarkdown.includes("| `stage_f_exit` | not_met |") && validationMarkdown.includes("| `accuracy_gate` | pending_owner_and_domain_review |"), "验证清单 Markdown 没有抄下台账头诚实字段");
expect(validationMarkdown.includes("| `calibration_source_role` | separate |") && validationMarkdown.includes("| `validation_source_role` | separate |") && validationMarkdown.includes("| `calibration_source` | missing |") && validationMarkdown.includes("| `validation_source` | missing |") && validationMarkdown.includes("| `literature_role` | input |") && validationMarkdown.includes("| `reference_measurement` | missing |") && validationMarkdown.includes("| `error` | missing |") && validationMarkdown.includes("| `uncertainty` | missing |"), "验证清单 Markdown 没有保持校准/验证来源分开或参考测量缺失");
expect(validationMarkdown.includes("| `scheme_count` | 2 |") && validationMarkdown.includes("| `quantity_count` | 68 |") && validationMarkdown.includes("这是 SAT-REQ-007 的验证台账，不是科学验收"), "验证清单 Markdown 没有抄下已发表方案份数、行数或原文 note");
expect(validationMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && validationMarkdown.includes("sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"), "验证清单 Markdown 没有抄下已发表冻结身份");
expect(validationMarkdown.includes("sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47") && validationMarkdown.includes("sha256:4e5c0a7a09aa48d6632bb6b0e312519d7f2c2028baf05913d6f791354fe19d73"), "验证清单 Markdown 没有抄下已发表源 SHA-256");
expect(validationMarkdown.includes("| value | power_margin_w | W | 13.728951 | simulated | unverified | missing | missing | missing | missing | missing |") && validationMarkdown.includes("| ledger | power_margin_w | W | 13.728951 | simulated | unverified | missing | missing | missing | missing | missing |"), "验证清单 Markdown 没有同时保留对照表和能量账里的方案 A 功率裕度");
expect(validationMarkdown.includes("| value | array_temperature_envelope_low_k | K | missing | simulated | unverified | missing | missing | missing | missing | missing |") && validationMarkdown.includes("| ledger | array_temperature_envelope_low_k | K | missing | simulated | unverified | missing | missing | missing | missing | missing |"), "验证清单 Markdown 没有把方案 B 帆板低值保持 missing");
expect(!validationMarkdown.includes("| value | array_temperature_envelope_low_k | K | 0 |") && !validationMarkdown.includes("| ledger | array_temperature_envelope_low_k | K | 0 |") && !validationMarkdown.includes("| value | array_temperature_envelope_low_k | K | 0.000000 |"), "验证清单 Markdown 把方案 B 帆板低值写成了 0");
expect(validationMarkdown.includes("| value | eclipse_duration_s | s | 2062.580341 | simulated | unverified |") && validationMarkdown.includes("| value | power_margin_w | W | -19.225324 | simulated | unverified |") && validationMarkdown.includes("| eclipse_verdict | eclipse_verdict | label | deficit | simulated | unverified |"), "验证清单 Markdown 没有抄下方案 B 已发表数字");
expect(validationMarkdown.includes("| value | orbit_altitude_m | m | 500000.000000 | assumed | unverified |") && validationMarkdown.includes("| value | nodal_local_time_h | h | 6.000000 | ltan | unverified |") && validationMarkdown.includes("| value | orbit_altitude_m | m | 600000.000000 | assumed | unverified |") && validationMarkdown.includes("| value | nodal_local_time_h | h | 10.500000 | ltan | unverified |"), "验证清单 Markdown 没有抄下已发表高度或 LTAN");
expect((validationMarkdown.match(/^\| (?:value|auxiliary|ledger|eclipse_energy|eclipse_verdict) \|/gm) ?? []).length === 68, "验证清单 Markdown 没有保留全部 68 行已发表量");
expect(validationMarkdown.includes("`simulated`") && validationMarkdown.includes("`unverified`") && validationMarkdown.includes("SAT-REQ-007: not_satisfied") && validationMarkdown.includes("Stage F: not_met"), "验证清单 Markdown 丢掉了诚实边界");
expect(validationMarkdown.includes(VALIDATION_EXPORT_SCOPE_NOTE) && validationMarkdown.includes(VALIDATION_EXPORT_HONESTY) && validationMarkdown.includes("这份台账不是科学验收") && validationMarkdown.includes("浏览器不计算误差、残差或验证") && validationMarkdown.includes("不声称 SAT-REQ-007 或 Stage F 通过"), "验证清单 Markdown 丢掉了范围说明");
expect(!validationMarkdown.includes("measured") && !validationMarkdown.includes("已验证") && !validationMarkdown.includes("SAT-REQ-007: satisfied") && !validationMarkdown.includes("Stage F: met"), "验证清单 Markdown 写成了测量、已验证或阶段通过");
expect(!/\d{4}-\d{2}-\d{2}/.test(validationMarkdown) && !validationMarkdown.includes("/agent") && !validationMarkdown.includes("workbench/public"), "验证清单 Markdown 写入了时间戳或绝对路径");
expect(validationCsv.startsWith(`${VALIDATION_EXPORT_CSV_HEADER.join(",")}\n`), "验证清单 CSV 表头不对");
expect(validationCsv.includes("ledger,validation_inventory,unverified,simulated,not_satisfied,not_met,pending_owner_and_domain_review,separate,separate,missing,missing,none,none,input,not_promoted,missing,missing,missing,false,false,not_a_validation_reference,not_a_validation_error,unchanged,not_rewritten,not_rewritten,2,68,"), "验证清单 CSV 没有抄下台账头");
expect(validationCsv.includes("scheme,validation_inventory,unverified,simulated,not_satisfied,not_met,") && validationCsv.includes(",scheme-a,sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92,sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47,ltan,") && validationCsv.includes(",scheme-b,sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f,sha256:4e5c0a7a09aa48d6632bb6b0e312519d7f2c2028baf05913d6f791354fe19d73,ltan,"), "验证清单 CSV 没有抄下两份方案冻结身份");
expect(validationCsv.includes(",scheme-a,") && validationCsv.includes(",value,power_margin_w,W,13.728951,simulated,unverified,missing,missing,missing,missing,missing,") && validationCsv.includes(",ledger,power_margin_w,W,13.728951,simulated,unverified,missing,missing,missing,missing,missing,"), "验证清单 CSV 没有同时保留对照表和能量账里的方案 A 功率裕度");
expect(validationCsv.includes(",scheme-b,") && validationCsv.includes(",value,array_temperature_envelope_low_k,K,missing,simulated,unverified,missing,missing,missing,missing,missing,") && validationCsv.includes(",ledger,array_temperature_envelope_low_k,K,missing,simulated,unverified,missing,missing,missing,missing,missing,"), "验证清单 CSV 没有把方案 B 帆板低值保持 missing");
expect(!validationCsv.includes(",array_temperature_envelope_low_k,K,0,") && !validationCsv.includes(",array_temperature_envelope_low_k,K,0.000000,"), "验证清单 CSV 把方案 B 帆板低值写成了 0");
expect(validationCsv.includes(",value,eclipse_duration_s,s,2062.580341,simulated,unverified,") && validationCsv.includes(",value,power_margin_w,W,-19.225324,simulated,unverified,"), "验证清单 CSV 没有抄下方案 B 已发表数字");
expect(validationCsv.trimEnd().split("\n").filter((line) => line.startsWith("inventory,")).length === 68, "验证清单 CSV 没有保留全部 68 行已发表量");
expect(validationCsv.includes("honesty,只读摘要,"), "验证清单 CSV 没有诚实说明行");
expect(validationCsv.includes(VALIDATION_EXPORT_SCOPE_NOTE) && validationCsv.includes("SAT-REQ-007: not_satisfied") && validationCsv.includes("Stage F: not_met"), "验证清单 CSV 没有诚实说明行");
expect(validationCsv.includes(",simulated,unverified,not_satisfied,not_met"), "验证清单 CSV 没有诚实列");
expect(validationCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === VALIDATION_EXPORT_CSV_HEADER.length), "验证清单 CSV 有行列数与表头不一致");
expect(formatValidationExportMarkdown(validationPublished) === validationMarkdown, "同一份验证清单 Markdown 两次格式化结果不一致");
expect(formatValidationExportCsv(validationPublished) === validationCsv, "同一份验证清单 CSV 两次格式化结果不一致");
expect(formatValidationExportMarkdown({ text: validationPublished }) === validationMarkdown, "验证清单 Markdown 没有从已发表原文转写");

const emptyValidationMarkdown = formatValidationExportMarkdown(null);
const emptyValidationCsv = formatValidationExportCsv({});
expect(emptyValidationMarkdown.includes(`## ${VALIDATION_EXPORT_MISSING}`) && emptyValidationMarkdown.includes(`- scheme_id: ${VALIDATION_EXPORT_MISSING}`) && emptyValidationMarkdown.includes(`| \`scheme_count\` | ${VALIDATION_EXPORT_MISSING} |`) && emptyValidationMarkdown.includes(`| \`note\` | ${VALIDATION_EXPORT_MISSING} |`), "空验证清单 Markdown 没有把缺值保持 missing");
expect(emptyValidationMarkdown.includes(VALIDATION_EXPORT_HONESTY) && emptyValidationMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyValidationMarkdown.includes("Stage F: not_met"), "空验证清单 Markdown 丢掉了诚实边界");
expect(!emptyValidationMarkdown.includes("scheme-a") && !emptyValidationMarkdown.includes("13.728951") && !emptyValidationMarkdown.includes("2062.580341") && !emptyValidationMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && !emptyValidationMarkdown.includes("scheme-6u"), "空验证清单 Markdown 编造了未发表方案标识、数字或冻结身份");
expect(emptyValidationCsv.startsWith(`${VALIDATION_EXPORT_CSV_HEADER.join(",")}\n`) && emptyValidationCsv.includes("honesty,只读摘要,"), "空验证清单 CSV 没有保留表头或诚实说明");
expect(emptyValidationCsv.includes(`scheme,${VALIDATION_EXPORT_MISSING},`) && emptyValidationCsv.includes(`,${VALIDATION_EXPORT_MISSING},${VALIDATION_EXPORT_MISSING},${VALIDATION_EXPORT_MISSING},`), "空验证清单 CSV 没有把未发表身份保持 missing");
expect(emptyValidationCsv.includes("simulated") && emptyValidationCsv.includes("unverified") && emptyValidationCsv.includes("not_satisfied") && emptyValidationCsv.includes("not_met"), "空验证清单 CSV 丢掉了诚实列");
expect(emptyValidationCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === VALIDATION_EXPORT_CSV_HEADER.length), "空验证清单 CSV 行列数与表头不一致");
expect(!emptyValidationCsv.includes("13.728951") && !emptyValidationCsv.includes("scheme-a") && !emptyValidationCsv.includes("scheme-6u"), "空验证清单 CSV 编造了未发表方案或数字");

const failedValidationMarkdown = formatValidationExportMarkdown("not a validation-record");
const failedValidationCsv = formatValidationExportCsv("broken");
expect(!failedValidationMarkdown.includes("scheme-a") && !failedValidationMarkdown.includes("13.728951") && !failedValidationMarkdown.includes("2062.580341") && !failedValidationMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && !failedValidationMarkdown.includes("quantity_count` | 68"), "失败的验证清单 Markdown 写出了替代摘要");
expect(!failedValidationCsv.includes("scheme-a") && !failedValidationCsv.includes("13.728951") && !failedValidationCsv.includes("2062.580341") && !failedValidationCsv.includes("scheme-6u"), "失败的验证清单 CSV 写出了替代摘要");
expect(failedValidationMarkdown.includes(VALIDATION_EXPORT_HONESTY) && failedValidationMarkdown.includes(`| \`role\` | ${VALIDATION_EXPORT_MISSING} |`) && failedValidationCsv.includes("honesty,只读摘要,"), "失败的验证清单导出没有保持 missing 或诚实边界");

const missingValidation = {
  role: "validation_inventory",
  scheme_count: "缺失",
  quantity_count: "缺失",
  schemes: [{ scheme_id: "scheme-gap", rows: [{ group: "value", quantity: "array_temperature_envelope_low_k", unit: "K", model_output: "缺失" }] }],
};
const missingValidationMarkdown = formatValidationExportMarkdown(missingValidation);
const missingValidationCsv = formatValidationExportCsv(missingValidation);
expect(missingValidationMarkdown.includes("- scheme_id: scheme-gap") && missingValidationMarkdown.includes("- 冻结身份: missing") && missingValidationMarkdown.includes("| value | array_temperature_envelope_low_k | K | missing |") && missingValidationMarkdown.includes("| `scheme_count` | missing |"), "缺值验证清单 Markdown 没有保持 missing");
expect(missingValidationCsv.includes("scheme,validation_inventory,") && missingValidationCsv.includes(",scheme-gap,missing,missing,") && missingValidationCsv.includes(",value,array_temperature_envelope_low_k,K,missing,"), "缺值验证清单 CSV 没有保持 missing");
expect(!missingValidationMarkdown.includes("13.728951") && !missingValidationCsv.includes("2062.580341") && !missingValidationMarkdown.includes("| value | array_temperature_envelope_low_k | K | 0 |") && !missingValidationMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "缺值验证清单导出编造了未发表数字、0 或冻结身份");

const pipeValidationMarkdown = formatValidationExportMarkdown({
  schemes: [{ scheme_id: "scheme|gap", rows: [{ group: "value", quantity: "power_margin_w", model_output: "13|728951", unit: "W" }] }],
});
expect(pipeValidationMarkdown.includes("scheme\\|gap") && pipeValidationMarkdown.includes("13\\|728951"), "验证清单 Markdown 没有转义管道符");
expect(!pipeValidationMarkdown.includes("| value | power_margin_w | W | 13|728951 |"), "验证清单 Markdown 管道符把表格列拆开了");

const escapedValidationCsv = formatValidationExportCsv({
  note: "台账,不是验收",
  schemes: [{ scheme_id: "scheme,gap", frozen_identity: "sha256:gap,\"id\"\n第二行", rows: [{ quantity: "power_margin_w", model_output: "13,728951" }] }],
});
expect(escapedValidationCsv.includes("\"scheme,gap\"") && escapedValidationCsv.includes("\"台账,不是验收\"") && escapedValidationCsv.includes("\"13,728951\""), "验证清单 CSV 没有按 RFC 4180 转义逗号");
expect(escapedValidationCsv.includes("\"sha256:gap,\"\"id\"\"\n第二行\""), "验证清单 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedValidationCsv.includes("honesty,只读摘要,"), "验证清单 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedValidationCsv.split("\n")[0] ?? "").length === VALIDATION_EXPORT_CSV_HEADER.length, "验证清单 CSV 转义表头列数不对");

}
