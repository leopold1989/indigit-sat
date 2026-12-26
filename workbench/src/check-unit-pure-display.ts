/**
 * 二维网格矩阵、指标清单、诚实声明、审计键与首屏标签的直接单元检查。
 * 导入生产纯逻辑模块本身，不经过导出门面。
 */
import { readFileSync } from "node:fs";
import { join } from "node:path";
import {
  CASE_VIEWS,
  FACTOR_VIEWS,
  caseKeyFromHash,
  casePanelId,
  caseTabId,
  caseView,
  factorKeyFromHash,
  factorPanelId,
  factorTabId,
  factorView,
  isCaseKey,
  isFactorKey,
} from "./audit-keys.ts";
import {
  DISPLAY_FIXTURE_NOTICE,
  GEOMETRY_AUTHORITY_NOTE,
  VIEWPORT_LIGHT_NOTE,
  differenceIntro,
  showsSimulatedBadge,
} from "./labels-first.ts";
import { parseCompare } from "./parse-compare.ts";
import { parseSweepGrid } from "./parse-sweep-grid.ts";
import {
  buildSweepGridMatrix,
  isSweepGridMetricId,
  moveSweepGridSelection,
  publishedSweepGridCell,
  sweepGridCrosshairKind,
  sweepGridExtremaIndexes,
  sweepGridExtremaLabel,
  sweepGridExtremaMarks,
  sweepGridFiniteRange,
  sweepGridHeaderCrosshair,
  sweepGridMetricLabel,
  sweepGridMetricUnit,
  sweepGridMetricValue,
  sweepGridNormalize,
  sweepGridPointAt,
} from "./sweep-grid-matrix.ts";
import { SWEEP_GRID_METRICS } from "./sweep-grid-metrics.ts";
import type { SweepGridPoint, SweepGridReport } from "./types.ts";
import { SWEEP_DETAIL_HONESTY } from "./ui/sweep-detail-honesty.ts";
import type { CheckUnitContext } from "./check-unit-shared.ts";
import { expect, fixtures, SCHEME_A_ID } from "./check-unit-shared.ts";

function throws(run: () => void, needle: string, message: string): void {
  try {
    run();
    expect(false, message);
  } catch (error) {
    const textMessage = error instanceof Error ? error.message : String(error);
    expect(textMessage.includes(needle), `${message}（实际: ${textMessage}）`);
  }
}

function gridPoint(partial: Partial<SweepGridPoint> & Pick<SweepGridPoint, "x_index" | "y_index">): SweepGridPoint {
  return {
    index: partial.y_index * 2 + partial.x_index,
    x_value: partial.x_index === 0 ? "500000.000000" : "600000.000000",
    y_value: partial.y_index === 0 ? "6.000000" : "12.000000",
    frozen_identity: SCHEME_A_ID,
    illumination_sunlit_fraction: "1.000000",
    eclipse_duration_s: "0.000000",
    array_generation_w: "43.728951",
    bus_load_w: "30.000000",
    power_margin_w: "13.728951",
    temp_min_c: "missing",
    temp_max_c: "missing",
    body_temperature_envelope_low_k: "255.729250",
    body_temperature_envelope_high_k: "260.176601",
    array_temperature_envelope_low_k: "305.188877",
    array_temperature_envelope_high_k: "305.188877",
    eclipse_energy_verdict: "carries",
    ...partial,
  };
}

function tinyGrid(points: SweepGridPoint[]): SweepGridReport {
  return {
    headline: "tiny",
    model_id: "sso-trade-estimate/v0",
    scientific_status: "unverified",
    output_marking: "simulated",
    node_kind: "ltan",
    baseline_name: "方案 A",
    baseline_id: "scheme-a",
    baseline_frozen_identity: SCHEME_A_ID,
    baseline_source_sha256: "sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47",
    x_param: "altitude_m",
    x_min: "500000.000000",
    x_max: "600000.000000",
    x_steps: 2,
    y_param: "ltan_hours",
    y_min: "6.000000",
    y_max: "12.000000",
    y_steps: 2,
    point_count: points.length,
    x_values: ["500000.000000", "600000.000000"],
    y_values: ["6.000000", "12.000000"],
    points,
    honesty: {
      output_marking: "simulated",
      scientific_status: "unverified",
      sat_req_007: "not_satisfied",
      stage_f: "not_met",
      note: "simulated",
    },
    notes: [],
  };
}

export function runCheckUnitPureDisplay(_ctx: CheckUnitContext): void {
  expect(SWEEP_GRID_METRICS.length === 5, "二维网格指标不是 5 项");
  expect(SWEEP_GRID_METRICS.map((metric) => metric.id).join(",") === "illumination_sunlit_fraction,eclipse_duration_s,power_margin_w,body_temperature_envelope_low_k,array_temperature_envelope_low_k", "二维网格指标顺序不对");
  expect(SWEEP_GRID_METRICS.map((metric) => metric.unit).join(",") === "1,s,W,K,K", "二维网格指标单位不对");
  expect(SWEEP_GRID_METRICS.map((metric) => metric.label).join(",") === "日照分数,地影时长 s,功率裕度 W,本体低 K,帆板低 K", "二维网格指标中文标签不对");
  expect(new Set(SWEEP_GRID_METRICS.map((metric) => metric.id)).size === 5, "二维网格指标 id 重复");
  expect(isSweepGridMetricId("power_margin_w") && isSweepGridMetricId("array_temperature_envelope_low_k"), "合法二维网格指标没有被识别");
  expect(!isSweepGridMetricId("") && !isSweepGridMetricId("array_generation_w") && !isSweepGridMetricId("POWER_MARGIN_W") && !isSweepGridMetricId("missing"), "非法二维网格指标被当成了合法指标");
  expect(sweepGridMetricLabel("power_margin_w") === "功率裕度 W" && sweepGridMetricUnit("eclipse_duration_s") === "s", "二维网格指标标签或单位没有按清单读取");
  expect(sweepGridMetricUnit("illumination_sunlit_fraction") === "1" && sweepGridMetricUnit("body_temperature_envelope_low_k") === "K", "日照分数或本体低值单位不对");

  expect(publishedSweepGridCell("") === "missing" && publishedSweepGridCell("missing") === "missing" && publishedSweepGridCell("13.728951") === "13.728951", "二维网格格子没有把空串或 missing 保持为 missing");
  expect(publishedSweepGridCell("0.000000") === "0.000000" && publishedSweepGridCell("-19.225324") === "-19.225324", "二维网格格子改写了已发表 0 或负值");
  expect(sweepGridFiniteRange([]) === null && sweepGridFiniteRange(["missing", "", "missing"]) === null, "空数组或全缺失没有返回空范围");
  expect(sweepGridFiniteRange(["NaN", "Infinity", "1e2", "13.72.0", "+1.000000"]) === null, "非已发表数字被算进了有限范围");
  const range = sweepGridFiniteRange(["0.000000", "missing", "2.000000", "-1.000000"]);
  expect(range !== null && range.min === -1 && range.max === 2 && range.count === 3, "有限范围没有忽略 missing，或没有计入负值");
  const equalRange = sweepGridFiniteRange(["1.000000", "1.000000"]);
  expect(equalRange !== null && equalRange.min === equalRange.max && equalRange.count === 2, "全相等范围没有保持同一最小最大");

  expect(sweepGridNormalize([]).length === 0, "空数组归一化没有保持空结果");
  expect(sweepGridNormalize(["missing", "", "NaN"]).every((value) => value === null), "全缺失或非法值归一化没有保持 null");
  expect(sweepGridNormalize(["1.000000", "1.000000"]).every((value) => value === 0), "全相等归一化没有落到统一 0");
  expect(sweepGridNormalize(["1.000000", "1.000000"]).every((value) => value !== null && Number.isFinite(value)), "全相等归一化出现了 NaN");
  const normalized = sweepGridNormalize(["0.000000", "1.000000", "2.000000", "missing", ""]);
  expect(normalized[0] === 0 && normalized[1] === 0.5 && normalized[2] === 1 && normalized[3] === null && normalized[4] === null, "归一化没有按有限值线性映射，或给缺失上了层次");
  expect(normalized.every((value) => value === null || Number.isFinite(value)), "归一化出现了 NaN");
  const negativeNorm = sweepGridNormalize(["-2.000000", "0.000000", "2.000000"]);
  expect(negativeNorm[0] === 0 && negativeNorm[1] === 0.5 && negativeNorm[2] === 1, "含负值的归一化没有按最小最大映射");

  expect(sweepGridExtremaIndexes(["missing", "missing"]).labeled === false && sweepGridExtremaMarks(["missing", "missing"]).every((mark) => mark === null), "无有效格时仍标注了极值");
  expect(sweepGridExtremaIndexes(["1.000000", "1.000000"]).labeled === false && sweepGridExtremaMarks(["1.000000", "1.000000"]).every((mark) => mark === null), "全相等时仍标注了最小或最大");
  const tied = sweepGridExtremaIndexes(["0.000000", "2.000000", "0.000000", "2.000000", "missing"]);
  expect(tied.labeled && tied.minIndexes.join(",") === "0,2" && tied.maxIndexes.join(",") === "1,3", "并列最小或最大没有全部标出");
  expect(sweepGridExtremaMarks(["0.000000", "1.000000", "2.000000", "missing"]).join(",") === "min,,max,", "极值标注没有按当前指标标出最小与最大");
  expect(sweepGridExtremaLabel("min") === "最小" && sweepGridExtremaLabel("max") === "最大" && sweepGridExtremaLabel(null) === "", "极值标注没有使用中立的最小或最大");
  expect(!["最优", "推荐", "最佳", "评分"].some((word) => sweepGridExtremaLabel("min").includes(word) || sweepGridExtremaLabel("max").includes(word)), "极值标注使用了主观排名词");

  const published = parseSweepGrid(readFileSync(join(fixtures, "sweep-grid-altitude-ltan.json"), "utf8"));
  expect(published.output_marking === "simulated" && published.scientific_status === "unverified" && published.node_kind === "ltan", "已发表网格丢掉了 simulated、unverified 或 ltan");
  expect(published.honesty.sat_req_007 === "not_satisfied" && published.honesty.stage_f === "not_met", "已发表网格改写了 SAT-REQ-007 或 Stage F");
  expect(sweepGridMetricValue(published.points[0]!, "power_margin_w") === "13.728951", "指标读取没有抄下方案 A 已发表功率裕度");
  expect(sweepGridMetricValue(published.points[5]!, "array_temperature_envelope_low_k") === "missing", "指标读取没有把帆板低值保持为 missing");
  const sunlit = buildSweepGridMatrix(published, "illumination_sunlit_fraction");
  expect(sunlit.xParam === "altitude_m" && sunlit.yParam === "ltan_hours" && sunlit.xValues.length === 5 && sunlit.yValues.length === 5, "矩阵轴参数或轴长不对");
  expect(sunlit.cells[0]?.[0] === "1.000000" && sunlit.cells[4]?.[4] === "0.632964", "矩阵没有按 y 行 x 列抄下已发表日照分数");
  expect(sunlit.equalFinite === false && sunlit.extrema.flat().includes("min") && sunlit.extrema.flat().includes("max"), "日照分数矩阵没有标出中立极值");
  const copiedX = sunlit.xValues;
  copiedX[0] = "mutated";
  expect(published.x_values[0] === "500000.000000", "矩阵轴值没有复制，改写了原报告");
  const arrayLow = buildSweepGridMatrix(published, "array_temperature_envelope_low_k");
  expect(arrayLow.cells[1]?.[0] === "missing" && arrayLow.intensities[1]?.[0] === null && arrayLow.extrema[1]?.[0] === null, "矩阵没有把 missing 保持为 missing，或给缺失上了层次");
  expect(!arrayLow.cells.flat().includes("0.000000") || arrayLow.cells[1]?.[0] !== "0.000000", "缺失帆板低值被填成了 0");

  const sparse = tinyGrid([
    gridPoint({ x_index: 0, y_index: 0, power_margin_w: "13.728951" }),
    gridPoint({ x_index: 1, y_index: 0, power_margin_w: "" }),
    gridPoint({ x_index: 0, y_index: 1, power_margin_w: "missing" }),
  ]);
  const sparseMatrix = buildSweepGridMatrix(sparse, "power_margin_w");
  expect(sparseMatrix.cells[0]?.[0] === "13.728951" && sparseMatrix.cells[0]?.[1] === "missing" && sparseMatrix.cells[1]?.[0] === "missing" && sparseMatrix.cells[1]?.[1] === "missing", "缺格或空串没有写成 missing");
  expect(sparseMatrix.intensities[1]?.[1] === null && sparseMatrix.equalFinite === true, "仅一格有效时没有视为全相等，或缺失格有了层次");
  expect(sparseMatrix.extrema.flat().every((mark) => mark === null), "仅一格有效时仍标注了最小或最大");
  expect(sweepGridPointAt(sparse, 0, 0)?.power_margin_w === "13.728951" && sweepGridPointAt(sparse, 1, 1) === undefined, "按行列取点没有找到已有格，或给缺格编造了点");
  const shuffled = tinyGrid([
    gridPoint({ x_index: 1, y_index: 1, illumination_sunlit_fraction: "0.500000" }),
    gridPoint({ x_index: 0, y_index: 0, illumination_sunlit_fraction: "1.000000" }),
    gridPoint({ x_index: 1, y_index: 0, illumination_sunlit_fraction: "0.800000" }),
    gridPoint({ x_index: 0, y_index: 1, illumination_sunlit_fraction: "0.600000" }),
  ]);
  expect(sweepGridPointAt(shuffled, 1, 1)?.illumination_sunlit_fraction === "0.500000" && sweepGridPointAt(shuffled, 0, 1)?.illumination_sunlit_fraction === "0.600000", "按 x_index/y_index 取点依赖了数组顺序");

  expect(sweepGridCrosshairKind(2, 3, 2, 3) === "selected", "十字引导没有把选中格单独标出");
  expect(sweepGridCrosshairKind(0, 3, 2, 3) === "row" && sweepGridCrosshairKind(4, 3, 2, 3) === "row", "十字引导没有标出同行单元格");
  expect(sweepGridCrosshairKind(2, 0, 2, 3) === "column" && sweepGridCrosshairKind(2, 4, 2, 3) === "column", "十字引导没有标出同列单元格");
  expect(sweepGridCrosshairKind(0, 0, 2, 3) === "none" && sweepGridCrosshairKind(1, 4, 2, 3) === "none", "十字引导把无关格也标上了");
  expect(sweepGridHeaderCrosshair("row", 3, 2, 3) && !sweepGridHeaderCrosshair("row", 1, 2, 3), "十字引导没有判定行首");
  expect(sweepGridHeaderCrosshair("column", 2, 2, 3) && !sweepGridHeaderCrosshair("column", 0, 2, 3), "十字引导没有判定列首");
  expect(moveSweepGridSelection(0, 0, "ArrowLeft", 5, 5).xIndex === 0 && moveSweepGridSelection(0, 0, "ArrowUp", 5, 5).yIndex === 0, "矩阵方向键在边缘没有停住");
  expect(moveSweepGridSelection(4, 4, "ArrowRight", 5, 5).xIndex === 4 && moveSweepGridSelection(4, 4, "ArrowDown", 5, 5).yIndex === 4, "矩阵方向键在右下边缘没有停住");
  expect(moveSweepGridSelection(2, 2, "ArrowRight", 5, 5).xIndex === 3 && moveSweepGridSelection(2, 2, "ArrowLeft", 5, 5).xIndex === 1, "矩阵左右方向键没有切换选中格");
  expect(moveSweepGridSelection(2, 2, "ArrowDown", 5, 5).yIndex === 3 && moveSweepGridSelection(2, 2, "ArrowUp", 5, 5).yIndex === 1, "矩阵上下方向键没有切换选中格");
  expect(moveSweepGridSelection(2, 2, "Home", 5, 5).xIndex === 2 && moveSweepGridSelection(2, 2, "Enter", 5, 5).yIndex === 2, "非方向键改变了矩阵选中格");
  expect(moveSweepGridSelection(0, 0, "ArrowRight", 1, 1).xIndex === 0 && moveSweepGridSelection(0, 0, "ArrowDown", 1, 1).yIndex === 0, "单格矩阵方向键越出了边界");

  expect(SWEEP_DETAIL_HONESTY.includes("simulated") && SWEEP_DETAIL_HONESTY.includes("unverified"), "扫频详情诚实声明丢掉了 simulated 或 unverified");
  expect(SWEEP_DETAIL_HONESTY.includes("SAT-REQ-007: not_satisfied") && SWEEP_DETAIL_HONESTY.includes("Stage F: not_met"), "扫频详情诚实声明丢掉了 SAT-REQ-007 或 Stage F");
  expect(SWEEP_DETAIL_HONESTY.includes("不重算") && SWEEP_DETAIL_HONESTY.includes("不排名"), "扫频详情诚实声明没有写明不重算或不排名");
  expect(!SWEEP_DETAIL_HONESTY.includes("measured") && !SWEEP_DETAIL_HONESTY.includes("calibrated") && !SWEEP_DETAIL_HONESTY.includes("最优") && !SWEEP_DETAIL_HONESTY.includes("推荐"), "扫频详情诚实声明写成了测量、校准或主观排名");

  expect(FACTOR_VIEWS.length === 30 && CASE_VIEWS.length === 3, "授权因素不是 30 项，或命名工况不是 3 项");
  expect(new Set(FACTOR_VIEWS.map((view) => view.key)).size === 30 && new Set(CASE_VIEWS.map((view) => view.key)).size === 3, "因素或工况键重复");
  expect(FACTOR_VIEWS[0]?.key === "altitude" && FACTOR_VIEWS[1]?.key === "ltan" && FACTOR_VIEWS[1]?.label === "升交点地方时 LTAN", "因素清单没有把 LTAN 放在高度之后");
  expect(FACTOR_VIEWS[29]?.key === "array_body_conductance" && CASE_VIEWS.map((view) => view.key).join(",") === "hottest,coldest,unpowered", "因素末项或工况顺序不对");
  expect(!FACTOR_VIEWS.some((view) => view.key.includes("ltdn") || view.label.includes("LTDN")), "因素清单把 LTDN 写成了授权因素");
  expect(factorView("ltan").title === "只改升交点地方时 LTAN" && caseView("unpowered").label === "整轨断电", "因素或工况视图没有返回已登记标签");
  expect(factorPanelId("altitude") === "factor-altitude" && factorTabId("altitude") === "factor-tab-altitude", "因素面板或页签 id 不对");
  expect(casePanelId("hottest") === "case-hottest" && caseTabId("coldest") === "case-tab-coldest", "工况面板或页签 id 不对");
  expect(isFactorKey("iam") && isFactorKey("design_margin") && !isFactorKey(undefined) && !isFactorKey("") && !isFactorKey("ltdn") && !isFactorKey("altitude "), "因素键判定放过了空值、LTDN 或空白");
  expect(isCaseKey("hottest") && isCaseKey("unpowered") && !isCaseKey(undefined) && !isCaseKey("hot") && !isCaseKey("Hottest"), "工况键判定放过了空值或大小写变体");
  expect(factorKeyFromHash("#factor-ltan") === "ltan" && factorKeyFromHash("#factor-altitude?group=orbit") === "altitude", "因素哈希没有解析面板 id 或查询串");
  expect(factorKeyFromHash("#factor-unknown") === undefined && factorKeyFromHash("#cases") === undefined && factorKeyFromHash("") === undefined, "非法因素哈希没有回退为空");
  expect(caseKeyFromHash("#case-coldest") === "coldest" && caseKeyFromHash("#case-unpowered?x=1") === "unpowered", "工况哈希没有解析面板 id");
  expect(caseKeyFromHash("#factor-altitude") === undefined && caseKeyFromHash("#case-unknown") === undefined, "非法工况哈希没有回退为空");
  throws(() => factorView("not-a-factor" as (typeof FACTOR_VIEWS)[number]["key"]), "未知单因素", "未知因素键没有抛出");
  throws(() => caseView("not-a-case" as (typeof CASE_VIEWS)[number]["key"]), "未知工况", "未知工况键没有抛出");

  const compare = parseCompare(readFileSync(join(fixtures, "compare.txt"), "utf8"));
  expect(DISPLAY_FIXTURE_NOTICE.includes("simulated") && DISPLAY_FIXTURE_NOTICE.includes("unverified") && DISPLAY_FIXTURE_NOTICE.includes("不是测量数据") && DISPLAY_FIXTURE_NOTICE.includes("不是验证参考"), "显示夹具说明丢掉了 simulated、unverified 或非测量声明");
  expect(DISPLAY_FIXTURE_NOTICE.includes("不把焦耳加进功率裕度"), "显示夹具说明没有写明焦耳不进入功率裕度");
  expect(GEOMETRY_AUTHORITY_NOTE.includes("参数化方案") && GEOMETRY_AUTHORITY_NOTE.includes("glTF 只是显示副本"), "几何权威说明没有把 glTF 标成显示副本");
  expect(VIEWPORT_LIGHT_NOTE.includes("不是轨道光照估算"), "视口光照说明没有排除轨道光照估算");
  expect(differenceIntro(compare).includes("方案差值") && differenceIntro(compare).includes("不是单因素结论"), "方案对照导语没有标明方案差值");
  expect(showsSimulatedBadge(compare) === true, "已发表对照没有显示 simulated 徽章");
  expect(differenceIntro({ ...compare, differenceClass: "single_factor", singleFactor: "altitude" }).includes("授权参数是 altitude"), "单因素导语没有抄下授权参数");
  expect(differenceIntro({ ...compare, differenceClass: "named_case", analysisCase: "hottest", analysisCaseLabel: "最热", caseBase: "scheme-a" }).includes("命名工况 最热") && differenceIntro({ ...compare, differenceClass: "named_case", analysisCase: "hottest", analysisCaseLabel: "最热", caseBase: "scheme-a" }).includes("不是单因素结论"), "命名工况导语没有标明工况或排除单因素结论");
  expect(differenceIntro({ ...compare, differenceClass: "none" }) === "没有可比较的物理输入差。", "无差异对照导语不对");
  expect(differenceIntro({ ...compare, differenceClass: "other" }) === "difference_class: other", "未知 difference_class 没有保持原文");
  expect(showsSimulatedBadge({ ...compare, outputMarking: "assumed", rows: compare.rows.map((row) => ({ ...row, marking: "assumed" })), auxiliary: compare.auxiliary.map((row) => ({ ...row, marking: "assumed" })) }) === false, "没有 simulated 标记时仍显示了徽章");
  expect(showsSimulatedBadge({ ...compare, outputMarking: "assumed" }) === true, "行内 simulated 标记没有点亮徽章");
  expect(!DISPLAY_FIXTURE_NOTICE.includes("measured") && !DISPLAY_FIXTURE_NOTICE.includes("SAT-REQ-007: satisfied") && !DISPLAY_FIXTURE_NOTICE.includes("Stage F: met"), "显示夹具说明把科学验收写成了已满足");
}
