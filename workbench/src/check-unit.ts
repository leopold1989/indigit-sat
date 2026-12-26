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

/**
 * 核对 Markdown 简报格式化和单因素筛选的纯逻辑。
 * 只读已经发表的夹具，不求解，不改三十项授权因素。
 */

const workbench = dirname(dirname(fileURLToPath(import.meta.url)));
const fixtures = join(workbench, "public", "fixtures");
const errors: string[] = [];

function expect(condition: boolean, message: string): void {
  if (!condition) errors.push(message);
}

function splitCsvLine(line: string): string[] {
  const cells: string[] = [];
  let current = "";
  let quoted = false;
  for (let i = 0; i < line.length; i += 1) {
    const ch = line[i];
    if (quoted) {
      if (ch === "\"") {
        if (line[i + 1] === "\"") {
          current += "\"";
          i += 1;
        } else {
          quoted = false;
        }
      } else {
        current += ch;
      }
      continue;
    }
    if (ch === "\"") {
      quoted = true;
      continue;
    }
    if (ch === ",") {
      cells.push(current);
      current = "";
      continue;
    }
    current += ch;
  }
  cells.push(current);
  return cells;
}

const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
const SCHEME_B_ID = "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f";

const compare = parseCompare(readFileSync(join(fixtures, "compare.txt"), "utf8"));
const markdown = formatCompareBrief(compare);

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

const again = formatCompareBrief(compare);
expect(again === markdown, "同一份对照两次格式化结果不一致");

const catalog = factorFilterCatalog();
expect(catalog.length === 30 && FACTOR_FILTER_TOTAL === 30 && FACTOR_VIEWS.length === 30, "筛选目录不是三十项");
expect(catalog.map((item) => item.key).join(",") === FACTOR_GROUPS.flatMap((group) => group.keys).join(","), "筛选目录顺序与分组基线不一致");
expect(FACTOR_VIEWS.map((view) => view.key).join(",") === "altitude,ltan,attitude,array_pointing,battery_capacity,battery_usable_fraction,battery_charge_discharge_efficiency,radiator_area,array_area,array_cell_efficiency,array_efficiency_temperature_coeff,array_packing_factor,iam,eol,line_loss,design_margin,array_solar_absorptance,array_substrate_solar_absorptance,eclipse_load,radiator_emissivity,radiator_solar_absorptance,albedo,earth_ir,sunlit_load,solar_declination,array_ir_emissivity,body_solar_absorptance,body_ir_emissivity,body_radiator_conductance,array_body_conductance", "授权因素登记顺序被改了");
expect(factorFilterDomains().join(",") === "全部,轨道与光照,姿态与指向,负载与蓄电池,帆板发电,热控", "领域筛选没有沿用现有分组");

const all = filterFactors(catalog, { domain: FACTOR_FILTER_ALL, keyword: "" });
expect(all.length === 30 && all.map((item) => item.key).join(",") === catalog.map((item) => item.key).join(","), "全部筛选没有恢复三十项基线顺序");

const orbit = filterFactors(catalog, { domain: "轨道与光照", keyword: "" });
expect(orbit.map((item) => item.key).join(",") === "altitude,ltan,solar_declination", "轨道与光照筛选结果不对");

const thermal = filterFactors(catalog, { domain: "热控", keyword: "" });
expect(thermal.length === 10 && thermal[0]?.key === "radiator_area" && thermal[9]?.key === "array_body_conductance", "热控筛选没有保持组内顺序");

const byName = filterFactors(catalog, { domain: FACTOR_FILTER_ALL, keyword: "高度" });
expect(byName.length === 1 && byName[0]?.key === "altitude", "按因素名检索没有命中轨道高度");

const byKey = filterFactors(catalog, { domain: FACTOR_FILTER_ALL, keyword: "LTAN" });
expect(byKey.some((item) => item.key === "ltan"), "按编号或说明检索没有命中 LTAN");

const byTitle = filterFactors(catalog, { domain: FACTOR_FILTER_ALL, keyword: "只改升交点" });
expect(byTitle.length === 1 && byTitle[0]?.key === "ltan", "按说明检索没有命中 LTAN");

const mixed = filterFactors(catalog, { domain: "帆板发电", keyword: "IAM" });
expect(mixed.length === 1 && mixed[0]?.key === "iam", "领域加关键词没有按大小写不敏感命中 iam");

const none = filterFactors(catalog, { domain: "姿态与指向", keyword: "高度" });
expect(none.length === 0, "互斥的领域和关键词仍返回了因素");

expect(factorHitCounter(30) === "显示 30 / 30 项" && factorHitCounter(3) === "显示 3 / 30 项", "命中计数文案不对");
expect(factorFilterIsActive({ domain: FACTOR_FILTER_ALL, keyword: "" }) === false, "未筛选时被当成已筛选");
expect(factorFilterIsActive({ domain: "热控", keyword: "" }) === true, "领域筛选没有记为已筛选");
expect(factorFilterIsActive({ domain: FACTOR_FILTER_ALL, keyword: " 高度 " }) === true, "关键词筛选没有记为已筛选");

const catalogAfter = factorFilterCatalog();
expect(catalogAfter.map((item) => item.key).join(",") === catalog.map((item) => item.key).join(","), "筛选改写了目录顺序");
expect(FACTOR_VIEWS.length === 30, "筛选改写了授权因素登记");

const batchText = readFileSync(join(fixtures, "batch-compare.json"), "utf8");
const batch = parseBatchCompare(batchText);
const batchMarkdown = formatBatchCompareMarkdown(batch);
const batchCsv = formatBatchCompareCsv(batch);

expect(BATCH_COMPARE_CSV_FILENAME === "indigit-sat-batch-compare.csv", "多方案 CSV 文件名不是 indigit-sat-batch-compare.csv");
expect(batch.scheme_count === 4 && batch.rows.length === 4, "多方案权衡不是四套预设");
expect(batch.rows.map((row) => row.scheme_id).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "多方案权衡没有按固定顺序保留四套预设");
expect(batch.rows[0]?.frozen_identity === SCHEME_A_ID && batch.rows[1]?.frozen_identity === SCHEME_B_ID, "多方案权衡丢掉了方案 A 或方案 B 的冻结身份");
expect(batch.rows[0]?.array_generation_w === "43.728951" && batch.rows[0]?.power_margin_w === "13.728951", "多方案权衡没有抄下方案 A 已发表发电或功率裕度");
expect(batch.rows[1]?.array_temperature_envelope_low_k === "missing", "方案 B 帆板温度低值没有保持 missing");
expect(batch.honesty.output_marking === "simulated" && batch.honesty.scientific_status === "unverified", "多方案权衡丢掉了 simulated 或 unverified");
expect(batch.honesty.sat_req_007 === "not_satisfied" && batch.honesty.stage_f === "not_met", "多方案权衡改写了 SAT-REQ-007 或 Stage F");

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
  ...JSON.parse(batchText) as Record<string, unknown>,
  rows: batch.rows.map((row, index) => index === 0 ? { ...row, power_margin_w: "missing" } : row),
}));
const missingMarkdown = formatBatchCompareMarkdown(missingReport);
const missingCsv = formatBatchCompareCsv(missingReport);
expect(missingMarkdown.includes("| 43.728951 | 30.000000 | missing | carries |"), "Markdown 没有把缺失功率裕度保持为 missing");
expect(!missingMarkdown.includes("| 43.728951 | 30.000000 | 0.000000 |"), "缺失功率裕度被填成了 0");
expect(missingCsv.split("\n")[1]?.includes(",missing,carries,") === true, "CSV 没有把缺失功率裕度保持为 missing");

const againMarkdown = formatBatchCompareMarkdown(batch);
const againCsv = formatBatchCompareCsv(batch);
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

const defaultIds = batch.rows.map((row) => row.scheme_id).join(",");
expect(sortBatchCompareRows(batch.rows, BATCH_COMPARE_SORT_DEFAULT).map((row) => row.scheme_id).join(",") === defaultIds, "默认顺序没有保持四套预设发表顺序");
expect(sortBatchCompareRows(batch.rows, { metric: "altitude_m", direction: BATCH_COMPARE_SORT_ASCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-6u-dd,scheme-6u-am,scheme-b", "高度升序没有按已发表数字排列，或相等高度没有保持原始顺序");
expect(sortBatchCompareRows(batch.rows, { metric: "altitude_m", direction: BATCH_COMPARE_SORT_DESCENDING }).map((row) => row.scheme_id).join(",") === "scheme-b,scheme-6u-dd,scheme-6u-am,scheme-a", "高度降序没有按已发表数字排列，或相等高度没有保持原始顺序");
expect(sortBatchCompareRows(batch.rows, { metric: "ltan_hours", direction: BATCH_COMPARE_SORT_ASCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-6u-dd,scheme-b,scheme-6u-am", "LTAN 升序没有在相等值上保持原始预设顺序");
expect(sortBatchCompareRows(batch.rows, { metric: "array_temperature_envelope_low_k", direction: BATCH_COMPARE_SORT_ASCENDING }).map((row) => row.scheme_id).join(",") === "scheme-6u-dd,scheme-a,scheme-b,scheme-6u-am", "帆板低值升序没有把 missing 放在末位，或 missing 之间没有保持原始顺序");
expect(sortBatchCompareRows(batch.rows, { metric: "array_temperature_envelope_low_k", direction: BATCH_COMPARE_SORT_DESCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-6u-dd,scheme-b,scheme-6u-am", "帆板低值降序没有把 missing 放在末位，或 missing 之间没有保持原始顺序");

const missingLowRows = batch.rows.map((row, index) => index === 2 ? { ...row, array_temperature_envelope_low_k: "NaN" } : row);
expect(sortBatchCompareRows(missingLowRows, { metric: "array_temperature_envelope_low_k", direction: BATCH_COMPARE_SORT_ASCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "非有限帆板低值在升序下没有排在末位");
expect(sortBatchCompareRows(missingLowRows, { metric: "array_temperature_envelope_low_k", direction: BATCH_COMPARE_SORT_DESCENDING }).map((row) => row.scheme_id).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "非有限帆板低值在降序下没有排在末位");

const sortedMarkdown = formatBatchCompareMarkdown({ ...batch, rows: sortBatchCompareRows(batch.rows, { metric: "altitude_m", direction: BATCH_COMPARE_SORT_DESCENDING }) });
expect(formatBatchCompareMarkdown(batch) === batchMarkdown && formatBatchCompareCsv(batch) === batchCsv, "展示层排序改写了原始发表顺序的导出");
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
expect(batchCompareExtremaMarksForMetric(batch.rows, "eclipse_verdict").every((mark) => mark === null), "非数值列被标了极值");
expect(batchCompareExtremaMarksForMetric(batch.rows, "altitude_m").join(",") === "min,max,,", "四方案高度列没有按已发表数字标出最小与最大");
expect(batchCompareExtremaMarksForMetric(batch.rows, "ltan_hours").join(",") === "min,max,min,max", "四方案 LTAN 列没有把并列最小与最大全部标出");
expect(batchCompareExtremaMarksForMetric(batch.rows, "array_temperature_envelope_low_k").join(",") === "max,,min,", "帆板低值列没有跳过 missing，或没有标出有效最小与最大");
const fixtureExtrema = batchCompareExtremaByScheme(batch.rows);
expect(fixtureExtrema.power_margin_w.get("scheme-a") === "max" && fixtureExtrema.power_margin_w.get("scheme-b") === "min", "功率裕度列没有按已发表数字标出最小与最大");
expect(fixtureExtrema.array_temperature_envelope_low_k.get("scheme-b") === undefined && fixtureExtrema.array_temperature_envelope_low_k.get("scheme-6u-am") === undefined, "missing 帆板低值被标了极值");
expect(formatBatchCompareMarkdown(batch) === batchMarkdown && formatBatchCompareCsv(batch) === batchCsv, "极值或列视图改写了原始发表顺序的导出");

const altitudeSweep = parseSweep(readFileSync(join(fixtures, "sweep-altitude.json"), "utf8"));
const ltanSweep = parseSweep(readFileSync(join(fixtures, "sweep-ltan.json"), "utf8"));
const altitudeCsv = formatSweepCsv(altitudeSweep);
const ltanCsv = formatSweepCsv(ltanSweep);
const sweepHeader = SWEEP_CSV_HEADER.join(",");

expect(SWEEP_ALTITUDE_CSV_FILENAME === "indigit-sat-sweep-altitude.csv" && SWEEP_LTAN_CSV_FILENAME === "indigit-sat-sweep-ltan.csv", "扫频 CSV 文件名不对");
expect(sweepCsvFilename("altitude_m") === SWEEP_ALTITUDE_CSV_FILENAME && sweepCsvFilename("ltan_hours") === SWEEP_LTAN_CSV_FILENAME, "扫频 CSV 文件名没有按当前参数选择");
expect(SWEEP_CSV_HEADER.length === 17, "扫频 CSV 不是 17 列");
expect(altitudeSweep.point_count === 9 && ltanSweep.point_count === 7, "扫频夹具点数不对");
expect(altitudeSweep.baseline_frozen_identity === SCHEME_A_ID && ltanSweep.baseline_frozen_identity === SCHEME_A_ID, "扫频夹具丢掉了方案 A 冻结身份");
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
expect(altitudeSweep.honesty.output_marking === "simulated" && altitudeSweep.honesty.scientific_status === "unverified", "扫频导出丢掉了 simulated 或 unverified");
expect(altitudeSweep.honesty.sat_req_007 === "not_satisfied" && altitudeSweep.honesty.stage_f === "not_met", "扫频导出改写了 SAT-REQ-007 或 Stage F");
expect(!altitudeCsv.includes("go run") && !ltanCsv.includes("go run"), "扫频 CSV 路径调用了 sat");

const missingSweep = parseSweep(JSON.stringify({
  ...JSON.parse(readFileSync(join(fixtures, "sweep-altitude.json"), "utf8")) as Record<string, unknown>,
  points: altitudeSweep.points.map((point, index) => index === 0 ? { ...point, power_margin_w: "missing" } : point),
}));
const missingSweepCsv = formatSweepCsv(missingSweep);
expect(missingSweepCsv.split("\n")[1]?.includes(",missing,carries,") === true, "扫频 CSV 没有把缺失功率裕度保持为 missing");
expect(!missingSweepCsv.split("\n")[1]?.includes(",0.000000,carries,"), "缺失功率裕度被填成了 0");

const againAltitudeCsv = formatSweepCsv(altitudeSweep);
const againLtanCsv = formatSweepCsv(ltanSweep);
expect(againAltitudeCsv === altitudeCsv && againLtanCsv === ltanCsv, "同一份扫频两次格式化结果不一致");

const altitudeMarkdown = formatSweepMarkdown(altitudeSweep);
const ltanMarkdown = formatSweepMarkdown(ltanSweep);
expect(altitudeMarkdown.startsWith("# 参数扫频报告\n") && ltanMarkdown.startsWith("# 参数扫频报告\n"), "扫频 Markdown 标题不对");
expect(altitudeMarkdown.includes(SCHEME_A_ID) && altitudeMarkdown.includes("43.728951") && altitudeMarkdown.includes("13.728951"), "高度扫频 Markdown 没有抄下方案 A 已发表发电或功率裕度");
expect(ltanMarkdown.includes("| missing |") && ltanMarkdown.includes("missing"), "LTAN 扫频 Markdown 没有把缺失格子保持为 missing");
expect(altitudeMarkdown.includes("不排名") && !altitudeMarkdown.includes("最佳方案") && !ltanMarkdown.includes("评分"), "扫频 Markdown 写成了主观排名");
expect(altitudeMarkdown.includes("SAT-REQ-007: not_satisfied") && ltanMarkdown.includes("Stage F: not_met"), "扫频 Markdown 没有写下阶段边界");
expect(!altitudeMarkdown.includes("go run") && !ltanMarkdown.includes("go run"), "扫频 Markdown 路径调用了 sat");
expect(formatSweepMarkdown(altitudeSweep) === altitudeMarkdown && formatSweepMarkdown(ltanSweep) === ltanMarkdown, "同一份扫频两次 Markdown 格式化结果不一致");

expect(sweepPointShownValue("missing") === "缺失" && sweepPointShownValue("") === "缺失" && sweepPointShownValue("13.728951") === "13.728951", "扫频详情没有把 missing 显示为缺失");
expect(moveSweepPointSelection(null, "ArrowRight", 9) === 0 && moveSweepPointSelection(null, "Home", 9) === 0, "尚未选中时右方向键或 Home 没有落到首点");
expect(moveSweepPointSelection(null, "ArrowLeft", 9) === 8 && moveSweepPointSelection(null, "End", 7) === 6, "尚未选中时左方向键或 End 没有落到末点");
expect(moveSweepPointSelection(0, "ArrowLeft", 9) === 0 && moveSweepPointSelection(8, "ArrowRight", 9) === 8, "扫频方向键在边缘没有停住");
expect(moveSweepPointSelection(2, "ArrowRight", 9) === 3 && moveSweepPointSelection(2, "ArrowLeft", 9) === 1, "扫频方向键没有切换选中点");
expect(moveSweepPointSelection(4, "Home", 9) === 0 && moveSweepPointSelection(4, "End", 9) === 8, "扫频 Home 或 End 没有落到首末点");
expect(moveSweepPointSelection(3, "Escape", 9) === null && moveSweepPointSelection(null, "Escape", 9) === null, "Escape 没有清除扫频选中");
expect(moveSweepPointSelection(0, "ArrowRight", 0) === null && moveSweepPointSelection(1, "Home", -1) === null, "空扫频仍给出了选中索引");
expect(isSweepPointNavKey("ArrowLeft") && isSweepPointNavKey("Home") && isSweepPointNavKey("Escape") && !isSweepPointNavKey("Enter"), "扫频导航键判定不对");
const altitudeDetail = formatSweepPointDetail(altitudeSweep, 2);
expect(altitudeDetail.includes("轨道高度 500000.000000 m") && altitudeDetail.includes("功率裕度 W 13.728951") && altitudeDetail.includes("发电 W 43.728951"), "高度扫频详情没有抄下方案 A 已发表工况");
expect(altitudeDetail.includes("simulated") && altitudeDetail.includes("unverified") && altitudeDetail.includes("SAT-REQ-007: not_satisfied") && altitudeDetail.includes("Stage F: not_met"), "扫频详情没有写下诚实边界");
expect(altitudeDetail.includes(SWEEP_POINT_DETAIL_HONESTY) && !altitudeDetail.includes("最优") && !altitudeDetail.includes("推荐") && !altitudeDetail.includes("最佳"), "扫频详情丢掉了诚实说明或写成了主观排名");
const ltanMissingDetail = formatSweepPointDetail(ltanSweep, 2);
expect(ltanMissingDetail.includes("升交点地方时 LTAN 8.000000 h") && ltanMissingDetail.includes("帆板低 K 缺失") && ltanMissingDetail.includes("温度低值 °C 缺失"), "LTAN 扫频详情没有把缺失帆板低值或温度低值显示为缺失");
expect(!ltanMissingDetail.includes("帆板低 K 0") && !ltanMissingDetail.includes("missing"), "缺失点被填成了 0，或详情条没有把 missing 写成缺失");
expect(formatSweepPointDetail(altitudeSweep, null) === SWEEP_POINT_DETAIL_IDLE, "未选中时详情条没有给出只读说明");
expect(formatSweepPointDetail(altitudeSweep, 99).includes("缺失"), "越界选中点没有保持缺失");
expect(formatSweepPointDetail(altitudeSweep, -1).includes("缺失"), "负索引选中点没有保持缺失");
const altitudeFocusMarkdown = formatSweepFocusMarkdown(altitudeSweep);
const ltanFocusMarkdown = formatSweepFocusMarkdown(ltanSweep);
expect(altitudeFocusMarkdown === altitudeMarkdown && ltanFocusMarkdown === ltanMarkdown, "扫频聚焦 Markdown 没有复用已发表扫频摘要");
expect(ltanFocusMarkdown.includes("| missing |") && ltanFocusMarkdown.includes("missing"), "扫频聚焦 Markdown 没有把缺失格子保持为 missing");
expect(altitudeFocusMarkdown.includes("simulated") && altitudeFocusMarkdown.includes("unverified") && altitudeFocusMarkdown.includes("SAT-REQ-007: not_satisfied") && altitudeFocusMarkdown.includes("Stage F: not_met"), "扫频聚焦 Markdown 没有写下诚实声明");
expect(formatSweepFocusMarkdown(altitudeSweep) === altitudeFocusMarkdown, "同一份扫频两次聚焦 Markdown 格式化结果不一致");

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

const fullBrief = formatFullEngineeringBriefMarkdown({
  compare,
  batchCompare: { status: "loaded", value: batch },
  sweepAltitude: { status: "loaded", value: altitudeSweep },
  sweepLtan: { status: "loaded", value: ltanSweep },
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
  compare,
  batchCompare: { status: "loaded", value: batch },
  sweepAltitude: { status: "loaded", value: altitudeSweep },
  sweepLtan: { status: "loaded", value: ltanSweep },
}) === fullBrief, "同一份完整简报两次格式化结果不一致");

const pendingBrief = formatFullEngineeringBriefMarkdown({
  compare,
  batchCompare: { status: "pending" },
  sweepAltitude: { status: "pending" },
  sweepLtan: { status: "loaded", value: ltanSweep },
});
expect(pendingBrief.includes("## 四套冻结预设方案权衡表") && pendingBrief.includes("待读取") && pendingBrief.includes("`batch-compare.json` 尚未加载完成"), "多方案权衡待读取时完整简报没有诚实降级");
expect(pendingBrief.includes("## 方案 A 轨道高度扫频") && pendingBrief.includes("`sweep-altitude.json` 尚未加载完成"), "高度扫频待读取时完整简报没有诚实降级");
expect(pendingBrief.includes("# 方案对比简报") && pendingBrief.includes("43.728951"), "部分夹具待读取时完整简报丢掉了已加载的主对照");
expect(pendingBrief.includes("# 参数扫频报告") && pendingBrief.includes("`ltan_hours`"), "一份扫频已加载时完整简报没有保留该份摘要");
expect(!pendingBrief.includes("scheme-6u-dd") && !pendingBrief.includes("450000.000000"), "待读取小节编造了多方案或高度扫频数据");
expect(pendingBrief.includes("SAT-REQ-007: not_satisfied") && pendingBrief.includes("Stage F: not_met"), "待读取完整简报丢掉了阶段边界");

const failedBrief = formatFullEngineeringBriefMarkdown({
  compare,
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
  schemeAId: compare.schemeA.id,
  schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
  schemeBId: compare.schemeB.id,
  schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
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
  schemeAId: compare.schemeA.id,
  schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
  schemeBId: compare.schemeB.id,
  schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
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
  schemeAId: compare.schemeA.id,
  schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
  schemeBId: compare.schemeB.id,
  schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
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
  schemeAId: compare.schemeA.id,
  schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
  schemeBId: compare.schemeB.id,
  schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
  compare: { status: "loaded" },
  batchCompare: { status: "loaded" },
  sweepAltitude: { status: "loaded" },
  sweepLtan: { status: "loaded" },
  sweepGrid: { status: "loaded" },
}).fixtures.every((item) => item.status === "loaded"), "同一份全加载摘要两次组装结果不一致");

expect(parsePublishedFinite("13.728951") === 13.728951 && parsePublishedFinite("-17.420750") === -17.42075, "已发表有限数字没有按原文解析");
expect(parsePublishedFinite("missing") === null && parsePublishedFinite("") === null && parsePublishedFinite("NaN") === null && parsePublishedFinite("Infinity") === null, "missing 或非有限值没有保持为空");

const altitudeCharts = sweepTrendChartsFromReport(altitudeSweep);
const ltanCharts = sweepTrendChartsFromReport(ltanSweep);
expect(altitudeCharts.length === 3 && ltanCharts.length === 3, "扫频趋势图不是三张并列小图");
expect(altitudeCharts[0]?.id === "sweep-trend-power-margin" && altitudeCharts[1]?.id === "sweep-trend-generation" && altitudeCharts[2]?.id === "sweep-trend-temperature", "扫频趋势图顺序不对");
expect(altitudeCharts.every((chart) => !chart.empty && chart.series.some((series) => series.validCount >= 1)), "高度扫频趋势图没有映射已发表点");
expect(altitudeCharts[0]?.series[0]?.points.length === 9 && altitudeCharts[0]?.series[0]?.segments.length === 1, "高度扫频功率裕度没有连成一段已发表折线");
expect(altitudeCharts[0]?.series[0]?.points[2]?.yRaw === "13.728951" && altitudeCharts[0]?.series[0]?.points[2]?.xRaw === "500000.000000", "高度扫频趋势图没有抄下方案 A 已发表功率裕度");
expect(ltanCharts[2]?.series[0]?.segments.length === 1 && ltanCharts[2]?.series[0]?.points.length === 2, "LTAN 温度低值没有在 missing 之后停止连线");
expect(ltanCharts[2]?.series[1]?.points.length === 6 && ltanCharts[2]?.series[1]?.segments.length === 1, "LTAN 温度高值没有按已发表有效点计数");
expect(ltanCharts[0]?.zeroBaselineY !== null, "LTAN 功率裕度跨过 0 时没有 0 基准线");
expect(altitudeCharts.every((chart) => chart.series.every((series) => series.points.every((point) => Number.isFinite(point.sx) && Number.isFinite(point.sy)))), "高度扫频趋势图坐标不是有限值");

const altitudeHtml = renderSweepTrendCharts(altitudeSweep);
const ltanHtml = renderSweepTrendCharts(ltanSweep);
expect(altitudeHtml.includes('role="img"') && altitudeHtml.includes("aria-label=") && altitudeHtml.includes("<title>"), "趋势图没有无障碍 role、aria-label 或 title");
expect(altitudeHtml.includes("13.747319") && altitudeHtml.includes("13.668758") && altitudeHtml.includes("13.728951") && altitudeHtml.includes("功率裕度") && altitudeHtml.includes("温度上下界包络"), "趋势图没有写出已发表功率裕度或温度包络");
expect(altitudeHtml.includes("<title>") && altitudeHtml.includes("sweep-trend-values"), "趋势图没有点位 title 或已发表数值行");
expect(ltanHtml.includes("sweep-trend-series-dash") && ltanHtml.includes("8.000000 missing") && !ltanHtml.includes(">missing<"), "温度高值没有用虚线，或数值行没有把缺失保持为 missing");
expect(ltanHtml.includes("折线断开") && ltanHtml.includes("Wh") && ltanHtml.includes("missing") && altitudeHtml.includes("SAT-REQ-007: not_satisfied"), "趋势图丢掉了断线说明或未发表量的 missing 边界");
expect(!svgHasNonFinite(altitudeHtml) && !svgHasNonFinite(ltanHtml), "已发表扫频趋势图输出含有 NaN 或 Infinity");
expect(altitudeHtml.includes("<polyline") && (ltanHtml.match(/<polyline /g) ?? []).length >= 3, "趋势图没有按段写出折线");
const selectedAltitudeHtml = renderSweepTrendCharts(altitudeSweep, 2);
expect(selectedAltitudeHtml.includes("sweep-trend-guide") && selectedAltitudeHtml.includes("is-selected") && selectedAltitudeHtml.includes("sweep-trend-dot-ring"), "选中工况点后趋势图没有辅助线或加粗描边圆环");
expect(selectedAltitudeHtml.includes('data-sweep-index="2"') && !svgHasNonFinite(selectedAltitudeHtml), "选中工况点后趋势图丢掉了点位索引或写出了非有限坐标");
const selectedLtanHtml = renderSweepTrendCharts(ltanSweep, 2);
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

const missingSweepCharts = sweepTrendChartsFromReport(missingSweep);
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
  compare,
  batchCompare: { status: "loaded", value: batch },
  sweepAltitude: { status: "loaded", value: altitudeSweep },
  sweepLtan: { status: "loaded", value: ltanSweep },
}) === fullBrief, "维度聚焦纯函数改动了完整简报格式化结果");

const powerCopy = formatCompareMetricCopyFromParsed(compare, "power_margin_w");
expect(powerCopy === "功率裕度 · 方案 A 13.728951 W · 方案 B -19.225324 W · 方案差值 -32.954275 W · simulated / unverified", "功率裕度单条复制摘要格式不对");
expect(powerCopy.includes(METRIC_COPY_HONESTY) && powerCopy.includes("simulated / unverified"), "单条复制没有强制附带 simulated / unverified");
expect(!powerCopy.includes("measured") && !powerCopy.includes("已验证"), "单条复制把仿真写成了测量或已验证");

const arrayLowCopy = formatCompareMetricCopyFromParsed(compare, "array_temperature_envelope_low_k");
expect(arrayLowCopy.includes("missing") && arrayLowCopy.endsWith("simulated / unverified"), "帆板温度低值单条复制没有保持 missing 或诚实边界");
expect(!arrayLowCopy.includes("0 K"), "帆板温度低值单条复制把缺失写成了 0 K");

const missingCopy = formatCompareMetricCopyFromParsed(compare, "not_a_published_quantity");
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
const batchScroll = tableScrollAttrs("多方案权衡表，可横向滚动");
expect(batchScroll.role === "region" && batchScroll.tabindex === "0" && batchScroll["aria-label"] === "多方案权衡表，可横向滚动", "多方案权衡表滚动容器属性不对");
const sweepScroll = tableScrollAttrs("参数扫频表，可横向滚动");
expect(sweepScroll.role === "region" && sweepScroll.tabindex === "0" && sweepScroll["aria-label"] === "参数扫频表，可横向滚动", "扫频表滚动容器属性不对");
const factorScroll = tableScrollAttrs("工况因素表，可横向滚动");
expect(factorScroll.role === "region" && factorScroll["aria-label"]?.includes("因素表") === true, "因素表滚动容器没有中文名称");
const emptyScroll = tableScrollAttrs("");
expect(emptyScroll.role === "region" && emptyScroll.tabindex === "0" && emptyScroll["aria-label"] === TABLE_SCROLL_FALLBACK_LABEL, "空标签滚动容器没有保住区域语义");

const unfilteredSummary = formatFactorFilterSummaryMarkdown({
  query: { domain: FACTOR_FILTER_ALL, keyword: "" },
  hits: catalog,
});
expect(unfilteredSummary.startsWith("# 只改一项筛选摘要\n"), "筛选摘要标题不是中文只改一项筛选摘要");
expect(unfilteredSummary.includes("- 筛选词: missing"), "空筛选词没有保持 missing");
expect(unfilteredSummary.includes("- 分组: 全部"), "未分组筛选摘要没有写下全部");
expect(unfilteredSummary.includes("- 命中: 30 / 30 项"), "未筛选摘要没有写下 30 / 30");
expect(unfilteredSummary.includes("`altitude`") && unfilteredSummary.includes("轨道高度") && unfilteredSummary.includes("只改轨道高度"), "筛选摘要没有抄下已发表的轨道高度字段");
expect(unfilteredSummary.includes("`array_body_conductance`") && unfilteredSummary.includes("热控"), "筛选摘要没有抄下已发表的末项因素");
expect(unfilteredSummary.includes("`simulated`") && unfilteredSummary.includes("`unverified`"), "筛选摘要丢掉了 simulated 或 unverified");
expect(unfilteredSummary.includes("SAT-REQ-007: not_satisfied") && unfilteredSummary.includes("Stage F: not_met"), "筛选摘要没有写下阶段边界");
expect(!unfilteredSummary.includes("measured") && !unfilteredSummary.includes("已验证"), "筛选摘要把仿真写成了测量或已验证");
expect(!unfilteredSummary.includes("go run") && !unfilteredSummary.includes("compare-factor"), "筛选摘要路径调用了 sat");

const altitudeHits = filterFactors(catalog, { domain: FACTOR_FILTER_ALL, keyword: "高度" });
const altitudeSummary = formatFactorFilterSummaryMarkdown({
  query: { domain: FACTOR_FILTER_ALL, keyword: "高度" },
  hits: altitudeHits,
});
expect(altitudeSummary.includes("- 筛选词: 高度") && altitudeSummary.includes("- 命中: 1 / 30 项"), "关键词筛选摘要没有写下筛选词或命中条数");
expect(altitudeSummary.includes("`altitude`") && !altitudeSummary.includes("`ltan`"), "关键词筛选摘要没有只列出命中因素");
expect(altitudeSummary.includes("SAT-REQ-007: not_satisfied") && altitudeSummary.includes("Stage F: not_met"), "关键词筛选摘要丢掉了阶段边界");

const emptyHits = filterFactors(catalog, { domain: "姿态与指向", keyword: "高度" });
const emptySummary = formatFactorFilterSummaryMarkdown({
  query: { domain: "姿态与指向", keyword: "高度" },
  hits: emptyHits,
});
expect(emptyHits.length === 0 && emptySummary.includes("- 命中: 0 / 30 项") && emptySummary.includes("当前筛选没有命中因素。"), "零命中摘要没有诚实写出空结果");
expect(emptySummary.includes("`simulated`") && emptySummary.includes("- 筛选词: 高度") && emptySummary.includes("- 分组: 姿态与指向"), "零命中摘要丢掉了筛选词、分组或诚实边界");
expect(emptySummary.includes("SAT-REQ-007: not_satisfied") && emptySummary.includes("Stage F: not_met"), "零命中摘要没有写下阶段边界");

const missingFieldSummary = formatFactorFilterSummaryMarkdown({
  query: { domain: "", keyword: "   " },
  hits: [{ key: "altitude", label: "", title: "只改轨道高度", domain: "轨道与光照" }],
});
expect(missingFieldSummary.includes("- 筛选词: missing") && missingFieldSummary.includes("- 分组: 全部"), "空筛选词没有保持 missing，或空分组没有回到全部");
expect(missingFieldSummary.includes("| `altitude` | missing | 只改轨道高度 | 轨道与光照 |"), "缺名称没有保持 missing");
expect(formatFactorFilterSummaryMarkdown({
  query: { domain: FACTOR_FILTER_ALL, keyword: "" },
  hits: catalog,
}) === unfilteredSummary, "同一份筛选摘要两次格式化结果不一致");

const exportCatalog = factorsExportCatalog();
expect(exportCatalog.length === 30, "授权因素工程表目录不是三十项");
expect(exportCatalog.map((item) => item.key).join(",") === catalog.map((item) => item.key).join(","), "工程表目录顺序与筛选目录不一致");
expect(factorsExportMarkdownFilename() === FACTORS_EXPORT_MARKDOWN_FILENAME && FACTORS_EXPORT_MARKDOWN_FILENAME === "indigit-sat-factors.md", "Markdown 下载文件名不是 indigit-sat-factors.md");
expect(factorsExportCsvFilename() === FACTORS_EXPORT_CSV_FILENAME && FACTORS_EXPORT_CSV_FILENAME === "indigit-sat-factors.csv", "CSV 下载文件名不是 indigit-sat-factors.csv");

for (const item of exportCatalog) {
  const fixture = readFileSync(join(fixtures, FACTOR_EXPORT_FILES[item.key as keyof typeof FACTOR_EXPORT_FILES]), "utf8");
  expect(fixture.includes(`single_factor: ${item.path}`), `工程表没有抄下 ${item.key} 已发表的 single_factor 路径`);
  expect(fixture.includes("difference_class: single_factor") && item.kind === FACTORS_EXPORT_PUBLISHED_KIND, `工程表没有把 ${item.key} 的类别保持为 single_factor`);
  expect(fixture.includes("scientific_status: unverified") && item.status === "unverified", `工程表改写了 ${item.key} 的科学状态`);
  expect(fixture.includes("output_marking: simulated") && item.marking === "simulated", `工程表改写了 ${item.key} 的输出标记`);
}

const publishedUnitChecks: Array<[string, string, string]> = [
  ["altitude", "orbit_altitude_m", "m"],
  ["ltan", "nodal_local_time_h", "h"],
  ["battery_capacity", "battery_energy_capacity_j", "J"],
  ["battery_usable_fraction", "battery_usable_fraction", "1"],
  ["battery_charge_discharge_efficiency", "battery_charge_discharge_efficiency", "1"],
  ["eclipse_load", "eclipse_load_w", "W"],
  ["sunlit_load", "sunlit_load_w", "W"],
];
for (const [key, quantity, unit] of publishedUnitChecks) {
  const row = exportCatalog.find((item) => item.key === key);
  const fixture = readFileSync(join(fixtures, FACTOR_EXPORT_FILES[key as keyof typeof FACTOR_EXPORT_FILES]), "utf8");
  expect(row?.unit === unit && fixture.includes(`\t${quantity}\t${unit}\t`), `工程表没有抄下 ${key} 夹具已发表单位 ${unit}`);
}
expect(exportCatalog.find((item) => item.key === "attitude")?.unit === "missing", "姿态模式夹具没有单独发表单位时没有保持 missing");
expect(exportCatalog.find((item) => item.key === "array_cell_efficiency")?.unit === "missing", "电池效率夹具没有单独发表单位时没有保持 missing");

const allExportQuery = { group: FACTOR_FILTER_ALL, kind: FACTORS_EXPORT_KIND_ALL, keyword: "" };
const allExportHits = filterFactorsExport(exportCatalog, allExportQuery);
const factorsExportAllMarkdown = formatFactorsExportMarkdown({ query: allExportQuery, hits: allExportHits });
const factorsExportAllCsv = formatFactorsExportCsv({ query: allExportQuery, hits: allExportHits });
expect(allExportHits.length === 30, "全量工程表没有保持三十项");
expect(factorsExportAllMarkdown.startsWith("# 只改一项授权因素工程表\n"), "全量 Markdown 标题不对");
expect(factorsExportAllMarkdown.includes("- 命中: 30 / 30") && factorsExportAllMarkdown.includes("`altitude`") && factorsExportAllMarkdown.includes("`array_body_conductance`"), "全量 Markdown 没有写下 30 / 30 或首末因素");
expect(factorsExportAllMarkdown.includes("| 编号 | 名称 | 分组 | 类别 | 参数 | 单位 | 状态 | 说明 |"), "全量 Markdown 没有完整表头");
expect(factorsExportAllMarkdown.includes("`simulated`") && factorsExportAllMarkdown.includes("`unverified`"), "全量 Markdown 丢掉了 simulated 或 unverified");
expect(factorsExportAllMarkdown.includes("SAT-REQ-007: not_satisfied") && factorsExportAllMarkdown.includes("Stage F: not_met"), "全量 Markdown 没有写下阶段边界");
expect(factorsExportAllMarkdown.includes(FACTORS_EXPORT_HONESTY), "全量 Markdown 丢掉了诚实边界句");
expect(!factorsExportAllMarkdown.includes("measured") && !factorsExportAllMarkdown.includes("已验证") && !factorsExportAllMarkdown.includes("权重") && !factorsExportAllMarkdown.includes("排序分"), "全量 Markdown 写成了测量、已验证或编造权重");
expect(!/\d{4}-\d{2}-\d{2}/.test(factorsExportAllMarkdown) && !factorsExportAllMarkdown.includes("/agent") && !factorsExportAllMarkdown.includes("workbench/public"), "全量 Markdown 写入了时间戳或绝对路径");
expect(factorsExportAllCsv.startsWith(`${FACTORS_EXPORT_CSV_HEADER.join(",")}\n`), "全量 CSV 表头不对");
expect(factorsExportAllCsv.includes("altitude,轨道高度,轨道与光照,single_factor,orbit.altitude_m.value,m,unverified,只改轨道高度,simulated,unverified,not_satisfied,not_met"), "全量 CSV 没有抄下轨道高度已发表字段");
expect(factorsExportAllCsv.includes("honesty,只读工程表,全部,全部,missing,missing,unverified,命中 30 / 30；筛选词 missing；只读工程表，不排名。simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。,simulated,unverified,not_satisfied,not_met"), "全量 CSV 没有把命中计数或诚实说明写进对齐列");
expect(factorsExportAllCsv.includes("SAT-REQ-007: not_satisfied") && factorsExportAllCsv.includes("Stage F: not_met"), "全量 CSV 没有写下阶段边界");
expect(factorsExportAllCsv.trimEnd().split("\n").every((line) => line.split(",").length === FACTORS_EXPORT_CSV_HEADER.length), "全量 CSV 有行列数与表头不一致");
expect(formatFactorsExportMarkdown({ query: allExportQuery, hits: allExportHits }) === factorsExportAllMarkdown, "同一份 Markdown 工程表两次格式化结果不一致");
expect(formatFactorsExportCsv({ query: allExportQuery, hits: allExportHits }) === factorsExportAllCsv, "同一份 CSV 工程表两次格式化结果不一致");

const orbitExportQuery = { group: "轨道与光照", kind: FACTORS_EXPORT_KIND_ALL, keyword: "" };
const orbitExportHits = filterFactorsExport(exportCatalog, orbitExportQuery);
const orbitMarkdown = formatFactorsExportMarkdown({ query: orbitExportQuery, hits: orbitExportHits });
expect(orbitExportHits.map((item) => item.key).join(",") === "altitude,ltan,solar_declination", "按分组筛选工程表结果不对");
expect(orbitMarkdown.includes("- 分组: 轨道与光照") && orbitMarkdown.includes("- 命中: 3 / 30") && orbitMarkdown.includes("`solar_declination`") && !orbitMarkdown.includes("`iam`"), "分组筛选 Markdown 没有只列出该组因素");

const kindExportQuery = { group: FACTOR_FILTER_ALL, kind: FACTORS_EXPORT_PUBLISHED_KIND, keyword: "" };
const kindExportHits = filterFactorsExport(exportCatalog, kindExportQuery);
expect(kindExportHits.length === 30, "按类别 single_factor 筛选没有保持三十项");
const otherKindHits = filterFactorsExport(exportCatalog, { group: FACTOR_FILTER_ALL, kind: "named_case", keyword: "" });
expect(otherKindHits.length === 0, "未知类别筛选仍返回了授权因素");

const keywordExportQuery = { group: FACTOR_FILTER_ALL, kind: FACTORS_EXPORT_KIND_ALL, keyword: "高度" };
const keywordExportHits = filterFactorsExport(exportCatalog, keywordExportQuery);
const keywordMarkdown = formatFactorsExportMarkdown({ query: keywordExportQuery, hits: keywordExportHits });
const keywordCsv = formatFactorsExportCsv({ query: keywordExportQuery, hits: keywordExportHits });
expect(keywordExportHits.length === 1 && keywordExportHits[0]?.key === "altitude", "按关键字筛选工程表没有只命中轨道高度");
expect(keywordMarkdown.includes("- 筛选词: 高度") && keywordMarkdown.includes("- 命中: 1 / 30") && keywordMarkdown.includes("`altitude`") && !keywordMarkdown.includes("`ltan`"), "关键字筛选 Markdown 没有写下筛选词或只列出命中因素");
expect(keywordCsv.includes("honesty,只读工程表,全部,全部,missing,missing,unverified,命中 1 / 30；筛选词 高度；只读工程表，不排名。simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。,simulated,unverified,not_satisfied,not_met"), "关键字筛选 CSV 没有写下筛选词或命中计数");

const emptyExportQuery = { group: "姿态与指向", kind: FACTORS_EXPORT_KIND_ALL, keyword: "高度" };
const emptyExportHits = filterFactorsExport(exportCatalog, emptyExportQuery);
const emptyMarkdown = formatFactorsExportMarkdown({ query: emptyExportQuery, hits: emptyExportHits });
const emptyCsv = formatFactorsExportCsv({ query: emptyExportQuery, hits: emptyExportHits });
expect(emptyExportHits.length === 0, "互斥筛选仍返回了工程表行");
expect(emptyMarkdown.includes("- 命中: 0 / 30") && emptyMarkdown.includes("| 编号 | 名称 | 分组 | 类别 | 参数 | 单位 | 状态 | 说明 |") && emptyMarkdown.includes("当前筛选没有命中授权因素。"), "零命中 Markdown 没有保留表头或诚实空结果");
expect(emptyMarkdown.includes("`simulated`") && emptyMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyMarkdown.includes("Stage F: not_met"), "零命中 Markdown 丢掉了诚实边界");
expect(emptyCsv.startsWith(`${FACTORS_EXPORT_CSV_HEADER.join(",")}\n`) && emptyCsv.includes("honesty,只读工程表,姿态与指向,全部,missing,missing,unverified,命中 0 / 30；筛选词 高度；当前筛选没有命中授权因素。simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。,simulated,unverified,not_satisfied,not_met") && emptyCsv.includes("当前筛选没有命中授权因素。"), "零命中 CSV 没有保留表头或诚实说明");

const escapedRow: FactorsExportRow = {
  key: "altitude",
  label: "轨道,高度",
  group: "轨道与光照",
  kind: "single_factor",
  path: "orbit.altitude_m.value",
  unit: "m",
  status: "unverified",
  note: "只改\"轨道\"高度\n第二行",
  marking: "simulated",
};
const escapedCsv = formatFactorsExportCsv({
  query: { group: FACTOR_FILTER_ALL, kind: FACTORS_EXPORT_KIND_ALL, keyword: "a,b\"c" },
  hits: [escapedRow],
});
expect(escapedCsv.includes("\"轨道,高度\""), "CSV 没有按 RFC 4180 转义逗号");
expect(escapedCsv.includes("\"只改\"\"轨道\"\"高度\n第二行\""), "CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedCsv.includes("\"命中 1 / 30；筛选词 a,b\"\"c；只读工程表，不排名。simulated / unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。\""), "CSV 没有转义筛选词里的逗号或双引号");

const pipeMarkdown = formatFactorsExportMarkdown({
  query: allExportQuery,
  hits: [{ ...escapedRow, label: "轨道|高度", note: "只改|轨道高度" }],
});
expect(pipeMarkdown.includes("轨道\\|高度") && pipeMarkdown.includes("只改\\|轨道高度"), "Markdown 没有转义管道符");
expect(!pipeMarkdown.includes("| 轨道|高度 |"), "Markdown 管道符把表格列拆开了");

const accessPublished = JSON.parse(readFileSync(join(fixtures, "imaging-access.json"), "utf8")) as {
  scheme_id: string;
  access_id: string;
  frozen_identity: string;
  lighting: { label: string; verdict: string; geometry_reachable: boolean };
  summary: { settle_time_s: number; sample_generation_w: number };
  beats: unknown[];
  samples: Array<{ time_s: number; phase: string }>;
  orbit: { semi_major_axis_m: number };
};
expect(accessExportMarkdownFilename() === ACCESS_EXPORT_MARKDOWN_FILENAME && ACCESS_EXPORT_MARKDOWN_FILENAME === "indigit-sat-access.md", "过境 Markdown 下载文件名不是 indigit-sat-access.md");
expect(accessExportCsvFilename() === ACCESS_EXPORT_CSV_FILENAME && ACCESS_EXPORT_CSV_FILENAME === "indigit-sat-access.csv", "过境 CSV 下载文件名不是 indigit-sat-access.csv");
const accessMarkdown = formatAccessExportMarkdown(accessPublished);
const accessCsv = formatAccessExportCsv(accessPublished);
expect(accessMarkdown.startsWith("# 成像过境只读摘要\n"), "过境 Markdown 标题不对");
expect(accessMarkdown.includes(`- 方案: ${accessPublished.scheme_id}`) && accessMarkdown.includes(`- 访问: ${accessPublished.access_id}`), "过境 Markdown 没有抄下已发表方案或访问标识");
expect(accessMarkdown.includes(accessPublished.frozen_identity) && accessMarkdown.includes(JSON.stringify(accessPublished.orbit.semi_major_axis_m)), "过境 Markdown 没有抄下冻结身份或已发表半长轴");
expect(accessMarkdown.includes(JSON.stringify(accessPublished.summary.settle_time_s)) && accessMarkdown.includes(accessPublished.lighting.label), "过境 Markdown 没有抄下稳住时刻或光照结论");
expect(accessMarkdown.includes("| wide |") && accessMarkdown.includes("| cruise_before |") && accessMarkdown.includes(JSON.stringify(accessPublished.samples[0]?.time_s ?? Number.NaN)), "过境 Markdown 没有抄下播放窗口或采样明细");
expect(accessMarkdown.includes(ACCESS_EXPORT_FRAME_NOTE) && accessMarkdown.includes("不冒充 ECEF") && accessMarkdown.includes("不虚构历元"), "过境 Markdown 没有写下轨道系诚实说明");
expect(accessMarkdown.includes("`simulated`") && accessMarkdown.includes("`unverified`") && accessMarkdown.includes("SAT-REQ-007: not_satisfied") && accessMarkdown.includes("Stage F: not_met"), "过境 Markdown 丢掉了诚实边界");
expect(accessMarkdown.includes(ACCESS_EXPORT_HONESTY) && accessMarkdown.includes("- 历元: missing"), "过境 Markdown 丢掉了诚实边界句或把历元写成了已发表值");
expect(!accessMarkdown.includes("measured") && !accessMarkdown.includes("已验证") && !accessMarkdown.includes("ECEF坐标"), "过境 Markdown 写成了测量、已验证或 ECEF");
expect(!/\d{4}-\d{2}-\d{2}/.test(accessMarkdown) && !accessMarkdown.includes("/agent") && !accessMarkdown.includes("workbench/public"), "过境 Markdown 写入了时间戳或绝对路径");
expect(accessCsv.startsWith(`${ACCESS_EXPORT_CSV_HEADER.join(",")}\n`), "过境 CSV 表头不对");
expect(accessCsv.includes(`summary,settle,稳住中点摘要,${JSON.stringify(accessPublished.summary.settle_time_s)}`), "过境 CSV 没有抄下稳住中点摘要");
expect(accessCsv.includes("beat,wide,") && accessCsv.includes(`sample,1,`) && accessCsv.includes(accessPublished.lighting.verdict), "过境 CSV 没有抄下窗口、采样或光照判定");
expect(accessCsv.includes("honesty,只读摘要,") && accessCsv.includes(ACCESS_EXPORT_FRAME_NOTE) && accessCsv.includes("SAT-REQ-007: not_satisfied") && accessCsv.includes("Stage F: not_met"), "过境 CSV 没有诚实说明行或轨道系说明");
expect(accessCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === ACCESS_EXPORT_CSV_HEADER.length), "过境 CSV 有行列数与表头不一致");
expect(formatAccessExportMarkdown(accessPublished) === accessMarkdown, "同一份过境 Markdown 两次格式化结果不一致");
expect(formatAccessExportCsv(accessPublished) === accessCsv, "同一份过境 CSV 两次格式化结果不一致");

const emptyAccessMarkdown = formatAccessExportMarkdown(null);
const emptyAccessCsv = formatAccessExportCsv({});
expect(emptyAccessMarkdown.includes(`- 方案: ${ACCESS_EXPORT_MISSING}`) && emptyAccessMarkdown.includes(`| \`semi_major_axis_m\` | ${ACCESS_EXPORT_MISSING} |`), "空过境 Markdown 没有把缺值保持 missing");
expect(emptyAccessMarkdown.includes("| missing | missing | missing | missing | missing | missing | missing | missing |") && emptyAccessMarkdown.includes(ACCESS_EXPORT_HONESTY), "空过境 Markdown 没有保留窗口表头或诚实边界");
expect(emptyAccessMarkdown.includes(ACCESS_EXPORT_FRAME_NOTE) && emptyAccessMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyAccessMarkdown.includes("Stage F: not_met"), "空过境 Markdown 丢掉了轨道系说明或阶段边界");
expect(!emptyAccessMarkdown.includes("6978137") && !emptyAccessMarkdown.includes("scheme-b"), "空过境 Markdown 编造了未发表轨道根数或方案标识");
expect(emptyAccessCsv.startsWith(`${ACCESS_EXPORT_CSV_HEADER.join(",")}\n`) && emptyAccessCsv.includes("honesty,只读摘要,"), "空过境 CSV 没有保留表头或诚实说明");
expect(emptyAccessCsv.includes("历元 missing") && emptyAccessCsv.includes("simulated") && emptyAccessCsv.includes("unverified") && emptyAccessCsv.includes("not_satisfied") && emptyAccessCsv.includes("not_met"), "空过境 CSV 丢掉了历元缺失或诚实列");
expect(emptyAccessCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === ACCESS_EXPORT_CSV_HEADER.length), "空过境 CSV 行列数与表头不一致");

const missingAccess = {
  scheme_id: "scheme-b",
  lighting: { label: "几何可达" },
  summary: { off_nadir_rad: 0.5 },
  beats: [{ id: "wide" }],
  samples: [{ time_s: 0, phase: "cruise_before" }],
};
const missingAccessMarkdown = formatAccessExportMarkdown(missingAccess);
const missingAccessCsv = formatAccessExportCsv(missingAccess);
expect(missingAccessMarkdown.includes("- 访问: missing") && missingAccessMarkdown.includes("| `settle_time_s` | missing |") && missingAccessMarkdown.includes("| `sample_generation_w` | missing |"), "缺值过境 Markdown 没有保持 missing");
expect(missingAccessMarkdown.includes("| wide | missing | missing | missing | missing | missing | missing | missing |"), "缺值窗口没有把未发表字段保持 missing");
expect(missingAccessCsv.includes("summary,settle,稳住中点摘要,missing,missing,missing,missing,missing,missing,missing,missing,0.5"), "缺值过境 CSV 没有保持 missing 或抄下已发表离底角");
expect(!missingAccessMarkdown.includes("4531.5904944846025") && !missingAccessCsv.includes("imaging-access-b"), "缺值过境导出编造了未发表时刻或访问标识");

const pipeAccessMarkdown = formatAccessExportMarkdown({
  lighting: { label: "几何|可达" },
  beats: [{ id: "wide", label: "远景|窗口" }],
  samples: [{ phase_label: "巡航|过境前" }],
});
expect(pipeAccessMarkdown.includes("几何\\|可达") && pipeAccessMarkdown.includes("远景\\|窗口") && pipeAccessMarkdown.includes("巡航\\|过境前"), "过境 Markdown 没有转义管道符");
expect(!pipeAccessMarkdown.includes("| 几何|可达 |") && !pipeAccessMarkdown.includes("| 远景|窗口 |"), "过境 Markdown 管道符把表格列拆开了");

const accessDoc = parseAccessDocument(JSON.parse(readFileSync(join(fixtures, "imaging-access.json"), "utf8")));
const mapped = frameToThree([1_000_000, 2_000_000, 3_000_000]);
expect(mapped.x === 1_000_000 && mapped.y === 3_000_000 && mapped.z === -2_000_000, "frameToThree 没有按 frame→Three 轴映射");
const midSample = accessDoc.samples[Math.min(3, accessDoc.samples.length - 1)];
expect(midSample !== undefined, "成像过境夹具没有足够样本做插值边界单测");
if (midSample) {
  const midTime = midSample.time_s;
  const bracket = samplesAround(accessDoc.samples, midTime);
  expect(bracket.a.time_s <= midTime && midTime <= bracket.b.time_s, "samplesAround 没有把目标时刻括在相邻样本之间");
  const beatIdx = beatIndexForTime(accessDoc, midTime, 0);
  expect(beatIdx >= 0 && beatIdx < accessDoc.beats.length, "beatIndexForTime 没有落到已发表拍索引");
  const readout = readoutLines(midSample);
  expect(readout.length >= 2 && readout.some((line) => line.includes("不是轨道平均账本")), "readoutLines 丢掉了样本读数或诚实说明");
  const clock = { beat: beatIdx, elapsed: 0 };
  const stepped = stepSample(accessDoc, clock, 1);
  expect(typeof stepped === "boolean", "stepSample 没有返回是否移动");
}
expect(typeof caseSection === "function" && typeof factorSection === "function", "render-audit-views 门面没有导出 caseSection 或 factorSection");
const accessMathSource = readFileSync(join(workbench, "src/access-view-math.ts"), "utf8");
expect(
  accessMathSource.includes("export function samplesAround") &&
    accessMathSource.includes("export function readoutLines") &&
    !accessMathSource.includes("document") &&
    !accessMathSource.includes("HTMLElement"),
  "access-view-math 没有导出纯数学助手或仍依赖 DOM",
);
const mainExportsSource = readFileSync(join(workbench, "src/main-exports.ts"), "utf8");
const secondaryLoadersSource = readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8");
expect(
  mainExportsSource.includes("export function bindLaunchExport") &&
    mainExportsSource.includes("lazyImport") &&
    mainExportsSource.includes("remountLaunchExportBar") &&
    !mainExportsSource.includes("loadLaunchInto"),
  "main-exports 没有把导出条绑定与次级夹具加载拆开",
);
expect(
  secondaryLoadersSource.includes("export async function loadLaunchInto") &&
    secondaryLoadersSource.includes("export async function loadReferenceInto") &&
    secondaryLoadersSource.includes("remountLaunchExportBar") &&
    secondaryLoadersSource.includes("fetchFixtureText"),
  "main-secondary-loaders 没有导出次级夹具懒加载或复用导出条重挂",
);
const conductanceNetworkParseSource = readFileSync(join(workbench, "src/ui/conductance-network-export-parse.ts"), "utf8");
const conductanceNetworkExportSource = readFileSync(join(workbench, "src/ui/conductance-network-export.ts"), "utf8");
expect(
  conductanceNetworkParseSource.includes("export function publishedRecord") &&
    conductanceNetworkParseSource.includes("parseCompare") &&
    conductanceNetworkParseSource.includes("export interface ConductanceNetworkExportRecord") &&
    !conductanceNetworkParseSource.includes("document") &&
    !conductanceNetworkParseSource.includes("formatConductanceNetworkExportMarkdown"),
  "conductance-network-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  conductanceNetworkExportSource.includes("formatConductanceNetworkExportMarkdown") &&
    conductanceNetworkExportSource.includes('from "./conductance-network-export-parse.ts"') &&
    !conductanceNetworkExportSource.includes("parseCompare"),
  "conductance-network-export 没有拆出格式化门面，或仍内联 parseCompare",
);
const validationParseSource = readFileSync(join(workbench, "src/ui/validation-export-parse.ts"), "utf8");
const validationExportSource = readFileSync(join(workbench, "src/ui/validation-export.ts"), "utf8");
expect(
  validationParseSource.includes("export function publishedRecord") &&
    validationParseSource.includes("parseValidationRecord") &&
    validationParseSource.includes("export interface ValidationExportRecord") &&
    !validationParseSource.includes("document") &&
    !validationParseSource.includes("formatValidationExportMarkdown"),
  "validation-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  validationExportSource.includes("formatValidationExportMarkdown") &&
    validationExportSource.includes('from "./validation-export-parse.ts"') &&
    !validationExportSource.includes("parseValidationRecord"),
  "validation-export 没有拆出格式化门面，或仍内联 parseValidationRecord",
);
const geometryParseSource = readFileSync(join(workbench, "src/ui/geometry-export-parse.ts"), "utf8");
const geometryExportGateSource = readFileSync(join(workbench, "src/ui/geometry-export.ts"), "utf8");
expect(
  geometryParseSource.includes("export function geometryExportSideIdentity") &&
    geometryParseSource.includes("export function geometryExportPublishedValue") &&
    geometryParseSource.includes("export function geometrySchemeCsvRecords") &&
    !geometryParseSource.includes("document") &&
    !geometryParseSource.includes("formatGeometryExportMarkdown") &&
    !geometryParseSource.includes("csvField"),
  "geometry-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  geometryExportGateSource.includes("formatGeometryExportMarkdown") &&
    geometryExportGateSource.includes('from "./geometry-export-parse.ts"') &&
    !geometryExportGateSource.includes("function sideIdentity") &&
    !geometryExportGateSource.includes("function publishedValue"),
  "geometry-export 没有拆出格式化门面，或仍内联 sideIdentity / publishedValue",
);
const coverageParseSource = readFileSync(join(workbench, "src/ui/coverage-export-parse.ts"), "utf8");
const coverageExportGateSource = readFileSync(join(workbench, "src/ui/coverage-export.ts"), "utf8");
expect(
  coverageParseSource.includes("export function publishedReport") &&
    coverageParseSource.includes("parseCoverageReport") &&
    coverageParseSource.includes("export interface CoverageExportReport") &&
    !coverageParseSource.includes("document") &&
    !coverageParseSource.includes("formatCoverageExportMarkdown") &&
    !coverageParseSource.includes("csvField"),
  "coverage-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  coverageExportGateSource.includes("formatCoverageExportMarkdown") &&
    coverageExportGateSource.includes('from "./coverage-export-parse.ts"') &&
    !coverageExportGateSource.includes("parseCoverageReport") &&
    !coverageExportGateSource.includes("function publishedReport"),
  "coverage-export 没有拆出格式化门面，或仍内联 parseCoverageReport",
);
const casesParseSource = readFileSync(join(workbench, "src/ui/cases-export-parse.ts"), "utf8");
const casesExportGateSource = readFileSync(join(workbench, "src/ui/cases-export.ts"), "utf8");
expect(
  casesParseSource.includes("export function caseSlots") &&
    casesParseSource.includes("export interface CaseExportSlot") &&
    !casesParseSource.includes("document") &&
    !casesParseSource.includes("formatCasesExportMarkdown") &&
    !casesParseSource.includes("csvField"),
  "cases-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  casesExportGateSource.includes("formatCasesExportMarkdown") &&
    casesExportGateSource.includes('from "./cases-export-parse.ts"') &&
    !casesExportGateSource.includes("function caseSlots") &&
    !casesExportGateSource.includes("function readCaseSlot"),
  "cases-export 没有拆出格式化门面，或仍内联 caseSlots",
);
const islParseSource = readFileSync(join(workbench, "src/ui/isl-export-parse.ts"), "utf8");
const islExportSource = readFileSync(join(workbench, "src/ui/isl-export.ts"), "utf8");
expect(
  islParseSource.includes("export function publishedReport") &&
    islParseSource.includes("parseISLReport") &&
    islParseSource.includes("export interface ISLExportReport") &&
    !islParseSource.includes("document") &&
    !islParseSource.includes("formatISLExportMarkdown"),
  "isl-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  islExportSource.includes("formatISLExportMarkdown") &&
    islExportSource.includes('from "./isl-export-parse.ts"') &&
    !islExportSource.includes("parseISLReport"),
  "isl-export 没有拆出格式化门面，或仍内联 parseISLReport",
);
const sweepTrendModelSource = readFileSync(join(workbench, "src/ui/sweep-trend-chart-model.ts"), "utf8");
const sweepTrendRenderSource = readFileSync(join(workbench, "src/ui/sweep-trend-chart.ts"), "utf8");
expect(
  sweepTrendModelSource.includes("export function buildSweepTrendChartModel") &&
    sweepTrendModelSource.includes("export function formatSvgNumber") &&
    sweepTrendModelSource.includes("export interface SweepTrendChartModel") &&
    !sweepTrendModelSource.includes("renderSweepTrendSvg") &&
    !sweepTrendModelSource.includes("escapeXml") &&
    !sweepTrendModelSource.includes("document"),
  "sweep-trend-chart-model 没有导出纯数据/坐标模型，或仍耦合 SVG 渲染",
);
expect(
  sweepTrendRenderSource.includes("renderSweepTrendSvg") &&
    sweepTrendRenderSource.includes('from "./sweep-trend-chart-model.ts"') &&
    !sweepTrendRenderSource.includes("function mapX") &&
    !sweepTrendRenderSource.includes("function axisTicks"),
  "sweep-trend-chart 没有拆出 SVG 渲染门面，或仍内联坐标映射",
);
const accessParseSource = readFileSync(join(workbench, "src/ui/access-export-parse.ts"), "utf8");
const accessExportGateSource = readFileSync(join(workbench, "src/ui/access-export.ts"), "utf8");
expect(
  accessParseSource.includes("export function accessExportIdentityFields") &&
    accessParseSource.includes("export function accessExportPublishedValue") &&
    accessParseSource.includes("export function accessExportSummaryCsvRecord") &&
    !accessParseSource.includes("document") &&
    !accessParseSource.includes("formatAccessExportMarkdown") &&
    !accessParseSource.includes("csvField"),
  "access-export-parse 没有导出纯解析助手或仍耦合 Markdown / CSV 格式化",
);
expect(
  accessExportGateSource.includes("formatAccessExportMarkdown") &&
    accessExportGateSource.includes('from "./access-export-parse.ts"') &&
    !accessExportGateSource.includes("function identityFields") &&
    !accessExportGateSource.includes("function publishedValue"),
  "access-export 没有拆出格式化门面，或仍内联 identity / publishedValue",
);

const escapedAccessCsv = formatAccessExportCsv({
  lighting: { label: "几何,可达\"差\n第二行" },
  beats: [{ id: "wide", label: "远景,窗口" }],
  samples: [{ phase_label: "巡航\"前", interval_load_name: "eclipse,load" }],
});
expect(escapedAccessCsv.includes("\"几何,可达\"\"差\n第二行\""), "过境 CSV 没有按 RFC 4180 转义逗号、双引号或换行");
expect(escapedAccessCsv.includes("\"远景,窗口\"") && escapedAccessCsv.includes("\"巡航\"\"前\"") && escapedAccessCsv.includes("\"eclipse,load\""), "过境 CSV 没有转义窗口或采样字段里的逗号或双引号");
expect(escapedAccessCsv.includes("summary,settle,") && escapedAccessCsv.includes("honesty,只读摘要,"), "过境 CSV 转义后没有保留记录");
expect(splitCsvLine(escapedAccessCsv.split("\n")[0] ?? "").length === ACCESS_EXPORT_CSV_HEADER.length, "过境 CSV 转义表头列数不对");

expect(
  geometryExportPublishedValue(1.25) === "1.25" &&
    geometryExportPublishedValue([]) === GEOMETRY_PARSE_MISSING &&
    geometryExportPublishedValue(true) === "true",
  "geometry-export-parse 没有把数字、空数组或布尔收成已发表文本",
);
expect(
  geometryExportSideIdentity(undefined).scheme_id === GEOMETRY_PARSE_MISSING &&
    geometryExportSideIdentity({ scheme: { output_marking: "simulated", scientific_status: "unverified" } }).output_marking === "simulated",
  "geometry-export-parse 没有把空侧或缺省诚实标记收成 missing",
);

const hottestPublished = parseCompare(readFileSync(join(fixtures, "case-hottest.txt"), "utf8"));
const coldestPublished = parseCompare(readFileSync(join(fixtures, "case-coldest.txt"), "utf8"));
const unpoweredPublished = parseCompare(readFileSync(join(fixtures, "case-unpowered.txt"), "utf8"));
const casesPublished = { hottest: hottestPublished, coldest: coldestPublished, unpowered: unpoweredPublished };
const casesParsed = casesPublishedSlots(casesPublished);
expect(
  casesParsed.length === 3 &&
    casesParsed[0]?.analysisCase === "hottest" &&
    casesParsed.some((slot) => slot.quantities.some((row) => row.name === "power_margin_w" && row.named !== CASES_PARSE_MISSING)),
  "cases-export-parse 没有按三槽位抄下已发表工况或对照量",
);
const emptyCasesParsed = casesPublishedSlots(null);
const sparseCasesParsed = casesPublishedSlots({ hottest: { compare: { analysis_case: "hottest", scheme_a: { id: "scheme-gap" } } } });
expect(
  emptyCasesParsed.length === 3 &&
    emptyCasesParsed.every((slot) => slot.analysisCase === CASES_PARSE_MISSING) &&
    sparseCasesParsed[0]?.schemeAId === "scheme-gap" &&
    sparseCasesParsed[0]?.schemeBId === CASES_PARSE_MISSING,
  "cases-export-parse 没有把空输入收成三槽 missing，或没保留已发表标识",
);
expect(casesExportMarkdownFilename() === CASES_EXPORT_MARKDOWN_FILENAME && CASES_EXPORT_MARKDOWN_FILENAME === "indigit-sat-cases.md", "工况 Markdown 下载文件名不是 indigit-sat-cases.md");
expect(casesExportCsvFilename() === CASES_EXPORT_CSV_FILENAME && CASES_EXPORT_CSV_FILENAME === "indigit-sat-cases.csv", "工况 CSV 下载文件名不是 indigit-sat-cases.csv");
const casesMarkdown = formatCasesExportMarkdown(casesPublished);
const casesCsv = formatCasesExportCsv(casesPublished);
expect(casesMarkdown.startsWith("# 命名工况只读摘要\n"), "工况 Markdown 标题不对");
expect(casesMarkdown.includes("- difference_class: `named_case`") && casesMarkdown.includes(CASES_EXPORT_CLASS_NOTE), "工况 Markdown 没有标出 named_case 或非单因素说明");
expect(casesMarkdown.includes("这不是单因素结论") && casesMarkdown.includes("也不是方案差值"), "工况 Markdown 没有写明不是单因素结论或方案差值");
expect(casesMarkdown.includes("## 最热") && casesMarkdown.includes("## 最冷") && casesMarkdown.includes("## 整轨断电"), "工况 Markdown 没有按已发表名称列出三份工况");
expect(casesMarkdown.includes("- analysis_case: hottest") && casesMarkdown.includes("- case_base: scheme-a") && casesMarkdown.includes("- case_base: scheme-b"), "工况 Markdown 没有抄下已发表工况编号或初态");
expect(casesMarkdown.includes(hottestPublished.schemeA.frozenIdentity) && casesMarkdown.includes(unpoweredPublished.schemeA.frozenIdentity), "工况 Markdown 没有抄下已发表冻结身份");
expect(casesMarkdown.includes("| radiator_emissivity | `radiators[0].ir_emissivity` | 0.5 | 1 | assumed |"), "工况 Markdown 没有抄下最热已发表假定因素");
expect(casesMarkdown.includes("| sunlit_load | `assumptions.sunlit_load_w.value` | 0 | W | assumed |"), "工况 Markdown 没有抄下整轨断电已发表负载");
expect(casesMarkdown.includes("| `power_margin_w` | W | simulated | 13.728951 | -1.694732 | -15.423683 |"), "工况 Markdown 没有抄下最热已发表功率裕度原文");
expect(casesMarkdown.includes("| `array_temperature_envelope_low_k` | K | simulated | missing | missing | missing |"), "工况 Markdown 没有把整轨断电缺失帆板低值保持 missing");
expect(casesMarkdown.includes("`simulated`") && casesMarkdown.includes("`unverified`") && casesMarkdown.includes("SAT-REQ-007: not_satisfied") && casesMarkdown.includes("Stage F: not_met"), "工况 Markdown 丢掉了诚实边界");
expect(casesMarkdown.includes(CASES_EXPORT_HONESTY), "工况 Markdown 丢掉了诚实边界句");
expect(!casesMarkdown.includes("measured") && !casesMarkdown.includes("已验证"), "工况 Markdown 写成了测量或已验证");
expect(!/\d{4}-\d{2}-\d{2}/.test(casesMarkdown) && !casesMarkdown.includes("/agent") && !casesMarkdown.includes("workbench/public"), "工况 Markdown 写入了时间戳或绝对路径");
expect(casesCsv.startsWith(`${CASES_EXPORT_CSV_HEADER.join(",")}\n`), "工况 CSV 表头不对");
expect(casesCsv.includes("case,hottest,最热,scheme-a,named_case,none,scheme-a,scheme-a-case-hottest,"), "工况 CSV 没有抄下最热已发表身份");
expect(casesCsv.includes("case,unpowered,整轨断电,scheme-b,named_case,none,scheme-b,scheme-b-case-unpowered,"), "工况 CSV 没有抄下整轨断电已发表身份");
expect(casesCsv.includes("13.728951,-1.694732,-15.423683"), "工况 CSV 没有抄下最热已发表功率裕度原文");
const casesCsvLines = casesCsv.trimEnd().split("\n");
const casesCsvHeader = splitCsvLine(casesCsvLines[0] ?? "");
const casesCsvCell = (line: string, name: string): string => splitCsvLine(line)[casesCsvHeader.indexOf(name)] ?? "";
expect(casesCsvCell(casesCsvLines[1] ?? "", "generated_power_w_base") === "43.728951" && casesCsvCell(casesCsvLines[1] ?? "", "generated_power_w_case") === "58.305268", "工况 CSV 最热发电列没有对上已发表原文");
expect(casesCsvCell(casesCsvLines[1] ?? "", "body_temperature_envelope_low_k_base") === "255.729250" && casesCsvCell(casesCsvLines[1] ?? "", "sunlit_load_w_case") === "60.000000", "工况 CSV 最热温度或日照负载列没有对上已发表原文");
expect(casesCsvCell(casesCsvLines[3] ?? "", "array_temperature_envelope_low_k_base") === CASES_EXPORT_MISSING && casesCsvCell(casesCsvLines[3] ?? "", "sunlit_load_w_case") === "0.000000", "工况 CSV 整轨断电缺值或负载列没有对上已发表原文");
expect(casesCsv.includes("honesty,只读摘要,") && casesCsv.includes(CASES_EXPORT_CLASS_NOTE) && casesCsv.includes("SAT-REQ-007: not_satisfied") && casesCsv.includes("Stage F: not_met"), "工况 CSV 没有诚实说明行或 named_case 边界");
expect(casesCsv.includes(",simulated,unverified,not_satisfied,not_met"), "工况 CSV 没有诚实列");
expect(casesCsvLines.every((line) => splitCsvLine(line).length === CASES_EXPORT_CSV_HEADER.length), "工况 CSV 有行列数与表头不一致");
expect(formatCasesExportMarkdown(casesPublished) === casesMarkdown, "同一份工况 Markdown 两次格式化结果不一致");
expect(formatCasesExportCsv(casesPublished) === casesCsv, "同一份工况 CSV 两次格式化结果不一致");

const emptyCasesMarkdown = formatCasesExportMarkdown(null);
const emptyCasesCsv = formatCasesExportCsv({});
expect(emptyCasesMarkdown.includes(`- analysis_case: ${CASES_EXPORT_MISSING}`) && emptyCasesMarkdown.includes("当前工况夹具未发表或尚未载入。"), "空工况 Markdown 没有把缺值保持 missing");
expect(emptyCasesMarkdown.includes("| missing | missing | missing | missing | missing |") && emptyCasesMarkdown.includes(CASES_EXPORT_HONESTY), "空工况 Markdown 没有保留因素表头或诚实边界");
expect(emptyCasesMarkdown.includes(CASES_EXPORT_CLASS_NOTE) && emptyCasesMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyCasesMarkdown.includes("Stage F: not_met"), "空工况 Markdown 丢掉了 named_case 说明或阶段边界");
expect(!emptyCasesMarkdown.includes("13.728951") && !emptyCasesMarkdown.includes("scheme-a-case-hottest"), "空工况 Markdown 编造了未发表功率裕度或派生方案");
expect(emptyCasesCsv.startsWith(`${CASES_EXPORT_CSV_HEADER.join(",")}\n`) && emptyCasesCsv.includes("honesty,只读摘要,"), "空工况 CSV 没有保留表头或诚实说明");
expect(emptyCasesCsv.includes("case,missing,missing,missing,missing,missing,"), "空工况 CSV 没有把未发表身份保持 missing");
expect(emptyCasesCsv.includes("simulated") && emptyCasesCsv.includes("unverified") && emptyCasesCsv.includes("not_satisfied") && emptyCasesCsv.includes("not_met"), "空工况 CSV 丢掉了诚实列");
expect(emptyCasesCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === CASES_EXPORT_CSV_HEADER.length), "空工况 CSV 行列数与表头不一致");

const missingCases = {
  hottest: {
    analysisCase: "hottest",
    analysisCaseLabel: "最热",
    caseBase: "scheme-a",
    differenceClass: "named_case",
    rows: [{ name: "power_margin_w", unit: "W", marking: "simulated", schemeA: { raw: "13.728951" }, schemeB: { raw: "missing" }, difference: { raw: "missing" } }],
    caseFactors: [{ factor: "albedo", path: "assumptions.albedo.value", value: "0.5", unit: "1", source: "assumed" }],
  },
};
const missingCasesMarkdown = formatCasesExportMarkdown(missingCases);
const missingCasesCsv = formatCasesExportCsv(missingCases);
expect(missingCasesMarkdown.includes("- 工况方案: missing") && missingCasesMarkdown.includes("| `power_margin_w` | W | simulated | 13.728951 | missing | missing |"), "缺值工况 Markdown 没有保持 missing 或抄下已发表初态功率裕度");
expect(missingCasesMarkdown.includes("- analysis_case: missing") && missingCasesMarkdown.includes("## 最冷"), "缺值工况 Markdown 没有把未载入工况保持 missing");
expect(missingCasesCsv.includes("13.728951,missing,missing") && missingCasesCsv.includes("albedo=0.5 1"), "缺值工况 CSV 没有保持 missing 或抄下已发表因素");
expect(!missingCasesMarkdown.includes("-1.694732") && !missingCasesCsv.includes("scheme-a-case-hottest"), "缺值工况导出编造了未发表工况功率裕度或派生方案");

const pipeCasesMarkdown = formatCasesExportMarkdown({
  hottest: {
    analysisCaseLabel: "最热|工况",
    caseFactors: [{ factor: "albedo|x", path: "assumptions.albedo.value", value: "0.5|1", unit: "1", source: "assumed" }],
    rows: [{ name: "power_margin_w", unit: "W|x", marking: "simulated", schemeA: { raw: "1|2" }, schemeB: { raw: "3" }, difference: { raw: "2" } }],
  },
});
expect(pipeCasesMarkdown.includes("最热\\|工况") && pipeCasesMarkdown.includes("albedo\\|x") && pipeCasesMarkdown.includes("0.5\\|1") && pipeCasesMarkdown.includes("1\\|2"), "工况 Markdown 没有转义管道符");
expect(!pipeCasesMarkdown.includes("| 最热|工况 |") && !pipeCasesMarkdown.includes("| albedo|x |"), "工况 Markdown 管道符把表格列拆开了");

const escapedCasesCsv = formatCasesExportCsv({
  hottest: {
    analysisCase: "hottest",
    analysisCaseLabel: "最热,工况",
    changedInputs: ["assumptions.albedo.value", "path,\"quoted\"\n第二行"],
    caseFactors: [{ factor: "albedo", path: "assumptions.albedo.value", value: "0.5", unit: "1", source: "assumed" }],
  },
});
expect(escapedCasesCsv.includes("\"最热,工况\""), "工况 CSV 没有按 RFC 4180 转义逗号");
expect(escapedCasesCsv.includes("\"assumptions.albedo.value path,\"\"quoted\"\"\n第二行\""), "工况 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedCasesCsv.includes("honesty,只读摘要,"), "工况 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedCasesCsv.split("\n")[0] ?? "").length === CASES_EXPORT_CSV_HEADER.length, "工况 CSV 转义表头列数不对");
expect(CASES_EXPORT_DIFFERENCE_CLASS === "named_case", "工况导出类别不是 named_case");

const geometrySchemeA = JSON.parse(readFileSync(join(fixtures, "scheme-a.json"), "utf8")) as unknown;
const geometrySchemeB = JSON.parse(readFileSync(join(fixtures, "scheme-b.json"), "utf8")) as unknown;
const geometryPublished = {
  scheme_a: {
    scheme: geometrySchemeA,
    gltf: JSON.parse(readFileSync(join(fixtures, "scheme-a.gltf"), "utf8")) as unknown,
    id: compare.schemeA.id,
    frozen_identity: compare.schemeA.frozenIdentity,
    source_sha256: compare.schemeA.sourceSha256,
  },
  scheme_b: {
    scheme: geometrySchemeB,
    gltf: JSON.parse(readFileSync(join(fixtures, "scheme-b.gltf"), "utf8")) as unknown,
    id: compare.schemeB.id,
    frozen_identity: compare.schemeB.frozenIdentity,
    source_sha256: compare.schemeB.sourceSha256,
  },
};
expect(geometryExportMarkdownFilename() === GEOMETRY_EXPORT_MARKDOWN_FILENAME && GEOMETRY_EXPORT_MARKDOWN_FILENAME === "indigit-sat-geometry.md", "几何 Markdown 下载文件名不是 indigit-sat-geometry.md");
expect(geometryExportCsvFilename() === GEOMETRY_EXPORT_CSV_FILENAME && GEOMETRY_EXPORT_CSV_FILENAME === "indigit-sat-geometry.csv", "几何 CSV 下载文件名不是 indigit-sat-geometry.csv");
const geometryMarkdown = formatGeometryExportMarkdown(geometryPublished);
const geometryCsv = formatGeometryExportCsv(geometryPublished);
expect(geometryMarkdown.startsWith("# 方案几何只读摘要\n"), "几何 Markdown 标题不对");
expect(geometryMarkdown.includes("- scheme_id: scheme-a") && geometryMarkdown.includes("- scheme_id: scheme-b"), "几何 Markdown 没有抄下已发表方案标识");
expect(geometryMarkdown.includes(compare.schemeA.frozenIdentity) && geometryMarkdown.includes(compare.schemeB.frozenIdentity), "几何 Markdown 没有抄下已发表冻结身份");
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

const provenanceSchemeA = JSON.parse(readFileSync(join(fixtures, "scheme-a.json"), "utf8")) as unknown;
const provenanceSchemeB = JSON.parse(readFileSync(join(fixtures, "scheme-b.json"), "utf8")) as unknown;
const provenanceItems = buildProvenance({
  compare,
  scheme_a: provenanceSchemeA,
  scheme_b: provenanceSchemeB,
} as ScreenFixture);
const provenancePublished = {
  items: provenanceItems,
  scheme_a: {
    id: compare.schemeA.id,
    frozen_identity: compare.schemeA.frozenIdentity,
    source_sha256: compare.schemeA.sourceSha256,
  },
  scheme_b: {
    id: compare.schemeB.id,
    frozen_identity: compare.schemeB.frozenIdentity,
    source_sha256: compare.schemeB.sourceSha256,
  },
  output_marking: compare.outputMarking,
  scientific_status: compare.scientificStatus,
};
expect(provenanceItems.length === PROVENANCE_EXPORT_ITEM_COUNT && PROVENANCE_EXPORT_ITEM_COUNT === 30, "已发表来源账本不是 30 项");
expect(provenanceExportMarkdownFilename() === PROVENANCE_EXPORT_MARKDOWN_FILENAME && PROVENANCE_EXPORT_MARKDOWN_FILENAME === "indigit-sat-provenance.md", "来源 Markdown 下载文件名不是 indigit-sat-provenance.md");
expect(provenanceExportCsvFilename() === PROVENANCE_EXPORT_CSV_FILENAME && PROVENANCE_EXPORT_CSV_FILENAME === "indigit-sat-provenance.csv", "来源 CSV 下载文件名不是 indigit-sat-provenance.csv");
const provenanceMarkdown = formatProvenanceExportMarkdown(provenancePublished);
const provenanceCsv = formatProvenanceExportCsv(provenancePublished);
expect(provenanceMarkdown.startsWith("# 来源账本只读摘要\n"), "来源 Markdown 标题不对");
expect(provenanceMarkdown.includes("- scheme_id: scheme-a") && provenanceMarkdown.includes("- scheme_id: scheme-b"), "来源 Markdown 没有抄下已发表方案标识");
expect(provenanceMarkdown.includes(compare.schemeA.frozenIdentity) && provenanceMarkdown.includes(compare.schemeB.frozenIdentity), "来源 Markdown 没有抄下已发表冻结身份");
expect(provenanceMarkdown.includes("| 1 | 轨道高度 | scheme-a |") && provenanceMarkdown.includes("升交点地方时 LTAN") && provenanceMarkdown.includes("蓄电池能量容量"), "来源 Markdown 没有抄下已发表来源条目");
expect(provenanceMarkdown.includes("| missing |") || provenanceMarkdown.includes(" | missing | "), "来源 Markdown 没有把不确定度缺值保持 missing");
expect(provenanceItems.every((item) => item.uncertainty === "缺失") && provenanceMarkdown.includes("missing") && !provenanceMarkdown.includes("| 缺失 |"), "来源 Markdown 没有把已发表缺失改写成 missing");
expect(provenanceMarkdown.includes("`simulated`") && provenanceMarkdown.includes("`unverified`") && provenanceMarkdown.includes("SAT-REQ-007: not_satisfied") && provenanceMarkdown.includes("Stage F: not_met"), "来源 Markdown 丢掉了诚实边界");
expect(provenanceMarkdown.includes(PROVENANCE_EXPORT_SCOPE_NOTE) && provenanceMarkdown.includes(PROVENANCE_EXPORT_HONESTY) && provenanceMarkdown.includes("不构成科学验收或实测认证"), "来源 Markdown 丢掉了离线夹具说明");
expect(!provenanceMarkdown.includes("measured") && !provenanceMarkdown.includes("已验证"), "来源 Markdown 写成了测量或已验证");
expect(!/\d{4}-\d{2}-\d{2}/.test(provenanceMarkdown) && !provenanceMarkdown.includes("/agent") && !provenanceMarkdown.includes("workbench/public"), "来源 Markdown 写入了时间戳或绝对路径");
expect(provenanceCsv.startsWith(`${PROVENANCE_EXPORT_CSV_HEADER.join(",")}\n`), "来源 CSV 表头不对");
expect(provenanceCsv.includes("scheme,missing,方案 A,scheme-a,") && provenanceCsv.includes(compare.schemeA.frozenIdentity), "来源 CSV 没有抄下方案 A 冻结身份");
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
expect(!emptyProvenanceMarkdown.includes("scheme-a") && !emptyProvenanceMarkdown.includes("54000") && !emptyProvenanceMarkdown.includes(compare.schemeA.frozenIdentity), "空来源 Markdown 编造了未发表方案标识或冻结身份");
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
expect(ORBIT_VIEWPORT_HONESTY_NOTE.includes("非 ECEF") && ORBIT_VIEWPORT_HONESTY_NOTE.includes("不编造历元"), "轨道视口说明没有写明非 ECEF 或不编造历元");
expect(ORBIT_VIEWPORT_HONESTY_NOTE.includes("只读仿真示意") && ORBIT_VIEWPORT_HONESTY_NOTE.includes("simulated") && ORBIT_VIEWPORT_HONESTY_NOTE.includes("unverified"), "轨道视口说明没有保持只读仿真与未验证");
expect(ORBIT_VIEWPORT_HONESTY_NOTE.includes("SAT-REQ-007: not_satisfied") && ORBIT_VIEWPORT_HONESTY_NOTE.includes("Stage F: not_met"), "轨道视口说明没有写下阶段边界");
expect(!ORBIT_VIEWPORT_HONESTY_NOTE.includes("measured") && !ORBIT_VIEWPORT_HONESTY_NOTE.includes("已验证"), "轨道视口说明把仿真写成了测量或已验证");
expect(GEOMETRY_VIEWPORT_HONESTY_NOTE.includes("不是轨道光照估算") && GEOMETRY_VIEWPORT_HONESTY_NOTE.includes("SAT-REQ-007: not_satisfied"), "方案几何视口说明没有保持显示光与阶段边界");

const schemeAFixture = JSON.parse(readFileSync(join(fixtures, "scheme-a.json"), "utf8")) as unknown;
const schemeBFixture = JSON.parse(readFileSync(join(fixtures, "scheme-b.json"), "utf8")) as unknown;
const schemeInputDiff = buildSchemeInputDiff({
  schemeA: schemeAFixture,
  schemeB: schemeBFixture,
  schemeAId: compare.schemeA.id,
  schemeBId: compare.schemeB.id,
  schemeASourceSha256: compare.schemeA.sourceSha256,
  schemeBSourceSha256: compare.schemeB.sourceSha256,
  schemeAFrozenIdentity: compare.schemeA.frozenIdentity,
  schemeBFrozenIdentity: compare.schemeB.frozenIdentity,
});
const altitudeDiff = schemeInputDiff.rows.find((row) => row.key === "orbit.altitude_m");
const ltanDiff = schemeInputDiff.rows.find((row) => row.key === "orbit.nodal_local_time_h");
expect(altitudeDiff?.schemeA === "500000" && altitudeDiff.schemeB === "600000" && altitudeDiff.unit === "m" && altitudeDiff.delta === "100000" && altitudeDiff.same === false, "轨道高度没有按已加载夹具写出中立差值 B − A");
expect(ltanDiff?.schemeA === "6" && ltanDiff.schemeB === "10.5" && ltanDiff.unit === "h" && ltanDiff.delta === "4.5" && ltanDiff.same === false, "升交点地方时 LTAN 没有按已加载夹具写出中立差值 B − A");
expect(schemeInputDiff.rows.every((row) => row.key !== "assumptions.iam_b0" && row.key !== "assumptions.line_loss_fraction" && row.key !== "assumptions.design_margin_fraction"), "缺省未写入的可选字段被编造成差异行");
expect(!schemeInputDiff.rows.some((row) => row.schemeA === "0" && row.key.includes("iam_b0")), "入射角修正缺省被写成 0");
const onlyDiffRows = filterSchemeInputDiffRows(schemeInputDiff.rows, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(onlyDiffRows.length === 2 && onlyDiffRows.every((row) => row.same === false), "仅差异筛选没有只保留真实差异行");
expect(onlyDiffRows.map((row) => row.key).join(",") === "orbit.altitude_m,orbit.nodal_local_time_h", "仅差异筛选没有按已提取字段顺序列出高度与 LTAN");
const allParamRows = filterSchemeInputDiffRows(schemeInputDiff.rows, SCHEME_INPUT_DIFF_VIEW_ALL);
expect(allParamRows.length === schemeInputDiff.rows.length && allParamRows.length > onlyDiffRows.length, "全部参数筛选没有保留已提取字段");
expect(allParamRows.some((row) => row.key === "assumptions.battery.energy_capacity_j" && row.same === true && row.delta === "0"), "全部参数没有保留相同的蓄电池容量，或相同数值差值不是中立 0");
expect(schemeInputDiff.identical === false, "方案 A 与方案 B 被误判为输入完全一致");
expect(schemeInputDiff.identityA.frozenIdentity === SCHEME_A_ID && schemeInputDiff.identityB.frozenIdentity === SCHEME_B_ID, "输入差异报告丢掉了方案 A 或方案 B 冻结身份");
expect(schemeInputDiff.identityA.sourceSha256 === compare.schemeA.sourceSha256 && schemeInputDiff.identityB.sourceSha256 === compare.schemeB.sourceSha256, "输入差异报告丢掉了方案源 SHA-256");

const missingSideDiff = buildSchemeInputDiff({
  schemeA: { id: "scheme-a", orbit: { altitude_m: { value: 500000, unit: "m" } } },
  schemeB: { id: "scheme-b", orbit: {} },
});
const missingAltitude = missingSideDiff.rows.find((row) => row.key === "orbit.altitude_m");
expect(missingAltitude?.schemeA === "500000" && missingAltitude.schemeB === SCHEME_INPUT_DIFF_MISSING && missingAltitude.delta === SCHEME_INPUT_DIFF_MISSING && missingAltitude.same === false, "一侧缺失的轨道高度没有保持缺失，或被填了默认值");
expect(!missingSideDiff.rows.some((row) => row.key === "orbit.nodal_local_time_h"), "两侧都没有的 LTAN 被编造成字段");

const identicalDiff = buildSchemeInputDiff({
  schemeA: schemeAFixture,
  schemeB: schemeAFixture,
  schemeAId: "scheme-a",
  schemeBId: "scheme-a",
  schemeAFrozenIdentity: SCHEME_A_ID,
  schemeBFrozenIdentity: SCHEME_A_ID,
});
expect(identicalDiff.identical === true && filterSchemeInputDiffRows(identicalDiff.rows, SCHEME_INPUT_DIFF_VIEW_DIFF).length === 0, "相同方案没有给出完全一致空状态所需的零差异行");
const identicalMarkdown = formatSchemeInputDiffMarkdown(identicalDiff, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(identicalMarkdown.includes(SCHEME_INPUT_DIFF_IDENTICAL_NOTE), "完全一致时 Markdown 没有中立空状态说明");

const diffMarkdown = formatSchemeInputDiffMarkdown(schemeInputDiff, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(diffMarkdown.startsWith("# 方案 A / B 输入参数差异\n"), "输入差异 Markdown 标题不对");
expect(diffMarkdown.includes("`scheme-a`") && diffMarkdown.includes("`scheme-b`"), "输入差异 Markdown 没有方案 A / B 标识");
expect(diffMarkdown.includes(SCHEME_A_ID) && diffMarkdown.includes(SCHEME_B_ID), "输入差异 Markdown 丢掉了冻结身份");
expect(diffMarkdown.includes(compare.schemeA.sourceSha256) && diffMarkdown.includes(compare.schemeB.sourceSha256), "输入差异 Markdown 丢掉了源 SHA-256");
expect(diffMarkdown.includes("| 轨道高度 | m | 500000 | 600000 | 100000 | 否 |"), "输入差异 Markdown 没有抄下高度差值");
expect(diffMarkdown.includes("| 升交点地方时 LTAN | h | 6 | 10.5 | 4.5 | 否 |"), "输入差异 Markdown 没有抄下 LTAN 差值");
expect(!diffMarkdown.includes("蓄电池容量"), "仅差异 Markdown 列出了相同参数");
expect(diffMarkdown.includes("`simulated`") && diffMarkdown.includes("`unverified`"), "输入差异 Markdown 丢掉了 simulated 或 unverified");
expect(diffMarkdown.includes("SAT-REQ-007: not_satisfied") && diffMarkdown.includes("Stage F: not_met"), "输入差异 Markdown 没有写下阶段边界");
expect(diffMarkdown.includes(SCHEME_INPUT_DIFF_HONESTY), "输入差异 Markdown 丢掉了诚实声明");
expect(!diffMarkdown.includes("measured") && !diffMarkdown.includes("已验证"), "输入差异 Markdown 把仿真写成了测量或已验证");
const allMarkdown = formatSchemeInputDiffMarkdown(schemeInputDiff, SCHEME_INPUT_DIFF_VIEW_ALL);
expect(allMarkdown.includes("蓄电池容量") && allMarkdown.includes("- 筛选: 全部参数"), "全部参数 Markdown 没有列出相同字段或筛选说明");
expect(formatSchemeInputDiffMarkdown(schemeInputDiff, SCHEME_INPUT_DIFF_VIEW_DIFF) === diffMarkdown, "同一份输入差异 Markdown 两次格式化结果不一致");

const pairOptions = batchPairDiffSchemeOptions(batch);
expect(pairOptions.map((item) => item.schemeId).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "两两差值没有列出四套已加载预设");
expect(BATCH_PAIR_DIFF_DEFAULT_BASE === "scheme-a" && BATCH_PAIR_DIFF_DEFAULT_COMPARE === "scheme-6u-dd", "两两差值默认方案不是 scheme-a 对 scheme-6u-dd");

const pairAto6u = buildBatchPairDiff(batch, "scheme-a", "scheme-6u-dd");
const pairAltitude = pairAto6u.rows.find((row) => row.key === "altitude_m");
const pairLtan = pairAto6u.rows.find((row) => row.key === "ltan_hours");
const pairMargin = pairAto6u.rows.find((row) => row.key === "power_margin_w");
expect(pairAto6u.sameScheme === false, "方案 A 对 6U 晨昏轨被误判为同一方案");
expect(pairAto6u.base.schemeId === "scheme-a" && pairAto6u.compare.schemeId === "scheme-6u-dd", "两两差值丢掉了默认方案标识");
expect(pairAto6u.base.frozenIdentity === SCHEME_A_ID && pairAto6u.compare.frozenIdentity === batch.rows[2]?.frozen_identity, "两两差值丢掉了冻结身份");
expect(pairAto6u.base.sourceSha256 === batch.rows[0]?.source_sha256 && pairAto6u.compare.sourceSha256 === batch.rows[2]?.source_sha256, "两两差值丢掉了源 SHA-256");
expect(pairAltitude?.base === "500000.000000" && pairAltitude.compare === "520000.000000" && pairAltitude.delta === "20000.000000" && pairAltitude.unit === "m", "轨道高度没有按已发表原文写出中立差值 对比 − 基准");
expect(pairLtan?.base === "6.000000" && pairLtan.compare === "6.000000" && pairLtan.delta === "0.000000", "相同 LTAN 没有保持中立零差值");
expect(pairMargin?.base === "13.728951" && pairMargin.compare === "10.646204" && pairMargin.delta === "-3.082747", "功率裕度没有按已发表原文写出中立差值 对比 − 基准");
expect(pairAto6u.rows.map((row) => row.key).join(",") === "altitude_m,ltan_hours,illumination_sunlit_fraction,eclipse_duration_s,array_generation_w,bus_load_w,power_margin_w,body_temperature_envelope_low_k,body_temperature_envelope_high_k,array_temperature_envelope_low_k,array_temperature_envelope_high_k", "两两差值没有只列出夹具里的数值指标");

const swappedIds = swapBatchPairDiffSelection({ baseId: "scheme-a", compareId: "scheme-6u-dd" });
expect(swappedIds.baseId === "scheme-6u-dd" && swappedIds.compareId === "scheme-a", "互换没有交换基准方案与对比方案");
const pair6uToA = buildBatchPairDiff(batch, swappedIds.baseId, swappedIds.compareId);
const swappedAltitude = pair6uToA.rows.find((row) => row.key === "altitude_m");
const swappedMargin = pair6uToA.rows.find((row) => row.key === "power_margin_w");
expect(swappedAltitude?.delta === "-20000.000000" && swappedMargin?.delta === "3.082747", "互换后差值没有改成相反符号");

const pairAtoB = buildBatchPairDiff(batch, "scheme-a", "scheme-b");
const pairArrayLow = pairAtoB.rows.find((row) => row.key === "array_temperature_envelope_low_k");
expect(pairArrayLow?.base === "305.188877" && pairArrayLow.compare === BATCH_PAIR_DIFF_MISSING && pairArrayLow.delta === BATCH_PAIR_DIFF_MISSING, "方案 B 帆板温度低值缺失没有保持缺失，或仍参与了减法");
expect(pairAtoB.rows.find((row) => row.key === "array_temperature_envelope_high_k")?.delta === "-65.205521", "方案 B 帆板温度高值没有按已发表原文写出差值");

const missingPairReport = parseBatchCompare(JSON.stringify({
  ...JSON.parse(batchText) as Record<string, unknown>,
  rows: batch.rows.map((row, index) => index === 0 ? { ...row, power_margin_w: "missing" } : row),
}));
const missingPair = buildBatchPairDiff(missingPairReport, "scheme-a", "scheme-b");
const missingMargin = missingPair.rows.find((row) => row.key === "power_margin_w");
expect(missingMargin?.base === BATCH_PAIR_DIFF_MISSING && missingMargin.compare === "-19.225324" && missingMargin.delta === BATCH_PAIR_DIFF_MISSING, "一侧缺失的功率裕度没有保持缺失，或被填了默认值");

const samePair = buildBatchPairDiff(batch, "scheme-a", "scheme-a");
expect(samePair.sameScheme === true, "同一方案没有给出同方案标记");
expect(samePair.rows.every((row) => row.delta === BATCH_PAIR_DIFF_MISSING), "同一方案仍计算了差值");
const sameMarkdown = formatBatchPairDiffMarkdown(samePair);
expect(sameMarkdown.includes(BATCH_PAIR_DIFF_SAME_NOTE), "同一方案 Markdown 没有中立提示");

const pairMarkdown = formatBatchPairDiffMarkdown(pairAto6u);
expect(pairMarkdown.startsWith("# 预设方案只读差值对照\n"), "两两差值 Markdown 标题不对");
expect(pairMarkdown.includes("`scheme-a`") && pairMarkdown.includes("`scheme-6u-dd`"), "两两差值 Markdown 没有方案标识");
expect(pairMarkdown.includes(SCHEME_A_ID) && pairMarkdown.includes(batch.rows[2]?.frozen_identity ?? ""), "两两差值 Markdown 丢掉了冻结身份");
expect(pairMarkdown.includes(batch.rows[0]?.source_sha256 ?? "") && pairMarkdown.includes(batch.rows[2]?.source_sha256 ?? ""), "两两差值 Markdown 丢掉了源 SHA-256");
expect(pairMarkdown.includes("| 轨道高度 | m | 500000.000000 | 520000.000000 | 20000.000000 |"), "两两差值 Markdown 没有抄下高度差值");
expect(pairMarkdown.includes("`simulated`") && pairMarkdown.includes("`unverified`"), "两两差值 Markdown 丢掉了 simulated 或 unverified");
expect(pairMarkdown.includes("SAT-REQ-007: not_satisfied") && pairMarkdown.includes("Stage F: not_met"), "两两差值 Markdown 没有写下阶段边界");
expect(pairMarkdown.includes(BATCH_PAIR_DIFF_HONESTY), "两两差值 Markdown 丢掉了诚实声明");
expect(!pairMarkdown.includes("measured") && !pairMarkdown.includes("已验证") && !pairMarkdown.includes("最佳方案") && !pairMarkdown.includes("评分"), "两两差值 Markdown 把仿真写成了测量、已验证或排名");
expect(formatBatchPairDiffMarkdown(pairAto6u) === pairMarkdown, "同一份两两差值 Markdown 两次格式化结果不一致");
const missingPairMarkdown = formatBatchPairDiffMarkdown(pairAtoB);
expect(missingPairMarkdown.includes("| 帆板温度包络低值 | K | 305.188877 | 缺失 | 缺失 |"), "两两差值 Markdown 没有把缺失帆板温度低值保持为缺失");

const deltaAll = formatCompareDeltaMarkdown(compare, COMPARE_FOCUS_ALL);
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
expect(formatCompareDeltaMarkdown(compare, COMPARE_FOCUS_ALL) === deltaAll, "同一份关键差值摘要两次格式化结果不一致");

const deltaOrbit = formatCompareDeltaMarkdown(compare, COMPARE_FOCUS_ORBIT);
expect(deltaOrbit.includes("- 维度范围: 轨道") && deltaOrbit.startsWith("# 关键差值摘要 · 轨道\n"), "轨道聚焦摘要没有写明轨道范围");
expect(deltaOrbit.includes("`illumination_sunlit_fraction`") && deltaOrbit.includes("`eclipse_duration_s`"), "轨道聚焦摘要没有列出日照分数或地影时长");
expect(!deltaOrbit.includes("`power_margin_w`") && !deltaOrbit.includes("`array_generation_w`") && !deltaOrbit.includes("`body_temperature_envelope_low_k`"), "轨道聚焦摘要列出了其他维度的直读项");
expect(compareDeltaKeyNames(COMPARE_FOCUS_ORBIT).join(",") === "illumination_sunlit_fraction,eclipse_duration_s", "轨道聚焦没有只保留轨道直读项");

const deltaEnergy = formatCompareDeltaMarkdown(compare, COMPARE_FOCUS_ENERGY);
expect(deltaEnergy.includes("- 维度范围: 能源") && deltaEnergy.includes("`array_generation_w`") && deltaEnergy.includes("`power_margin_w`"), "能源聚焦摘要没有列出发电或功率裕度");
expect(!deltaEnergy.includes("`illumination_sunlit_fraction`") && !deltaEnergy.includes("`body_temperature_envelope_low_k`"), "能源聚焦摘要列出了其他维度的直读项");

const deltaThermal = formatCompareDeltaMarkdown(compare, COMPARE_FOCUS_THERMAL);
expect(deltaThermal.includes("- 维度范围: 热") && deltaThermal.includes("`body_temperature_envelope_low_k`") && deltaThermal.includes("`array_temperature_envelope_high_k`"), "热聚焦摘要没有列出温度包络");
expect(!deltaThermal.includes("`illumination_sunlit_fraction`") && !deltaThermal.includes("`power_margin_w`"), "热聚焦摘要列出了其他维度的直读项");
expect(deltaThermal.includes("missing"), "热聚焦摘要没有把缺值保持为 missing");

const deltaAttitude = formatCompareDeltaMarkdown(compare, COMPARE_DELTA_FOCUS_ATTITUDE);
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

const summaryExportFormatSource = readFileSync(join(workbench, "src/ui/summary-export-format.ts"), "utf8");
expect(summaryExportFormatSource.includes("export function publishedText") && summaryExportFormatSource.includes("export function publishedMissingText") && summaryExportFormatSource.includes("export function markdownCell") && summaryExportFormatSource.includes("export function asRecord") && summaryExportFormatSource.includes("export function asArray"), "共享摘要格式模块没有导出纯逻辑助手");
expect(!summaryExportFormatSource.includes("document") && !summaryExportFormatSource.includes("window") && !summaryExportFormatSource.includes("HTMLElement") && !summaryExportFormatSource.includes("three") && !summaryExportFormatSource.includes("gltf-view") && !summaryExportFormatSource.includes("parseFloat") && !summaryExportFormatSource.includes("Number(") && !summaryExportFormatSource.includes("Math."), "共享摘要格式模块碰到了 DOM、三维库或浮点再解析");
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

const mainSource = `${readFileSync(join(workbench, "src/main.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-exports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-three-viewports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-view-state.ts"), "utf8")}`;
const lazyExportBindSource = readFileSync(join(workbench, "src/lazy-export-bind.ts"), "utf8");
expect(mainSource.includes('from "./lazy-export-bind.ts"') && mainSource.includes("lazyImport") && mainSource.includes("mountTextExportIfCurrent") && mainSource.includes("createOnceLazyMount"), "主入口没有复用共享懒加载绑定");
expect(lazyExportBindSource.includes("pending = undefined") && lazyExportBindSource.includes("不写出替代摘要") && !lazyExportBindSource.includes("export-bar") && !lazyExportBindSource.includes("import(") && !lazyExportBindSource.includes("summary-export-bar"), "共享懒加载绑定丢掉了失败重试或失败不写替代摘要，或把导出模块拉进了共享绑定");
expect(mainSource.includes('import("./ui/geometry-export-bar.ts")') && mainSource.includes("treeViewNeedsGltf") && mainSource.includes("createOnceLazyMount"), "方案几何摘要没有在需要 glTF 的视图按需加载");
expect(mainSource.includes('import("./ui/provenance-export-bar.ts")') && mainSource.includes('tree === "basis"') && mainSource.includes("bindProvenanceExport"), "来源账本摘要没有在依据视图按需加载");
expect(mainSource.includes('import("./ui/launch-export-bar.ts")') && mainSource.includes('tree === "launch"') && mainSource.includes("bindLaunchExport"), "发射约束摘要没有在发射约束视图按需加载");
expect(mainSource.includes('import("./ui/coverage-export-bar.ts")') && mainSource.includes('tree === "coverage"') && mainSource.includes("bindCoverageExport"), "覆盖与重访摘要没有在覆盖视图按需加载");
expect(mainSource.includes('import("./ui/isl-export-bar.ts")') && mainSource.includes('tree === "isl"') && mainSource.includes("bindISLExport"), "星间视线摘要没有在星间视线视图按需加载");
expect(mainSource.includes('import("./ui/reference-eclipse-export-bar.ts")') && mainSource.includes('tree === "records"') && mainSource.includes("bindReferenceEclipseExport"), "地影参考摘要没有在账本与记录视图按需加载");
expect(mainSource.includes('import("./ui/validation-export-bar.ts")') && mainSource.includes('tree === "validation"') && mainSource.includes("bindValidationExport"), "验证清单摘要没有在验证清单视图按需加载");
expect(mainSource.includes('import("./ui/conductance-network-export-bar.ts")') && mainSource.includes('tree === "conductance-network"') && mainSource.includes("bindConductanceNetworkExport"), "导热网络摘要没有在导热网络视图按需加载");
const renderSource = readFileSync(join(workbench, "src/render.ts"), "utf8");
const branchSource = `${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}`;
const headerSource = readFileSync(join(workbench, "src/render-header.ts"), "utf8");
const nodesSource = readFileSync(join(workbench, "src/render-nodes.ts"), "utf8");
const provenancePaintSource = readFileSync(join(workbench, "src/render-provenance.ts"), "utf8");
const firstPaintSource = `${renderSource}\n${headerSource}\n${nodesSource}\n${provenancePaintSource}\n${readFileSync(join(workbench, "src/render-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-tree.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-texts.ts"), "utf8")}`;
const dispatchSource = `${firstPaintSource}\n${branchSource}`;
const secondaryFacadeSource = readFileSync(join(workbench, "src/render-secondary.ts"), "utf8");
const secondaryLaunchSource = readFileSync(join(workbench, "src/render-secondary-launch.ts"), "utf8");
const secondaryCoverageSource = readFileSync(join(workbench, "src/render-secondary-coverage.ts"), "utf8");
const secondaryIslSource = readFileSync(join(workbench, "src/render-secondary-isl.ts"), "utf8");
const secondaryValidationSource = readFileSync(join(workbench, "src/render-secondary-validation.ts"), "utf8");
const secondaryNetworkSource = readFileSync(join(workbench, "src/render-secondary-network.ts"), "utf8");
const secondarySharedSource = readFileSync(join(workbench, "src/render-secondary-shared.ts"), "utf8");
const secondarySource = `${secondaryFacadeSource}\n${secondaryLaunchSource}\n${secondaryCoverageSource}\n${secondaryIslSource}\n${secondaryValidationSource}\n${secondaryNetworkSource}\n${secondarySharedSource}`;
const loadFixtureSource = readFileSync(join(workbench, "src/load-fixture.ts"), "utf8");
expect(renderSource.includes('import("./render-branch.ts")') && renderSource.includes("lazyImport") && !renderSource.includes('import { createWorkbenchBranch } from "./render-branch.ts"') && (renderSource.includes('import type { AccessMount } from "./render-access.ts"') || nodesSource.includes('import type { AccessMount } from "./render-access.ts"')) && !firstPaintSource.includes("renderAccessSection") && !firstPaintSource.includes("renderAccessError") && renderSource.includes("ensureBranch") && renderSource.includes("ensureAccessViews"), "非首屏装配或成像过境没有用字符串字面量按需动态加载，或首屏渲染仍静态依赖 #access");
expect(branchSource.includes('import("./render-access.ts")') && branchSource.includes("lazyImport") && !branchSource.includes('from "./render-access.ts"') && branchSource.includes("ensureAccessViews") && branchSource.includes("ACCESS_VIEWS_FAILED_TEXT"), "成像过境没有在非首屏装配里按需动态加载，或加载失败没有诚实降级");
expect(dispatchSource.includes('import("./render-secondary.ts")') && dispatchSource.includes("lazyImport") && !dispatchSource.includes('from "./render-secondary.ts"'), "次级审计视图没有用字符串字面量按需动态加载");
expect(!renderSource.includes('from "./parse-launch.ts"') && !renderSource.includes('from "./parse-coverage.ts"') && !renderSource.includes('from "./parse-isl.ts"') && !renderSource.includes('from "./parse-validation.ts"') && !branchSource.includes('from "./parse-launch.ts"') && !branchSource.includes('from "./parse-coverage.ts"') && !branchSource.includes('from "./parse-isl.ts"') && !branchSource.includes('from "./parse-validation.ts"'), "首屏渲染仍静态依赖次级审计解析器");
expect(!mainSource.includes('from "./parse-launch.ts"') && !mainSource.includes('from "./parse-coverage.ts"') && !mainSource.includes('from "./parse-isl.ts"') && !mainSource.includes('from "./parse-validation.ts"') && !mainSource.includes('from "./render-secondary.ts"'), "主入口仍静态依赖次级审计解析器或渲染");
expect(!loadFixtureSource.includes("parse-launch") && !loadFixtureSource.includes("parse-coverage") && !loadFixtureSource.includes("parse-isl") && !loadFixtureSource.includes("parse-validation") && !loadFixtureSource.includes("render-secondary"), "首屏夹具读取拉入了次级审计解析器或渲染");
expect(!loadFixtureSource.includes("parse-batch-compare") && !loadFixtureSource.includes("parse-sweep") && !loadFixtureSource.includes("parse-sweep-grid") && !loadFixtureSource.includes("loadBatchCompare") && loadFixtureSource.includes('import("./parse-compare.ts")') && !loadFixtureSource.includes('from "./parse-compare.ts"'), "首屏夹具读取仍静态拉入对照解析或次级夹具加载");
expect(!mainSource.includes('from "./parse-compare.ts"') && mainSource.includes('import("./parse-compare.ts")') && !mainSource.includes('from "./partition.ts"') && mainSource.includes('import("./load-compare-fixture.ts")') && !mainSource.includes('from "./load-compare-fixture.ts"'), "主入口仍静态依赖主对照解析、对照分区或对照夹具加载");
expect(dispatchSource.includes('import("./partition.ts")') && !renderSource.includes('from "./partition.ts"') && !branchSource.includes('from "./partition.ts"') && renderSource.includes('import("./ui/provenance-summary.ts")') && provenancePaintSource.includes('import type { ProvenanceSummary } from "./ui/provenance-summary.ts"') && !renderSource.includes('from "./ui/provenance-summary.ts"'), "首屏渲染仍静态依赖对照分区或冻结基线摘要");
expect(mainSource.includes('import("./viewport-load.ts")') && mainSource.includes('import type { ViewportHandle } from "./viewport-load.ts"') && mainSource.split('from "./viewport-load.ts"').length === 2 && mainSource.includes('from "./load-gate.ts"'), "主入口仍静态依赖三维视口加载助手，或丢掉了加载代次");
expect(headerSource.includes('import("./ui/shortcut-help.ts")') && headerSource.includes('import type { ShortcutHelp } from "./ui/shortcut-help.ts"') && headerSource.split('from "./ui/shortcut-help.ts"').length === 2 && headerSource.includes("createShortcutHelpTrigger") && headerSource.includes("mountShortcutHelp"), "首屏渲染仍静态依赖快捷键帮助表，或丢掉了顶栏入口");
expect(secondarySource.includes('from "./parse-launch.ts"') && secondarySource.includes('from "./parse-coverage.ts"') && secondarySource.includes('from "./parse-isl.ts"') && secondarySource.includes('from "./parse-validation.ts"') && secondarySource.includes("launchLoaded") && secondarySource.includes("coverageLoaded") && secondarySource.includes("islLoaded") && secondarySource.includes("validationLoaded") && secondarySource.includes("networkLoaded"), "次级审计懒块没有接上解析器或五张视图");
expect(dispatchSource.includes("SECONDARY_AUDIT_LOADING_TEXT") && dispatchSource.includes("SECONDARY_AUDIT_FAILED_TEXT") && mainSource.includes("failLaunch") && mainSource.includes("void loadLaunchInto(view)"), "次级审计加载失败没有诚实降级或重试入口");
const auditViewsSource = readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8");
const auditCasesSource = readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8");
const auditFactorsSource = readFileSync(join(workbench, "src/render-factors-view.ts"), "utf8");
const auditViewsBundle = `${auditViewsSource}\n${auditCasesSource}\n${auditFactorsSource}\n${readFileSync(join(workbench, "src/render-audit-shared.ts"), "utf8")}`;
const auditSharedSource = readFileSync(join(workbench, "src/render-audit.ts"), "utf8");
expect(dispatchSource.includes('import("./render-audit-views.ts")') && dispatchSource.includes("lazyImport") && !renderSource.includes('from "./render-audit-views.ts"') && !branchSource.includes('from "./render-audit-views.ts"') && !renderSource.includes("caseSection,") && !renderSource.includes("factorSection,") && !firstPaintSource.includes('from "./render-cases-view.ts"') && !firstPaintSource.includes('from "./render-factors-view.ts"') && !firstPaintSource.includes('from "./render-audit-shared.ts"'), "工况与只改一项没有用字符串字面量按需动态加载");
expect(!mainSource.includes('from "./render-audit-views.ts"') && !mainSource.includes('from "./render-cases-view.ts"') && !mainSource.includes('from "./render-factors-view.ts"') && !mainSource.includes('from "./render-audit-shared.ts"') && mainSource.includes("ensureAuditViews") && mainSource.includes('tree === "compare"'), "主入口仍静态依赖工况或只改一项，或没有在对照层按需加载");
const mainOnlySource = readFileSync(join(workbench, "src/main.ts"), "utf8");
expect(mainOnlySource.includes('from "./main-exports.ts"') && mainOnlySource.includes('from "./main-secondary-loaders.ts"') && mainOnlySource.includes('from "./main-three-viewports.ts"') && mainOnlySource.includes('from "./main-view-state.ts"') && !mainOnlySource.includes("export async function loadLaunchInto") && !mainOnlySource.includes("function bindThreeViewports"), "主入口没有拆出 main-exports、main-secondary-loaders、main-three-viewports 或 main-view-state，或仍内联次级夹具加载");
expect(auditViewsSource.includes('export { caseSection } from "./render-cases-view.ts"') && auditViewsSource.includes('export { factorSection } from "./render-factors-view.ts"') && auditCasesSource.includes("export function caseSection") && auditFactorsSource.includes("export function factorSection") && auditViewsBundle.includes("factor-filter") && auditViewsBundle.includes("formatCasesExportMarkdown") && auditViewsBundle.includes("formatFactorsExportMarkdown"), "审计视图懒块没有接上工况、只改一项、筛选或导出");
expect(!auditSharedSource.includes("export function caseSection") && !auditSharedSource.includes("export function factorSection") && auditSharedSource.includes("export function quantitySheet") && auditSharedSource.includes("export function ledgerCard") && auditSharedSource.includes("export function supportingCards"), "共享审计辅助仍夹带工况或只改一项，或丢掉了对照与账本共用的表辅助");
expect(dispatchSource.includes("AUDIT_VIEWS_LOADING_TEXT") && dispatchSource.includes("AUDIT_VIEWS_FAILED_TEXT") && renderSource.includes("ensureAuditViews"), "工况与只改一项加载失败没有诚实降级或重试入口");
expect(dispatchSource.includes('import("./render-audit.ts")') && dispatchSource.includes("lazyImport") && !renderSource.includes('from "./render-audit.ts"') && !branchSource.includes('from "./render-audit.ts"') && renderSource.includes("ensureAuditRecords") && dispatchSource.includes("AUDIT_RECORDS_LOADING_TEXT") && dispatchSource.includes("AUDIT_RECORDS_FAILED_TEXT"), "账本审计没有用字符串字面量按需动态加载，或加载失败没有诚实降级");
expect(!mainSource.includes('from "./render-audit.ts"') && mainSource.includes('import("./render-audit.ts")') && mainSource.includes("ensureAuditRecords") && mainSource.includes('tree === "records"') && mainSource.includes("lazyImport"), "主入口仍静态依赖账本审计，或没有在账本与记录层按需加载");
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
expect(mainSource.includes('import("./trade-inspect.ts")') && !mainSource.includes('from "./trade-inspect.ts"') && detailViewsSource.includes('import("./trade-inspect.ts")') && !detailViewsSource.includes('from "./trade-inspect.ts"') && !renderSource.includes('from "./trade-inspect.ts"'), "对照悬停没有按需动态加载");
expect(dispatchSource.includes('import("./render-detail-views.ts")') && dispatchSource.includes("lazyImport") && !renderSource.includes('from "./render-detail-views.ts"') && !branchSource.includes('from "./render-detail-views.ts"') && renderSource.includes("ensureDetailViews") && dispatchSource.includes("DETAIL_VIEWS_LOADING_TEXT") && dispatchSource.includes("DETAIL_VIEWS_FAILED_TEXT"), "非首屏视图没有用字符串字面量按需动态加载，或加载失败没有诚实降级");
expect(!mainSource.includes('from "./render-detail-views.ts"') && mainSource.includes("ensureDetailViews") && mainSource.includes('tree === "geometry"'), "主入口仍静态依赖非首屏视图，或没有在方案几何等层按需加载");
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
  !firstPaintSource.includes('from "./render-secondary.ts"') &&
    !firstPaintSource.includes('from "./render-secondary-launch.ts"') &&
    !firstPaintSource.includes('from "./render-secondary-coverage.ts"') &&
    !firstPaintSource.includes('from "./render-secondary-isl.ts"') &&
    !firstPaintSource.includes('from "./render-secondary-validation.ts"') &&
    !firstPaintSource.includes('from "./render-secondary-network.ts"') &&
    !firstPaintSource.includes('from "./render-secondary-shared.ts"') &&
    !firstPaintSource.includes('from "./render-detail-views.ts"') &&
    !firstPaintSource.includes('from "./render-detail-geometry.ts"') &&
    !firstPaintSource.includes('from "./render-detail-basis.ts"') &&
    !firstPaintSource.includes('from "./render-detail-imaging.ts"') &&
    !firstPaintSource.includes('from "./render-detail-schemes.ts"') &&
    !firstPaintSource.includes('from "./render-detail-chrome.ts"') &&
    !mainSource.includes('from "./render-secondary-launch.ts"') &&
    !mainSource.includes('from "./render-detail-geometry.ts"') &&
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
const marginMeta = compareQuantityMeta(compare, "power_margin_w");
const eclipseMeta = compareQuantityMeta(compare, "eclipse_energy_margin_j");
expect(marginMeta.role === "system_total" && typeof marginMeta.sign === "string" && typeof marginMeta.owner === "string", "功率裕度没有从已发表账本取出角色、符号或所有者");
expect(typeof eclipseMeta.role === "string" && eclipseMeta.role.length > 0 && typeof eclipseMeta.owner === "string", "地影能量余量没有从已发表焦耳账取出角色或所有者");
expect(Object.keys(compareQuantityMeta(compare, "not_a_published_quantity")).length === 0, "未知对照量被编造了角色或所有者");
expect(currentCompareDeltaFocus() === COMPARE_FOCUS_ALL, "无 location 时关键差值聚焦没有回到全部");
expect(schemeInputDiffFilterStatus(SCHEME_INPUT_DIFF_VIEW_ALL) === "当前显示全部参数" && schemeInputDiffFilterStatus(SCHEME_INPUT_DIFF_VIEW_DIFF) === "当前显示仅差异", "输入差异筛选状态文案不对");
expect(isSchemeInputDiffViewId("diff") && isSchemeInputDiffViewId("all") && !isSchemeInputDiffViewId("rank") && !isSchemeInputDiffViewId(""), "输入差异视图标识没有拒绝未知值");
const identicalEmpty = schemeInputDiffEmptyState(identicalDiff, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(identicalEmpty.hidden === false && identicalEmpty.text === SCHEME_INPUT_DIFF_IDENTICAL_NOTE, "完全一致时空状态没有给出中立说明");
const changedEmpty = schemeInputDiffEmptyState(schemeInputDiff, SCHEME_INPUT_DIFF_VIEW_DIFF);
expect(changedEmpty.hidden === true && changedEmpty.text === "", "有差异时输入差异空状态没有收起");
expect(COMPARE_TABLE_METRICS.every((metric) => batchCompareMetricLabel(metric).length > 0), "四方案表列名有空标签");
expect(batchCompareMetricLabel("scheme") === "方案" && batchCompareMetricLabel("altitude_m") === "高度 m" && batchCompareMetricLabel("ltan_hours") === "LTAN h" && batchCompareMetricLabel("power_margin_w") === "功率裕度 W", "四方案表列名没有保持已发表中文标签");
const defaultPairIds = defaultBatchPairDiffIds(pairOptions);
expect(defaultPairIds.baseId === "scheme-a" && defaultPairIds.compareId === "scheme-6u-dd", "两两差值默认配对不是 scheme-a 对 scheme-6u-dd");
expect(defaultBatchPairDiffIds([]).baseId === BATCH_PAIR_DIFF_DEFAULT_BASE && defaultBatchPairDiffIds([]).compareId === BATCH_PAIR_DIFF_DEFAULT_COMPARE, "空方案列表没有回退默认配对标识");
expect(defaultBatchPairDiffIds([{ schemeId: "scheme-b" }]).baseId === "scheme-b" && defaultBatchPairDiffIds([{ schemeId: "scheme-b" }]).compareId === "scheme-b", "只有一套方案时没有用该方案作为两侧回退");
expect(batchPairDiffStatusText(pairAto6u).includes("方案") && batchPairDiffStatusText(pairAto6u).includes("对比 − 基准") && !batchPairDiffStatusText(pairAto6u).includes("排名"), "两两差值状态没有写明中立对照");
expect(batchPairDiffStatusText(samePair) === BATCH_PAIR_DIFF_SAME_NOTE, "同一方案对照没有给出中立相同说明");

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
  !firstPaintSource.includes('from "./render-compare.ts"') &&
    !firstPaintSource.includes('from "./render-compare-lead.ts"') &&
    !firstPaintSource.includes('from "./render-compare-batch.ts"') &&
    !firstPaintSource.includes('from "./render-compare-scan.ts"') &&
    !mainSource.includes('from "./render-compare.ts"') &&
    !mainSource.includes('from "./render-compare-lead.ts"') &&
    !mainSource.includes('from "./render-compare-batch-table.ts"') &&
    mainSource.includes('import("./render-compare.ts")'),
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

const schemeARecord = provenanceSchemeA as { orbit?: { altitude_m?: unknown }; body?: { size_m?: { x?: unknown } } };
const altitudeQuantity = readQuantity(schemeARecord.orbit?.altitude_m);
expect(altitudeQuantity !== null && altitudeQuantity.value === "500000" && altitudeQuantity.unit === "m" && altitudeQuantity.source === "assumed", "provenance-parse 没有从方案 A 已发表高度读出数值、单位或来源");
expect(readQuantity(null) === null && readQuantity({ value: 1, unit: "m" }) === null && readQuantity({ value: "500000", unit: "m", source: "assumed" }) === null, "provenance-parse 没有把缺字段或非数字高度保持缺失");
expect(numberText(6) === "6" && numberText("6") === "缺失" && numberText(undefined) === "缺失", "provenance-parse 没有把非数字保持缺失");
expect(vectorText([0, 1, 0]) === "[0, 1, 0]" && vectorText([0, "1", 0]) === "缺失" && vectorText("0,1,0") === "缺失", "provenance-parse 没有按已发表向量格式化，或把非数字向量写成了数");
expect(frozenState(compare.schemeA.frozenIdentity) === "已冻结" && frozenState("sha256:") === "未冻结" && frozenState("missing") === "未冻结", "provenance-parse 没有按 sha256 冻结身份判断已冻结");
expect(geometryRelation(provenanceSchemeA, provenanceSchemeB).includes("本体、帆板和散热面参数相同") && geometryRelation(null, provenanceSchemeB) === "几何参数缺失。", "geometryRelation 没有保持方案 A/B 几何相同说明或缺失边界");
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
  frozenIdentity: compare.schemeA.frozenIdentity,
  units: "m",
  bodyFrame: "nadir_body_axes",
  axisMap: "gltf_xyz = (body_x, -body_z, body_y)",
  colorNote: "颜色只用于区分零件",
  modelId: "sso-trade-estimate/v0",
  nodeNames: ["body"],
  materialNames: ["body_material"],
};
const readyLines = gltfReadyStatusLines(readyMeta);
expect(readyLines.includes("scientific_status unverified") && readyLines.includes("output_marking simulated") && readyLines.includes("geometry_authority parametric_scheme") && readyLines.includes(`frozen_identity ${compare.schemeA.frozenIdentity}`), "gltf-view-status 没有抄下已发表科学状态、仿真标记或冻结身份");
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
const accessStatus = accessViewportStatusText(accessDoc, "自然色影像是示意，simulated，未验证。");
expect(accessStatus.includes(`scientific_status ${accessDoc.scientific_status}`) && accessStatus.includes(`output_marking ${accessDoc.output_marking}`) && accessStatus.includes("读数用不晚于该时刻的 Go 样本") && accessStatus.includes("simulated"), "access-view-scene 没有抄下已发表科学状态、仿真标记或插值说明");
const playbackClock = createAccessClock();
let playbackDraws = 0;
const playback = createAccessPlayback({
  doc: accessDoc,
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
expect(playbackClock.beat !== startBeat || playbackClock.elapsed !== startElapsed || accessDoc.samples.length < 2, "access-view-playback 没有按已发表样本后退一步");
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

if (errors.length > 0) {
  for (const error of errors) console.error(error);
  process.exit(1);
}

console.log("unit checks ok: compare brief, factor filter, batch-compare export, batch-compare sort/row focus/column view/extrema, sweep export, sweep point focus/detail/markdown, sweep-grid parse/matrix/csv/normalize/detail/crosshair/markdown/copy, full engineering brief, sweep trend charts, provenance summary, three lazy load, compare lazy load, WebGL fallback, shortcut help, compare focus, metric copy, table scroll, factor filter summary, factors export, access export, access-view-math, round49 main split, render-audit-views facade, round50 conductance-network-export split, round51 render-compare split, round52 secondary and detail view split, round53 stage2 workbench split, cases export, geometry export, provenance export, launch export, coverage export, isl export, reference-eclipse export, validation export, conductance-network export, shared summary export format, shared summary export bar, lazy export bind, view hash, viewport reset, scheme input diff, batch pair diff, compare delta markdown and honesty notes");
