import type { CheckFixturesContext } from "./check-fixtures-shared.ts";
import { detailSourceJoined, expect, fixtures, readWorkbenchSrc, secondarySourceJoined, workbench } from "./check-fixtures-shared.ts";
import { CONDUCTANCE_NETWORK_EXPORT_FILE, ISL_EXPORT_FILE, VALIDATION_EXPORT_FILE } from "./export-view.ts";
import { coverageLabel, parseCoverageReport } from "./parse-coverage.ts";
import { islLimitLabel, islSampleLabel, losLabel, parseISLReport } from "./parse-isl.ts";
import { consistencyLabel, parseLaunchReports } from "./parse-launch.ts";
import { inventoryGapLabel, inventoryGroupLabel, parseValidationRecord, validationStateLabel } from "./parse-validation.ts";
import { FACTOR_VIEWS } from "./partition.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";

export function runCheckFixturesReports(ctx: CheckFixturesContext): void {
const referenceText = readFileSync(join(fixtures, "reference-eclipse.txt"), "utf8");
expect(referenceText.split("indigit-sat reference-eclipse").length === 3, "地影参考原文应有两份命令输出");
for (const phrase of [
  "role: reference_only",
  "authority: published_cylindrical_umbra",
  "replaces_published_output: false",
  "scientific_status: unverified",
  "output_marking: simulated",
  "reference_shadow: conical_umbra",
  "published_model: cylindrical_umbra",
  "frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
  "published_eclipse_duration_s: 0.000000",
  "reference_eclipse_duration_s: 0.000000",
  "difference_reference_minus_published_s: 0.000000",
  "published_eclipse_duration_s: 2062.580341",
  "reference_eclipse_duration_s: 2053.227009",
  "difference_reference_minus_published_s: -9.353332",
  "unchanged_quantities: none",
  "temperature: not_in_this_report",
  "setup_check_role: not_published",
]) {
  expect(referenceText.includes(phrase), `地影参考原文缺少 ${phrase}`);
}
expect(!referenceText.includes("unchanged_quantities: eclipse_duration_s"), "地影参考把地影时长写成了不变");
expect(!referenceText.includes("unchanged_quantities: illumination_sunlit_fraction"), "地影参考把日照分数写成了不变");
const renderSource = `${readFileSync(join(workbench, "src/render.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-placeholders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-disclosure.ts"), "utf8")}\n${detailSourceJoined}\n${secondarySourceJoined}\n${readFileSync(join(workbench, "src/render-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-scan.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-input-diff.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-lead.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-logic.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-pair.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-table.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep-grid.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep-grid-table.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-header.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-nodes.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-tree.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-provenance.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-texts.ts"), "utf8")}`;
const secondarySource = secondarySourceJoined;
const mainSource = `${readFileSync(join(workbench, "src/main.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-exports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-three-viewports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-view-state.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-audit-loaders.ts"), "utf8")}`;
expect(renderSource.includes('id: "reference-eclipse"') && renderSource.includes("浏览器不重算"), "工作台没有只读地影参考区");
expect(mainSource.includes("fixtures/reference-eclipse.txt"), "工作台没有读取地影参考原文");
expect(FACTOR_VIEWS.length === 30, "地影参考不能变成第三十一个因素");

const launchText = readFileSync(join(fixtures, "launch-constraint.txt"), "utf8");
expect(!ctx.firstPaintFiles.includes("launch-constraint.txt"), "发射约束被算进了首屏");
expect(launchText.split("indigit-sat launch-constraint").length === 3, "发射约束原文应有两份命令输出");
for (const phrase of [
  "role: design_constraint",
  "scientific_status: unverified",
  "output_marking: simulated",
  "mass_kg: 8.000000",
  "mass_source: assumed",
  "mass_properties: missing",
  "energy_ledger: not_entered",
  "authorized_factors: not_added",
  "orbit_inputs: not_rewritten",
  "scheme_altitude_m: 500000.000000",
  "scheme_ltan_h: 6.000000",
  "injection_consistency: consistent",
  "injection_consistency: inconsistent",
  "disagreement: none",
  "disagreement: altitude_m,ltan",
  "injection_altitude_m: 600000.000000",
  "injection_ltan_h: 10.500000",
]) {
  expect(launchText.includes(phrase), `发射约束原文缺少 ${phrase}`);
}
const launchReports = parseLaunchReports(launchText);
expect(launchReports.length === 2, "发射约束原文没有拆成两份");
expect(launchReports[0]?.consistency === "consistent" && launchReports[0].disagreement === "none", "一致的结论没有按原文读出");
expect(launchReports[1]?.consistency === "inconsistent" && launchReports[1].disagreement === "altitude_m,ltan", "不一致的结论没有按原文读出");
expect(launchReports[0]?.schemeAltitudeM === "500000.000000" && launchReports[1]?.schemeAltitudeM === "500000.000000", "方案轨道高度被改写了");
expect(launchReports[0]?.frozenIdentity === "sha256:cacfcff9213c214ff4b42531b34858a13be06e1fd4c22438d69aaefcbb8f0958" && launchReports[1]?.frozenIdentity === "sha256:1256e16d4d707d8f010e9b29cea0011b76fefbe86fe19450934fc20e0ab395e4", "发射约束冻结身份没有按原文读出");
const swapped = launchText.replace("injection_consistency: consistent", "injection_consistency: inconsistent");
expect(parseLaunchReports(swapped)[0]?.consistency === "inconsistent", "解析器改写了已发表的一致性词");
expect(consistencyLabel("inconsistent") === "不一致 · inconsistent" && consistencyLabel("") === "缺失", "一致性标题没有跟着已发表的词");
const parserSource = readFileSync(join(workbench, "src/parse-launch.ts"), "utf8");
expect(!parserSource.includes("Number(") && !parserSource.includes("parseFloat"), "浏览器把发射约束再解析成了浮点数");
const launchCardSource = readWorkbenchSrc("render-secondary-launch.ts");
const launchCardStart = launchCardSource.indexOf("function launchCard");
const launchCardEnd = launchCardSource.indexOf("function publishedEnvelope");
const launchCardBody = launchCardStart === -1 || launchCardEnd === -1 ? "" : launchCardSource.slice(launchCardStart, launchCardEnd);
expect(launchCardBody.includes("consistencyLabel(report.consistency)") && !launchCardBody.includes("if (report.altitudeAgreement"), "发射卡片用高度对照重算了一致性");
expect(renderSource.includes("浏览器不求解运载"), "工作台没有写明浏览器不求解运载");
const loadFixtureSource = readFileSync(join(workbench, "src/load-fixture.ts"), "utf8");
expect(!loadFixtureSource.includes("launch-constraint.txt"), "首屏读取了发射约束");
const openDeferredAt = mainSource.indexOf("function openDeferred");
expect(openDeferredAt !== -1 && mainSource.indexOf("fixtures/launch-constraint.txt") > openDeferredAt, "发射约束没有留到打开锚点再读");
expect(FACTOR_VIEWS.length === 30, "发射约束不能变成第三十一个因素");
const coverageText = readFileSync(join(fixtures, "coverage.txt"), "utf8");
expect(!ctx.firstPaintFiles.includes("coverage.txt"), "覆盖与重访被算进了首屏");
expect(coverageText.split("indigit-sat coverage-scheme").length === 3, "覆盖报告应有两份方案");
for (const phrase of [
  "role: regional_coverage",
  "scientific_status: unverified",
  "output_marking: simulated",
  "target_region: assumed",
  "place_name: missing",
  "epoch: missing",
  "same_target: true",
  "published_access_count: 2",
  "coverage_count: 2",
  "revisit_interval_s: missing",
  "revisit_interval_source: missing",
  "energy_ledger: not_entered",
  "authorized_factors: not_added",
  "orbit_inputs: not_rewritten",
  "scheme_id: scheme-a",
  "altitude_m: 500000.000000",
  "ltan_h: 6.000000",
  "scheme_id: scheme-b",
  "altitude_m: 600000.000000",
  "ltan_h: 10.500000",
  "lighting_verdict: target_eclipse",
  "sun_elevation_rad: -0.279079",
  "sun_elevation_rad: -0.090086",
  "coverage: covered",
  "access_source: assumed",
]) {
  expect(coverageText.includes(phrase), `覆盖报告原文缺少 ${phrase}`);
}
expect(!coverageText.includes("power_margin") && !coverageText.includes("period_s"), "覆盖报告写进了功率或轨道周期");
const coverageReport = parseCoverageReport(coverageText);
expect(coverageReport.coverageCount === "2" && coverageReport.revisitIntervalS === "missing" && coverageReport.schemes.length === 2, "覆盖报告没有按原文读出");
expect(coverageReport.schemes[0]?.schemeId === "scheme-a" && coverageReport.schemes[0].coverage === "covered" && coverageReport.schemes[0].lightingVerdict === "target_eclipse", "方案 A 的覆盖结论没有按原文读出");
expect(coverageReport.schemes[0]?.frozenIdentity === "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" && coverageReport.schemes[1]?.frozenIdentity === "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f", "覆盖报告没有按原文读出方案冻结身份");
expect(coverageReport.schemes[1]?.schemeId === "scheme-b" && coverageReport.schemes[1].sunElevationRad === "-0.279079", "方案 B 的太阳高度没有按原文读出");
const swappedCoverage = coverageText.replace("coverage_count: 2", "coverage_count: 1");
expect(parseCoverageReport(swappedCoverage).coverageCount === "1", "解析器改写了已发表的覆盖份数");
expect(coverageLabel("not_covered") === "几何未覆盖 · not_covered" && coverageLabel("") === "缺失", "覆盖标题没有跟着已发表的词");
const coverageParser = readFileSync(join(workbench, "src/parse-coverage.ts"), "utf8");
expect(!coverageParser.includes("Number(") && !coverageParser.includes("parseFloat"), "浏览器把覆盖报告再解析成了浮点数");
const summaryStart = secondarySource.indexOf("function coverageSummary");
const summaryEnd = secondarySource.indexOf("function coverageSchemeCard");
const summaryBody = summaryStart === -1 || summaryEnd === -1 ? "" : secondarySource.slice(summaryStart, summaryEnd);
expect(summaryBody.includes("report.coverageCount") && summaryBody.includes("publishedInterval(report.revisitIntervalS") && !summaryBody.includes("schemes.length"), "覆盖卡片用方案份数重算了覆盖或重访");
expect(renderSource.includes("浏览器不求解覆盖") && renderSource.includes("不重算重访"), "工作台没有写明浏览器不求解覆盖");
expect(!loadFixtureSource.includes("coverage.txt"), "首屏读取了覆盖与重访");
expect(mainSource.indexOf("fixtures/coverage.txt") > openDeferredAt, "覆盖与重访没有留到打开锚点再读");
expect(FACTOR_VIEWS.length === 30, "覆盖与重访不能变成第三十一个因素");

const islText = readFileSync(join(fixtures, ISL_EXPORT_FILE), "utf8");
expect(!ctx.firstPaintFiles.includes(ISL_EXPORT_FILE), "星间视线被算进了首屏");
expect(islText.startsWith("indigit-sat isl\n"), "星间视线原文不是 sat isl");
expect(islText.split("indigit-sat isl-spacecraft").length === 3, "星间视线应有两份方案");
expect(islText.split("indigit-sat isl-link").length === 2, "星间视线应有一条链路");
for (const phrase of [
  "role: geometric_isl",
  "scientific_status: unverified",
  "output_marking: simulated",
  "place_name: missing",
  "epoch: missing",
  "sample: orbit_noon",
  "psi_rad: 0.000000",
  "psi_source: assumed",
  "spacecraft_count: 2",
  "link_count: 1",
  "earth_radius_m: 6378137.000000",
  "catalog: not_ingested",
  "next_pass: not_predicted",
  "energy_ledger: not_entered",
  "authorized_factors: not_added",
  "orbit_inputs: not_rewritten",
  "scheme_id: scheme-a",
  "frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
  "altitude_m: 500000.000000",
  "ltan_h: 6.000000",
  "semi_major_axis_m: 6878137.000000",
  "inclination_rad: 1.699982",
  "scheme_id: scheme-b",
  "altitude_m: 600000.000000",
  "ltan_h: 10.500000",
  "semi_major_axis_m: 6978137.000000",
  "inclination_rad: 1.706716",
  "from_scheme_id: scheme-a",
  "to_scheme_id: scheme-b",
  "range_m: 8903637.954640",
  "range_marking: simulated",
  "earth_occulted: true",
  "geometric_los: occulted",
]) {
  expect(islText.includes(phrase), `星间视线原文缺少 ${phrase}`);
}
expect(!islText.includes("power_margin") && !islText.includes("period_s") && !islText.includes("tle"), "星间视线写进了功率、轨道周期或星历目录");
const islReport = parseISLReport(islText);
expect(islReport.linkCount === "1" && islReport.epoch === "missing" && islReport.craft.length === 2 && islReport.links.length === 1, "星间视线没有按原文读出");
expect(islReport.craft[0]?.schemeId === "scheme-a" && islReport.craft[0].altitudeM === "500000.000000" && islReport.craft[0].frozenIdentity.includes("ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && islReport.craft[0].sourceSha256.includes("f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47"), "方案 A 的轨道没有按原文读出");
expect(islReport.craft[1]?.schemeId === "scheme-b" && islReport.craft[1].sourceSha256.includes("4e5c0a7a09aa48d6632bb6b0e312519d7f2c2028baf05913d6f791354fe19d73"), "方案 B 的源 SHA-256 没有按原文读出");
expect(islReport.links[0]?.geometricLos === "occulted" && islReport.links[0].rangeM === "8903637.954640" && islReport.links[0].earthOcculted === "true", "视线结论没有按原文读出");
const swappedISL = islText.replace("geometric_los: occulted", "geometric_los: clear");
expect(parseISLReport(swappedISL).links[0]?.geometricLos === "clear", "解析器改写了已发表的视线词");
expect(losLabel("occulted") === "地球遮挡 · occulted" && losLabel("clear") === "几何视线通 · clear" && losLabel("") === "缺失", "视线标题没有跟着已发表的词");
expect(islSampleLabel("orbit_noon") === "轨道正午 · orbit_noon" && islLimitLabel("not_predicted") === "不预报下一次建链 · not_predicted", "样本或预报标题没有跟着已发表的词");
const islParser = readFileSync(join(workbench, "src/parse-isl.ts"), "utf8");
expect(!islParser.includes("Number(") && !islParser.includes("parseFloat") && !islParser.includes("Math."), "浏览器把星间视线再解析成了浮点数");
const islCardStart = secondarySource.indexOf("function islSummary");
const islCardEnd = secondarySource.indexOf("function islCraftCard");
const islCardBody = islCardStart === -1 || islCardEnd === -1 ? "" : secondarySource.slice(islCardStart, islCardEnd);
expect(islCardBody.includes("report.linkCount") && islCardBody.includes("report.spacecraftCount") && !islCardBody.includes("report.craft.length") && !islCardBody.includes("report.links.length"), "星间视线卡片用方案份数重算了视线");
expect(renderSource.includes("浏览器不求解距离或地球遮挡") && renderSource.includes("不根据星历目录预测下一次建链"), "工作台没有写明浏览器不求解星间视线");
expect(!loadFixtureSource.includes(ISL_EXPORT_FILE), "首屏读取了星间视线");
expect(mainSource.indexOf(`fixtures/${ISL_EXPORT_FILE}`) > openDeferredAt, "星间视线没有留到打开锚点再读");
expect(FACTOR_VIEWS.length === 30, "星间视线不能变成第三十一个因素");

const validationText = readFileSync(join(fixtures, VALIDATION_EXPORT_FILE), "utf8");
expect(!ctx.firstPaintFiles.includes(VALIDATION_EXPORT_FILE), "验证清单被算进了首屏");
expect(validationText.startsWith("indigit-sat validation-record\n"), "验证清单原文不是 sat validation-record");
expect(validationText.split("indigit-sat validation-scheme").length === 3, "验证清单应有两份方案");
for (const phrase of [
  "role: validation_inventory",
  "scientific_status: unverified",
  "output_marking: simulated",
  "sat_req_007: not_satisfied",
  "stage_f_exit: not_met",
  "accuracy_gate: pending_owner_and_domain_review",
  "calibration_source_role: separate",
  "validation_source_role: separate",
  "calibration_set: none",
  "independent_validation_set: none",
  "literature_role: input",
  "registered_literature: not_promoted",
  "reference_measurement: missing",
  "error: missing",
  "uncertainty: missing",
  "simulated_as_measurement: false",
  "simulated_as_validation_reference: false",
  "optional_eclipse_reference: not_a_validation_reference",
  "time_refinement: not_a_validation_error",
  "authorized_factors: unchanged",
  "energy_ledger: not_rewritten",
  "orbit_inputs: not_rewritten",
  "scheme_count: 2",
  "quantity_count: 68",
  "frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
  "scheme_id: scheme-a",
  "power_margin_w\tW\t13.728951\tsimulated\tunverified\tmissing\tmissing\tmissing\tmissing\tmissing",
  "scheme_id: scheme-b",
  "array_temperature_envelope_low_k\tK\tmissing\tsimulated\tunverified\tmissing\tmissing\tmissing\tmissing\tmissing",
  "eclipse_duration_s\ts\t2062.580341\tsimulated",
]) {
  expect(validationText.includes(phrase), `验证清单原文缺少 ${phrase}`);
}
expect(!validationText.includes("measured") && !validationText.includes("calibrated") && !validationText.includes("2053.227009") && !validationText.includes("sat_req_007: satisfied") && !validationText.includes("stage_f_exit: met"), "验证清单写成了测量、校准、地影参考或已满足");
const validationRecord = parseValidationRecord(validationText);
expect(validationRecord.satReq007 === "not_satisfied" && validationRecord.stageFExit === "not_met" && validationRecord.literatureRole === "input" && validationRecord.quantityCount === "68" && validationRecord.schemes.length === 2 && validationRecord.note.includes("不是科学验收"), "验证清单没有按原文读出");
expect(validationRecord.schemes[0]?.schemeId === "scheme-a" && validationRecord.schemes[0].frozenIdentity.includes("ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "方案 A 的冻结身份没有按原文读出");
const schemeBLow = validationRecord.schemes[1]?.rows.find((row) => row.quantity === "array_temperature_envelope_low_k" && row.group === "value");
expect(schemeBLow?.modelOutput === "missing" && schemeBLow.outputMarking === "simulated" && schemeBLow.scientificStatus === "unverified", "方案 B 的帆板低值没有保持缺失");
expect(validationRecord.schemes.every((scheme) => scheme.rows.every((row) => row.referenceMeasurement === "missing" && row.error === "missing" && row.uncertainty === "missing" && row.calibrationSource === "missing" && row.validationSource === "missing" && row.scientificStatus === "unverified")), "验证清单的误差或科学状态被填上了");
const swappedValidation = validationText.replace("\tmissing\tmissing\tmissing\tmissing\tmissing\n", "\t9.000000\tmissing\tmissing\tmissing\tmissing\n");
expect(parseValidationRecord(swappedValidation).schemes[0]?.rows[0]?.referenceMeasurement === "9.000000", "解析器改写了已发表的参考测量");
expect(validationStateLabel("not_satisfied") === "未满足 · not_satisfied" && validationStateLabel("not_met") === "未达成 · not_met" && inventoryGapLabel("missing") === "缺失 · missing" && inventoryGroupLabel("ledger") === "能量账", "验证清单标题没有跟着已发表的词");
const validationParser = readFileSync(join(workbench, "src/parse-validation.ts"), "utf8");
expect(!validationParser.includes("Number(") && !validationParser.includes("parseFloat") && !validationParser.includes("Math."), "浏览器把验证清单再解析成了浮点数");
const validationSummaryStart = secondarySource.indexOf("function validationSummary");
const validationSummaryEnd = secondarySource.indexOf("function validationSchemeCard");
const validationSummaryBody = validationSummaryStart === -1 || validationSummaryEnd === -1 ? "" : secondarySource.slice(validationSummaryStart, validationSummaryEnd);
expect(validationSummaryBody.includes("record.quantityCount") && validationSummaryBody.includes("record.schemeCount") && !validationSummaryBody.includes(".length") && !validationSummaryBody.includes("parseFloat"), "验证清单卡片用行数重算了台账");
const validationOutputSource = readWorkbenchSrc("render-secondary-validation.ts");
const validationOutputStart = validationOutputSource.indexOf("function inventoryModelOutput");
const validationOutputBody = validationOutputStart === -1 ? "" : validationOutputSource.slice(validationOutputStart);
expect(validationOutputBody.includes("row.modelOutput") && !validationOutputBody.includes("parseFloat") && !validationOutputBody.includes(" - "), "验证清单用模型输出重算了误差");
expect(renderSource.includes("浏览器不计算误差、残差或验证"), "工作台没有写明浏览器不计算误差");
expect(!loadFixtureSource.includes(VALIDATION_EXPORT_FILE), "首屏读取了验证清单");
expect(mainSource.indexOf(`fixtures/${VALIDATION_EXPORT_FILE}`) > openDeferredAt, "验证清单没有留到打开锚点再读");
expect(FACTOR_VIEWS.length === 30, "验证清单不能变成第三十一个因素");

const networkText = readFileSync(join(fixtures, CONDUCTANCE_NETWORK_EXPORT_FILE), "utf8");
expect(!ctx.firstPaintFiles.includes(CONDUCTANCE_NETWORK_EXPORT_FILE), "导热网络被算进了首屏");
expect(networkText.startsWith("indigit-sat compare\n"), "导热网络原文不是 compare");
for (const phrase of [
  "difference_class: scheme",
  "single_factor: none",
  "assumptions.conductance_network.couplings[0].conductance_w_per_k",
  "body_temperature_envelope_low_k\tK\tsimulated\t271.703093\t273.031096\t1.328003",
  "array_temperature_envelope_high_k\tK\tsimulated\t304.286505\t302.679933\t-1.606571",
  "radiator_temperature_envelope_low_k\tK\tsimulated\t239.817996\t242.243634\t2.425638",
  "array_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
  "eclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
  "不是第三十一个授权因素",
  "simulated",
  "unverified",
]) {
  expect(networkText.includes(phrase), `导热网络原文缺少 ${phrase}`);
}
expect(!networkText.includes("unchanged_quantities:"), "导热网络把差值为 0 的量改写成不变");
expect(!loadFixtureSource.includes(CONDUCTANCE_NETWORK_EXPORT_FILE), "首屏读取了导热网络");
expect(openDeferredAt !== -1 && mainSource.indexOf(`fixtures/${CONDUCTANCE_NETWORK_EXPORT_FILE}`) > openDeferredAt, "导热网络没有留到打开锚点再读");
const networkCardStart = secondarySource.indexOf("function networkLoaded");
const networkCardEnd = secondarySource.indexOf("function networkFailed");
const networkCardBody = networkCardStart === -1 || networkCardEnd === -1 ? "" : secondarySource.slice(networkCardStart, networkCardEnd);
expect(networkCardBody.includes("differenceText(") && networkCardBody.includes("displayCliNumber(") && !networkCardBody.includes("parseFloat"), "导热网络卡片重算了对照");
expect(FACTOR_VIEWS.length === 30, "导热网络不能变成第三十一个因素");
}