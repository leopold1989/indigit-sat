import { createHash } from "node:crypto";
import { parseAccessDocument } from "./parse-access.ts";
import { readFileSync, statSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { buildEvidence } from "./evidence.ts";
import {
  frameToDisplay,
  sphereNormalFromUv,
  sunFacing,
  terminatorWeight,
  uvFromDisplayNormal,
} from "./earth-schematic.ts";
import { treeCrumbs, treeHash, treeParent, treeViewFromHash } from "./tree.ts";
import { consistencyLabel, parseLaunchReports } from "./parse-launch.ts";
import { coverageLabel, parseCoverageReport } from "./parse-coverage.ts";
import { islLimitLabel, islSampleLabel, losLabel, parseISLReport } from "./parse-isl.ts";
import {
  inventoryGapLabel,
  inventoryGroupLabel,
  parseValidationRecord,
  validationStateLabel,
} from "./parse-validation.ts";
import {
  ACCESS_EXPORT_FILE,
  ACCESS_EXPORT_IDS,
  CASE_EXPORT_FILES,
  COMPARE_EXPORT_FILE,
  currentNavHref,
  exportControlName,
  exportControlText,
  exportFile,
  exportViewFromHash,
  FACTOR_EXPORT_FILES,
  CONDUCTANCE_NETWORK_EXPORT_FILE,
  LAUNCH_EXPORT_FILE,
  COVERAGE_EXPORT_FILE,
  ISL_EXPORT_FILE,
  VALIDATION_EXPORT_FILE,
  loadedExportFromFixture,
  REFERENCE_EXPORT_FILE,
} from "./export-view.ts";
import { readGltfMeta } from "./gltf-meta.ts";
import { isRecord } from "./json.ts";
import {
  differenceColumnLabel,
  differenceIntro,
  displayCliNumber,
  DISPLAY_FIXTURE_NOTICE,
  FIXTURE_COMMANDS,
  GEOMETRY_AUTHORITY_NOTE,
  marksBesideNumber,
  showsSimulatedBadge,
  SIMULATED_QUANTITIES,
} from "./labels.ts";
import {
  CASE_VIEWS,
  differenceText,
  FACTOR_GROUPS,
  FACTOR_VIEWS,
  type FactorKey,
  findQuantity,
  isListedUnchanged,
  listedUnchanged,
  otherValueRows,
  temperatureLedgerRows,
  temperatureRows,
  unchangedNames,
  wattLedgerRows,
} from "./partition.ts";
import { parseBatchCompare } from "./parse-batch-compare.ts";
import { formatBatchCompareCsv, formatBatchCompareMarkdown } from "./batch-compare-export.ts";
import { parseSweep } from "./parse-sweep.ts";
import { formatSweepCsv, SWEEP_ALTITUDE_CSV_FILENAME, SWEEP_LTAN_CSV_FILENAME } from "./sweep-export.ts";
import { parseSweepGrid } from "./parse-sweep-grid.ts";
import { formatSweepGridCsv, SWEEP_GRID_CSV_FILENAME, SWEEP_GRID_CSV_HEADER } from "./sweep-grid-export.ts";
import { parseCompare } from "./parse-compare.ts";
import { buildProvenance, geometryRelation } from "./provenance.ts";
import {
  readingInspectFacts,
  refinementInspectFacts,
  singleCellInspectFacts,
  sweepInspectFacts,
  visibleRowInspectFacts,
} from "./trade-inspect.ts";
import type { DisplayFixture, ParsedCompare } from "./types.ts";


const workbench = dirname(dirname(fileURLToPath(import.meta.url)));
const fixtures = join(workbench, "public", "fixtures");
const repo = dirname(workbench);
const errors: string[] = [];

function readWorkbenchSrc(name: string): string {
  return readFileSync(join(workbench, "src", name), "utf8");
}

function concatWorkbenchSrc(names: readonly string[]): string {
  return names.map((name) => readWorkbenchSrc(name)).join("\n");
}

const secondarySplitFiles = [
  "render-secondary.ts",
  "render-secondary-network.ts",
  "render-secondary-isl.ts",
  "render-secondary-validation.ts",
  "render-secondary-launch.ts",
  "render-secondary-coverage.ts",
  "render-secondary-shared.ts",
] as const;

const detailSplitFiles = [
  "render-detail-views.ts",
  "render-detail-geometry.ts",
  "render-detail-basis.ts",
  "render-detail-imaging.ts",
  "render-detail-chrome.ts",
  "render-detail-schemes.ts",
] as const;

const secondarySourceJoined = concatWorkbenchSrc(secondarySplitFiles);
const detailSourceJoined = concatWorkbenchSrc(detailSplitFiles);

function expect(condition: boolean, message: string): void {
  if (!condition) errors.push(message);
}

const cliText = readFileSync(join(fixtures, "compare.txt"), "utf8");
const fixture = JSON.parse(readFileSync(join(fixtures, "compare.json"), "utf8")) as DisplayFixture;
const parsed = parseCompare(cliText);

expect(fixture.cli_text === cliText, "compare.json 的 cli_text 与 compare.txt 不一致");
expect(JSON.stringify(fixture.compare) === JSON.stringify(parsed), "compare.json 的对照与命令行文本解析结果不一致");
expect(fixture.fixture.role === "display_fixture", "夹具角色不对");
expect(fixture.fixture.not_measured_data === true, "夹具必须标明不是测量数据");
expect(fixture.fixture.not_validation_reference === true, "夹具必须标明不是验证参考");
expect(fixture.fixture.scientific_status === "unverified", "夹具科学状态不是 unverified");
expect(fixture.fixture.notice === DISPLAY_FIXTURE_NOTICE, "夹具说明与界面文案不一致");
expect(JSON.stringify(fixture.commands) === JSON.stringify([...FIXTURE_COMMANDS]), "记录的命令与锁定列表不一致");
expect(parsed.scientificStatus === "unverified", "scientific_status 不是 unverified");
expect(parsed.outputMarking === "simulated", "output_marking 不是 simulated");
expect(parsed.nodeKind === "ltan", "node_kind 不是 ltan");
expect(parsed.betaMapping === "ltan", "beta_mapping 不是 ltan");
expect(parsed.differenceClass === "scheme", "示例对照的 difference_class 不是 scheme");
expect(parsed.samplesPerOrbit === "360", "发表样本数不是 360");
expect(parsed.refinementSamples === "720", "细化样本数不是 720");
expect(parsed.sampleSpan === "one_nodal_orbit", "采样没有覆盖一轨");
expect(parsed.sharedSampleTimes === "psi", "共享采样时刻不是 ψ");
expect(parsed.refinementMarking === "simulated", "时间细化标记不是 simulated");
expect(/^sha256:[0-9a-f]{64}$/.test(parsed.sampleTimesSha256), "样本时刻哈希不是计算出的 sha256");
expect(!cliText.includes("pending"), "命令行文本仍含 pending");
expect(!cliText.includes("ltdn"), "命令行文本把 ltdn 当成了输入词");
expect(showsSimulatedBadge(parsed), "本屏有仿真输出，应显示 simulated 标记");
expect(differenceColumnLabel(parsed.differenceClass).startsWith("方案差值"), "方案差值列名不对");
expect(differenceIntro(parsed).includes("方案差值"), "方案差值说明不对");
expect(GEOMETRY_AUTHORITY_NOTE.includes("Three.js 场景图不是几何权威"), "几何权威说明丢失");

for (const name of SIMULATED_QUANTITIES) {
  const row = parsed.rows.find((item) => item.name === name);
  expect(row !== undefined, `缺少 ${name}`);
  expect(row?.marking === "simulated", `${name} 的标记不是 simulated`);
  if (row) {
    const marks = marksBesideNumber(parsed.scientificStatus, row.marking);
    expect(marks.includes("未验证") && marks.includes("unverified") && marks.includes("simulated"), `${name} 的单元格标记不完整`);
  }
}

const phrases = ["circular SSO approximation", "no epoch", "assumed nadir_body_axes"];
for (const model of ["environment", "geometry", "attitude", "array_pointing", "power", "battery", "thermal"]) {
  const domain = parsed.domains.find((item) => item.model === model);
  expect(domain !== undefined, `缺少 ${model} 的适用域`);
  for (const phrase of phrases) {
    expect(domain?.text.includes(phrase) === true, `${model} 的适用域缺少 ${phrase}`);
  }
}
const ledgerMargin = parsed.ledger.find((item) => item.name === "power_margin_w");
const valueMargin = parsed.rows.find((item) => item.name === "power_margin_w");
expect(ledgerMargin?.role === "system_total" && ledgerMargin.sign === "sum_of_power_ports", "功率裕度不是系统合计");
expect(ledgerMargin !== undefined && valueMargin !== undefined && ledgerMargin.schemeA.raw === valueMargin.schemeA.raw && ledgerMargin.schemeB.raw === valueMargin.schemeB.raw && ledgerMargin.difference.raw === valueMargin.difference.raw, "账本合计与对照表功率裕度不是同一格原文");
const ledgerLoad = parsed.ledger.find((item) => item.name === "bus_load_w");
expect(ledgerLoad?.sign === "negative_draw" && ledgerLoad.owner === "composed.bus_load_w" && ledgerLoad.schemeA.raw === "-30.000000" && ledgerLoad.schemeB.raw === "-30.000000", "账本负载不是记负号的合成负载");
const auxBus = parsed.auxiliary.find((item) => item.name === "bus_load_w");
const auxSun = parsed.auxiliary.find((item) => item.name === "sunlit_load_w");
expect(auxBus?.marking === "simulated" && auxBus.schemeA.raw === "30.000000" && auxBus.schemeB.raw === "30.000000" && auxBus.difference.raw === "0.000000", "主对照的轨道平均负载不是合成后的 30 W");
expect(auxSun?.marking === "assumed" && auxSun.schemeA.raw === "30.000000" && auxSun.schemeB.raw === "30.000000", "日照负载不是假定的 30 W");
const ledgerGeneration = parsed.ledger.find((item) => item.name === "array_generation_w");
const auxiliaryGeneration = parsed.auxiliary.find((item) => item.name === "generated_power_w");
expect(ledgerGeneration?.role === "power_port" && ledgerGeneration.sign === "positive_supply", "帆板发电不是正的功率端口");
expect(ledgerGeneration !== undefined && auxiliaryGeneration !== undefined && ledgerGeneration.schemeA.raw === auxiliaryGeneration.schemeA.raw && ledgerGeneration.schemeB.raw === auxiliaryGeneration.schemeB.raw, "账本发电与辅助发电不是同一格原文");
expect(parsed.ledger.every((row) => row.marking === "simulated"), "账本有一项不是 simulated");
expect(parsed.ledger.every((row) => row.unit !== "J"), "账本含有焦耳项");
expect(parsed.ledger.some((row) => row.name === "illumination_sunlit_fraction" && row.role === "context" && row.sign === "not_in_power_total" && row.unit === "1"), "光照没有作为背景量留在账本里");
expect(parsed.ledger.some((row) => row.name === "eclipse_duration_s" && row.unit === "s" && row.sign === "not_in_power_total"), "地影没有留在账本里");
expect(parsed.ledger.some((row) => row.name === "body_temperature_envelope_low_k" && row.role === "thermal" && row.unit === "K"), "温度低值没有留在账本里");
const eclipseNames = ["eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"];
for (const name of eclipseNames) {
  const row = parsed.eclipseEnergy.find((item) => item.name === name);
  expect(row !== undefined && row.unit === "J" && row.role === "eclipse_joule" && row.sign === "not_in_power_total" && row.marking === "simulated", `${name} 不在账本旁的地影焦耳段`);
}
const eclipseLoad = parsed.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const eclipseGen = parsed.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
expect(eclipseLoad?.schemeA.raw === "0.000000" && eclipseLoad.schemeB.raw !== "0.000000", "主对照的地影负载抽取与方案 A 无地影、方案 B 有地影不一致");
expect(eclipseGen?.schemeA.raw === "0.000000" && eclipseGen.schemeB.raw === "0.000000", "地影发电不是 0 J");
expect(parsed.eclipseVerdictA === "carries" && parsed.eclipseVerdictB === "deficit", "主对照的地影结论不对");
const powerDomain = parsed.domains.find((item) => item.model === "power");
expect(powerDomain?.text.includes("not restated as joules") === true, "电源适用域仍把瓦特写成了焦耳");
expect(parsed.refinement.some((row) => row.name === "body_temperature_envelope_low_k" && row.baseSamples === "360" && row.fineSamples === "720"), "温度细化没有使用 360 和 720");

const factorFile = Object.fromEntries(FACTOR_VIEWS.map((view) => {
  const text = readFileSync(join(fixtures, FACTOR_EXPORT_FILES[view.key]), "utf8");
  return [view.key, { text, parsed: parseCompare(text) }];
})) as Record<FactorKey, { text: string; parsed: ReturnType<typeof parseCompare> }>;
for (const view of FACTOR_VIEWS) {
  const file = factorFile[view.key];
  const published = fixture.factors[view.key];
  expect(published.cli_text === file.text && JSON.stringify(published.compare) === JSON.stringify(file.parsed), `${view.label}单因素夹具与命令行文本不一致`);
}
const altitude = factorFile.altitude.parsed;
const ltanOnly = factorFile.ltan.parsed;
const attitudeOnly = factorFile.attitude.parsed;
const arrayPointingOnly = factorFile.array_pointing.parsed;
const batteryOnly = factorFile.battery_capacity.parsed;
const batteryUsableFractionOnly = factorFile.battery_usable_fraction.parsed;
const batteryChargeDischargeEfficiencyOnly = factorFile.battery_charge_discharge_efficiency.parsed;
const radiatorOnly = factorFile.radiator_area.parsed;
const arrayAreaOnly = factorFile.array_area.parsed;
const arrayCellEfficiencyOnly = factorFile.array_cell_efficiency.parsed;
const arrayEfficiencyTemperatureCoeffOnly = factorFile.array_efficiency_temperature_coeff.parsed;
const arrayPackingFactorOnly = factorFile.array_packing_factor.parsed;
const iamOnly = factorFile.iam.parsed;
const eolOnly = factorFile.eol.parsed;
const lineLossOnly = factorFile.line_loss.parsed;
const designMarginOnly = factorFile.design_margin.parsed;
const arraySolarAbsorptanceOnly = factorFile.array_solar_absorptance.parsed;
const arraySubstrateSolarAbsorptanceOnly = factorFile.array_substrate_solar_absorptance.parsed;
const eclipseLoadOnly = factorFile.eclipse_load.parsed;
const radiatorEmissivityOnly = factorFile.radiator_emissivity.parsed;
const radiatorSolarAbsorptanceOnly = factorFile.radiator_solar_absorptance.parsed;
const albedoOnly = factorFile.albedo.parsed;
const earthIrOnly = factorFile.earth_ir.parsed;
const sunlitLoadOnly = factorFile.sunlit_load.parsed;
const solarDeclinationOnly = factorFile.solar_declination.parsed;
const arrayIREmissivityOnly = factorFile.array_ir_emissivity.parsed;
const bodySolarAbsorptanceOnly = factorFile.body_solar_absorptance.parsed;
const bodyIREmissivityOnly = factorFile.body_ir_emissivity.parsed;
const bodyRadiatorConductanceOnly = factorFile.body_radiator_conductance.parsed;
const arrayBodyConductanceOnly = factorFile.array_body_conductance.parsed;

expect(altitude.differenceClass === "single_factor" && altitude.singleFactor === "orbit.altitude_m.value" && JSON.stringify(altitude.changedInputs) === JSON.stringify(["orbit.altitude_m.value"]), "高度对照不是单因素");
expect(ltanOnly.differenceClass === "single_factor" && ltanOnly.singleFactor === "orbit.nodal_local_time_h.value" && JSON.stringify(ltanOnly.changedInputs) === JSON.stringify(["orbit.nodal_local_time_h.value"]), "LTAN 对照不是单因素");
expect(altitude.derivedFactor === "altitude" && altitude.derivedBase === "scheme-a" && altitude.derivedOther === "scheme-b" && altitude.derivedSource === "canonical_bytes", "高度派生说明不对");
expect(ltanOnly.derivedFactor === "ltan" && ltanOnly.derivedSource === "canonical_bytes", "LTAN 派生说明不对");
expect(altitude.schemeB.frozenIdentity === altitude.schemeB.sourceSha256 && ltanOnly.schemeB.frozenIdentity === ltanOnly.schemeB.sourceSha256, "派生方案的源哈希应等于其规范字节的冻结身份");
expect(altitude.sampleTimesSha256 === parsed.sampleTimesSha256 && ltanOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "单因素对照没有使用主对照的同一组样本时刻");
const altitudeRow = altitude.rows.find((item) => item.name === "orbit_altitude_m");
const altitudeLtan = altitude.rows.find((item) => item.name === "nodal_local_time_h");
expect(altitudeRow?.difference.raw === "100000.000000" && altitudeLtan?.difference.raw === "0.000000", "高度单因素把 LTAN 也改了");
const ltanAltitude = ltanOnly.rows.find((item) => item.name === "orbit_altitude_m");
const ltanRow = ltanOnly.rows.find((item) => item.name === "nodal_local_time_h");
expect(ltanAltitude?.difference.raw === "0.000000" && ltanRow?.difference.raw === "4.500000", "LTAN 单因素把高度也改了");
expect(altitude.scientificStatus === "unverified" && ltanOnly.outputMarking === "simulated", "单因素对照的标记不对");
expect(altitude.ledger.every((row) => row.marking === "simulated") && ltanOnly.ledger.every((row) => row.marking === "simulated"), "单因素账本不是 simulated");
expect(attitudeOnly.differenceClass === "single_factor" && attitudeOnly.singleFactor === "assumptions.attitude_mode.mode" && JSON.stringify(attitudeOnly.changedInputs) === JSON.stringify(["assumptions.attitude_mode.mode"]), "姿态对照不是单因素");
expect(attitudeOnly.derivedFactor === "attitude" && attitudeOnly.derivedBase === "scheme-a" && attitudeOnly.derivedOther === "scheme-attitude" && attitudeOnly.derivedSource === "canonical_bytes", "姿态派生说明不对");
expect(attitudeOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "姿态单因素没有使用主对照的同一组样本时刻");
expect(attitudeOnly.scientificStatus === "unverified" && attitudeOnly.outputMarking === "simulated", "姿态对照的标记不对");
expect(attitudeOnly.ledger.every((row) => row.marking === "simulated"), "姿态账本不是 simulated");
const attitudeAltitude = attitudeOnly.rows.find((item) => item.name === "orbit_altitude_m");
const attitudeLtan = attitudeOnly.rows.find((item) => item.name === "nodal_local_time_h");
const attitudeSun = attitudeOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const attitudeEclipse = attitudeOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(attitudeAltitude?.difference.raw === "0.000000" && attitudeLtan?.difference.raw === "0.000000", "姿态单因素改了轨道输入");
expect(attitudeSun?.difference.raw === "0.000000" && attitudeEclipse?.difference.raw === "0.000000", "姿态模式改变了光照或地影");
const attitudeGeneration = attitudeOnly.ledger.find((item) => item.name === "array_generation_w");
const attitudeMargin = attitudeOnly.ledger.find((item) => item.name === "power_margin_w");
expect(attitudeGeneration?.role === "power_port" && attitudeGeneration.sign === "positive_supply" && attitudeGeneration.difference.present && attitudeGeneration.difference.raw !== "0.000000", "姿态模式没有改变账本发电");
expect(attitudeMargin?.role === "system_total" && attitudeMargin.difference.raw === attitudeGeneration?.difference.raw, "姿态模式的功率裕度差不是发电差");
expect(
  attitudeGeneration !== undefined && differenceText(unchangedNames(attitudeOnly.unchangedQuantities), "array_generation_w", attitudeGeneration.difference) !== "不变",
  "姿态发电的差值被写成了不变",
);
expect(arrayPointingOnly.differenceClass === "single_factor" && arrayPointingOnly.singleFactor === "assumptions.array_pointing.mode" && JSON.stringify(arrayPointingOnly.changedInputs) === JSON.stringify(["assumptions.array_pointing.mode"]), "帆板指向对照不是单因素");
expect(arrayPointingOnly.derivedFactor === "array_pointing" && arrayPointingOnly.derivedBase === "scheme-a" && arrayPointingOnly.derivedOther === "scheme-array-pointing" && arrayPointingOnly.derivedSource === "canonical_bytes", "帆板指向派生说明不对");
expect(arrayPointingOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "帆板指向单因素没有使用主对照的同一组样本时刻");
expect(arrayPointingOnly.scientificStatus === "unverified" && arrayPointingOnly.outputMarking === "simulated", "帆板指向对照的标记不对");
expect(arrayPointingOnly.ledger.every((row) => row.marking === "simulated"), "帆板指向账本不是 simulated");
const pointingAltitude = arrayPointingOnly.rows.find((item) => item.name === "orbit_altitude_m");
const pointingLtan = arrayPointingOnly.rows.find((item) => item.name === "nodal_local_time_h");
const pointingSun = arrayPointingOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const pointingEclipse = arrayPointingOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(pointingAltitude?.difference.raw === "0.000000" && pointingLtan?.difference.raw === "0.000000", "帆板指向单因素改了轨道输入");
expect(pointingSun?.difference.raw === "0.000000" && pointingEclipse?.difference.raw === "0.000000", "帆板指向改变了光照或地影");
const pointingGeneration = arrayPointingOnly.ledger.find((item) => item.name === "array_generation_w");
const pointingMargin = arrayPointingOnly.ledger.find((item) => item.name === "power_margin_w");
expect(pointingGeneration?.role === "power_port" && pointingGeneration.sign === "positive_supply" && pointingGeneration.difference.present && pointingGeneration.difference.raw !== "0.000000", "帆板指向没有改变账本发电");
expect(pointingMargin?.role === "system_total" && pointingMargin.difference.raw === pointingGeneration?.difference.raw, "帆板指向的功率裕度差不是发电差");
const pointingDomain = arrayPointingOnly.domains.find((item) => item.model === "array_pointing");
expect(pointingDomain?.text.includes("body_fixed") === true && pointingDomain.text.includes("sun_facing") === true, "帆板指向适用域没有写明模式词");
expect(batteryOnly.differenceClass === "single_factor" && batteryOnly.singleFactor === "assumptions.battery.energy_capacity_j.value" && JSON.stringify(batteryOnly.changedInputs) === JSON.stringify(["assumptions.battery.energy_capacity_j.value"]), "蓄电池对照不是单因素");
expect(batteryOnly.derivedFactor === "battery_capacity" && batteryOnly.derivedBase === "scheme-b" && batteryOnly.derivedOther === "scheme-battery" && batteryOnly.derivedSource === "canonical_bytes", "蓄电池派生说明不对");
expect(batteryOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "蓄电池单因素没有使用主对照的同一组样本时刻");
expect(batteryOnly.scientificStatus === "unverified" && batteryOnly.outputMarking === "simulated", "蓄电池对照的标记不对");
expect(batteryOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "蓄电池账本不是纯瓦特账");
const batteryAltitude = batteryOnly.rows.find((item) => item.name === "orbit_altitude_m");
const batteryLtan = batteryOnly.rows.find((item) => item.name === "nodal_local_time_h");
const batterySun = batteryOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const batteryEclipse = batteryOnly.rows.find((item) => item.name === "eclipse_duration_s");
const batteryMargin = batteryOnly.rows.find((item) => item.name === "power_margin_w");
expect(batteryAltitude?.difference.raw === "0.000000" && batteryLtan?.difference.raw === "0.000000", "蓄电池单因素改了轨道输入");
expect(batterySun?.difference.raw === "0.000000" && batteryEclipse?.difference.raw === "0.000000", "蓄电池容量改变了光照或地影时长");
expect(batteryMargin?.difference.raw === "0.000000", "蓄电池容量改变了瓦特功率裕度");
const batteryLoadJ = batteryOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const batteryGenJ = batteryOnly.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
const batteryMarginJ = batteryOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
expect(batteryLoadJ?.difference.raw === "0.000000" && batteryGenJ?.schemeA.raw === "0.000000" && batteryGenJ.schemeB.raw === "0.000000", "蓄电池单因素改变了地影抽取或发电");
expect(batteryMarginJ?.difference.present === true && batteryMarginJ.difference.raw !== "0.000000", "蓄电池容量没有改变地影焦耳余量");
expect(
  batteryMarginJ !== undefined && differenceText(unchangedNames(batteryOnly.unchangedQuantities), "eclipse_energy_margin_j", batteryMarginJ.difference) !== "不变",
  "蓄电池余量的变化被写成了不变",
);
expect(batteryOnly.eclipseVerdictA === "deficit" && batteryOnly.eclipseVerdictB === "carries", "蓄电池单因素没有从亏缺变成可以携带");
expect(batteryOnly.eclipseEnergy.every((row) => row.unit === "J" && row.role === "eclipse_joule" && row.sign === "not_in_power_total" && row.marking === "simulated"), "蓄电池地影焦耳合同不对");
const batteryDomain = batteryOnly.domains.find((item) => item.model === "battery");
expect(batteryDomain?.text.includes("not added to power_margin_w") === true && batteryDomain.text.includes("eclipse samples to 0 W") === true, "蓄电池适用域没有写明焦耳不进瓦特合计");
expect(batteryUsableFractionOnly.differenceClass === "single_factor" && batteryUsableFractionOnly.singleFactor === "assumptions.battery.usable_fraction.value" && JSON.stringify(batteryUsableFractionOnly.changedInputs) === JSON.stringify(["assumptions.battery.usable_fraction.value"]), "可用比例对照不是单因素");
expect(batteryUsableFractionOnly.derivedFactor === "battery_usable_fraction" && batteryUsableFractionOnly.derivedBase === "scheme-b" && batteryUsableFractionOnly.derivedOther === "scheme-battery-usable-fraction" && batteryUsableFractionOnly.derivedSource === "canonical_bytes", "可用比例派生说明不对");
expect(batteryUsableFractionOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "可用比例单因素没有使用主对照的同一组样本时刻");
expect(batteryUsableFractionOnly.scientificStatus === "unverified" && batteryUsableFractionOnly.outputMarking === "simulated", "可用比例对照的标记不对");
expect(batteryUsableFractionOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "可用比例账本不是纯瓦特账");
expect(batteryUsableFractionOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j", "可用比例里不变的量没有按命令行列出");
const usableFractionGeneration = batteryUsableFractionOnly.ledger.find((item) => item.name === "array_generation_w");
const usableFractionMargin = batteryUsableFractionOnly.ledger.find((item) => item.name === "power_margin_w");
const usableFractionLow = batteryUsableFractionOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const usableFractionHigh = batteryUsableFractionOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const usableFractionLoad = batteryUsableFractionOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const usableFractionGen = batteryUsableFractionOnly.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
const usableFractionUsable = batteryUsableFractionOnly.eclipseEnergy.find((item) => item.name === "battery_usable_energy_j");
const usableFractionEnergyMargin = batteryUsableFractionOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
expect(usableFractionGeneration?.schemeA.raw === "10.774676" && usableFractionGeneration.schemeB.raw === "10.774676" && usableFractionGeneration.difference.raw === "0.000000", "可用比例改变了发电");
expect(usableFractionMargin?.schemeA.raw === "-19.225324" && usableFractionMargin.schemeB.raw === "-19.225324" && usableFractionMargin.difference.raw === "0.000000", "可用比例改变了功率裕度");
expect(usableFractionLow?.schemeA.raw === "205.973620" && usableFractionLow.difference.raw === "0.000000" && usableFractionLow.marking === "simulated", "可用比例改变了温度低值");
expect(usableFractionHigh?.schemeA.raw === "275.017099" && usableFractionHigh.difference.raw === "0.000000" && usableFractionHigh.marking === "simulated", "可用比例改变了温度高值");
expect(usableFractionLoad?.schemeA.raw === "61877.410238" && usableFractionLoad.difference.raw === "0.000000" && usableFractionGen?.schemeA.raw === "0.000000" && usableFractionGen.difference.raw === "0.000000", "可用比例改变了地影抽取或发电");
expect(usableFractionUsable?.schemeA.raw === "43200.000000" && usableFractionUsable.schemeB.raw === "27000.000000" && usableFractionUsable.difference.raw === "-16200.000000" && usableFractionUsable.marking === "simulated", "可用能量没有出现命令行给出的差值");
expect(usableFractionEnergyMargin?.schemeA.raw === "-18677.410238" && usableFractionEnergyMargin.schemeB.raw === "-34877.410238" && usableFractionEnergyMargin.difference.raw === "-16200.000000" && usableFractionEnergyMargin.marking === "simulated", "地影能量余量没有出现命令行给出的差值");
expect(batteryUsableFractionOnly.eclipseVerdictA === "deficit" && batteryUsableFractionOnly.eclipseVerdictB === "deficit", "可用比例对照的地影结论不对");
const usableFractionUnchanged = unchangedNames(batteryUsableFractionOnly.unchangedQuantities);
for (const name of ["illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"]) {
  expect(isListedUnchanged(usableFractionUnchanged, name) === false, `${name} 差值为 0 时也不改写成不变`);
}
expect(
  usableFractionUsable !== undefined && differenceText(usableFractionUnchanged, "battery_usable_energy_j", usableFractionUsable.difference) === "-16200",
  "可用能量的差值被写成了不变",
);
expect(batteryUsableFractionOnly.notes.some((note) => note.includes("仅蓄电池可用比例发生变化") && note.includes("不是充放电效率")), "输出没有写明可用比例只进入可用能量");
const usableFractionDomain = batteryUsableFractionOnly.domains.find((item) => item.model === "battery");
expect(usableFractionDomain?.text.includes("battery_usable_fraction changes only assumptions.battery.usable_fraction.value") === true && usableFractionDomain.text.includes("does not enter the watt ledger or the temperature envelope") === true, "蓄电池适用域没有写明可用比例已经进入可用能量");
expect(batteryChargeDischargeEfficiencyOnly.differenceClass === "single_factor" && batteryChargeDischargeEfficiencyOnly.singleFactor === "assumptions.battery.charge_discharge_efficiency.value" && JSON.stringify(batteryChargeDischargeEfficiencyOnly.changedInputs) === JSON.stringify(["assumptions.battery.charge_discharge_efficiency.value"]), "充放电效率对照不是单因素");
expect(batteryChargeDischargeEfficiencyOnly.derivedFactor === "battery_charge_discharge_efficiency" && batteryChargeDischargeEfficiencyOnly.derivedBase === "scheme-a" && batteryChargeDischargeEfficiencyOnly.derivedOther === "scheme-battery-charge-discharge-efficiency" && batteryChargeDischargeEfficiencyOnly.derivedSource === "canonical_bytes", "充放电效率派生说明不对");
expect(batteryChargeDischargeEfficiencyOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "充放电效率单因素没有使用主对照的同一组样本时刻");
expect(batteryChargeDischargeEfficiencyOnly.scientificStatus === "unverified" && batteryChargeDischargeEfficiencyOnly.outputMarking === "simulated", "充放电效率对照的标记不对");
expect(batteryChargeDischargeEfficiencyOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "充放电效率账本不是纯瓦特账");
expect(batteryChargeDischargeEfficiencyOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j", "充放电效率里不变的量没有按命令行列出");
const efficiencyGeneration = batteryChargeDischargeEfficiencyOnly.ledger.find((item) => item.name === "array_generation_w");
const efficiencyMargin = batteryChargeDischargeEfficiencyOnly.ledger.find((item) => item.name === "power_margin_w");
const efficiencyLow = batteryChargeDischargeEfficiencyOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const efficiencyHigh = batteryChargeDischargeEfficiencyOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const efficiencyLoad = batteryChargeDischargeEfficiencyOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const efficiencyGen = batteryChargeDischargeEfficiencyOnly.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
const efficiencyUsable = batteryChargeDischargeEfficiencyOnly.eclipseEnergy.find((item) => item.name === "battery_usable_energy_j");
const efficiencyEnergyMargin = batteryChargeDischargeEfficiencyOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
expect(efficiencyGeneration?.schemeA.raw === "43.728951" && efficiencyGeneration.schemeB.raw === "43.728951" && efficiencyGeneration.difference.raw === "0.000000", "充放电效率改变了发电");
expect(efficiencyMargin?.schemeA.raw === "13.728951" && efficiencyMargin.schemeB.raw === "13.728951" && efficiencyMargin.difference.raw === "0.000000", "充放电效率改变了功率裕度");
expect(efficiencyLow?.schemeA.raw === "255.729250" && efficiencyLow.difference.raw === "0.000000" && efficiencyLow.marking === "simulated", "充放电效率改变了温度低值");
expect(efficiencyHigh?.schemeA.raw === "260.176601" && efficiencyHigh.difference.raw === "0.000000" && efficiencyHigh.marking === "simulated", "充放电效率改变了温度高值");
expect(efficiencyLoad?.schemeA.raw === "0.000000" && efficiencyLoad.difference.raw === "0.000000" && efficiencyGen?.schemeA.raw === "0.000000" && efficiencyGen.difference.raw === "0.000000", "充放电效率改变了地影抽取或发电");
expect(efficiencyUsable?.schemeA.raw === "43200.000000" && efficiencyUsable.schemeB.raw === "34560.000000" && efficiencyUsable.difference.raw === "-8640.000000" && efficiencyUsable.marking === "simulated", "充放电效率没有让可用能量出现命令行给出的差值");
expect(efficiencyEnergyMargin?.schemeA.raw === "43200.000000" && efficiencyEnergyMargin.schemeB.raw === "34560.000000" && efficiencyEnergyMargin.difference.raw === "-8640.000000" && efficiencyEnergyMargin.marking === "simulated", "充放电效率没有让地影能量余量出现命令行给出的差值");
expect(batteryChargeDischargeEfficiencyOnly.eclipseVerdictA === "carries" && batteryChargeDischargeEfficiencyOnly.eclipseVerdictB === "carries", "充放电效率对照的地影结论不对");
const efficiencyUnchanged = unchangedNames(batteryChargeDischargeEfficiencyOnly.unchangedQuantities);
for (const name of ["illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"]) {
  expect(isListedUnchanged(efficiencyUnchanged, name) === false, `${name} 差值为 0 时也不改写成不变`);
}
expect(
  efficiencyUsable !== undefined && differenceText(efficiencyUnchanged, "battery_usable_energy_j", efficiencyUsable.difference) === "-8640",
  "可用能量的差值被写成了不变",
);
expect(batteryChargeDischargeEfficiencyOnly.notes.some((note) => note.includes("仅蓄电池充放电效率发生变化") && note.includes("合成一个因素") && note.includes("至少 1 J")), "输出没有写明充放电效率只进入可用能量");
const efficiencyDomain = batteryChargeDischargeEfficiencyOnly.domains.find((item) => item.model === "battery");
expect(efficiencyDomain?.text.includes("battery_charge_discharge_efficiency changes only assumptions.battery.charge_discharge_efficiency.value") === true && efficiencyDomain.text.includes("one shared factor on usable energy") === true && efficiencyDomain.text.includes("at least 1 J") === true, "蓄电池适用域没有写明充放电效率已经进入可用能量");
expect(radiatorOnly.differenceClass === "single_factor" && radiatorOnly.singleFactor === "radiators[0].width_m" && JSON.stringify(radiatorOnly.changedInputs) === JSON.stringify(["radiators[0].width_m"]), "散热面积对照不是单因素");
expect(radiatorOnly.derivedFactor === "radiator_area" && radiatorOnly.derivedBase === "scheme-a" && radiatorOnly.derivedOther === "scheme-radiator" && radiatorOnly.derivedSource === "canonical_bytes", "散热面积派生说明不对");
expect(radiatorOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "散热面积单因素没有使用主对照的同一组样本时刻");
expect(radiatorOnly.scientificStatus === "unverified" && radiatorOnly.outputMarking === "simulated", "散热面积对照的标记不对");
expect(radiatorOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "散热面积账本不是纯瓦特或温度账");
expect(radiatorOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "不变的量没有按命令行列出");
const radiatorLow = radiatorOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const radiatorHigh = radiatorOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(radiatorLow?.marking === "simulated" && radiatorLow.unit === "K" && radiatorLow.difference.raw === "-25.231660", "温度低值没有出现命令行给出的差值");
expect(radiatorHigh?.marking === "simulated" && radiatorHigh.unit === "K" && radiatorHigh.difference.raw === "-21.165579", "温度高值没有出现命令行给出的差值");
const radiatorGeneration = radiatorOnly.ledger.find((item) => item.name === "array_generation_w");
const radiatorMargin = radiatorOnly.ledger.find((item) => item.name === "power_margin_w");
expect(radiatorGeneration?.difference.raw === "0.000000" && radiatorMargin?.difference.raw === "0.000000", "散热面积改变了发电或功率裕度");
expect(radiatorOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "散热面积改变了地影焦耳");
expect(radiatorOnly.notes.some((note) => note.includes("差值为 0，不是变化")), "输出没有写明不变的量不是变化");
const radiatorDomain = radiatorOnly.domains.find((item) => item.model === "thermal");
expect(radiatorDomain?.text.includes("width_m times height_m") === true && radiatorDomain.text.includes("the array node owns solar-array planforms") === true && radiatorDomain.text.includes("the two nodes do not exchange heat") === true && radiatorDomain.text.includes("no finite-element model") === true, "热适用域没有写明面积和单节点包络");
expect(arrayAreaOnly.differenceClass === "single_factor" && arrayAreaOnly.singleFactor === "solar_arrays.width_m" && JSON.stringify(arrayAreaOnly.changedInputs) === JSON.stringify(["solar_arrays[0].width_m", "solar_arrays[1].width_m"]), "帆板面积对照不是单因素");
expect(arrayAreaOnly.derivedFactor === "array_area" && arrayAreaOnly.derivedBase === "scheme-a" && arrayAreaOnly.derivedOther === "scheme-array-area" && arrayAreaOnly.derivedSource === "canonical_bytes", "帆板面积派生说明不对");
expect(arrayAreaOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "帆板面积单因素没有使用主对照的同一组样本时刻");
expect(arrayAreaOnly.scientificStatus === "unverified" && arrayAreaOnly.outputMarking === "simulated", "帆板面积对照的标记不对");
expect(arrayAreaOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "帆板面积账本不是纯瓦特或温度账");
expect(arrayAreaOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "帆板面积里不变的量没有按命令行列出");
const arrayAreaGeneration = arrayAreaOnly.ledger.find((item) => item.name === "array_generation_w");
const arrayAreaMargin = arrayAreaOnly.ledger.find((item) => item.name === "power_margin_w");
const arrayAreaAux = arrayAreaOnly.auxiliary.find((item) => item.name === "generated_power_w");
expect(arrayAreaGeneration?.difference.raw === "43.728951" && arrayAreaGeneration.schemeA.raw === "43.728951" && arrayAreaGeneration.schemeB.raw === "87.457903", "帆板发电没有出现命令行给出的差值");
expect(arrayAreaMargin?.difference.raw === "43.728951" && arrayAreaMargin.schemeA.raw === "13.728951" && arrayAreaMargin.schemeB.raw === "57.457903", "功率裕度没有出现命令行给出的差值");
expect(arrayAreaAux?.difference.raw === "43.728951" && arrayAreaAux.marking === "simulated", "辅助发电没有出现命令行给出的差值");
expect(
  arrayAreaGeneration !== undefined && differenceText(unchangedNames(arrayAreaOnly.unchangedQuantities), "array_generation_w", arrayAreaGeneration.difference) === "43.728951",
  "帆板发电的差值被写成了不变",
);
const arrayAreaLow = arrayAreaOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const arrayAreaHigh = arrayAreaOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(arrayAreaLow?.marking === "simulated" && arrayAreaLow.unit === "K" && arrayAreaLow.difference.raw === "0.000000", "温度低值没有出现命令行给出的差值");
expect(arrayAreaHigh?.marking === "simulated" && arrayAreaHigh.unit === "K" && arrayAreaHigh.difference.raw === "0.000000", "温度高值没有出现命令行给出的差值");
expect(arrayAreaOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "帆板面积改变了地影焦耳");
const arrayAreaUnchanged = unchangedNames(arrayAreaOnly.unchangedQuantities);
for (const name of arrayAreaUnchanged) {
  const found = findQuantity(arrayAreaOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(arrayAreaUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(arrayAreaUnchanged, "body_temperature_envelope_low_k") === true && isListedUnchanged(arrayAreaUnchanged, "array_temperature_envelope_low_k") === true, "相消的节点温度没有列入不变的量");
expect(isListedUnchanged(arrayAreaUnchanged, "array_generation_w") === false && isListedUnchanged(arrayAreaUnchanged, "power_margin_w") === false, "发电或功率裕度被列入不变的量");
const arrayAreaPower = arrayAreaOnly.domains.find((item) => item.model === "power");
expect(arrayAreaPower?.text.includes("width_m times height_m") === true && arrayAreaPower.text.includes("authorized geometric size for generation") === true, "电源适用域没有写明帆板面积");
expect(arrayCellEfficiencyOnly.differenceClass === "single_factor" && arrayCellEfficiencyOnly.singleFactor === "solar_arrays.cell_efficiency" && JSON.stringify(arrayCellEfficiencyOnly.changedInputs) === JSON.stringify(["solar_arrays[0].cell_efficiency", "solar_arrays[1].cell_efficiency"]), "电池效率对照不是单因素");
expect(arrayCellEfficiencyOnly.derivedFactor === "array_cell_efficiency" && arrayCellEfficiencyOnly.derivedBase === "scheme-a" && arrayCellEfficiencyOnly.derivedOther === "scheme-array-cell-efficiency" && arrayCellEfficiencyOnly.derivedSource === "canonical_bytes", "电池效率派生说明不对");
expect(arrayEfficiencyTemperatureCoeffOnly.differenceClass === "single_factor" && arrayEfficiencyTemperatureCoeffOnly.singleFactor === "solar_arrays.efficiency_temperature_coeff_per_k" && JSON.stringify(arrayEfficiencyTemperatureCoeffOnly.changedInputs) === JSON.stringify(["solar_arrays[0].efficiency_temperature_coeff_per_k", "solar_arrays[1].efficiency_temperature_coeff_per_k"]), "效率温度系数对照不是单因素");
expect(arrayEfficiencyTemperatureCoeffOnly.derivedFactor === "array_efficiency_temperature_coeff" && arrayEfficiencyTemperatureCoeffOnly.derivedBase === "scheme-a" && arrayEfficiencyTemperatureCoeffOnly.derivedOther === "scheme-array-efficiency-temperature-coeff" && arrayEfficiencyTemperatureCoeffOnly.derivedSource === "canonical_bytes", "效率温度系数派生说明不对");
expect(arrayEfficiencyTemperatureCoeffOnly.scientificStatus === "unverified" && arrayEfficiencyTemperatureCoeffOnly.outputMarking === "simulated", "效率温度系数对照的标记不对");
expect(arrayEfficiencyTemperatureCoeffOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "效率温度系数里不变的量没有按命令行列出");
const temperatureCoeffGeneration = arrayEfficiencyTemperatureCoeffOnly.ledger.find((item) => item.name === "array_generation_w");
const temperatureCoeffMargin = arrayEfficiencyTemperatureCoeffOnly.ledger.find((item) => item.name === "power_margin_w");
expect(temperatureCoeffGeneration?.schemeA.raw === "43.728951" && temperatureCoeffGeneration.schemeB.raw === "42.594431" && temperatureCoeffGeneration.difference.raw === "-1.134521", "效率温度系数没有让帆板发电出现命令行给出的差值");
expect(temperatureCoeffMargin?.schemeA.raw === "13.728951" && temperatureCoeffMargin.schemeB.raw === "12.594431" && temperatureCoeffMargin.difference.raw === "-1.134521", "效率温度系数没有让功率裕度出现命令行给出的差值");
const temperatureCoeffLow = arrayEfficiencyTemperatureCoeffOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const temperatureCoeffHigh = arrayEfficiencyTemperatureCoeffOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(temperatureCoeffLow?.difference.raw === "0.000000" && temperatureCoeffLow.schemeA.raw === "305.188877" && temperatureCoeffHigh?.difference.raw === "0.000000" && temperatureCoeffHigh.schemeA.raw === "305.188877", "效率温度系数改动了帆板温度");
expect(isListedUnchanged(unchangedNames(arrayEfficiencyTemperatureCoeffOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(arrayEfficiencyTemperatureCoeffOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(arrayEfficiencyTemperatureCoeffOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const temperatureCoeffPower = arrayEfficiencyTemperatureCoeffOnly.domains.find((item) => item.model === "power");
expect(temperatureCoeffPower?.text.includes("efficiency_temperature_coeff_per_k") === true && temperatureCoeffPower.text.includes("not a DET voltage model") === true, "电源适用域没有写明效率温度系数");
expect(lineLossOnly.differenceClass === "single_factor" && lineLossOnly.singleFactor === "assumptions.line_loss_fraction" && JSON.stringify(lineLossOnly.changedInputs) === JSON.stringify(["assumptions.line_loss_fraction"]), "线损对照不是单因素");
expect(lineLossOnly.derivedFactor === "line_loss" && lineLossOnly.derivedBase === "scheme-a" && lineLossOnly.derivedOther === "scheme-line-loss" && lineLossOnly.derivedSource === "canonical_bytes", "线损派生说明不对");
expect(lineLossOnly.scientificStatus === "unverified" && lineLossOnly.outputMarking === "simulated", "线损对照的标记不对");
expect(lineLossOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "线损里不变的量没有按命令行列出");
const lineLossGeneration = lineLossOnly.ledger.find((item) => item.name === "array_generation_w");
const lineLossMargin = lineLossOnly.ledger.find((item) => item.name === "power_margin_w");
expect(lineLossGeneration?.schemeA.raw === "43.728951" && lineLossGeneration.schemeB.raw === "41.542504" && lineLossGeneration.difference.raw === "-2.186448", "线损没有让帆板发电出现命令行给出的差值");
expect(lineLossMargin?.schemeA.raw === "13.728951" && lineLossMargin.schemeB.raw === "11.542504" && lineLossMargin.difference.raw === "-2.186448", "线损没有让功率裕度出现命令行给出的差值");
const lineLossBodyLow = lineLossOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const lineLossArrayHigh = lineLossOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(lineLossBodyLow?.difference.raw === "0.000000" && lineLossBodyLow.schemeA.raw === "255.729250" && lineLossArrayHigh?.difference.raw === "0.000000" && lineLossArrayHigh.schemeA.raw === "305.188877", "线损改动了温度包络");
expect(lineLossOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "线损改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(lineLossOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(lineLossOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(lineLossOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const lineLossPower = lineLossOnly.domains.find((item) => item.model === "power");
expect(lineLossPower?.text.includes("line_loss_fraction") === true && lineLossPower.text.includes("not an incidence modifier") === true && lineLossPower.text.includes("efficiency_temperature_coeff_per_k") === true, "电源适用域没有写明线损或效率温度系数");
const lineLossThermal = lineLossOnly.domains.find((item) => item.model === "thermal");
expect(lineLossThermal?.text.includes("line_loss_fraction") === true && lineLossThermal.text.includes("harness ohmic heat is not a node") === true, "热适用域没有写明线损不进入残差");
expect(lineLossOnly.notes.some((note) => note.includes("仅可选线损分数发生变化") && note.includes("不抄讲义里的百分数")), "输出没有写明线损只进入发电");
expect(designMarginOnly.differenceClass === "single_factor" && designMarginOnly.singleFactor === "assumptions.design_margin_fraction" && JSON.stringify(designMarginOnly.changedInputs) === JSON.stringify(["assumptions.design_margin_fraction"]), "设计裕度对照不是单因素");
expect(designMarginOnly.derivedFactor === "design_margin" && designMarginOnly.derivedBase === "scheme-a" && designMarginOnly.derivedOther === "scheme-design-margin" && designMarginOnly.derivedSource === "canonical_bytes", "设计裕度派生说明不对");
expect(designMarginOnly.scientificStatus === "unverified" && designMarginOnly.outputMarking === "simulated", "设计裕度对照的标记不对");
expect(designMarginOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "设计裕度里不变的量没有按命令行列出");
const designMarginGeneration = designMarginOnly.ledger.find((item) => item.name === "array_generation_w");
const designMarginPowerMargin = designMarginOnly.ledger.find((item) => item.name === "power_margin_w");
expect(designMarginGeneration?.schemeA.raw === "43.728951" && designMarginGeneration.schemeB.raw === "42.417083" && designMarginGeneration.difference.raw === "-1.311869", "设计裕度没有让帆板发电出现命令行给出的差值");
expect(designMarginPowerMargin?.schemeA.raw === "13.728951" && designMarginPowerMargin.schemeB.raw === "12.417083" && designMarginPowerMargin.difference.raw === "-1.311869", "设计裕度没有让功率裕度出现命令行给出的差值");
const designMarginBodyLow = designMarginOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const designMarginArrayHigh = designMarginOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(designMarginBodyLow?.difference.raw === "0.000000" && designMarginBodyLow.schemeA.raw === "255.729250" && designMarginArrayHigh?.difference.raw === "0.000000" && designMarginArrayHigh.schemeA.raw === "305.188877" && designMarginArrayHigh.schemeB.raw === "305.188877", "设计裕度改动了温度包络");
expect(designMarginOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "设计裕度改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(designMarginOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(designMarginOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(designMarginOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const designMarginPower = designMarginOnly.domains.find((item) => item.model === "power");
expect(designMarginPower?.text.includes("design_margin_fraction") === true && designMarginPower.text.includes("planning contingency") === true, "电源适用域没有写明设计裕度");
const designMarginThermal = designMarginOnly.domains.find((item) => item.model === "thermal");
expect(designMarginThermal?.text.includes("design_margin_fraction") === true && designMarginThermal.text.includes("not written into this residual") === true, "热适用域没有写明设计裕度不进入残差");
expect(designMarginOnly.notes.some((note) => note.includes("仅可选设计裕度分数发生变化") && note.includes("不抄讲义里的百分数")), "输出没有写明设计裕度只进入发电");
expect(iamOnly.differenceClass === "single_factor" && iamOnly.singleFactor === "assumptions.iam_b0" && JSON.stringify(iamOnly.changedInputs) === JSON.stringify(["assumptions.iam_b0"]), "入射角修正对照不是单因素");
expect(iamOnly.derivedFactor === "iam" && iamOnly.derivedBase === "scheme-a" && iamOnly.derivedOther === "scheme-iam" && iamOnly.derivedSource === "canonical_bytes", "入射角修正派生说明不对");
expect(iamOnly.scientificStatus === "unverified" && iamOnly.outputMarking === "simulated", "入射角修正对照的标记不对");
expect(iamOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "入射角修正里不变的量没有按命令行列出");
const iamGeneration = iamOnly.ledger.find((item) => item.name === "array_generation_w");
const iamMargin = iamOnly.ledger.find((item) => item.name === "power_margin_w");
expect(iamGeneration?.schemeA.raw === "43.728951" && iamGeneration.schemeB.raw === "42.626605" && iamGeneration.difference.raw === "-1.102346", "入射角修正没有让帆板发电出现命令行给出的差值");
expect(iamMargin?.schemeA.raw === "13.728951" && iamMargin.schemeB.raw === "12.626605" && iamMargin.difference.raw === "-1.102346", "入射角修正没有让功率裕度出现命令行给出的差值");
const iamArrayLow = iamOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const iamArrayHigh = iamOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
const iamBodyLow = iamOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
expect(iamArrayLow?.schemeA.raw === "305.188877" && iamArrayLow.schemeB.raw === "303.247076" && iamArrayLow.difference.raw === "-1.941801", "入射角修正没有让帆板温度低值出现命令行给出的差值");
expect(iamArrayHigh?.schemeA.raw === "305.188877" && iamArrayHigh.schemeB.raw === "303.247076" && iamArrayHigh.difference.raw === "-1.941801", "入射角修正没有让帆板温度高值出现命令行给出的差值");
expect(iamBodyLow?.difference.raw === "0.000000" && iamBodyLow.schemeA.raw === "255.729250", "入射角修正改动了本体温度");
expect(isListedUnchanged(unchangedNames(iamOnly.unchangedQuantities), "array_temperature_envelope_low_k") === false && isListedUnchanged(unchangedNames(iamOnly.unchangedQuantities), "array_temperature_envelope_high_k") === false, "有差值的帆板温度被写成不变");
expect(iamOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "入射角修正改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(iamOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(iamOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(iamOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const iamPower = iamOnly.domains.find((item) => item.model === "power");
expect(iamPower?.text.includes("iam_b0") === true && iamPower.text.includes("does not replace the cosine") === true, "电源适用域没有写明入射角修正");
expect(iamOnly.notes.some((note) => note.includes("仅可选入射角修正系数发生变化") && note.includes("不抄讲义里的百分数") && note.includes("不是寿命末期") && note.includes("不是设计裕度")), "输出没有写明入射角修正的范围");
expect(eolOnly.differenceClass === "single_factor" && eolOnly.singleFactor === "assumptions.eol_degradation" && JSON.stringify(eolOnly.changedInputs) === JSON.stringify(["assumptions.eol_degradation"]), "寿命末期退化对照不是单因素");
expect(eolOnly.derivedFactor === "eol" && eolOnly.derivedBase === "scheme-a" && eolOnly.derivedOther === "scheme-eol" && eolOnly.derivedSource === "canonical_bytes", "寿命末期退化派生说明不对");
expect(eolOnly.scientificStatus === "unverified" && eolOnly.outputMarking === "simulated", "寿命末期退化对照的标记不对");
expect(eolOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "寿命末期退化里不变的量没有按命令行列出");
const eolGeneration = eolOnly.ledger.find((item) => item.name === "array_generation_w");
const eolMargin = eolOnly.ledger.find((item) => item.name === "power_margin_w");
expect(eolGeneration?.schemeA.raw === "43.728951" && eolGeneration.schemeB.raw === "42.417083" && eolGeneration.difference.raw === "-1.311869", "寿命末期退化没有让帆板发电出现命令行给出的差值");
expect(eolMargin?.schemeA.raw === "13.728951" && eolMargin.schemeB.raw === "12.417083" && eolMargin.difference.raw === "-1.311869", "寿命末期退化没有让功率裕度出现命令行给出的差值");
const eolArrayLow = eolOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const eolArrayHigh = eolOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
const eolBodyLow = eolOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
expect(eolArrayLow?.schemeA.raw === "305.188877" && eolArrayLow.schemeB.raw === "306.102402" && eolArrayLow.difference.raw === "0.913525", "寿命末期退化没有让帆板温度低值出现命令行给出的差值");
expect(eolArrayHigh?.schemeA.raw === "305.188877" && eolArrayHigh.schemeB.raw === "306.102402" && eolArrayHigh.difference.raw === "0.913525", "寿命末期退化没有让帆板温度高值出现命令行给出的差值");
expect(eolBodyLow?.difference.raw === "0.000000" && eolBodyLow.schemeA.raw === "255.729250", "寿命末期退化改动了本体温度");
expect(isListedUnchanged(unchangedNames(eolOnly.unchangedQuantities), "array_temperature_envelope_low_k") === false && isListedUnchanged(unchangedNames(eolOnly.unchangedQuantities), "array_temperature_envelope_high_k") === false, "有差值的帆板温度被写成不变");
expect(eolOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "寿命末期退化改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(eolOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(eolOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(eolOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const eolPower = eolOnly.domains.find((item) => item.model === "power");
expect(eolPower?.text.includes("eol_degradation") === true && eolPower.text.includes("same effective efficiency") === true, "电源适用域没有写明寿命末期退化");
expect(eolOnly.notes.some((note) => note.includes("仅可选寿命末期退化分数发生变化") && note.includes("不是讲义里的剩余 93%") && note.includes("不是设计裕度")), "输出没有写明寿命末期退化的范围");
expect(arrayCellEfficiencyOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "电池效率单因素没有使用主对照的同一组样本时刻");
expect(arrayCellEfficiencyOnly.scientificStatus === "unverified" && arrayCellEfficiencyOnly.outputMarking === "simulated", "电池效率对照的标记不对");
expect(arrayCellEfficiencyOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "电池效率账本不是纯瓦特或温度账");
expect(arrayCellEfficiencyOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "电池效率里不变的量没有按命令行列出");
const cellEfficiencyGeneration = arrayCellEfficiencyOnly.ledger.find((item) => item.name === "array_generation_w");
const cellEfficiencyMargin = arrayCellEfficiencyOnly.ledger.find((item) => item.name === "power_margin_w");
const cellEfficiencyAux = arrayCellEfficiencyOnly.auxiliary.find((item) => item.name === "generated_power_w");
const cellEfficiencyBus = arrayCellEfficiencyOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(cellEfficiencyGeneration?.difference.raw === "14.576317" && cellEfficiencyGeneration.schemeA.raw === "43.728951" && cellEfficiencyGeneration.schemeB.raw === "58.305268", "电池效率没有让帆板发电出现命令行给出的差值");
expect(cellEfficiencyMargin?.difference.raw === "14.576317" && cellEfficiencyMargin.schemeA.raw === "13.728951" && cellEfficiencyMargin.schemeB.raw === "28.305268", "电池效率没有让功率裕度出现命令行给出的差值");
expect(cellEfficiencyAux?.difference.raw === "14.576317" && cellEfficiencyAux.marking === "simulated", "辅助发电没有出现命令行给出的差值");
expect(cellEfficiencyBus?.difference.raw === "0.000000" && cellEfficiencyBus.schemeA.raw === "30.000000" && cellEfficiencyBus.marking === "simulated", "电池效率改动了合成后的轨道平均负载");
expect(
  cellEfficiencyGeneration !== undefined && differenceText(unchangedNames(arrayCellEfficiencyOnly.unchangedQuantities), "array_generation_w", cellEfficiencyGeneration.difference) === "14.576317",
  "帆板发电的差值被写成了不变",
);
const cellEfficiencyLow = arrayCellEfficiencyOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const cellEfficiencyHigh = arrayCellEfficiencyOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(cellEfficiencyLow?.marking === "simulated" && cellEfficiencyLow.unit === "K" && cellEfficiencyLow.schemeA.raw === "305.188877" && cellEfficiencyLow.schemeB.raw === "294.438079" && cellEfficiencyLow.difference.raw === "-10.750798", "温度低值没有出现命令行给出的差值");
expect(cellEfficiencyHigh?.marking === "simulated" && cellEfficiencyHigh.unit === "K" && cellEfficiencyHigh.schemeA.raw === "305.188877" && cellEfficiencyHigh.schemeB.raw === "294.438079" && cellEfficiencyHigh.difference.raw === "-10.750798", "温度高值没有出现命令行给出的差值");
expect(arrayCellEfficiencyOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "电池效率改变了地影焦耳");
const cellEfficiencyUnchanged = unchangedNames(arrayCellEfficiencyOnly.unchangedQuantities);
for (const name of cellEfficiencyUnchanged) {
  const found = findQuantity(arrayCellEfficiencyOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(cellEfficiencyUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(cellEfficiencyUnchanged, "array_temperature_envelope_low_k") === false && isListedUnchanged(cellEfficiencyUnchanged, "array_temperature_envelope_high_k") === false, "有差值的温度包络被列入不变的量");
expect(isListedUnchanged(cellEfficiencyUnchanged, "array_generation_w") === false && isListedUnchanged(cellEfficiencyUnchanged, "power_margin_w") === false && isListedUnchanged(cellEfficiencyUnchanged, "bus_load_w") === false, "发电、功率裕度或合成负载被列入不变的量");
const cellEfficiencyPower = arrayCellEfficiencyOnly.domains.find((item) => item.model === "power");
expect(cellEfficiencyPower?.text.includes("shared solar-array cell_efficiency") === true && cellEfficiencyPower.text.includes("not a cell I-V library") === true, "电源适用域没有写明电池效率");
const cellEfficiencyThermal = arrayCellEfficiencyOnly.domains.find((item) => item.model === "thermal");
expect(cellEfficiencyThermal?.text.includes("generation leftover is not a heat input") === true && cellEfficiencyThermal.text.includes("electrical heat uses the composed orbit-average bus_load_w") === true, "热适用域没有写明电热仍用合成负载");
expect(arrayCellEfficiencyOnly.notes.some((note) => note.includes("仅发电表面共同的电池效率发生变化") && note.includes("不把发电余量当作热输入")), "输出没有写明电池效率只进入发电");
expect(arrayPackingFactorOnly.differenceClass === "single_factor" && arrayPackingFactorOnly.singleFactor === "solar_arrays.packing_factor" && JSON.stringify(arrayPackingFactorOnly.changedInputs) === JSON.stringify(["solar_arrays[0].packing_factor", "solar_arrays[1].packing_factor"]), "装填因子对照不是单因素");
expect(arrayPackingFactorOnly.derivedFactor === "array_packing_factor" && arrayPackingFactorOnly.derivedBase === "scheme-a" && arrayPackingFactorOnly.derivedOther === "scheme-array-packing-factor" && arrayPackingFactorOnly.derivedSource === "canonical_bytes", "装填因子派生说明不对");
expect(arrayPackingFactorOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "装填因子单因素没有使用主对照的同一组样本时刻");
expect(arrayPackingFactorOnly.scientificStatus === "unverified" && arrayPackingFactorOnly.outputMarking === "simulated", "装填因子对照的标记不对");
expect(arrayPackingFactorOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "装填因子账本不是纯瓦特或温度账");
expect(arrayPackingFactorOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "装填因子里不变的量没有按命令行列出");
const packingGeneration = arrayPackingFactorOnly.ledger.find((item) => item.name === "array_generation_w");
const packingMargin = arrayPackingFactorOnly.ledger.find((item) => item.name === "power_margin_w");
const packingAux = arrayPackingFactorOnly.auxiliary.find((item) => item.name === "generated_power_w");
const packingBus = arrayPackingFactorOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(packingGeneration?.difference.raw === "-9.717545" && packingGeneration.schemeA.raw === "43.728951" && packingGeneration.schemeB.raw === "34.011407", "装填因子没有让帆板发电出现命令行给出的差值");
expect(packingMargin?.difference.raw === "-9.717545" && packingMargin.schemeA.raw === "13.728951" && packingMargin.schemeB.raw === "4.011407", "装填因子没有让功率裕度出现命令行给出的差值");
expect(packingAux?.difference.raw === "-9.717545" && packingAux.marking === "simulated", "辅助发电没有出现命令行给出的差值");
expect(packingBus?.difference.raw === "0.000000" && packingBus.schemeA.raw === "30.000000" && packingBus.marking === "simulated", "装填因子改动了合成后的轨道平均负载");
expect(
  packingGeneration !== undefined && differenceText(unchangedNames(arrayPackingFactorOnly.unchangedQuantities), "array_generation_w", packingGeneration.difference) === "-9.717545",
  "帆板发电的差值被写成了不变",
);
const packingLow = arrayPackingFactorOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const packingHigh = arrayPackingFactorOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(packingLow?.marking === "simulated" && packingLow.unit === "K" && packingLow.schemeA.raw === "305.188877" && packingLow.schemeB.raw === "298.993564" && packingLow.difference.raw === "-6.195313", "温度低值没有出现命令行给出的差值");
expect(packingHigh?.marking === "simulated" && packingHigh.unit === "K" && packingHigh.schemeA.raw === "305.188877" && packingHigh.schemeB.raw === "298.993564" && packingHigh.difference.raw === "-6.195313", "温度高值没有出现命令行给出的差值");
expect(arrayPackingFactorOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "装填因子改变了地影焦耳");
const packingUnchanged = unchangedNames(arrayPackingFactorOnly.unchangedQuantities);
for (const name of packingUnchanged) {
  const found = findQuantity(arrayPackingFactorOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(packingUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(packingUnchanged, "array_temperature_envelope_low_k") === false && isListedUnchanged(packingUnchanged, "array_temperature_envelope_high_k") === false, "有差值的温度包络被列入不变的量");
expect(isListedUnchanged(packingUnchanged, "array_generation_w") === false && isListedUnchanged(packingUnchanged, "power_margin_w") === false && isListedUnchanged(packingUnchanged, "bus_load_w") === false, "发电、功率裕度或合成负载被列入不变的量");
const packingPower = arrayPackingFactorOnly.domains.find((item) => item.model === "power");
expect(packingPower?.text.includes("shared solar-array packing_factor") === true && packingPower.text.includes("not a shadowing model") === true, "电源适用域没有写明装填因子");
const packingThermal = arrayPackingFactorOnly.domains.find((item) => item.model === "thermal");
expect(packingThermal?.text.includes("generation leftover is not a heat input") === true && packingThermal.text.includes("array_packing_factor changes only that shared packing_factor") === true, "热适用域没有写明装填因子仍用合成负载");
expect(arrayPackingFactorOnly.notes.some((note) => note.includes("仅发电表面共同的装填因子发生变化") && note.includes("不把发电余量当作热输入")), "输出没有写明装填因子只进入发电");
expect(arraySolarAbsorptanceOnly.differenceClass === "single_factor" && arraySolarAbsorptanceOnly.singleFactor === "solar_arrays.solar_absorptance" && JSON.stringify(arraySolarAbsorptanceOnly.changedInputs) === JSON.stringify(["solar_arrays[0].solar_absorptance", "solar_arrays[1].solar_absorptance"]), "帆板太阳吸收率对照不是单因素");
expect(arraySolarAbsorptanceOnly.derivedFactor === "array_solar_absorptance" && arraySolarAbsorptanceOnly.derivedBase === "scheme-a" && arraySolarAbsorptanceOnly.derivedOther === "scheme-array-solar-absorptance" && arraySolarAbsorptanceOnly.derivedSource === "canonical_bytes", "帆板太阳吸收率派生说明不对");
expect(arraySolarAbsorptanceOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "帆板太阳吸收率单因素没有使用主对照的同一组样本时刻");
expect(arraySolarAbsorptanceOnly.scientificStatus === "unverified" && arraySolarAbsorptanceOnly.outputMarking === "simulated", "帆板太阳吸收率对照的标记不对");
expect(arraySolarAbsorptanceOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "帆板太阳吸收率账本不是纯瓦特或温度账");
expect(arraySolarAbsorptanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "帆板太阳吸收率里不变的量没有按命令行列出");
const arraySolarGeneration = arraySolarAbsorptanceOnly.ledger.find((item) => item.name === "array_generation_w");
const arraySolarMargin = arraySolarAbsorptanceOnly.ledger.find((item) => item.name === "power_margin_w");
const arraySolarAux = arraySolarAbsorptanceOnly.auxiliary.find((item) => item.name === "generated_power_w");
const arraySolarBus = arraySolarAbsorptanceOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(arraySolarGeneration?.difference.raw === "0.000000" && arraySolarGeneration.schemeA.raw === "43.728951" && arraySolarGeneration.schemeB.raw === "43.728951", "帆板太阳吸收率改变了帆板发电");
expect(arraySolarMargin?.difference.raw === "0.000000" && arraySolarMargin.schemeA.raw === "13.728951" && arraySolarMargin.schemeB.raw === "13.728951", "帆板太阳吸收率改变了功率裕度");
expect(arraySolarAux?.difference.raw === "0.000000" && arraySolarAux.marking === "simulated", "辅助发电被帆板太阳吸收率改动");
expect(arraySolarBus?.difference.raw === "0.000000" && arraySolarBus.schemeA.raw === "30.000000" && arraySolarBus.marking === "simulated", "帆板太阳吸收率改动了合成后的轨道平均负载");
expect(
  arraySolarGeneration !== undefined && differenceText(unchangedNames(arraySolarAbsorptanceOnly.unchangedQuantities), "array_generation_w", arraySolarGeneration.difference) === "不变",
  "差值为 0 的帆板发电没有写成不变",
);
const arraySolarLow = arraySolarAbsorptanceOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const arraySolarHigh = arraySolarAbsorptanceOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(arraySolarLow?.marking === "simulated" && arraySolarLow.unit === "K" && arraySolarLow.schemeA.raw === "305.188877" && arraySolarLow.schemeB.raw === "276.589009" && arraySolarLow.difference.raw === "-28.599867", "温度低值没有出现命令行给出的差值");
expect(arraySolarHigh?.marking === "simulated" && arraySolarHigh.unit === "K" && arraySolarHigh.schemeA.raw === "305.188877" && arraySolarHigh.schemeB.raw === "276.589009" && arraySolarHigh.difference.raw === "-28.599867", "温度高值没有出现命令行给出的差值");
expect(arraySolarAbsorptanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "帆板太阳吸收率改变了地影焦耳");
const arraySolarUnchanged = unchangedNames(arraySolarAbsorptanceOnly.unchangedQuantities);
for (const name of arraySolarUnchanged) {
  const found = findQuantity(arraySolarAbsorptanceOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(arraySolarUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(arraySolarUnchanged, "array_temperature_envelope_low_k") === false && isListedUnchanged(arraySolarUnchanged, "array_temperature_envelope_high_k") === false, "有差值的温度包络被列入不变的量");
expect(isListedUnchanged(arraySolarUnchanged, "array_generation_w") === true && isListedUnchanged(arraySolarUnchanged, "power_margin_w") === true, "差值为 0 的发电或功率裕度没有列入不变的量");
expect(isListedUnchanged(arraySolarUnchanged, "illumination_sunlit_fraction") === false && isListedUnchanged(arraySolarUnchanged, "eclipse_duration_s") === false && isListedUnchanged(arraySolarUnchanged, "orbit_altitude_m") === false && isListedUnchanged(arraySolarUnchanged, "bus_load_w") === false, "差值为 0 的日照分数、地影时长、高度或合成负载被改写成不变");
const arraySolarSun = arraySolarAbsorptanceOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const arraySolarEclipse = arraySolarAbsorptanceOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(
  arraySolarSun !== undefined && arraySolarSun.difference.raw === "0.000000" && differenceText(arraySolarUnchanged, "illumination_sunlit_fraction", arraySolarSun.difference) === "0",
  "未被点名的日照分数 0 被改写成了不变",
);
expect(
  arraySolarEclipse !== undefined && arraySolarEclipse.difference.raw === "0.000000" && differenceText(arraySolarUnchanged, "eclipse_duration_s", arraySolarEclipse.difference) === "0",
  "未被点名的地影时长 0 被改写成了不变",
);
const arraySolarPower = arraySolarAbsorptanceOnly.domains.find((item) => item.model === "power");
expect(arraySolarPower?.text.includes("shared solar-array solar_absorptance does not scale electrical generation") === true, "电源适用域没有写明帆板太阳吸收率不进入发电");
const arraySolarThermal = arraySolarAbsorptanceOnly.domains.find((item) => item.model === "thermal");
expect(arraySolarThermal?.text.includes("array_solar_absorptance changes only the shared solar-array solar_absorptance") === true && arraySolarThermal.text.includes("does not enter electrical generation") === true && arraySolarThermal.text.includes("no view factor") === true && arraySolarThermal.text.includes("no multi-node thermal network") === true, "热适用域没有写明帆板太阳吸收率已经进入吸收残差");
expect(arraySolarAbsorptanceOnly.notes.some((note) => note.includes("仅发电表面共同的太阳吸收率发生变化") && note.includes("不进入帆板发电")), "输出没有写明帆板太阳吸收率不进入发电");
expect(arraySubstrateSolarAbsorptanceOnly.differenceClass === "single_factor" && arraySubstrateSolarAbsorptanceOnly.singleFactor === "solar_arrays.substrate_solar_absorptance" && JSON.stringify(arraySubstrateSolarAbsorptanceOnly.changedInputs) === JSON.stringify(["solar_arrays[0].substrate_solar_absorptance", "solar_arrays[1].substrate_solar_absorptance"]), "基板太阳吸收率对照不是单因素");
expect(arraySubstrateSolarAbsorptanceOnly.derivedFactor === "array_substrate_solar_absorptance" && arraySubstrateSolarAbsorptanceOnly.derivedBase === "scheme-a" && arraySubstrateSolarAbsorptanceOnly.derivedOther === "scheme-array-substrate-solar-absorptance" && arraySubstrateSolarAbsorptanceOnly.derivedSource === "canonical_bytes", "基板太阳吸收率派生说明不对");
expect(arraySubstrateSolarAbsorptanceOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "基板太阳吸收率单因素没有使用主对照的同一组样本时刻");
expect(arraySubstrateSolarAbsorptanceOnly.scientificStatus === "unverified" && arraySubstrateSolarAbsorptanceOnly.outputMarking === "simulated", "基板太阳吸收率对照的标记不对");
expect(arraySubstrateSolarAbsorptanceOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "基板太阳吸收率账本不是纯瓦特或温度账");
expect(arraySubstrateSolarAbsorptanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "基板太阳吸收率里不变的量没有按命令行列出");
const arraySubstrateGeneration = arraySubstrateSolarAbsorptanceOnly.ledger.find((item) => item.name === "array_generation_w");
const arraySubstrateMargin = arraySubstrateSolarAbsorptanceOnly.ledger.find((item) => item.name === "power_margin_w");
const arraySubstrateAux = arraySubstrateSolarAbsorptanceOnly.auxiliary.find((item) => item.name === "generated_power_w");
const arraySubstrateBus = arraySubstrateSolarAbsorptanceOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(arraySubstrateGeneration?.difference.raw === "0.000000" && arraySubstrateGeneration.schemeA.raw === "43.728951" && arraySubstrateGeneration.schemeB.raw === "43.728951", "基板太阳吸收率改变了帆板发电");
expect(arraySubstrateMargin?.difference.raw === "0.000000" && arraySubstrateMargin.schemeA.raw === "13.728951" && arraySubstrateMargin.schemeB.raw === "13.728951", "基板太阳吸收率改变了功率裕度");
expect(arraySubstrateAux?.difference.raw === "0.000000" && arraySubstrateAux.marking === "simulated", "辅助发电被基板太阳吸收率改动");
expect(arraySubstrateBus?.difference.raw === "0.000000" && arraySubstrateBus.schemeA.raw === "30.000000" && arraySubstrateBus.marking === "simulated", "基板太阳吸收率改动了合成后的轨道平均负载");
expect(
  arraySubstrateGeneration !== undefined && differenceText(unchangedNames(arraySubstrateSolarAbsorptanceOnly.unchangedQuantities), "array_generation_w", arraySubstrateGeneration.difference) === "不变",
  "差值为 0 的帆板发电没有写成不变",
);
const arraySubstrateLow = arraySubstrateSolarAbsorptanceOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const arraySubstrateHigh = arraySubstrateSolarAbsorptanceOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(arraySubstrateLow?.marking === "simulated" && arraySubstrateLow.unit === "K" && arraySubstrateLow.schemeA.raw === "305.188877" && arraySubstrateLow.schemeB.raw === "311.167843" && arraySubstrateLow.difference.raw === "5.978967", "基板太阳吸收率的温度低值没有出现命令行给出的差值");
expect(arraySubstrateHigh?.marking === "simulated" && arraySubstrateHigh.unit === "K" && arraySubstrateHigh.schemeA.raw === "305.188877" && arraySubstrateHigh.schemeB.raw === "311.167843" && arraySubstrateHigh.difference.raw === "5.978967", "基板太阳吸收率的温度高值没有出现命令行给出的差值");
expect(arraySubstrateSolarAbsorptanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "基板太阳吸收率改变了地影焦耳");
const arraySubstrateUnchanged = unchangedNames(arraySubstrateSolarAbsorptanceOnly.unchangedQuantities);
for (const name of arraySubstrateUnchanged) {
  const found = findQuantity(arraySubstrateSolarAbsorptanceOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(arraySubstrateUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(arraySubstrateUnchanged, "array_temperature_envelope_low_k") === false && isListedUnchanged(arraySubstrateUnchanged, "array_temperature_envelope_high_k") === false, "有差值的温度包络被列入不变的量");
expect(isListedUnchanged(arraySubstrateUnchanged, "array_generation_w") === true && isListedUnchanged(arraySubstrateUnchanged, "power_margin_w") === true, "差值为 0 的发电或功率裕度没有列入不变的量");
expect(isListedUnchanged(arraySubstrateUnchanged, "illumination_sunlit_fraction") === false && isListedUnchanged(arraySubstrateUnchanged, "eclipse_duration_s") === false && isListedUnchanged(arraySubstrateUnchanged, "orbit_altitude_m") === false && isListedUnchanged(arraySubstrateUnchanged, "bus_load_w") === false, "差值为 0 的日照分数、地影时长、高度或合成负载被改写成不变");
const arraySubstrateSun = arraySubstrateSolarAbsorptanceOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const arraySubstrateEclipse = arraySubstrateSolarAbsorptanceOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(
  arraySubstrateSun !== undefined && arraySubstrateSun.difference.raw === "0.000000" && differenceText(arraySubstrateUnchanged, "illumination_sunlit_fraction", arraySubstrateSun.difference) === "0",
  "未被点名的日照分数 0 被改写成了不变",
);
expect(
  arraySubstrateEclipse !== undefined && arraySubstrateEclipse.difference.raw === "0.000000" && differenceText(arraySubstrateUnchanged, "eclipse_duration_s", arraySubstrateEclipse.difference) === "0",
  "未被点名的地影时长 0 被改写成了不变",
);
const arraySubstratePower = arraySubstrateSolarAbsorptanceOnly.domains.find((item) => item.model === "power");
expect(arraySubstratePower?.text.includes("shared solar-array substrate_solar_absorptance does not scale electrical generation") === true, "电源适用域没有写明基板太阳吸收率不进入发电");
const arraySubstrateThermal = arraySubstrateSolarAbsorptanceOnly.domains.find((item) => item.model === "thermal");
expect(arraySubstrateThermal?.text.includes("array_substrate_solar_absorptance changes only that shared substrate_solar_absorptance") === true && arraySubstrateThermal.text.includes("does not enter electrical generation") === true && arraySubstrateThermal.text.includes("not a scientifically accepted input") === true && arraySubstrateThermal.text.includes("no view factor") === true && arraySubstrateThermal.text.includes("no multi-node thermal network") === true, "热适用域没有写明基板太阳吸收率进入直射残差");
expect(arraySubstrateSolarAbsorptanceOnly.notes.some((note) => note.includes("仅发电表面共同的基板太阳吸收率发生变化") && note.includes("不进入帆板发电") && note.includes("至少 1 K")), "输出没有写明基板太阳吸收率的发表门槛");
expect(eclipseLoadOnly.differenceClass === "single_factor" && eclipseLoadOnly.singleFactor === "assumptions.eclipse_load_w.value" && JSON.stringify(eclipseLoadOnly.changedInputs) === JSON.stringify(["assumptions.eclipse_load_w.value"]), "地影负载对照不是单因素");
expect(eclipseLoadOnly.derivedFactor === "eclipse_load" && eclipseLoadOnly.derivedBase === "scheme-b" && eclipseLoadOnly.derivedOther === "scheme-eclipse-load" && eclipseLoadOnly.derivedSource === "canonical_bytes", "地影负载派生说明不对");
expect(eclipseLoadOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "地影负载单因素没有使用主对照的同一组样本时刻");
expect(eclipseLoadOnly.scientificStatus === "unverified" && eclipseLoadOnly.outputMarking === "simulated", "地影负载对照的标记不对");
expect(eclipseLoadOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "地影负载账本不是纯瓦特或温度账");
expect(eclipseLoadOnly.unchangedQuantities === "array_generation_w generated_power_w array_temperature_envelope_high_k eclipse_generation_energy_j battery_usable_energy_j", "地影负载里不变的量没有按命令行列出");
const eclipseLoadDuration = eclipseLoadOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(eclipseLoadDuration?.difference.raw === "0.000000" && eclipseLoadDuration.schemeA.raw === "2062.580341", "发表用的地影负载对照初态地影时长不是大于 0 的命令行原文");
const eclipseLoadJ = eclipseLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const eclipseMarginJ = eclipseLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
const eclipseGenJ = eclipseLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
expect(eclipseLoadJ?.schemeA.raw === "61877.410238" && eclipseLoadJ.schemeB.raw === "123754.820476" && eclipseLoadJ.difference.raw === "61877.410238" && eclipseLoadJ.marking === "simulated" && eclipseLoadJ.unit === "J", "地影负载抽取没有出现命令行给出的差值");
expect(eclipseMarginJ?.schemeA.raw === "-18677.410238" && eclipseMarginJ.schemeB.raw === "-80554.820476" && eclipseMarginJ.difference.raw === "-61877.410238" && eclipseMarginJ.marking === "simulated", "地影能量余量没有出现命令行给出的差值");
expect(eclipseGenJ?.difference.raw === "0.000000", "地影发电被地影负载改动");
expect(
  eclipseLoadJ !== undefined && differenceText(unchangedNames(eclipseLoadOnly.unchangedQuantities), "eclipse_load_energy_j", eclipseLoadJ.difference) === "61877.410238",
  "地影负载抽取的差值被写成了不变",
);
expect(
  eclipseMarginJ !== undefined && differenceText(unchangedNames(eclipseLoadOnly.unchangedQuantities), "eclipse_energy_margin_j", eclipseMarginJ.difference) === "-61877.410238",
  "地影能量余量的差值被写成了不变",
);
const eclipseLoadGeneration = eclipseLoadOnly.ledger.find((item) => item.name === "array_generation_w");
const eclipseLoadMargin = eclipseLoadOnly.ledger.find((item) => item.name === "power_margin_w");
expect(eclipseLoadGeneration?.difference.raw === "0.000000" && eclipseLoadGeneration.schemeA.raw === "10.774676", "地影负载改变了帆板发电");
expect(eclipseLoadMargin?.difference.raw === "-10.666254" && eclipseLoadMargin.schemeA.raw === "-19.225324" && eclipseLoadMargin.schemeB.raw === "-29.891577" && eclipseLoadMargin.role === "system_total", "地影负载没有通过合成负载改动功率裕度");
const eclipseLoadLow = eclipseLoadOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const eclipseLoadHigh = eclipseLoadOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(eclipseLoadLow?.difference.raw === "14.665652" && eclipseLoadLow.schemeA.raw === "205.973620" && eclipseLoadLow.schemeB.raw === "220.639272", "地影负载的温度低值没有按合成负载写出");
expect(eclipseLoadHigh?.difference.raw === "6.608832" && eclipseLoadHigh.schemeA.raw === "275.017099" && eclipseLoadHigh.schemeB.raw === "281.625931", "地影负载的温度高值没有按合成负载写出");
const eclipseLoadBus = eclipseLoadOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(eclipseLoadBus?.marking === "simulated" && eclipseLoadBus.schemeA.raw === "30.000000" && eclipseLoadBus.schemeB.raw === "40.666254" && eclipseLoadBus.difference.raw === "10.666254", "地影负载没有改动合成后的轨道平均负载");
const eclipseLoadUnchanged = unchangedNames(eclipseLoadOnly.unchangedQuantities);
for (const name of eclipseLoadUnchanged) {
  const found = findQuantity(eclipseLoadOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(eclipseLoadUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(eclipseLoadUnchanged, "eclipse_load_energy_j") === false && isListedUnchanged(eclipseLoadUnchanged, "eclipse_energy_margin_j") === false, "有差值的地影焦耳被列入不变的量");
expect(isListedUnchanged(eclipseLoadUnchanged, "power_margin_w") === false && isListedUnchanged(eclipseLoadUnchanged, "body_temperature_envelope_low_k") === false && isListedUnchanged(eclipseLoadUnchanged, "body_temperature_envelope_high_k") === false, "有差值的功率裕度或温度被列入不变的量");
expect(
  eclipseLoadMargin !== undefined && differenceText(eclipseLoadUnchanged, "power_margin_w", eclipseLoadMargin.difference) === "-10.666254",
  "功率裕度的差值被写成了不变",
);
const eclipseLoadWatts = eclipseLoadOnly.auxiliary.find((item) => item.name === "eclipse_load_w");
expect(eclipseLoadWatts?.marking === "assumed" && eclipseLoadWatts.schemeA.raw === "30.000000" && eclipseLoadWatts.schemeB.raw === "60.000000" && eclipseLoadWatts.difference.raw === "30.000000", "地影负载输入没有出现命令行给出的差值");
expect(eclipseLoadOnly.eclipseVerdictA === "deficit" && eclipseLoadOnly.eclipseVerdictB === "deficit", "地影负载对照的结论词不对");
expect(eclipseLoadOnly.eclipseEnergy.every((row) => row.unit === "J" && row.role === "eclipse_joule" && row.sign === "not_in_power_total" && row.marking === "simulated"), "地影负载的焦耳合同不对");
const eclipseLoadDomain = eclipseLoadOnly.domains.find((item) => item.model === "battery");
expect(eclipseLoadDomain?.text.includes("assumptions.eclipse_load_w") === true && eclipseLoadDomain.text.includes("not added to power_margin_w") === true && eclipseLoadDomain.text.includes("not a charge controller") === true && eclipseLoadDomain.text.includes("only through the composed bus_load_w") === true, "蓄电池适用域没有写明地影负载只通过合成负载进入瓦特账");
expect(sunlitLoadOnly.differenceClass === "single_factor" && sunlitLoadOnly.singleFactor === "assumptions.sunlit_load_w.value" && JSON.stringify(sunlitLoadOnly.changedInputs) === JSON.stringify(["assumptions.sunlit_load_w.value"]), "日照负载对照不是单因素");
expect(sunlitLoadOnly.derivedFactor === "sunlit_load" && sunlitLoadOnly.derivedBase === "scheme-b" && sunlitLoadOnly.derivedOther === "scheme-sunlit-load" && sunlitLoadOnly.derivedSource === "canonical_bytes", "日照负载派生说明不对");
expect(sunlitLoadOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "日照负载单因素没有使用主对照的同一组样本时刻");
expect(sunlitLoadOnly.scientificStatus === "unverified" && sunlitLoadOnly.outputMarking === "simulated", "日照负载对照的标记不对");
expect(sunlitLoadOnly.unchangedQuantities === "array_generation_w generated_power_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_high_k", "日照负载里不变的量没有按命令行列出");
const sunlitMargin = sunlitLoadOnly.ledger.find((item) => item.name === "power_margin_w");
const sunlitGeneration = sunlitLoadOnly.ledger.find((item) => item.name === "array_generation_w");
const sunlitBus = sunlitLoadOnly.auxiliary.find((item) => item.name === "bus_load_w");
const sunlitWatts = sunlitLoadOnly.auxiliary.find((item) => item.name === "sunlit_load_w");
const sunlitJ = sunlitLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const sunlitMarginJ = sunlitLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
const sunlitLow = sunlitLoadOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const sunlitHigh = sunlitLoadOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(sunlitGeneration?.difference.raw === "0.000000" && sunlitGeneration.schemeA.raw === "10.774676", "日照负载改变了帆板发电");
expect(sunlitMargin?.difference.raw === "-19.333746" && sunlitMargin.schemeA.raw === "-19.225324" && sunlitMargin.schemeB.raw === "-38.559070" && sunlitMargin.role === "system_total", "日照负载没有让功率裕度出现命令行给出的差值");
expect(sunlitBus?.marking === "simulated" && sunlitBus.schemeA.raw === "30.000000" && sunlitBus.schemeB.raw === "49.333746" && sunlitBus.difference.raw === "19.333746", "日照负载没有改动合成后的轨道平均负载");
expect(sunlitWatts?.marking === "assumed" && sunlitWatts.schemeA.raw === "30.000000" && sunlitWatts.schemeB.raw === "60.000000" && sunlitWatts.difference.raw === "30.000000", "日照负载输入没有出现命令行给出的差值");
expect(sunlitJ?.difference.raw === "0.000000" && sunlitJ.schemeA.raw === "61877.410238" && sunlitJ.schemeB.raw === "61877.410238", "日照负载改变了地影负载抽取");
expect(sunlitMarginJ?.difference.raw === "0.000000" && sunlitMarginJ.schemeA.raw === "-18677.410238" && sunlitMarginJ.schemeB.raw === "-18677.410238", "日照负载改变了地影能量余量");
expect(sunlitLow?.difference.raw === "24.736001" && sunlitLow.schemeA.raw === "205.973620" && sunlitLow.schemeB.raw === "230.709620", "日照负载的温度低值没有按合成负载写出");
expect(sunlitHigh?.difference.raw === "11.655830" && sunlitHigh.schemeA.raw === "275.017099" && sunlitHigh.schemeB.raw === "286.672930", "日照负载的温度高值没有按合成负载写出");
const sunlitUnchanged = unchangedNames(sunlitLoadOnly.unchangedQuantities);
expect(isListedUnchanged(sunlitUnchanged, "eclipse_load_energy_j") === true && isListedUnchanged(sunlitUnchanged, "eclipse_energy_margin_j") === true, "差值为 0 的地影焦耳没有列入不变的量");
expect(isListedUnchanged(sunlitUnchanged, "power_margin_w") === false && isListedUnchanged(sunlitUnchanged, "body_temperature_envelope_low_k") === false, "有差值的功率裕度或温度被列入不变的量");
expect(isListedUnchanged(sunlitUnchanged, "illumination_sunlit_fraction") === false && isListedUnchanged(sunlitUnchanged, "eclipse_duration_s") === false, "未被点名的 0 被列入不变的量");
expect(
  sunlitJ !== undefined && differenceText(sunlitUnchanged, "eclipse_load_energy_j", sunlitJ.difference) === "不变",
  "差值为 0 的地影负载抽取没有写成不变",
);
const sunlitSunFraction = sunlitLoadOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
expect(
  sunlitSunFraction !== undefined && sunlitSunFraction.difference.raw === "0.000000" && differenceText(sunlitUnchanged, "illumination_sunlit_fraction", sunlitSunFraction.difference) === "0",
  "未被点名的日照分数 0 被改写成了不变",
);
expect(sunlitLoadOnly.notes.some((note) => note.includes("按 illumination_sunlit_fraction 合成") && note.includes("eclipse_load_energy_j 与 eclipse_energy_margin_j 差值为 0")), "输出没有写明日照负载的合成和不变的地影焦耳");
expect(solarDeclinationOnly.differenceClass === "single_factor" && solarDeclinationOnly.singleFactor === "assumptions.solar_declination_rad.value" && JSON.stringify(solarDeclinationOnly.changedInputs) === JSON.stringify(["assumptions.solar_declination_rad.value"]), "太阳赤纬对照不是单因素");
expect(solarDeclinationOnly.derivedFactor === "solar_declination" && solarDeclinationOnly.derivedBase === "scheme-a" && solarDeclinationOnly.derivedOther === "scheme-solar-declination" && solarDeclinationOnly.derivedSource === "canonical_bytes", "太阳赤纬派生说明不对");
expect(solarDeclinationOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "太阳赤纬单因素没有使用主对照的同一组样本时刻");
expect(solarDeclinationOnly.scientificStatus === "unverified" && solarDeclinationOnly.outputMarking === "simulated", "太阳赤纬对照的标记不对");
expect(solarDeclinationOnly.unchangedQuantities === "eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "太阳赤纬里不变的量没有按命令行列出");
const declinationGeneration = solarDeclinationOnly.ledger.find((item) => item.name === "array_generation_w");
const declinationMargin = solarDeclinationOnly.ledger.find((item) => item.name === "power_margin_w");
const declinationBus = solarDeclinationOnly.auxiliary.find((item) => item.name === "bus_load_w");
const declinationSun = solarDeclinationOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const declinationEclipse = solarDeclinationOnly.rows.find((item) => item.name === "eclipse_duration_s");
const declinationLow = solarDeclinationOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const declinationHigh = solarDeclinationOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const declinationLoadJ = solarDeclinationOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const declinationMarginJ = solarDeclinationOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
expect(declinationGeneration?.difference.raw === "-1.239718" && declinationGeneration.schemeA.raw === "43.728951" && declinationGeneration.schemeB.raw === "42.489233", "太阳赤纬没有让帆板发电出现命令行给出的差值");
expect(declinationMargin?.difference.raw === "-1.239718" && declinationMargin.schemeA.raw === "13.728951" && declinationMargin.schemeB.raw === "12.489233", "太阳赤纬没有让功率裕度出现命令行给出的差值");
expect(declinationSun?.difference.raw === "0.000000" && declinationSun.schemeA.raw === "1.000000" && declinationSun.schemeB.raw === "1.000000", "方案 A 的日照分数被赤纬改动");
expect(declinationEclipse?.difference.raw === "0.000000" && declinationEclipse.schemeA.raw === "0.000000" && declinationEclipse.schemeB.raw === "0.000000", "方案 A 的地影时长被赤纬改动");
expect(declinationBus?.marking === "simulated" && declinationBus.schemeA.raw === "30.000000" && declinationBus.schemeB.raw === "30.000000" && declinationBus.difference.raw === "0.000000", "方案 A 的合成负载被赤纬改动");
expect(declinationLow?.schemeA.raw === "255.729250" && declinationLow.schemeB.raw === "256.337661" && declinationLow.difference.raw === "0.608411" && declinationLow.marking === "simulated", "温度低值没有出现命令行给出的差值");
expect(declinationHigh?.schemeA.raw === "260.176601" && declinationHigh.schemeB.raw === "265.271286" && declinationHigh.difference.raw === "5.094685" && declinationHigh.marking === "simulated", "温度高值没有出现命令行给出的差值");
expect(declinationLoadJ?.difference.raw === "0.000000" && declinationLoadJ.schemeA.raw === "0.000000" && declinationMarginJ?.difference.raw === "0.000000" && declinationMarginJ.schemeA.raw === "43200.000000", "方案 A 的地影焦耳被赤纬改动");
const declinationUnchanged = unchangedNames(solarDeclinationOnly.unchangedQuantities);
expect(isListedUnchanged(declinationUnchanged, "eclipse_load_energy_j") === true && isListedUnchanged(declinationUnchanged, "eclipse_energy_margin_j") === true, "差值为 0 的地影焦耳没有列入不变的量");
expect(isListedUnchanged(declinationUnchanged, "array_generation_w") === false && isListedUnchanged(declinationUnchanged, "power_margin_w") === false && isListedUnchanged(declinationUnchanged, "body_temperature_envelope_low_k") === false && isListedUnchanged(declinationUnchanged, "array_temperature_envelope_high_k") === false, "有差值的发电或温度被列入不变的量");
expect(isListedUnchanged(declinationUnchanged, "illumination_sunlit_fraction") === false && isListedUnchanged(declinationUnchanged, "eclipse_duration_s") === false && isListedUnchanged(declinationUnchanged, "orbit_altitude_m") === false && isListedUnchanged(declinationUnchanged, "bus_load_w") === false, "差值为 0 的日照分数、地影时长、高度或合成负载被改写成不变");
expect(
  declinationSun !== undefined && differenceText(declinationUnchanged, "illumination_sunlit_fraction", declinationSun.difference) === "0",
  "未被点名的日照分数 0 被改写成了不变",
);
expect(
  declinationEclipse !== undefined && differenceText(declinationUnchanged, "eclipse_duration_s", declinationEclipse.difference) === "0",
  "未被点名的地影时长 0 被改写成了不变",
);
expect(solarDeclinationOnly.notes.some((note) => note.includes("不是精密星历，不是带日期的季节模型，也不引入历元") && note.includes("合成母线负载的公式不改")), "输出没有写明赤纬不是历元并且不改合成公式");
const declinationDomain = solarDeclinationOnly.domains.find((item) => item.model === "environment");
expect(declinationDomain?.text.includes("assumed solar_declination_rad in rad enters that existing beta mapping") === true && declinationDomain.text.includes("not an epoch") === true, "环境适用域没有写明假定赤纬");
expect(radiatorEmissivityOnly.differenceClass === "single_factor" && radiatorEmissivityOnly.singleFactor === "radiators[0].ir_emissivity" && JSON.stringify(radiatorEmissivityOnly.changedInputs) === JSON.stringify(["radiators[0].ir_emissivity"]), "散热发射率对照不是单因素");
expect(radiatorEmissivityOnly.derivedFactor === "radiator_emissivity" && radiatorEmissivityOnly.derivedBase === "scheme-a" && radiatorEmissivityOnly.derivedOther === "scheme-radiator-emissivity" && radiatorEmissivityOnly.derivedSource === "canonical_bytes", "散热发射率派生说明不对");
expect(radiatorEmissivityOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "散热发射率单因素没有使用主对照的同一组样本时刻");
expect(radiatorEmissivityOnly.scientificStatus === "unverified" && radiatorEmissivityOnly.outputMarking === "simulated", "散热发射率对照的标记不对");
expect(radiatorEmissivityOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "散热发射率账本不是纯瓦特或温度账");
expect(radiatorEmissivityOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "散热发射率里不变的量没有按命令行列出");
const emissivityLow = radiatorEmissivityOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const emissivityHigh = radiatorEmissivityOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(emissivityLow?.marking === "simulated" && emissivityLow.unit === "K" && emissivityLow.schemeA.raw === "255.729250" && emissivityLow.schemeB.raw === "271.434816" && emissivityLow.difference.raw === "15.705566", "温度低值没有出现命令行给出的差值");
expect(emissivityHigh?.marking === "simulated" && emissivityHigh.unit === "K" && emissivityHigh.schemeA.raw === "260.176601" && emissivityHigh.schemeB.raw === "276.155300" && emissivityHigh.difference.raw === "15.978700", "温度高值没有出现命令行给出的差值");
const emissivityGeneration = radiatorEmissivityOnly.ledger.find((item) => item.name === "array_generation_w");
const emissivityMargin = radiatorEmissivityOnly.ledger.find((item) => item.name === "power_margin_w");
const emissivityAux = radiatorEmissivityOnly.auxiliary.find((item) => item.name === "generated_power_w");
expect(emissivityGeneration?.difference.raw === "0.000000" && emissivityGeneration.schemeA.raw === "43.728951" && emissivityGeneration.schemeB.raw === "43.728951", "散热发射率改变了帆板发电");
expect(emissivityMargin?.difference.raw === "0.000000" && emissivityMargin.schemeA.raw === "13.728951" && emissivityMargin.schemeB.raw === "13.728951" && emissivityMargin.role === "system_total", "散热发射率改变了功率裕度");
expect(emissivityAux?.difference.raw === "0.000000" && emissivityAux.marking === "simulated", "辅助发电被发射率改动");
expect(radiatorEmissivityOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "散热发射率改变了地影焦耳");
const emissivityUnchanged = unchangedNames(radiatorEmissivityOnly.unchangedQuantities);
for (const name of emissivityUnchanged) {
  const found = findQuantity(radiatorEmissivityOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(emissivityUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(emissivityUnchanged, "body_temperature_envelope_low_k") === false && isListedUnchanged(emissivityUnchanged, "body_temperature_envelope_high_k") === false, "有差值的温度包络被列入不变的量");
expect(
  emissivityLow !== undefined && differenceText(emissivityUnchanged, "body_temperature_envelope_low_k", emissivityLow.difference) === "15.705566",
  "温度低值的差值被写成了不变",
);
expect(
  emissivityGeneration !== undefined && differenceText(emissivityUnchanged, "array_generation_w", emissivityGeneration.difference) === "不变",
  "差值为 0 的发电没有写成不变",
);
expect(radiatorEmissivityOnly.notes.some((note) => note.includes("同时用于该散热面的热辐射和地球红外吸收") && note.includes("净结果")), "输出没有写明发射率同时用于热辐射和地球红外吸收");
const emissivityDomain = radiatorEmissivityOnly.domains.find((item) => item.model === "thermal");
expect(emissivityDomain?.text.includes("used both for that radiator's heat rejection and for its Earth-infrared absorption") === true && emissivityDomain.text.includes("published temperature envelope is the net") === true && emissivityDomain.text.includes("no view factor") === true && emissivityDomain.text.includes("no multi-node thermal network") === true, "热适用域没有写明发射率的两项用途");
expect(radiatorSolarAbsorptanceOnly.differenceClass === "single_factor" && radiatorSolarAbsorptanceOnly.singleFactor === "radiators[0].solar_absorptance" && JSON.stringify(radiatorSolarAbsorptanceOnly.changedInputs) === JSON.stringify(["radiators[0].solar_absorptance"]), "太阳吸收率对照不是单因素");
expect(radiatorSolarAbsorptanceOnly.derivedFactor === "radiator_solar_absorptance" && radiatorSolarAbsorptanceOnly.derivedBase === "scheme-a" && radiatorSolarAbsorptanceOnly.derivedOther === "scheme-radiator-solar-absorptance" && radiatorSolarAbsorptanceOnly.derivedSource === "canonical_bytes", "太阳吸收率派生说明不对");
expect(radiatorSolarAbsorptanceOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "太阳吸收率单因素没有使用主对照的同一组样本时刻");
expect(radiatorSolarAbsorptanceOnly.scientificStatus === "unverified" && radiatorSolarAbsorptanceOnly.outputMarking === "simulated", "太阳吸收率对照的标记不对");
expect(radiatorSolarAbsorptanceOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "太阳吸收率账本不是纯瓦特或温度账");
expect(radiatorSolarAbsorptanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j body_temperature_envelope_low_k array_temperature_envelope_low_k array_temperature_envelope_high_k", "太阳吸收率里不变的量没有按命令行列出");
const absorptanceLow = radiatorSolarAbsorptanceOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const absorptanceHigh = radiatorSolarAbsorptanceOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(absorptanceLow?.marking === "simulated" && absorptanceLow.unit === "K" && absorptanceLow.schemeA.raw === "255.729250" && absorptanceLow.schemeB.raw === "255.729250" && absorptanceLow.difference.raw === "0.000000", "温度低值不应随太阳吸收率改变");
expect(absorptanceHigh?.marking === "simulated" && absorptanceHigh.unit === "K" && absorptanceHigh.schemeA.raw === "260.176601" && absorptanceHigh.schemeB.raw === "270.007808" && absorptanceHigh.difference.raw === "9.831207", "温度高值没有出现命令行给出的差值");
const absorptanceGeneration = radiatorSolarAbsorptanceOnly.ledger.find((item) => item.name === "array_generation_w");
const absorptanceMargin = radiatorSolarAbsorptanceOnly.ledger.find((item) => item.name === "power_margin_w");
const absorptanceAux = radiatorSolarAbsorptanceOnly.auxiliary.find((item) => item.name === "generated_power_w");
expect(absorptanceGeneration?.difference.raw === "0.000000" && absorptanceGeneration.schemeA.raw === "43.728951" && absorptanceGeneration.schemeB.raw === "43.728951", "太阳吸收率改变了帆板发电");
expect(absorptanceMargin?.difference.raw === "0.000000" && absorptanceMargin.schemeA.raw === "13.728951" && absorptanceMargin.schemeB.raw === "13.728951" && absorptanceMargin.role === "system_total", "太阳吸收率改变了功率裕度");
expect(absorptanceAux?.difference.raw === "0.000000" && absorptanceAux.marking === "simulated", "辅助发电被太阳吸收率改动");
expect(radiatorSolarAbsorptanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "太阳吸收率改变了地影焦耳");
const absorptanceUnchanged = unchangedNames(radiatorSolarAbsorptanceOnly.unchangedQuantities);
for (const name of absorptanceUnchanged) {
  const found = findQuantity(radiatorSolarAbsorptanceOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(absorptanceUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(absorptanceUnchanged, "body_temperature_envelope_low_k") === true && isListedUnchanged(absorptanceUnchanged, "body_temperature_envelope_high_k") === false, "温度包络的不变端和变化端列错了");
expect(
  absorptanceHigh !== undefined && differenceText(absorptanceUnchanged, "body_temperature_envelope_high_k", absorptanceHigh.difference) === "9.831207",
  "温度高值的差值被写成了不变",
);
expect(
  absorptanceLow !== undefined && differenceText(absorptanceUnchanged, "body_temperature_envelope_low_k", absorptanceLow.difference) === "不变",
  "差值为 0 的温度低值没有写成不变",
);
expect(radiatorSolarAbsorptanceOnly.notes.some((note) => note.includes("只缩放该散热面的太阳直射吸收和反照吸收") && note.includes("不进入帆板发电")), "输出没有写明太阳吸收率只缩放该面的太阳吸收");
const absorptanceDomain = radiatorSolarAbsorptanceOnly.domains.find((item) => item.model === "thermal");
expect(absorptanceDomain?.text.includes("scales that face's direct solar absorption and its albedo absorption") === true && absorptanceDomain.text.includes("does not scale Earth-infrared absorption or electrical generation") === true && absorptanceDomain.text.includes("radiator_solar_absorptance changes only radiators[0].solar_absorptance") === true && absorptanceDomain.text.includes("no view factor") === true && absorptanceDomain.text.includes("no multi-node thermal network") === true, "热适用域没有写明太阳吸收率");
expect(albedoOnly.differenceClass === "single_factor" && albedoOnly.singleFactor === "assumptions.albedo.value" && JSON.stringify(albedoOnly.changedInputs) === JSON.stringify(["assumptions.albedo.value"]), "反照率对照不是单因素");
expect(albedoOnly.derivedFactor === "albedo" && albedoOnly.derivedBase === "scheme-a" && albedoOnly.derivedOther === "scheme-albedo" && albedoOnly.derivedSource === "canonical_bytes", "反照率派生说明不对");
expect(albedoOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "反照率单因素没有使用主对照的同一组样本时刻");
expect(albedoOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "反照率里不变的量没有按命令行列出");
const albedoLow = albedoOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const albedoHigh = albedoOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(albedoLow?.marking === "simulated" && albedoLow.unit === "K" && albedoLow.schemeA.raw === "255.729250" && albedoLow.schemeB.raw === "257.876561" && albedoLow.difference.raw === "2.147312", "温度低值没有出现命令行给出的差值");
expect(albedoHigh?.marking === "simulated" && albedoHigh.unit === "K" && albedoHigh.schemeA.raw === "260.176601" && albedoHigh.schemeB.raw === "262.217358" && albedoHigh.difference.raw === "2.040757", "温度高值没有出现命令行给出的差值");
const albedoGeneration = albedoOnly.ledger.find((item) => item.name === "array_generation_w");
const albedoMargin = albedoOnly.ledger.find((item) => item.name === "power_margin_w");
expect(albedoGeneration?.difference.raw === "0.000000" && albedoMargin?.difference.raw === "0.000000", "反照率改变了发电或功率裕度");
expect(albedoOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J"), "反照率改变了地影焦耳");
expect(albedoOnly.notes.some((note) => note.includes("已经缩放进该面所在节点的稳态包络") && note.includes("不进入帆板发电")), "输出没有写明反照率缩放包络吸收");
const albedoDomain = albedoOnly.domains.find((item) => item.model === "thermal");
expect(albedoDomain?.text.includes("SAT-REQ-005 albedo changes only assumptions.albedo.value") === true && albedoDomain.text.includes("does not change orbit illumination, electrical generation or eclipse joules") === true && albedoDomain.text.includes("no view factor") === true && albedoDomain.text.includes("no multi-node thermal network") === true, "热适用域没有写明反照率");
expect(earthIrOnly.differenceClass === "single_factor" && earthIrOnly.singleFactor === "assumptions.earth_ir_w_m2.value" && JSON.stringify(earthIrOnly.changedInputs) === JSON.stringify(["assumptions.earth_ir_w_m2.value"]), "地球红外对照不是单因素");
expect(earthIrOnly.derivedFactor === "earth_ir" && earthIrOnly.derivedBase === "scheme-a" && earthIrOnly.derivedOther === "scheme-earth-ir" && earthIrOnly.derivedSource === "canonical_bytes", "地球红外派生说明不对");
expect(earthIrOnly.sampleTimesSha256 === parsed.sampleTimesSha256, "地球红外单因素没有使用主对照的同一组样本时刻");
expect(earthIrOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "地球红外里不变的量没有按命令行列出");
const earthIrLow = earthIrOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const earthIrHigh = earthIrOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(earthIrLow?.marking === "simulated" && earthIrLow.unit === "K" && earthIrLow.schemeA.raw === "255.729250" && earthIrLow.schemeB.raw === "254.051166" && earthIrLow.difference.raw === "-1.678083", "地球红外温度低值没有出现命令行给出的差值");
expect(earthIrHigh?.marking === "simulated" && earthIrHigh.unit === "K" && earthIrHigh.schemeA.raw === "260.176601" && earthIrHigh.schemeB.raw === "258.584164" && earthIrHigh.difference.raw === "-1.592437", "地球红外温度高值没有出现命令行给出的差值");
const earthIrGeneration = earthIrOnly.ledger.find((item) => item.name === "array_generation_w");
const earthIrMargin = earthIrOnly.ledger.find((item) => item.name === "power_margin_w");
expect(earthIrGeneration?.difference.raw === "0.000000" && earthIrMargin?.difference.raw === "0.000000", "地球红外改变了发电或功率裕度");
expect(earthIrOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J"), "地球红外改变了地影焦耳");
expect(earthIrOnly.notes.some((note) => note.includes("已经缩放进该面所在节点的稳态包络") && note.includes("不进入帆板发电")), "输出没有写明地球红外缩放包络吸收");
const earthIrDomain = earthIrOnly.domains.find((item) => item.model === "thermal");
expect(earthIrDomain?.text.includes("SAT-REQ-005 earth_ir changes only assumptions.earth_ir_w_m2.value") === true && earthIrDomain.text.includes("earth_ir does not change orbit illumination, electrical generation or eclipse joules") === true && earthIrDomain.text.includes("no view factor") === true && earthIrDomain.text.includes("no multi-node thermal network") === true, "热适用域没有写明地球红外");
expect(arrayIREmissivityOnly.differenceClass === "single_factor" && arrayIREmissivityOnly.singleFactor === "solar_arrays.ir_emissivity" && JSON.stringify(arrayIREmissivityOnly.changedInputs) === JSON.stringify(["solar_arrays[0].ir_emissivity", "solar_arrays[1].ir_emissivity"]), "帆板红外发射率对照不是单因素");
expect(arrayIREmissivityOnly.derivedFactor === "array_ir_emissivity" && arrayIREmissivityOnly.derivedBase === "scheme-a" && arrayIREmissivityOnly.derivedOther === "scheme-array-ir-emissivity" && arrayIREmissivityOnly.derivedSource === "canonical_bytes", "帆板红外发射率派生说明不对");
expect(arrayIREmissivityOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j body_temperature_envelope_low_k body_temperature_envelope_high_k", "帆板红外发射率里不变的量没有按命令行列出");
const arrayIRLow = arrayIREmissivityOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const arrayIRHigh = arrayIREmissivityOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(arrayIRLow?.marking === "simulated" && arrayIRLow.schemeA.raw === "305.188877" && arrayIRLow.schemeB.raw === "348.482466" && arrayIRLow.difference.raw === "43.293589", "帆板红外发射率温度低值没有出现命令行给出的差值");
expect(arrayIRHigh?.marking === "simulated" && arrayIRHigh.schemeA.raw === "305.188877" && arrayIRHigh.schemeB.raw === "348.482466" && arrayIRHigh.difference.raw === "43.293589", "帆板红外发射率温度高值没有出现命令行给出的差值");
expect(arrayIREmissivityOnly.notes.some((note) => note.includes("不是背面发射率") && note.includes("不是已接受的科学输入")), "输出没有写明帆板红外发射只用一面");
const arrayIRDomain = arrayIREmissivityOnly.domains.find((item) => item.model === "thermal");
expect(arrayIRDomain?.text.includes("SAT-REQ-005 array_ir_emissivity changes only that shared ir_emissivity") === true && arrayIRDomain.text.includes("not a scientifically accepted input") === true, "热适用域没有写明帆板红外发射率");
expect(bodySolarAbsorptanceOnly.differenceClass === "single_factor" && bodySolarAbsorptanceOnly.singleFactor === "body.faces.solar_absorptance" && bodySolarAbsorptanceOnly.changedInputs.length === 6, "本体太阳吸收率对照不是单因素");
expect(bodySolarAbsorptanceOnly.derivedFactor === "body_solar_absorptance" && bodySolarAbsorptanceOnly.derivedOther === "scheme-body-solar-absorptance", "本体太阳吸收率派生说明不对");
expect(bodySolarAbsorptanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "本体太阳吸收率里不变的量没有按命令行列出");
const bodySolarLow = bodySolarAbsorptanceOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const bodySolarHigh = bodySolarAbsorptanceOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(bodySolarLow?.marking === "simulated" && bodySolarLow.schemeA.raw === "255.729250" && bodySolarLow.schemeB.raw === "229.840708" && bodySolarLow.difference.raw === "-25.888541", "本体太阳吸收率温度低值没有出现命令行给出的差值");
expect(bodySolarHigh?.marking === "simulated" && bodySolarHigh.schemeA.raw === "260.176601" && bodySolarHigh.schemeB.raw === "236.561801" && bodySolarHigh.difference.raw === "-23.614799", "本体太阳吸收率温度高值没有出现命令行给出的差值");
expect(bodyIREmissivityOnly.differenceClass === "single_factor" && bodyIREmissivityOnly.singleFactor === "body.faces.ir_emissivity" && bodyIREmissivityOnly.changedInputs.length === 6, "本体红外发射率对照不是单因素");
expect(bodyIREmissivityOnly.derivedFactor === "body_ir_emissivity" && bodyIREmissivityOnly.derivedOther === "scheme-body-ir-emissivity", "本体红外发射率派生说明不对");
expect(bodyIREmissivityOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "本体红外发射率里不变的量没有按命令行列出");
const bodyIRLow = bodyIREmissivityOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const bodyIRHigh = bodyIREmissivityOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(bodyIRLow?.marking === "simulated" && bodyIRLow.schemeA.raw === "255.729250" && bodyIRLow.schemeB.raw === "267.719128" && bodyIRLow.difference.raw === "11.989878", "本体红外发射率温度低值没有出现命令行给出的差值");
expect(bodyIRHigh?.marking === "simulated" && bodyIRHigh.schemeA.raw === "260.176601" && bodyIRHigh.schemeB.raw === "272.454581" && bodyIRHigh.difference.raw === "12.277980", "本体红外发射率温度高值没有出现命令行给出的差值");
expect(bodyIREmissivityOnly.notes.some((note) => note.includes("不是多节点热网络") && note.includes("不是多层隔热网络")), "输出没有写明本体红外发射仍是单节点");
expect(bodyRadiatorConductanceOnly.differenceClass === "single_factor" && bodyRadiatorConductanceOnly.singleFactor === "assumptions.body_radiator_conductance_w_per_k" && JSON.stringify(bodyRadiatorConductanceOnly.changedInputs) === JSON.stringify(["assumptions.body_radiator_conductance_w_per_k"]), "本体到散热面导热对照不是单因素");
expect(bodyRadiatorConductanceOnly.derivedFactor === "body_radiator_conductance" && bodyRadiatorConductanceOnly.derivedBase === "scheme-a" && bodyRadiatorConductanceOnly.derivedOther === "scheme-body-radiator-conductance" && bodyRadiatorConductanceOnly.derivedSource === "canonical_bytes", "本体到散热面导热派生说明不对");
expect(bodyRadiatorConductanceOnly.scientificStatus === "unverified" && bodyRadiatorConductanceOnly.outputMarking === "simulated", "本体到散热面导热对照的标记不对");
expect(bodyRadiatorConductanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "本体到散热面导热里不变的量没有按命令行列出");
const conductanceBodyLow = bodyRadiatorConductanceOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const conductanceBodyHigh = bodyRadiatorConductanceOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const conductanceArrayHigh = bodyRadiatorConductanceOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
const conductanceRadiatorLow = bodyRadiatorConductanceOnly.rows.find((item) => item.name === "radiator_temperature_envelope_low_k");
const conductanceRadiatorHigh = bodyRadiatorConductanceOnly.rows.find((item) => item.name === "radiator_temperature_envelope_high_k");
expect(conductanceBodyLow?.schemeA.raw === "255.729250" && conductanceBodyLow.schemeB.raw === "270.487378" && conductanceBodyLow.difference.raw === "14.758128", "本体到散热面导热没有让本体温度低值出现命令行给出的差值");
expect(conductanceBodyHigh?.schemeA.raw === "260.176601" && conductanceBodyHigh.schemeB.raw === "273.683286" && conductanceBodyHigh.difference.raw === "13.506685", "本体到散热面导热没有让本体温度高值出现命令行给出的差值");
expect(conductanceArrayHigh?.difference.raw === "0.000000" && conductanceArrayHigh.schemeA.raw === "305.188877" && conductanceArrayHigh.schemeB.raw === "305.188877", "本体到散热面导热改动了帆板温度");
expect(conductanceRadiatorLow?.schemeA.present === false && conductanceRadiatorLow.schemeA.raw === "missing" && conductanceRadiatorLow.schemeB.raw === "239.022987" && conductanceRadiatorLow.difference.present === false && conductanceRadiatorLow.difference.raw === "missing", "散热节点低值应只在导热一侧出现");
expect(conductanceRadiatorHigh?.schemeA.present === false && conductanceRadiatorHigh.schemeA.raw === "missing" && conductanceRadiatorHigh.schemeB.raw === "245.363470" && conductanceRadiatorHigh.difference.present === false && conductanceRadiatorHigh.difference.raw === "missing", "散热节点高值应只在导热一侧出现");
expect(bodyRadiatorConductanceOnly.ledger.find((item) => item.name === "array_generation_w")?.difference.raw === "0.000000", "本体到散热面导热改变了发电");
expect(bodyRadiatorConductanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "本体到散热面导热改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(bodyRadiatorConductanceOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(bodyRadiatorConductanceOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(bodyRadiatorConductanceOnly.unchangedQuantities), "bus_load_w") === false && isListedUnchanged(unchangedNames(bodyRadiatorConductanceOnly.unchangedQuantities), "radiator_temperature_envelope_low_k") === false, "光照、地影时长、合成负载或单侧散热温度被写成不变");
const conductanceThermal = bodyRadiatorConductanceOnly.domains.find((item) => item.model === "thermal");
expect(conductanceThermal?.text.includes("body-to-radiator conductance") === true && conductanceThermal.text.includes("no multi-node thermal network") === true && conductanceThermal.text.includes("not a Thermal Desktop replacement") === true, "热适用域没有写明可选散热节点");
expect(bodyRadiatorConductanceOnly.notes.some((note) => note.includes("仅可选本体到散热面导热发生变化") && note.includes("不是为了跨过门槛而故意加大的陡峭假设")), "输出没有写明导热是假定圆整值");
expect(arrayBodyConductanceOnly.differenceClass === "single_factor" && arrayBodyConductanceOnly.singleFactor === "assumptions.array_body_conductance_w_per_k" && JSON.stringify(arrayBodyConductanceOnly.changedInputs) === JSON.stringify(["assumptions.array_body_conductance_w_per_k"]), "帆板到本体导热对照不是单因素");
expect(arrayBodyConductanceOnly.derivedFactor === "array_body_conductance" && arrayBodyConductanceOnly.derivedBase === "scheme-a" && arrayBodyConductanceOnly.derivedOther === "scheme-array-body-conductance" && arrayBodyConductanceOnly.derivedSource === "canonical_bytes", "帆板到本体导热派生说明不对");
expect(arrayBodyConductanceOnly.scientificStatus === "unverified" && arrayBodyConductanceOnly.outputMarking === "simulated", "帆板到本体导热对照的标记不对");
expect(arrayBodyConductanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "帆板到本体导热里不变的量没有按命令行列出");
const arrayBodyBodyLow = arrayBodyConductanceOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const arrayBodyBodyHigh = arrayBodyConductanceOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const arrayBodyArrayLow = arrayBodyConductanceOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const arrayBodyArrayHigh = arrayBodyConductanceOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(arrayBodyBodyLow?.schemeA.raw === "255.729250" && arrayBodyBodyLow.schemeB.raw === "257.204205" && arrayBodyBodyLow.difference.raw === "1.474955", "帆板到本体导热没有让本体温度低值出现命令行给出的差值");
expect(arrayBodyBodyHigh?.schemeA.raw === "260.176601" && arrayBodyBodyHigh.schemeB.raw === "261.454796" && arrayBodyBodyHigh.difference.raw === "1.278196", "帆板到本体导热没有让本体温度高值出现命令行给出的差值");
expect(arrayBodyArrayLow?.schemeA.raw === "305.188877" && arrayBodyArrayLow.schemeB.raw === "303.762947" && arrayBodyArrayLow.difference.raw === "-1.425930", "帆板到本体导热没有让帆板温度低值出现命令行给出的差值");
expect(arrayBodyArrayHigh?.schemeA.raw === "305.188877" && arrayBodyArrayHigh.schemeB.raw === "303.890047" && arrayBodyArrayHigh.difference.raw === "-1.298830", "帆板到本体导热没有让帆板温度高值出现命令行给出的差值");
expect(arrayBodyConductanceOnly.rows.some((item) => item.name.startsWith("radiator_temperature_")) === false, "帆板到本体导热不应拆出散热节点");
expect(arrayBodyConductanceOnly.ledger.find((item) => item.name === "array_generation_w")?.difference.raw === "0.000000", "帆板到本体导热改变了发电");
expect(arrayBodyConductanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "帆板到本体导热改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(arrayBodyConductanceOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(arrayBodyConductanceOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(arrayBodyConductanceOnly.unchangedQuantities), "orbit_altitude_m") === false && isListedUnchanged(unchangedNames(arrayBodyConductanceOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长、高度或合成负载被写成不变");
const arrayBodyThermal = arrayBodyConductanceOnly.domains.find((item) => item.model === "thermal");
expect(arrayBodyThermal?.text.includes("array-to-body conductance") === true && arrayBodyThermal.text.includes("no multi-node thermal network") === true && arrayBodyThermal.text.includes("not a Thermal Desktop replacement") === true, "热适用域没有写明可选帆板到本体导热");
expect(arrayBodyConductanceOnly.notes.some((note) => note.includes("Q = G (T_array - T_body)") && note.includes("偏陡的假定 what-if") && note.includes("0.0063") && note.includes("不是 DET")), "输出没有写明帆板到本体导热是偏陡的假定");
expect(FACTOR_VIEWS.map((view) => view.key).join(",") === "altitude,ltan,attitude,array_pointing,battery_capacity,battery_usable_fraction,battery_charge_discharge_efficiency,radiator_area,array_area,array_cell_efficiency,array_efficiency_temperature_coeff,array_packing_factor,iam,eol,line_loss,design_margin,array_solar_absorptance,array_substrate_solar_absorptance,eclipse_load,radiator_emissivity,radiator_solar_absorptance,albedo,earth_ir,sunlit_load,solar_declination,array_ir_emissivity,body_solar_absorptance,body_ir_emissivity,body_radiator_conductance,array_body_conductance", "授权因素登记顺序不对");
expect(FACTOR_VIEWS.length === 30, "授权因素不是三十项");
checkNamedCases(fixture);
checkBatchCompareFixture();
checkSweepFixtures();
checkSweepGridFixture();
checkTradeInspect(parsed, arrayBodyConductanceOnly, bodyRadiatorConductanceOnly);
expect(parsed.analysisCase === "" && parsed.caseFactors.length === 0 && parsed.differenceClass === "scheme", "主对照被写成了命名工况");
expect(differenceColumnLabel("named_case") === "工况差值" && differenceColumnLabel("scheme") === "方案差值" && differenceColumnLabel("single_factor") === "单因素差值", "差值列标题不对");
const groupedKeys = FACTOR_GROUPS.flatMap((group) => group.keys);
expect(groupedKeys.join(",") === "altitude,ltan,solar_declination,attitude,array_pointing,sunlit_load,eclipse_load,battery_capacity,battery_usable_fraction,battery_charge_discharge_efficiency,array_area,array_cell_efficiency,array_efficiency_temperature_coeff,array_packing_factor,iam,eol,line_loss,design_margin,array_solar_absorptance,array_substrate_solar_absorptance,radiator_area,radiator_emissivity,radiator_solar_absorptance,array_ir_emissivity,body_ir_emissivity,body_solar_absorptance,albedo,earth_ir,body_radiator_conductance,array_body_conductance", "单因素分组顺序不对");
expect(FACTOR_GROUPS.map((group) => group.label).join(",") === "轨道与光照,姿态与指向,负载与蓄电池,帆板发电,热控", "单因素分组标签不对");
expect(new Set(groupedKeys).size === groupedKeys.length && groupedKeys.length === FACTOR_VIEWS.length && FACTOR_VIEWS.every((view) => groupedKeys.includes(view.key)), "单因素分组没有覆盖全部授权因素");
for (const view of FACTOR_VIEWS) {
  expect(fixture.factors[view.key] !== undefined, `夹具缺少 ${view.key}`);
}
const radiatorUnchanged = unchangedNames(radiatorOnly.unchangedQuantities);
expect(radiatorUnchanged.join(" ") === radiatorOnly.unchangedQuantities, "不变的量拆分后与原文不一致");
for (const name of radiatorUnchanged) {
  const found = findQuantity(radiatorOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(radiatorUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
const radiatorAltitude = radiatorOnly.rows.find((row) => row.name === "orbit_altitude_m");
expect(radiatorAltitude?.difference.raw === "0.000000", "散热面积对照的高度差值原文不是 0");
expect(isListedUnchanged(radiatorUnchanged, "orbit_altitude_m") === false, "高度不应被浏览器列入不变的量");
expect(radiatorAltitude !== undefined && differenceText(radiatorUnchanged, "orbit_altitude_m", radiatorAltitude.difference) === "0", "未被点名的 0 被改写成了不变");
const radiatorLoad = radiatorOnly.ledger.find((row) => row.name === "bus_load_w");
expect(
  radiatorLoad !== undefined && radiatorLoad.difference.raw === "0.000000" && differenceText(radiatorUnchanged, "bus_load_w", radiatorLoad.difference) === "0",
  "负载的 0 被改写成了不变",
);
const radiatorWatts = wattLedgerRows(radiatorOnly.ledger);
expect(radiatorWatts.map((row) => row.name).join(" ") === "array_generation_w bus_load_w power_margin_w", "瓦特账本混入了非瓦特行");
expect(radiatorWatts.every((row) => row.unit === "W"), "瓦特账本的单位不是 W");
expect(!radiatorWatts.some((row) => row.unit === "K" || row.unit === "J"), "瓦特账本含有温度或焦耳");
const radiatorTemperature = temperatureRows(radiatorOnly.rows);
const radiatorTemperatureLedger = temperatureLedgerRows(radiatorOnly.ledger);
expect(radiatorTemperature.map((row) => row.name).join(" ") === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k", "温度包络没有按低值、高值分开");
expect(radiatorTemperatureLedger.map((row) => row.name).join(" ") === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k", "账本里的温度包络没有按低值、高值分开");
expect(radiatorTemperature.filter((row) => row.name.startsWith("body_")).every((row) => row.unit === "K" && differenceText(radiatorUnchanged, row.name, row.difference) !== "不变"), "本体节点温度被写成了不变");
expect(radiatorTemperature.filter((row) => row.name.startsWith("array_")).every((row) => differenceText(radiatorUnchanged, row.name, row.difference) === "不变"), "帆板节点温度没有写成不变");
for (const name of ["body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k"] as const) {
  const value = radiatorOnly.rows.find((row) => row.name === name);
  const ledger = radiatorOnly.ledger.find((row) => row.name === name);
  expect(
    value !== undefined && ledger !== undefined && value.schemeA.raw === ledger.schemeA.raw && value.schemeB.raw === ledger.schemeB.raw && value.difference.raw === ledger.difference.raw,
    `${name} 的 value 与 ledger 原文不一致`,
  );
}
expect(unchangedNames(altitude.unchangedQuantities).length === 0, "高度对照不应带有 unchanged_quantities");
expect(listedUnchanged(altitude).length === 0, "高度对照不应列出不变的量");
const altitudeMargin = altitude.ledger.find((row) => row.name === "power_margin_w");
expect(
  altitudeMargin !== undefined && differenceText([], "power_margin_w", altitudeMargin.difference) === displayCliNumber(altitudeMargin.difference.raw, altitudeMargin.difference.present),
  "没有点名时不应改写功率裕度差值",
);
expect(otherValueRows(radiatorOnly.rows).every((row) => row.name !== "body_temperature_envelope_low_k" && row.name !== "body_temperature_envelope_high_k" && row.name !== "array_temperature_envelope_low_k" && row.name !== "array_temperature_envelope_high_k"), "其他对照量仍含温度包络");
expect(otherValueRows(parsed.rows).some((row) => row.name === "power_margin_w") && !otherValueRows(parsed.rows).some((row) => row.name === "body_temperature_envelope_low_k"), "主对照的温度包络没有从瓦特对照量里分开");
expect(listedUnchanged(radiatorOnly).some((item) => item.name === "generated_power_w" && item.marking === "simulated"), "辅助发电没有进入不变的量分区");
expect(listedUnchanged(radiatorOnly).some((item) => item.name === "eclipse_energy_margin_j" && item.unit === "J" && item.marking === "simulated"), "地影余量没有进入不变的量分区");
expect(wattLedgerRows(parsed.ledger).every((row) => row.unit === "W") && temperatureLedgerRows(parsed.ledger).every((row) => row.unit === "K" && row.role === "thermal"), "主对照的瓦特账本和温度包络没有分开");

const ltan = parsed.rows.find((item) => item.name === "nodal_local_time_h");
expect(ltan?.marking === "ltan", "节点地方时标记不是 ltan");
expect(ltan !== undefined && marksBesideNumber(parsed.scientificStatus, ltan.marking).includes("ltan"), "LTAN 单元格没有 ltan");
const schemeAltitude = parsed.rows.find((item) => item.name === "orbit_altitude_m");
expect(schemeAltitude?.marking === "assumed", "轨道高度标记不是 assumed");
expect(schemeAltitude?.difference.raw === "100000.000000", "高度差值没有保留命令行原文");
expect(schemeAltitude !== undefined && displayCliNumber(schemeAltitude.difference.raw, schemeAltitude.difference.present) === "100000", "高度差值显示被重算或改写");

const missing = parseCompare(missingSample());
const missingRow = missing.rows[0];
expect(missingRow?.schemeA.present === false && displayCliNumber(missingRow.schemeA.raw, missingRow.schemeA.present) === "缺失", "缺值被填上了数字");
expect(missingRow?.difference.raw === "missing", "缺差值被写成了 0");

for (const [id, textKey, side] of [
  ["scheme-a.json", "scheme_a_text", fixture.compare.schemeA],
  ["scheme-b.json", "scheme_b_text", fixture.compare.schemeB],
] as const) {
  const path = join(repo, "configs", "schemes", id);
  const bytes = readFileSync(path);
  const text = bytes.toString("utf8");
  expect(fixture[textKey] === text, `${id} 原文没有原样放进夹具`);
  expect(JSON.stringify(JSON.parse(text)) === JSON.stringify(fixture[id === "scheme-a.json" ? "scheme_a" : "scheme_b"]), `${id} 与夹具对象不一致`);
  expect(side.sourceSha256 === `sha256:${createHash("sha256").update(bytes).digest("hex")}`, `${id} 的源文件哈希与命令行不一致`);
  const published = readFileSync(join(fixtures, id));
  expect(published.equals(bytes), `public/fixtures/${id} 不是方案原文`);
}
const compareJsonBytes = statSync(join(fixtures, "compare.json")).size;
const firstPaintFiles = ["compare.txt", "scheme-a.json", "scheme-b.json", "export-a.txt", "export-b.txt", "imaging-access.json"];
const firstPaintBytes = firstPaintFiles.reduce((sum, name) => sum + statSync(join(fixtures, name)).size, 0);
expect(compareJsonBytes > 1_000_000, "compare.json 应仍是构建与测试用的大夹具");
expect(firstPaintFiles.includes("imaging-access.json") && !firstPaintFiles.includes("compare.json") && !firstPaintFiles.includes("reference-eclipse.txt") && !firstPaintFiles.includes("batch-compare.json") && !firstPaintFiles.includes("sweep-altitude.json") && !firstPaintFiles.includes("sweep-ltan.json") && !firstPaintFiles.includes("sweep-grid-altitude-ltan.json"), "首屏读取清单不对");
expect(firstPaintBytes < 500_000 && firstPaintBytes < compareJsonBytes, "首屏原文没有小于 compare.json");

const provenance = buildProvenance(fixture);
expect(provenance.some((item) => item.label === "升交点地方时 LTAN" && item.valueText.includes("node_kind ltan") && item.source === "assumed"), "LTAN 追溯不是 ltan / assumed");
expect(provenance.some((item) => item.label === "姿态模式" && item.valueText.includes("nadir_pointing") && item.source === "assumed"), "姿态模式追溯不是 nadir_pointing / assumed");
expect(provenance.some((item) => item.label === "帆板指向" && item.valueText.includes("body_fixed") && item.source === "assumed"), "帆板指向追溯不是 body_fixed / assumed");
expect(provenance.some((item) => item.label === "蓄电池能量容量" && item.valueText.includes("54000") && item.unit === "J" && item.source === "assumed"), "蓄电池容量追溯不是 54000 J / assumed");
expect(provenance.some((item) => item.label === "日照负载" && item.valueText.includes("30") && item.unit === "W" && item.source === "assumed"), "日照负载追溯不是 30 W / assumed");
expect(provenance.some((item) => item.label === "地影负载" && item.valueText.includes("30") && item.unit === "W" && item.source === "assumed"), "地影负载追溯不是 30 W / assumed");
expect(provenance.some((item) => item.label === "负载") === false, "轨道平均负载不应再作为假定输入出现在追溯里");
expect(provenance.some((item) => item.label === "蓄电池可用比例" && item.valueText.includes("0.8") && item.source === "assumed"), "可用比例追溯不是 assumed");
expect(provenance.some((item) => item.label === "蓄电池充放电效率" && item.valueText.includes("1") && item.unit === "1" && item.source === "assumed"), "充放电效率追溯不是 1 / assumed");
expect(provenance.filter((item) => item.label === "地球半径").every((item) => item.source === "assumed"), "地球半径来源不是 assumed");
expect(provenance.every((item) => item.uncertainty === "缺失"), "不确定度未知时必须保持缺失");
expect(provenance.every((item) => item.frozenState === "已冻结" && item.frozenIdentity.includes("sha256:")), "冻结身份没有从命令行带上");
expect(!provenance.some((item) => item.source === "measured" || item.source === "calibrated" || item.source === "official_spec"), "示例输入被标成了测量或规范值");
expect(geometryRelation(fixture.scheme_a, fixture.scheme_b).includes("本体、帆板和散热面参数相同"), "几何关系说明不对");

const evidence = buildEvidence(fixture);
expect(evidence.every((row) => row.status === "未验证"), "证据科学状态不是未验证");
expect(evidence.some((row) => row.item === "光照" && row.mark === "simulated"), "光照证据不是 simulated");
expect(evidence.some((row) => row.item === "能量/功率账本" && row.mark === "simulated"), "账本证据不是 simulated");
expect(evidence.some((row) => row.item === "地影能量" && row.mark === "simulated" && row.source.includes("焦耳") && row.source.includes("eclipse_joule")), "地影能量证据不是 simulated");
expect(evidence.some((row) => row.item === "蓄电池能量容量、可用比例与充放电效率" && row.mark === "assumed"), "蓄电池输入证据标记不对");
expect(evidence.some((row) => row.item === "日照区间负载" && row.mark === "assumed"), "日照负载证据标记不对");
expect(evidence.some((row) => row.item === "地影区间负载" && row.mark === "assumed"), "地影负载证据标记不对");
expect(evidence.some((row) => row.item === "轨道平均负载" && row.mark === "simulated"), "合成后的轨道平均负载没有标成 simulated");
expect(evidence.some((row) => row.item === "一轨采样与时间细化" && row.mark === "simulated"), "时间细化证据不是 simulated");
expect(evidence.some((row) => row.item.startsWith("升交点地方时") && row.mark === "assumed"), "LTAN 证据标记不对");
expect(evidence.some((row) => row.item === "姿态模式" && row.mark === "assumed"), "姿态模式证据标记不对");
expect(evidence.some((row) => row.item === "帆板指向" && row.mark === "assumed"), "帆板指向证据标记不对");
expect(evidence.some((row) => row.mark === "公开登记"), "缺少公开登记行");
expect(evidence.some((row) => row.item.startsWith("质量") && row.mark === "缺失"), "缺失项被填上了");
expect(evidence.some((row) => row.item === "命名工况假定值" && row.mark === "assumed"), "命名工况假定值没有标成 assumed");
expect(evidence.some((row) => row.item === "成像访问的目标、万向架限度和机动时长" && row.mark === "assumed"), "成像访问假定输入没有标成 assumed");
expect(evidence.some((row) => row.item === "成像访问样本发电与功率裕度" && row.mark === "simulated"), "成像访问样本功率没有标成 simulated");
expect(evidence.some((row) => row.item === "成像访问地面示意格网" && row.mark === "simulated"), "示意格网没有标成 simulated");
expect(evidence.some((row) => row.item === "足迹分辨率" && row.mark === "缺失"), "足迹分辨率被写成了已验证的 GSD");

const access = parseAccessDocument(JSON.parse(readFileSync(join(fixtures, "imaging-access.json"), "utf8")));
expect(access.scheme_id === "scheme-b" && access.scientific_status === "unverified" && access.output_marking === "simulated", "成像访问夹具标记不对");
expect(access.footprint_resolution === "missing", "成像访问夹具把足迹分辨率写成了数值");
expect(access.lighting.geometry_reachable && access.lighting.lighting_poor && access.lighting.label.includes("光照差"), "成像访问应写明几何可达但光照差");
expect(access.schematic_map.marking === "simulated" && access.schematic_map.note.includes("不是测量影像"), "示意格网说明不对");
expect(Math.abs(access.summary.generation_change_w) > 0.2, "本体机动没有带来可读的发电变化");
expect(access.summary.power_margin_change_w === access.summary.generation_change_w && access.summary.not_orbit_average_ledger, "样本裕度变化应等于发电变化，且不是轨道平均账本");
const alongLimit = access.assumed.find((item) => item.name === "gimbal_limit_along_rad");
const crossLimit = access.assumed.find((item) => item.name === "gimbal_limit_cross_rad");
expect(alongLimit !== undefined && crossLimit !== undefined && alongLimit.source === "assumed" && crossLimit.source === "assumed", "万向架限度不是 assumed");
const phases = new Set(access.samples.map((sample) => sample.phase));
for (const phase of ["cruise_before", "slew_to_imaging", "settle", "slew_to_cruise", "cruise_after"]) {
  expect(phases.has(phase), `成像访问缺少阶段 ${phase}`);
}
expect(access.beats.map((beat) => beat.id).join(",") === "wide,slew,settle,magnify,pullback", "成像访问不是五拍");
expect(
  access.samples.some((sample) => sample.phase === "settle" && sample.gimbal_saturated && sample.body_slew_rad > 0.05 && sample.body_boresight_separation_rad > 0.05),
  "稳住时本体没有补足万向架，或视线与本体 +Z 重合",
);
for (const sample of access.samples) {
  expect(alongLimit !== undefined && Math.abs(sample.gimbal_along_rad) <= alongLimit.value + 1e-9, "万向架沿迹角超出限度");
  expect(crossLimit !== undefined && Math.abs(sample.gimbal_cross_rad) <= crossLimit.value + 1e-9, "万向架跨轨角超出限度");
  expect(Math.abs(sample.sample_power_margin_w - (sample.sample_generation_w - sample.interval_load_w)) < 1e-6, "样本功率裕度与发表的发电、负载不一致");
  expect(sample.not_orbit_average_ledger && sample.power_marking === "simulated", "样本功率标记不对");
}
expect(evidence.every((row) => row.mark === "公开登记" || row.mark === "assumed" || row.mark === "simulated" || row.mark === "缺失"), "证据标记超出允许的词");
expect(evidence.some((row) => row.item.startsWith("质量") && row.mark === "缺失"), "质量、质心、惯量不再标成缺失");
expect(evidence.some((row) => row.item === "发射约束的质量、包络与入轨假定" && row.mark === "assumed"), "发射约束没有标成 assumed");
expect(evidence.some((row) => row.item === "发射约束与方案轨道的一致性结论" && row.mark === "simulated"), "一致性结论没有标成 simulated");
expect(evidence.some((row) => row.item === "同一假定区域的成像访问" && row.mark === "assumed"), "覆盖用的访问没有标成 assumed");
expect(evidence.some((row) => row.item === "同一假定区域的几何覆盖结论" && row.mark === "simulated"), "覆盖结论没有标成 simulated");
expect(evidence.some((row) => row.item === "重访间隔" && row.mark === "缺失"), "重访间隔没有保持缺失");
expect(evidence.some((row) => row.item === "星间视线的沿轨相位" && row.mark === "assumed"), "星间视线的相位没有标成 assumed");
expect(evidence.some((row) => row.item === "星间视线的距离与地球遮挡" && row.mark === "simulated"), "星间视线没有标成 simulated");

for (const [file, side] of [
  ["scheme-a.gltf", fixture.compare.schemeA],
  ["scheme-b.gltf", fixture.compare.schemeB],
] as const) {
  const doc: unknown = JSON.parse(readFileSync(join(fixtures, file), "utf8"));
  const meta = readGltfMeta(doc);
  expect(meta.scientificStatus === "unverified", `${file} scientific_status 不是 unverified`);
  expect(meta.outputMarking === "simulated", `${file} output_marking 不是 simulated`);
  expect(meta.geometryAuthority === "parametric_scheme", `${file} 几何权威不是 parametric_scheme`);
  expect(meta.frozenIdentity === side.frozenIdentity, `${file} 冻结身份与对照不一致`);
  expect(meta.schemeId === side.id, `${file} 的方案编号不一致`);
}

const exportA = readFileSync(join(fixtures, "export-a.txt"), "utf8");
const exportB = readFileSync(join(fixtures, "export-b.txt"), "utf8");
expect(exportA.includes("scientific_status: unverified") && exportA.includes("output_marking: simulated") && exportA.includes("geometry_authority: parametric_scheme"), "方案 A 的 export-gltf 原文缺标记");
expect(exportB.includes("scientific_status: unverified") && exportB.includes("output_marking: simulated"), "方案 B 的 export-gltf 原文缺标记");
expect(fixture.export_gltf.scheme_a === exportA && fixture.export_gltf.scheme_b === exportB, "export 原文没有放进夹具");
expect(isRecord(fixture.scheme_a) && isRecord(fixture.scheme_b), "方案对象缺失");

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
const renderSource = `${readFileSync(join(workbench, "src/render.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-placeholders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-disclosure.ts"), "utf8")}\n${detailSourceJoined}\n${secondarySourceJoined}\n${readFileSync(join(workbench, "src/render-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-scan.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-input-diff.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-lead.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-logic.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-pair.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-table.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep-grid.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-header.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-nodes.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-tree.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-provenance.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-texts.ts"), "utf8")}`;
const secondarySource = secondarySourceJoined;
const mainSource = `${readFileSync(join(workbench, "src/main.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-exports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-three-viewports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-view-state.ts"), "utf8")}`;
expect(renderSource.includes('id: "reference-eclipse"') && renderSource.includes("浏览器不重算"), "工作台没有只读地影参考区");
expect(mainSource.includes("fixtures/reference-eclipse.txt"), "工作台没有读取地影参考原文");
expect(FACTOR_VIEWS.length === 30, "地影参考不能变成第三十一个因素");

const launchText = readFileSync(join(fixtures, "launch-constraint.txt"), "utf8");
expect(!firstPaintFiles.includes("launch-constraint.txt"), "发射约束被算进了首屏");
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
expect(!firstPaintFiles.includes("coverage.txt"), "覆盖与重访被算进了首屏");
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
expect(!firstPaintFiles.includes(ISL_EXPORT_FILE), "星间视线被算进了首屏");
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
expect(!firstPaintFiles.includes(VALIDATION_EXPORT_FILE), "验证清单被算进了首屏");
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
expect(!firstPaintFiles.includes(CONDUCTANCE_NETWORK_EXPORT_FILE), "导热网络被算进了首屏");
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
checkExportPayload(fixture);
checkEarthSchematic();

if (errors.length > 0) {
  for (const error of errors) console.error(error);
  process.exitCode = 1;
} else {
  console.log(`fixtures ok: ${String(parsed.rows.length)} value rows, ${String(provenance.length)} provenance items`);
}

function checkEarthSchematic(): void {
  const access = JSON.parse(readFileSync(join(fixtures, "imaging-access.json"), "utf8")) as {
    orbit: { sun_direction_f: [number, number, number] };
  };
  const sunFrame = access.orbit.sun_direction_f;
  expect(
    sunFrame[0] === 0.9253335960605653 && sunFrame[1] === 0 && sunFrame[2] === -0.3791539740021493,
    "地球着色测试读到的太阳方向不是已发表夹具",
  );
  const sun = frameToDisplay(sunFrame);
  const dayUv = uvFromDisplayNormal(sun);
  const dayFacing = sunFacing(sphereNormalFromUv(dayUv.u, dayUv.v), sun);
  expect(dayFacing > 0.999, "向阳点的法向没有对齐已发表太阳方向");
  const day = terminatorWeight(dayFacing);
  const nightUv = uvFromDisplayNormal([-sun[0], -sun[1], -sun[2]]);
  const nightFacing = sunFacing(sphereNormalFromUv(nightUv.u, nightUv.v), sun);
  const night = terminatorWeight(nightFacing);
  expect(day > 0.9 && night < 0.1 && day > night, "已发表太阳方向没有分出昼侧和夜侧");
  const flipped = frameToDisplay([-sunFrame[0], -sunFrame[1], -sunFrame[2]]);
  const flippedDay = terminatorWeight(sunFacing(sphereNormalFromUv(dayUv.u, dayUv.v), flipped));
  expect(flippedDay < 0.1, "反转已发表太阳方向后，原向阳点没有落到夜侧");
  const equator = sphereNormalFromUv(0.5, 0.5);
  expect(Math.abs(equator[0] - 1) < 1e-9 && Math.abs(equator[1]) < 1e-9 && Math.abs(equator[2]) < 1e-9, "经度 0、赤道没有贴到显示帧 +X");

  const mask = readFileSync(join(workbench, "public/earth/land-ocean-mask.png"));
  expect(mask[0] === 0x89 && mask[1] === 0x50 && mask[2] === 0x4e && mask[3] === 0x47, "海陆掩膜不是 PNG");
  expect(mask.readUInt32BE(16) === 1024 && mask.readUInt32BE(20) === 512 && mask[24] === 8 && mask[25] === 6, "海陆掩膜不是 1024×512 的 RGBA");
  const maskHash = createHash("sha256").update(mask).digest("hex");
  const provenance = readFileSync(join(workbench, "public/earth/PROVENANCE.md"), "utf8");
  expect(provenance.includes(`mask_sha256: ${maskHash}`), "海陆掩膜哈希与出处记录不一致");
  expect(
    provenance.includes("公有领域") && provenance.includes("Natural Earth") && provenance.includes("simulated") && provenance.includes("未验证") && provenance.includes("不是温度") && provenance.includes("不是地固"),
    "海陆掩膜出处没有写明许可、示意和未验证",
  );
  const sourceHash = createHash("sha256").update(readFileSync(join(repo, "docs/references/land/ne_110m_land.geojson"))).digest("hex");
  expect(sourceHash === "9e0729ee253ca7d7a5c4ae9395fb1902264c5377c52e224d13dd85010e2835d9", "陆地多边形哈希变了");
  expect(
    readFileSync(join(repo, "docs/references/SHA256SUMS"), "utf8").includes(`${sourceHash}  land/ne_110m_land.geojson`),
    "SHA256SUMS 没有登记陆地多边形",
  );
  const texture = readFileSync(join(workbench, "public/earth/land-ocean-ice-2048.jpg"));
  expect(texture[0] === 0xff && texture[1] === 0xd8, "自然色地球影像不是 JPEG");
  const textureHash = createHash("sha256").update(texture).digest("hex");
  expect(textureHash === "d4dc80a6ef571939d0abe04a9bed3d3d1e6cd63e59514be1c5e43a6b069e6f1e", "自然色地球影像哈希变了");
  const referenceTexture = readFileSync(join(repo, "docs/references/land/land_ocean_ice_2048.jpg"));
  expect(createHash("sha256").update(referenceTexture).digest("hex") === textureHash, "参考文献里的蓝大理石影像和工作台贴图不是同一份字节");
  expect(
    provenance.includes(`texture_sha256: ${textureHash}`) && provenance.includes("NASA") && provenance.includes("公有领域") && provenance.includes("simulated") && provenance.includes("未验证") && provenance.includes("不是温度") && provenance.includes("不是地固") && provenance.includes("不是谷歌地球"),
    "自然色地球影像出处没有写明许可、示意和未验证",
  );
  expect(!provenance.includes("赤红"), "出处仍把陆地写成赤红");
  expect(
    readFileSync(join(repo, "docs/references/SHA256SUMS"), "utf8").includes(`${textureHash}  land/land_ocean_ice_2048.jpg`),
    "SHA256SUMS 没有登记蓝大理石影像",
  );

  const accessView = `${readFileSync(join(workbench, "src/access-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-math.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-scene.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-playback.ts"), "utf8")}`;
  const textureSource = readFileSync(join(workbench, "src/earth-texture.ts"), "utf8");
  const renderAccess = readFileSync(join(workbench, "src/render-access.ts"), "utf8");
  const loadSource = readFileSync(join(workbench, "src/load-fixture.ts"), "utf8");
  expect(accessView.includes("doc.orbit.earth_radius_m") && accessView.includes("doc.orbit.sun_direction_f") && accessView.includes("EARTH_TEXTURE_PATH") && accessView.includes("wide_camera_f_m") && accessView.includes("WIDE_VIEW_FOV_DEG = 36"), "地球没有沿用已发表半径、太阳方向、自然色贴图和远景相机点");
  expect(accessView.includes("slew_camera_offset_f_m") && accessView.includes('cameraPreset: CameraPreset = "beat"') && accessView.includes("stepSample") && accessView.includes("ArrowLeft") && accessView.includes("ArrowRight") && accessView.includes("prefers-reduced-motion"), "过境视口没有已发表相机点、样本步进或减弱动态效果");
  expect(!accessView.includes("propagate") && !accessView.includes("kepler"), "过境视口在浏览器里另解了轨道");
  expect(!accessView.includes("cesium") && !accessView.includes("three-globe") && !textureSource.includes("cesium") && !textureSource.includes("three-globe"), "地球视图引入了别的地球引擎");
  expect(!loadSource.includes("land-ocean-mask") && !loadSource.includes("land-ocean-ice"), "地球贴图被算进了首屏读取");
  expect(!textureSource.includes("LAND_SCARLET") && !accessView.includes("赤红") && textureSource.includes("sunDirection"), "地球仍按赤红色带填陆地，或没有用太阳方向");
  expect(textureSource.includes("LinearMipmapLinearFilter") && textureSource.includes("anisotropy"), "地球贴图没有做远景过滤");
  expect(accessView.includes("fill.position.copy(sunDirection)") && accessView.includes("sunLight.position.copy(sunDirection)") && textureSource.includes("TERMINATOR_LO") && textureSource.includes("NIGHT_FILL"), "轨道视口的灯没有沿已发表太阳方向，或地球终止器被换掉了");
  expect(
    renderAccess.includes("示意") && renderAccess.includes("simulated") && renderAccess.includes("未验证") && renderAccess.includes("不是温度") && renderAccess.includes("不是地球红外") && renderAccess.includes("温度包络") && renderAccess.includes("已发表的太阳方向") && renderAccess.includes("不是谷歌地球") && renderAccess.includes("不使用谷歌影像或商标") && renderAccess.includes("不是地固坐标") && renderAccess.includes("不是 ECEF") && renderAccess.includes("没有历元") && renderAccess.includes("不编造历元") && renderAccess.includes("晨昏线") && renderAccess.includes("不标地名") && renderAccess.includes("自然色"),
    "过境视口没有写明自然色地球是示意",
  );
}

function checkExportPayload(fixture: DisplayFixture): void {
  const accessText = readFileSync(join(fixtures, ACCESS_EXPORT_FILE), "utf8");
  const accessBytes = readFileSync(join(fixtures, ACCESS_EXPORT_FILE));
  const referenceText = readFileSync(join(fixtures, REFERENCE_EXPORT_FILE), "utf8");
  const loaded = loadedExportFromFixture(fixture, accessText, referenceText);
  expect(loaded.compareText === fixture.cli_text, "导出主对照没有使用已加载的命令行原文");
  expect(exportViewFromHash("").kind === "compare" && exportViewFromHash("#compare").kind === "compare", "主对照锚点没有导出主对照");
  expect(exportViewFromHash("#ledger").kind === "compare" && exportViewFromHash("#temperature").kind === "compare", "主对照分区被当成了另一份夹具");
  expect(exportViewFromHash("#factors").kind === "compare" && exportViewFromHash("#cases").kind === "compare", "分区标题被当成了单因素或工况");
  const compareFile = exportFile({ kind: "compare" }, loaded);
  expect(compareFile?.filename === COMPARE_EXPORT_FILE && compareFile.body === readFileSync(join(fixtures, COMPARE_EXPORT_FILE), "utf8"), "主对照导出与 compare.txt 不一致");
  expect(compareFile !== undefined && compareFile.body.includes("scientific_status: unverified") && compareFile.body.includes("output_marking: simulated"), "主对照导出丢掉了未验证或 simulated 标记");
  expect(compareFile?.mediaType === "text/plain", "主对照导出的类型不对");
  expect(Buffer.from(compareFile?.body ?? "", "utf8").equals(readFileSync(join(fixtures, COMPARE_EXPORT_FILE))), "主对照导出字节与夹具文件不一致");

  expect(Object.keys(FACTOR_EXPORT_FILES).length === FACTOR_VIEWS.length, "单因素导出没有覆盖全部因素");
  for (const view of FACTOR_VIEWS) {
    const filename = FACTOR_EXPORT_FILES[view.key];
    const disk = readFileSync(join(fixtures, filename));
    const text = disk.toString("utf8");
    const hashed = exportViewFromHash(`#factor-${view.key}`);
    expect(hashed.kind === "factor" && hashed.key === view.key, `${view.key} 的锚点没有指向这一单因素`);
    const file = exportFile({ kind: "factor", key: view.key }, loaded);
    expect(file?.filename === filename && file.body === text && file.body === fixture.factors[view.key].cli_text, `${view.key} 导出与已发表夹具不一致`);
    expect(file !== undefined && Buffer.from(file.body, "utf8").equals(disk), `${view.key} 导出字节与夹具文件不一致`);
    expect(exportControlName({ kind: "factor", key: view.key }).includes(view.label), `${view.key} 的导出控件没有可访问名称`);
    expect(currentNavHref({ kind: "factor", key: view.key }) === `#factor-${view.key}`, `${view.key} 的当前项链接不对`);
  }
  expect(FACTOR_EXPORT_FILES.battery_capacity === "compare-battery.txt", "蓄电池导出改用了新文件名");
  expect(FACTOR_EXPORT_FILES.radiator_area === "compare-radiator.txt", "散热面积导出改用了新文件名");

  for (const view of CASE_VIEWS) {
    const filename = CASE_EXPORT_FILES[view.key];
    const disk = readFileSync(join(fixtures, filename));
    const text = disk.toString("utf8");
    const hashed = exportViewFromHash(`#case-${view.key}`);
    expect(hashed.kind === "case" && hashed.key === view.key, `${view.key} 的锚点没有指向这一工况`);
    const file = exportFile({ kind: "case", key: view.key }, loaded);
    expect(file?.filename === filename && file.body === text && file.body === fixture.cases[view.key].cli_text, `${view.key} 导出与已发表夹具不一致`);
    expect(file !== undefined && Buffer.from(file.body, "utf8").equals(disk), `${view.key} 导出字节与夹具文件不一致`);
    expect(exportControlText({ kind: "case", key: view.key }).includes(view.label), `${view.key} 的导出按钮没有名称`);
  }

  const accessView = exportViewFromHash("#access");
  expect(accessView.kind === "access", "成像过境锚点不对");
  for (const id of ACCESS_EXPORT_IDS) {
    expect(exportViewFromHash(`#${id}`).kind === "access", `${id} 没有导出成像过境原文`);
    expect(currentNavHref({ kind: "access" }, `#${id}`) === `#${id}`, `${id} 的当前项没有跟着哈希`);
  }
  const accessFile = exportFile({ kind: "access" }, loaded);
  const reserialized = JSON.stringify(JSON.parse(accessText));
  expect(accessText !== reserialized, "成像 JSON 夹具应保留原文空白，测试才能发现重新序列化");
  expect(accessFile?.filename === ACCESS_EXPORT_FILE && accessFile.mediaType === "application/json" && accessFile.body === accessText, "成像过境导出与 imaging-access.json 不一致");
  expect(accessFile !== undefined && Buffer.from(accessFile.body, "utf8").equals(accessBytes), "成像过境导出字节与夹具文件不一致");
  expect(exportFile({ kind: "access" }, { ...loaded, accessText: undefined }) === undefined, "成像夹具缺失时仍导出了内容");

  const referenceView = exportViewFromHash("#reference-eclipse");
  expect(referenceView.kind === "reference-eclipse", "地影参考锚点不对");
  const referenceFile = exportFile({ kind: "reference-eclipse" }, loaded);
  expect(referenceFile?.filename === REFERENCE_EXPORT_FILE && referenceFile.body === referenceText, "地影参考导出与 reference-eclipse.txt 不一致");
  expect(referenceFile !== undefined && Buffer.from(referenceFile.body, "utf8").equals(readFileSync(join(fixtures, REFERENCE_EXPORT_FILE))), "地影参考导出字节与夹具文件不一致");
  expect(exportFile({ kind: "reference-eclipse" }, { ...loaded, referenceText: undefined }) === undefined, "地影参考缺失时仍导出了内容");
  const launchDisk = readFileSync(join(fixtures, LAUNCH_EXPORT_FILE));
  const launchBody = launchDisk.toString("utf8");
  expect(exportViewFromHash("#launch").kind === "launch", "发射约束锚点被当成了主对照");
  expect(exportViewFromHash("#compare").kind === "compare" && exportViewFromHash("#ledger").kind === "compare", "主对照锚点被改成了发射约束");
  const launchFile = exportFile({ kind: "launch" }, { ...loaded, launchText: launchBody });
  expect(launchFile?.filename === LAUNCH_EXPORT_FILE && launchFile.body === launchBody, "发射约束导出与 launch-constraint.txt 不一致");
  expect(launchFile !== undefined && Buffer.from(launchFile.body, "utf8").equals(launchDisk), "发射约束导出字节与夹具文件不一致");
  expect(exportFile({ kind: "launch" }, { ...loaded, launchText: undefined }) === undefined, "发射约束缺失时仍导出了内容");
  expect(exportControlText({ kind: "launch" }) === "导出发射约束" && exportControlName({ kind: "launch" }).includes("launch-constraint"), "发射约束导出控件没有写明原文");
  expect(currentNavHref({ kind: "launch" }) === "#launch", "发射约束的当前项链接不对");
  const coverageDisk = readFileSync(join(fixtures, COVERAGE_EXPORT_FILE));
  const coverageBody = coverageDisk.toString("utf8");
  expect(exportViewFromHash("#coverage").kind === "coverage", "覆盖锚点被当成了主对照或成像过境");
  expect(exportViewFromHash("#access").kind === "access" && exportViewFromHash("#access-region").kind === "access" && exportViewFromHash("#compare").kind === "compare", "已有导出锚点被改成了覆盖");
  const coverageFile = exportFile({ kind: "coverage" }, { ...loaded, coverageText: coverageBody });
  expect(coverageFile?.filename === COVERAGE_EXPORT_FILE && coverageFile.body === coverageBody, "覆盖导出与 coverage.txt 不一致");
  expect(coverageFile !== undefined && Buffer.from(coverageFile.body, "utf8").equals(coverageDisk), "覆盖导出字节与夹具文件不一致");
  expect(exportFile({ kind: "coverage" }, { ...loaded, coverageText: undefined }) === undefined, "覆盖夹具缺失时仍导出了内容");
  expect(exportControlText({ kind: "coverage" }) === "导出覆盖与重访" && exportControlName({ kind: "coverage" }).includes("coverage"), "覆盖导出控件没有写明原文");
  expect(currentNavHref({ kind: "coverage" }) === "#coverage", "覆盖的当前项链接不对");
  const networkDisk = readFileSync(join(fixtures, CONDUCTANCE_NETWORK_EXPORT_FILE));
  const networkBody = networkDisk.toString("utf8");
  expect(exportViewFromHash("#conductance-network").kind === "conductance-network", "导热网络锚点被当成了主对照");
  const networkFile = exportFile({ kind: "conductance-network" }, { ...loaded, networkText: networkBody });
  expect(networkFile?.filename === CONDUCTANCE_NETWORK_EXPORT_FILE && networkFile.body === networkBody, "导热网络导出与 compare-conductance-network.txt 不一致");
  expect(networkFile !== undefined && Buffer.from(networkFile.body, "utf8").equals(networkDisk), "导热网络导出字节与夹具文件不一致");
  expect(exportFile({ kind: "conductance-network" }, { ...loaded, networkText: undefined }) === undefined, "导热网络缺失时仍导出了内容");
  expect(exportControlText({ kind: "conductance-network" }) === "导出导热网络" && exportControlName({ kind: "conductance-network" }).includes("compare-conductance-network"), "导热网络导出控件没有写明原文");
  expect(currentNavHref({ kind: "conductance-network" }) === "#conductance-network", "导热网络的当前项链接不对");
  const islDisk = readFileSync(join(fixtures, ISL_EXPORT_FILE));
  const islBody = islDisk.toString("utf8");
  expect(exportViewFromHash("#isl").kind === "isl", "星间视线锚点被当成了主对照");
  expect(exportViewFromHash("#compare").kind === "compare" && exportViewFromHash("#launch").kind === "launch", "已有导出锚点被改成了星间视线");
  const islFile = exportFile({ kind: "isl" }, { ...loaded, islText: islBody });
  expect(islFile?.filename === ISL_EXPORT_FILE && islFile.body === islBody, "星间视线导出与 isl.txt 不一致");
  expect(islFile !== undefined && Buffer.from(islFile.body, "utf8").equals(islDisk), "星间视线导出字节与夹具文件不一致");
  expect(exportFile({ kind: "isl" }, { ...loaded, islText: undefined }) === undefined, "星间视线缺失时仍导出了内容");
  expect(exportControlText({ kind: "isl" }) === "导出星间视线" && exportControlName({ kind: "isl" }).includes("isl"), "星间视线导出控件没有写明原文");
  expect(currentNavHref({ kind: "isl" }) === "#isl", "星间视线的当前项链接不对");
  const validationDisk = readFileSync(join(fixtures, VALIDATION_EXPORT_FILE));
  const validationBody = validationDisk.toString("utf8");
  expect(exportViewFromHash("#validation").kind === "validation", "验证清单锚点被当成了主对照");
  expect(exportViewFromHash("#provenance").kind === "compare" && exportViewFromHash("#evidence").kind === "compare", "来源或证据被改成了验证清单导出");
  const validationFile = exportFile({ kind: "validation" }, { ...loaded, validationText: validationBody });
  expect(validationFile?.filename === VALIDATION_EXPORT_FILE && validationFile.body === validationBody, "验证清单导出与 validation-record.txt 不一致");
  expect(validationFile !== undefined && Buffer.from(validationFile.body, "utf8").equals(validationDisk), "验证清单导出字节与夹具文件不一致");
  expect(exportFile({ kind: "validation" }, { ...loaded, validationText: undefined }) === undefined, "验证清单缺失时仍导出了内容");
  expect(exportControlText({ kind: "validation" }) === "导出验证清单" && exportControlName({ kind: "validation" }).includes("validation-record"), "验证清单导出控件没有写明原文");
  expect(currentNavHref({ kind: "validation" }) === "#validation", "验证清单的当前项链接不对");
  expect(currentNavHref({ kind: "compare" }) === "#compare" && currentNavHref({ kind: "access" }) === "#access" && currentNavHref({ kind: "reference-eclipse" }) === "#reference-eclipse", "主对照、成像过境或地影参考的当前项链接不对");
  expect(exportControlName({ kind: "compare" }).includes("命令行原文") && exportControlName({ kind: "access" }).includes("JSON") && exportControlName({ kind: "reference-eclipse" }).includes("地影参考"), "导出控件的可访问名称没有写明夹具种类");

  const renderSource = `${readFileSync(join(workbench, "src/render.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-placeholders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-disclosure.ts"), "utf8")}\n${detailSourceJoined}\n${secondarySourceJoined}\n${readFileSync(join(workbench, "src/render-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-scan.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-input-diff.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-lead.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-logic.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-pair.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-table.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep-grid.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-header.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-nodes.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-tree.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-provenance.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-texts.ts"), "utf8")}`;
  const secondarySource = secondarySourceJoined;
  const auditSource = `${readFileSync(join(workbench, "src/render-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8")}`;
  const accessSource = readFileSync(join(workbench, "src/render-access.ts"), "utf8");
  const mainSource = `${readFileSync(join(workbench, "src/main.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-exports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-three-viewports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-view-state.ts"), "utf8")}`;
  const downloadSource = readFileSync(join(workbench, "src/download.ts"), "utf8");
  const cssSource = readFileSync(join(workbench, "src/styles.css"), "utf8");
  const loadSource = readFileSync(join(workbench, "src/load-fixture.ts"), "utf8");
  expect(renderSource.includes('id: "export-current"') && renderSource.includes("aria-current") && renderSource.includes("未验证"), "工作台没有导出按钮，或撤下了未验证标记");
  expect(!renderSource.includes("response.json") && !downloadSource.includes("JSON.parse") && downloadSource.includes("new Blob([body]"), "下载路径重写了夹具正文");
  expect(!downloadSource.includes("sat ") && !renderSource.includes("go run ./cmd/sat"), "导出路径调用了 sat");
  expect(loadSource.includes("fixtures/imaging-access.json") && loadSource.includes("response.text()") && !loadSource.includes("response.json("), "成像过境没有保留已加载的 JSON 原文");
  expect(loadSource.includes("ok: false"), "过境读失败时没有单独记下错误");
  expect(auditSource.includes('role: "tablist"') && auditSource.includes("aria-selected") && auditSource.includes("ArrowRight") && auditSource.includes("ArrowLeft") && auditSource.includes("ArrowDown") && auditSource.includes("Home") && auditSource.includes("End"), "单因素或工况不能只用键盘切换");
  expect(auditSource.includes('"aria-label": group.label') && auditSource.includes('"aria-label": "命名工况"'), "单因素组或工况没有可访问名称");
  expect(accessSource.includes("aria-pressed") && accessSource.includes('"aria-label": "成像过境播放"'), "成像过境播放控件没有按下状态或名称");
  expect(accessSource.includes("默认全景") && accessSource.includes("贴近卫星") && accessSource.includes("重置视角") && accessSource.includes('"aria-label": "视口视角"'), "成像过境没有视口视角按钮");
  expect(accessSource.includes('"aria-live": "polite"') && accessSource.includes("ORBIT_VIEWPORT_HONESTY_NOTE") && accessSource.includes("重置成像过境默认视角"), "成像过境没有重置提示、诚实说明或重置按钮名称");
  expect(renderSource.includes("重置视角") && renderSource.includes('"aria-live": "polite"') && renderSource.includes("GEOMETRY_VIEWPORT_HONESTY_NOTE") && renderSource.includes("按 R 重置默认视角"), "方案几何没有重置视角、读屏提示或诚实说明");
  expect(accessSource.includes("writeSampleStatus") && accessSource.includes("样本 "), "成像过境没有当前样本读数");
  const accessExportSource = readFileSync(join(workbench, "src/ui/access-export.ts"), "utf8");
  const summaryExportBarSource = readFileSync(join(workbench, "src/ui/summary-export-bar.ts"), "utf8");
  const summaryExportBarReady = summaryExportBarSource.includes("复制摘要 Markdown") && summaryExportBarSource.includes("下载 Markdown") && summaryExportBarSource.includes("下载 CSV") && summaryExportBarSource.includes("downloadFixtureFile") && summaryExportBarSource.includes("bindCopyButton") && summaryExportBarSource.includes('role: "status"') && summaryExportBarSource.includes('"aria-live": "polite"') && summaryExportBarSource.includes("已复制摘要 Markdown") && summaryExportBarSource.includes("已下载");
  const summaryExportCssReady = cssSource.includes(".summary-export") && cssSource.includes(".summary-export-actions") && cssSource.includes(".summary-export-status") && cssSource.includes("@media print") && cssSource.includes("@media (max-width: 480px)");
  expect(summaryExportBarReady && !summaryExportBarSource.includes("three") && !mainSource.includes("summary-export-bar") && !mainSource.includes('from "./ui/summary-export-bar.ts"'), "共享只读摘要导出条缺失，或进入了主入口");
  const summaryExportFormatSource = readFileSync(join(workbench, "src/ui/summary-export-format.ts"), "utf8");
  expect(summaryExportFormatSource.includes("export function publishedText") && summaryExportFormatSource.includes("export function publishedMissingText") && summaryExportFormatSource.includes("export function markdownCell") && summaryExportFormatSource.includes("export function markdownMissingCell") && summaryExportFormatSource.includes("export function publishedMarking") && summaryExportFormatSource.includes("export function publishedStatus") && summaryExportFormatSource.includes("export function publishedSatReq") && summaryExportFormatSource.includes("export function publishedStageF") && summaryExportFormatSource.includes("export function asRecord") && summaryExportFormatSource.includes("export function asArray") && summaryExportFormatSource.includes("SUMMARY_EXPORT_MISSING") && summaryExportFormatSource.includes("缺失"), "共享摘要格式模块没有导出缺值、诚实回退或 Markdown 单元格助手");
  expect(!summaryExportFormatSource.includes("document") && !summaryExportFormatSource.includes("window") && !summaryExportFormatSource.includes("HTMLElement") && !summaryExportFormatSource.includes("three") && !summaryExportFormatSource.includes("gltf-view") && !summaryExportFormatSource.includes("parseFloat") && !summaryExportFormatSource.includes("Number(") && !summaryExportFormatSource.includes("Math."), "共享摘要格式模块碰到了 DOM、三维库或浮点再解析");
  expect(!mainSource.includes("summary-export-format"), "主入口静态拉入了共享摘要格式模块");
  const summaryExportFormatConsumers = [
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
  for (const file of summaryExportFormatConsumers) {
    const source = readFileSync(join(workbench, "src/ui", file), "utf8");
    expect(source.includes('from "./summary-export-format.ts"') && !source.includes("function asRecord") && !source.includes("function publishedText") && !source.includes("function markdownCell"), `${file} 没有改用共享摘要格式模块，或仍保留重复助手`);
  }
  expect(accessSource.includes("复制摘要 Markdown") && accessSource.includes("下载 Markdown") && accessSource.includes("下载 CSV") && accessSource.includes("formatAccessExportMarkdown") && accessSource.includes("formatAccessExportCsv") && accessSource.includes("downloadFixtureFile"), "成像过境没有只读摘要复制或 Markdown / CSV 下载");
  expect(accessSource.includes('"aria-label": "复制成像过境摘要 Markdown"') && accessSource.includes('"aria-label": "下载成像过境 Markdown 摘要"') && accessSource.includes('"aria-label": "下载成像过境 CSV 摘要"') && accessSource.includes('role: "status"'), "成像过境导出按钮没有可访问名称或状态反馈");
  expect(accessExportSource.includes("formatAccessExportMarkdown") && accessExportSource.includes("formatAccessExportCsv") && accessExportSource.includes("csvField") && accessExportSource.includes("SAT-REQ-007: not_satisfied") && accessExportSource.includes("不冒充 ECEF") && !accessExportSource.includes("document."), "过境摘要纯逻辑没有独立模块，或丢掉了诚实边界与轨道系说明");
  expect(summaryExportCssReady && accessSource.includes("summary-export") && accessSource.includes("summary-export-actions") && accessSource.includes("summary-export-status") && accessSource.includes("access-export"), "过境摘要导出没有换行样式或打印隐藏");
  const casesExportSource = readFileSync(join(workbench, "src/ui/cases-export.ts"), "utf8");
  expect(auditSource.includes("复制摘要 Markdown") && auditSource.includes("下载 Markdown") && auditSource.includes("下载 CSV") && auditSource.includes("formatCasesExportMarkdown") && auditSource.includes("formatCasesExportCsv") && auditSource.includes("downloadFixtureFile"), "命名工况没有只读摘要复制或 Markdown / CSV 下载");
  expect(auditSource.includes('"aria-label": "复制命名工况摘要 Markdown"') && auditSource.includes('"aria-label": "下载命名工况 Markdown 摘要"') && auditSource.includes('"aria-label": "下载命名工况 CSV 摘要"') && auditSource.includes('role: "status"'), "命名工况导出按钮没有可访问名称或状态反馈");
  const casesExportParseSource = readFileSync(join(workbench, "src/ui/cases-export-parse.ts"), "utf8");
  expect(casesExportParseSource.includes("export function caseSlots") && casesExportParseSource.includes("CaseExportSlot") && !casesExportParseSource.includes("document.") && !casesExportParseSource.includes("formatCasesExportMarkdown"), "工况解析模块没有独立承载 caseSlots，或碰到了 DOM 或 Markdown 格式化");
  expect(casesExportSource.includes("formatCasesExportMarkdown") && casesExportSource.includes("formatCasesExportCsv") && casesExportSource.includes("csvField") && casesExportSource.includes('from "./cases-export-parse.ts"') && !casesExportSource.includes("function caseSlots") && casesExportSource.includes("named_case") && casesExportSource.includes("SAT-REQ-007: not_satisfied") && casesExportSource.includes("这不是单因素结论") && !casesExportSource.includes("document."), "工况摘要纯逻辑没有独立模块，或仍内联了解析逻辑，或丢掉了 named_case 与诚实边界");
  expect(summaryExportCssReady && auditSource.includes("summary-export") && auditSource.includes("summary-export-actions") && auditSource.includes("summary-export-status") && auditSource.includes("cases-export"), "工况摘要导出没有换行样式或打印隐藏");
  const geometryExportSource = readFileSync(join(workbench, "src/ui/geometry-export.ts"), "utf8");
  const geometryExportBarSource = readFileSync(join(workbench, "src/ui/geometry-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && geometryExportBarSource.includes("mountSummaryExportBar") && geometryExportBarSource.includes("formatGeometryExportMarkdown") && geometryExportBarSource.includes("formatGeometryExportCsv") && geometryExportBarSource.includes("geometry-copy-markdown") && geometryExportBarSource.includes("beforeDownload"), "方案几何没有只读摘要复制或 Markdown / CSV 下载");
  expect(geometryExportBarSource.includes('copyAriaLabel: "复制方案几何摘要 Markdown"') && geometryExportBarSource.includes('downloadMarkdownAriaLabel: "下载方案几何 Markdown 摘要"') && geometryExportBarSource.includes('downloadCsvAriaLabel: "下载方案几何 CSV 摘要"') && geometryExportBarSource.includes('sectionClass: "geometry-export"'), "方案几何导出按钮没有可访问名称或状态反馈");
  const geometryExportParseSource = readFileSync(join(workbench, "src/ui/geometry-export-parse.ts"), "utf8");
  expect(geometryExportParseSource.includes("export function geometryExportSideIdentity") && geometryExportParseSource.includes("export function geometryExportPublishedValue") && !geometryExportParseSource.includes("document.") && !geometryExportParseSource.includes("formatGeometryExportMarkdown"), "几何解析模块没有独立承载侧身份或已发表值助手，或碰到了 DOM 或 Markdown 格式化");
  expect(geometryExportSource.includes("formatGeometryExportMarkdown") && geometryExportSource.includes("formatGeometryExportCsv") && geometryExportSource.includes("csvField") && geometryExportSource.includes('from "./geometry-export-parse.ts"') && !geometryExportSource.includes("function sideIdentity") && geometryExportSource.includes("parametric_scheme") && geometryExportSource.includes("SAT-REQ-007: not_satisfied") && geometryExportSource.includes("非 CAD/FreeCAD 详细结构件") && !geometryExportSource.includes("document."), "几何摘要纯逻辑没有独立模块，或仍内联了解析逻辑，或丢掉了诚实边界与预览说明");
  expect(summaryExportCssReady && geometryExportBarSource.includes('sectionClass: "geometry-export"'), "几何摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "geometry-export"') && renderSource.includes("geometryExportHost"), "方案几何没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/geometry-export-bar.ts")') && !mainSource.includes('from "./ui/geometry-export-bar.ts"') && !mainSource.includes('from "./ui/geometry-export.ts"'), "方案几何摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(!geometryExportBarSource.includes("three") && !geometryExportBarSource.includes("gltf-view") && !geometryExportSource.includes("three"), "几何摘要导出把三维库拉进了业务模块");
  const provenanceExportSource = readFileSync(join(workbench, "src/ui/provenance-export.ts"), "utf8");
  const provenanceExportBarSource = readFileSync(join(workbench, "src/ui/provenance-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && provenanceExportBarSource.includes("mountSummaryExportBar") && provenanceExportBarSource.includes("formatProvenanceExportMarkdown") && provenanceExportBarSource.includes("formatProvenanceExportCsv") && provenanceExportBarSource.includes("provenance-copy-markdown"), "来源账本没有只读摘要复制或 Markdown / CSV 下载");
  expect(provenanceExportBarSource.includes('copyAriaLabel: "复制来源账本摘要 Markdown"') && provenanceExportBarSource.includes('downloadMarkdownAriaLabel: "下载来源账本 Markdown 摘要"') && provenanceExportBarSource.includes('downloadCsvAriaLabel: "下载来源账本 CSV 摘要"') && provenanceExportBarSource.includes('sectionClass: "provenance-export"'), "来源账本导出按钮没有可访问名称或状态反馈");
  expect(provenanceExportSource.includes("formatProvenanceExportMarkdown") && provenanceExportSource.includes("formatProvenanceExportCsv") && provenanceExportSource.includes("csvField") && provenanceExportSource.includes("SAT-REQ-007: not_satisfied") && provenanceExportSource.includes("不构成科学验收或实测认证") && !provenanceExportSource.includes("document."), "来源摘要纯逻辑没有独立模块，或丢掉了诚实边界与离线夹具说明");
  expect(summaryExportCssReady && provenanceExportBarSource.includes('sectionClass: "provenance-export"'), "来源摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "provenance-export"') && renderSource.includes("provenanceExportHost") && renderSource.includes('id: "provenance"'), "来源账本没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/provenance-export-bar.ts")') && !mainSource.includes('from "./ui/provenance-export-bar.ts"') && !mainSource.includes('from "./ui/provenance-export.ts"'), "来源账本摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "basis"') && mainSource.includes("bindProvenanceExport"), "来源账本摘要没有在依据视图按需加载");
  expect(!provenanceExportBarSource.includes("three") && !provenanceExportBarSource.includes("gltf-view") && !provenanceExportSource.includes("three"), "来源摘要导出把三维库拉进了业务模块");
  const launchExportSource = readFileSync(join(workbench, "src/ui/launch-export.ts"), "utf8");
  const launchExportBarSource = readFileSync(join(workbench, "src/ui/launch-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && launchExportBarSource.includes("mountSummaryExportBar") && launchExportBarSource.includes("formatLaunchExportMarkdown") && launchExportBarSource.includes("formatLaunchExportCsv") && launchExportBarSource.includes("launch-copy-markdown"), "发射约束没有只读摘要复制或 Markdown / CSV 下载");
  expect(launchExportBarSource.includes('copyAriaLabel: "复制发射约束摘要 Markdown"') && launchExportBarSource.includes('downloadMarkdownAriaLabel: "下载发射约束 Markdown 摘要"') && launchExportBarSource.includes('downloadCsvAriaLabel: "下载发射约束 CSV 摘要"') && launchExportBarSource.includes('sectionClass: "launch-export"'), "发射约束导出按钮没有可访问名称或状态反馈");
  expect(launchExportSource.includes("formatLaunchExportMarkdown") && launchExportSource.includes("formatLaunchExportCsv") && launchExportSource.includes("csvField") && launchExportSource.includes("SAT-REQ-007: not_satisfied") && launchExportSource.includes("不进入能量账") && launchExportSource.includes("不是授权单因素") && launchExportSource.includes("不是火箭飞行") && launchExportSource.includes("不是运载选型") && !launchExportSource.includes("document."), "发射约束摘要纯逻辑没有独立模块，或丢掉了诚实边界与范围说明");
  expect(summaryExportCssReady && launchExportBarSource.includes('sectionClass: "launch-export"'), "发射约束摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "launch-export"') && renderSource.includes("launchExportHost") && renderSource.includes('id: "launch"'), "发射约束没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/launch-export-bar.ts")') && !mainSource.includes('from "./ui/launch-export-bar.ts"') && !mainSource.includes('from "./ui/launch-export.ts"'), "发射约束摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "launch"') && mainSource.includes("bindLaunchExport"), "发射约束摘要没有在发射约束视图按需加载");
  expect(!launchExportBarSource.includes("three") && !launchExportBarSource.includes("gltf-view") && !launchExportSource.includes("three"), "发射约束摘要导出把三维库拉进了业务模块");
  const coverageExportSource = readFileSync(join(workbench, "src/ui/coverage-export.ts"), "utf8");
  const coverageExportBarSource = readFileSync(join(workbench, "src/ui/coverage-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && coverageExportBarSource.includes("mountSummaryExportBar") && coverageExportBarSource.includes("formatCoverageExportMarkdown") && coverageExportBarSource.includes("formatCoverageExportCsv") && coverageExportBarSource.includes("coverage-copy-markdown"), "覆盖与重访没有只读摘要复制或 Markdown / CSV 下载");
  expect(coverageExportBarSource.includes('copyAriaLabel: "复制覆盖与重访摘要 Markdown"') && coverageExportBarSource.includes('downloadMarkdownAriaLabel: "下载覆盖与重访 Markdown 摘要"') && coverageExportBarSource.includes('downloadCsvAriaLabel: "下载覆盖与重访 CSV 摘要"') && coverageExportBarSource.includes('sectionClass: "coverage-export"'), "覆盖与重访导出按钮没有可访问名称或状态反馈");
  const coverageExportParseSource = readFileSync(join(workbench, "src/ui/coverage-export-parse.ts"), "utf8");
  expect(coverageExportParseSource.includes("export function publishedReport") && coverageExportParseSource.includes("parseCoverageReport") && coverageExportParseSource.includes("CoverageExportReport") && !coverageExportParseSource.includes("document.") && !coverageExportParseSource.includes("formatCoverageExportMarkdown"), "覆盖与重访解析模块没有独立承载 parseCoverageReport，或碰到了 DOM 或 Markdown 格式化");
  expect(coverageExportSource.includes("formatCoverageExportMarkdown") && coverageExportSource.includes("formatCoverageExportCsv") && coverageExportSource.includes("csvField") && coverageExportSource.includes('from "./coverage-export-parse.ts"') && !coverageExportSource.includes("parseCoverageReport") && coverageExportSource.includes("SAT-REQ-007: not_satisfied") && coverageExportSource.includes("不进入能量账") && coverageExportSource.includes("不是授权因素") && coverageExportSource.includes("不是星座运行台") && coverageExportSource.includes("不是星历预报") && coverageExportSource.includes("不是星间链路") && !coverageExportSource.includes("document."), "覆盖与重访摘要纯逻辑没有独立模块，或仍内联了解析逻辑，或丢掉了诚实边界与范围说明");
  expect(summaryExportCssReady && coverageExportBarSource.includes('sectionClass: "coverage-export"'), "覆盖与重访摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "coverage-export"') && renderSource.includes("coverageExportHost") && renderSource.includes('id: "coverage"'), "覆盖与重访没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/coverage-export-bar.ts")') && !mainSource.includes('from "./ui/coverage-export-bar.ts"') && !mainSource.includes('from "./ui/coverage-export.ts"'), "覆盖与重访摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "coverage"') && mainSource.includes("bindCoverageExport"), "覆盖与重访摘要没有在覆盖视图按需加载");
  expect(!coverageExportBarSource.includes("three") && !coverageExportBarSource.includes("gltf-view") && !coverageExportSource.includes("three"), "覆盖与重访摘要导出把三维库拉进了业务模块");
  expect(!coverageExportSource.includes("period_s") && !coverageExportSource.includes("parseFloat") && !coverageExportSource.includes("Number("), "覆盖与重访摘要从轨道周期推算了重访，或把原文再解析成了浮点数");
  const islExportParseSource = readFileSync(join(workbench, "src/ui/isl-export-parse.ts"), "utf8");
  const islExportSource = readFileSync(join(workbench, "src/ui/isl-export.ts"), "utf8");
  const islExportBarSource = readFileSync(join(workbench, "src/ui/isl-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && islExportBarSource.includes("mountSummaryExportBar") && islExportBarSource.includes("formatISLExportMarkdown") && islExportBarSource.includes("formatISLExportCsv") && islExportBarSource.includes("isl-copy-markdown"), "星间视线没有只读摘要复制或 Markdown / CSV 下载");
  expect(islExportBarSource.includes('copyAriaLabel: "复制星间视线摘要 Markdown"') && islExportBarSource.includes('downloadMarkdownAriaLabel: "下载星间视线 Markdown 摘要"') && islExportBarSource.includes('downloadCsvAriaLabel: "下载星间视线 CSV 摘要"') && islExportBarSource.includes('sectionClass: "isl-export"'), "星间视线导出按钮没有可访问名称或状态反馈");
  expect(islExportParseSource.includes("export function publishedReport") && islExportParseSource.includes("parseISLReport") && islExportParseSource.includes("ISLExportReport") && !islExportParseSource.includes("document.") && !islExportParseSource.includes("parseFloat") && !islExportParseSource.includes("Number(") && !islExportParseSource.includes("Math."), "星间视线解析模块没有独立承载 parseISLReport，或碰到了 DOM 或浮点再解析");
  expect(islExportSource.includes("formatISLExportMarkdown") && islExportSource.includes("formatISLExportCsv") && islExportSource.includes("csvField") && islExportSource.includes('from "./isl-export-parse.ts"') && !islExportSource.includes("parseISLReport") && islExportSource.includes("SAT-REQ-007: not_satisfied") && islExportSource.includes("视线不进入能量账") && islExportSource.includes("不是授权因素") && islExportSource.includes("不是星座运行台") && islExportSource.includes("不是路由或调度") && islExportSource.includes("浏览器不求解距离或地球遮挡") && !islExportSource.includes("document."), "星间视线格式化模块丢掉了诚实边界与范围说明，或仍内联了解析逻辑");
  expect(summaryExportCssReady && islExportBarSource.includes('sectionClass: "isl-export"'), "星间视线摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "isl-export"') && renderSource.includes("islExportHost") && renderSource.includes('id: "isl"'), "星间视线没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/isl-export-bar.ts")') && !mainSource.includes('from "./ui/isl-export-bar.ts"') && !mainSource.includes('from "./ui/isl-export.ts"') && !mainSource.includes('from "./ui/isl-export-parse.ts"'), "星间视线摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "isl"') && mainSource.includes("bindISLExport"), "星间视线摘要没有在星间视线视图按需加载");
  expect(!islExportBarSource.includes("three") && !islExportBarSource.includes("gltf-view") && !islExportSource.includes("three"), "星间视线摘要导出把三维库拉进了业务模块");
  expect(!islExportSource.includes("parseFloat") && !islExportSource.includes("Number(") && !islExportSource.includes("Math.") && !islExportParseSource.includes("parseFloat") && !islExportParseSource.includes("Number(") && !islExportParseSource.includes("Math."), "星间视线摘要把原文再解析成了浮点数");
  const referenceEclipseExportSource = readFileSync(join(workbench, "src/ui/reference-eclipse-export.ts"), "utf8");
  const referenceEclipseExportBarSource = readFileSync(join(workbench, "src/ui/reference-eclipse-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && referenceEclipseExportBarSource.includes("mountSummaryExportBar") && referenceEclipseExportBarSource.includes("formatReferenceEclipseExportMarkdown") && referenceEclipseExportBarSource.includes("formatReferenceEclipseExportCsv") && referenceEclipseExportBarSource.includes("reference-eclipse-copy-markdown"), "地影参考没有只读摘要复制或 Markdown / CSV 下载");
  expect(referenceEclipseExportBarSource.includes('copyAriaLabel: "复制地影参考摘要 Markdown"') && referenceEclipseExportBarSource.includes('downloadMarkdownAriaLabel: "下载地影参考 Markdown 摘要"') && referenceEclipseExportBarSource.includes('downloadCsvAriaLabel: "下载地影参考 CSV 摘要"') && referenceEclipseExportBarSource.includes('sectionClass: "reference-eclipse-export"'), "地影参考导出按钮没有可访问名称或状态反馈");
  expect(referenceEclipseExportSource.includes("formatReferenceEclipseExportMarkdown") && referenceEclipseExportSource.includes("formatReferenceEclipseExportCsv") && referenceEclipseExportSource.includes("csvField") && referenceEclipseExportSource.includes("SAT-REQ-007: not_satisfied") && referenceEclipseExportSource.includes("权威地影时长仍是已发表的圆柱本影") && referenceEclipseExportSource.includes("不写回光照、地影或能量账") && referenceEclipseExportSource.includes("这不是阶段 F") && referenceEclipseExportSource.includes("也不是飞行预测") && referenceEclipseExportSource.includes("浏览器不重算") && !referenceEclipseExportSource.includes("document."), "地影参考摘要纯逻辑没有独立模块，或丢掉了诚实边界与范围说明");
  expect(summaryExportCssReady && referenceEclipseExportBarSource.includes('sectionClass: "reference-eclipse-export"'), "地影参考摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "reference-eclipse-export"') && renderSource.includes("referenceEclipseExportHost") && renderSource.includes('id: "reference-eclipse"'), "地影参考没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/reference-eclipse-export-bar.ts")') && !mainSource.includes('from "./ui/reference-eclipse-export-bar.ts"') && !mainSource.includes('from "./ui/reference-eclipse-export.ts"'), "地影参考摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "records"') && mainSource.includes("bindReferenceEclipseExport"), "地影参考摘要没有在账本与记录视图按需加载");
  expect(!referenceEclipseExportBarSource.includes("three") && !referenceEclipseExportBarSource.includes("gltf-view") && !referenceEclipseExportSource.includes("three"), "地影参考摘要导出把三维库拉进了业务模块");
  expect(!referenceEclipseExportSource.includes("parseFloat") && !referenceEclipseExportSource.includes("Number(") && !referenceEclipseExportSource.includes("Math."), "地影参考摘要把原文再解析成了浮点数");
  const validationExportParseSource = readFileSync(join(workbench, "src/ui/validation-export-parse.ts"), "utf8");
  const validationExportSource = readFileSync(join(workbench, "src/ui/validation-export.ts"), "utf8");
  const validationExportBarSource = readFileSync(join(workbench, "src/ui/validation-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && validationExportBarSource.includes("mountSummaryExportBar") && validationExportBarSource.includes("formatValidationExportMarkdown") && validationExportBarSource.includes("formatValidationExportCsv") && validationExportBarSource.includes("validation-copy-markdown"), "验证清单没有只读摘要复制或 Markdown / CSV 下载");
  expect(validationExportBarSource.includes('copyAriaLabel: "复制验证清单摘要 Markdown"') && validationExportBarSource.includes('downloadMarkdownAriaLabel: "下载验证清单 Markdown 摘要"') && validationExportBarSource.includes('downloadCsvAriaLabel: "下载验证清单 CSV 摘要"') && validationExportBarSource.includes('sectionClass: "validation-export"'), "验证清单导出按钮没有可访问名称或状态反馈");
  expect(validationExportParseSource.includes("export function publishedRecord") && validationExportParseSource.includes("parseValidationRecord") && validationExportParseSource.includes("ValidationExportRecord") && !validationExportParseSource.includes("document.") && !validationExportParseSource.includes("parseFloat") && !validationExportParseSource.includes("Number(") && !validationExportParseSource.includes("Math."), "验证清单解析模块没有独立承载 parseValidationRecord，或碰到了 DOM 或浮点再解析");
  expect(validationExportSource.includes("formatValidationExportMarkdown") && validationExportSource.includes("formatValidationExportCsv") && validationExportSource.includes("csvField") && validationExportSource.includes('from "./validation-export-parse.ts"') && !validationExportSource.includes("parseValidationRecord") && validationExportSource.includes("SAT-REQ-007: not_satisfied") && validationExportSource.includes("这份台账不是科学验收") && validationExportSource.includes("浏览器不计算误差、残差或验证") && validationExportSource.includes("不声称 SAT-REQ-007 或 Stage F 通过") && !validationExportSource.includes("document."), "验证清单格式化模块丢掉了诚实边界与范围说明，或仍内联了解析逻辑");
  expect(summaryExportCssReady && validationExportBarSource.includes('sectionClass: "validation-export"'), "验证清单摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "validation-export"') && renderSource.includes("validationExportHost") && renderSource.includes('id: "validation"'), "验证清单没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/validation-export-bar.ts")') && !mainSource.includes('from "./ui/validation-export-bar.ts"') && !mainSource.includes('from "./ui/validation-export.ts"') && !mainSource.includes('from "./ui/validation-export-parse.ts"'), "验证清单摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "validation"') && mainSource.includes("bindValidationExport"), "验证清单摘要没有在验证清单视图按需加载");
  expect(!validationExportBarSource.includes("three") && !validationExportBarSource.includes("gltf-view") && !validationExportSource.includes("three"), "验证清单摘要导出把三维库拉进了业务模块");
  expect(!validationExportSource.includes("parseFloat") && !validationExportSource.includes("Number(") && !validationExportSource.includes("Math.") && !validationExportParseSource.includes("parseFloat") && !validationExportParseSource.includes("Number(") && !validationExportParseSource.includes("Math."), "验证清单摘要把原文再解析成了浮点数");
  const conductanceNetworkExportParseSource = readFileSync(join(workbench, "src/ui/conductance-network-export-parse.ts"), "utf8");
  const conductanceNetworkExportSource = readFileSync(join(workbench, "src/ui/conductance-network-export.ts"), "utf8");
  const conductanceNetworkExportBarSource = readFileSync(join(workbench, "src/ui/conductance-network-export-bar.ts"), "utf8");
  expect(summaryExportBarReady && conductanceNetworkExportBarSource.includes("mountSummaryExportBar") && conductanceNetworkExportBarSource.includes("formatConductanceNetworkExportMarkdown") && conductanceNetworkExportBarSource.includes("formatConductanceNetworkExportCsv") && conductanceNetworkExportBarSource.includes("conductance-network-copy-markdown"), "导热网络没有只读摘要复制或 Markdown / CSV 下载");
  expect(conductanceNetworkExportBarSource.includes('copyAriaLabel: "复制导热网络摘要 Markdown"') && conductanceNetworkExportBarSource.includes('downloadMarkdownAriaLabel: "下载导热网络 Markdown 摘要"') && conductanceNetworkExportBarSource.includes('downloadCsvAriaLabel: "下载导热网络 CSV 摘要"') && conductanceNetworkExportBarSource.includes('sectionClass: "conductance-network-export"'), "导热网络导出按钮没有可访问名称或状态反馈");
  expect(conductanceNetworkExportParseSource.includes("export function publishedRecord") && conductanceNetworkExportParseSource.includes("parseCompare") && conductanceNetworkExportParseSource.includes("ConductanceNetworkExportRecord") && !conductanceNetworkExportParseSource.includes("document.") && !conductanceNetworkExportParseSource.includes("parseFloat") && !conductanceNetworkExportParseSource.includes("Number(") && !conductanceNetworkExportParseSource.includes("Math."), "导热网络解析模块没有独立承载 parseCompare，或碰到了 DOM 或浮点再解析");
  expect(conductanceNetworkExportSource.includes("formatConductanceNetworkExportMarkdown") && conductanceNetworkExportSource.includes("formatConductanceNetworkExportCsv") && conductanceNetworkExportSource.includes("csvField") && conductanceNetworkExportSource.includes('from "./conductance-network-export-parse.ts"') && !conductanceNetworkExportSource.includes("parseCompare") && conductanceNetworkExportSource.includes("SAT-REQ-007: not_satisfied") && conductanceNetworkExportSource.includes("这不是科学验收") && conductanceNetworkExportSource.includes("浏览器不解这个网络") && conductanceNetworkExportSource.includes("不是第三十一个授权因素") && conductanceNetworkExportSource.includes("不是一般 N 节点热网络") && conductanceNetworkExportSource.includes("不声称 SAT-REQ-007 或 Stage F 通过") && !conductanceNetworkExportSource.includes("document."), "导热网络格式化模块丢掉了诚实边界与范围说明，或仍内联了解析逻辑");
  expect(summaryExportCssReady && conductanceNetworkExportBarSource.includes('sectionClass: "conductance-network-export"'), "导热网络摘要导出没有换行样式或打印隐藏");
  expect(renderSource.includes('id: "conductance-network-export"') && renderSource.includes("conductanceNetworkExportHost") && renderSource.includes('id: "conductance-network"'), "导热网络没有导出操作栏挂载点");
  expect(mainSource.includes('import("./ui/conductance-network-export-bar.ts")') && !mainSource.includes('from "./ui/conductance-network-export-bar.ts"') && !mainSource.includes('from "./ui/conductance-network-export.ts"') && !mainSource.includes('from "./ui/conductance-network-export-parse.ts"'), "导热网络摘要没有按需动态加载，或主入口仍静态依赖导出模块");
  expect(mainSource.includes('tree === "conductance-network"') && mainSource.includes("bindConductanceNetworkExport"), "导热网络摘要没有在导热网络视图按需加载");
  expect(!conductanceNetworkExportBarSource.includes("three") && !conductanceNetworkExportBarSource.includes("gltf-view") && !conductanceNetworkExportSource.includes("three") && !conductanceNetworkExportParseSource.includes("three"), "导热网络摘要导出把三维库拉进了业务模块");
  expect(!conductanceNetworkExportSource.includes("parseFloat") && !conductanceNetworkExportSource.includes("Number(") && !conductanceNetworkExportSource.includes("Math.") && !conductanceNetworkExportParseSource.includes("parseFloat") && !conductanceNetworkExportParseSource.includes("Number(") && !conductanceNetworkExportParseSource.includes("Math."), "导热网络摘要把原文再解析成了浮点数");
  const lazyExportBindSource = readFileSync(join(workbench, "src/lazy-export-bind.ts"), "utf8");
  expect(mainSource.includes('from "./lazy-export-bind.ts"') && mainSource.includes("lazyImport") && mainSource.includes("mountTextExportIfCurrent") && mainSource.includes("createOnceLazyMount"), "主入口没有复用共享懒加载绑定");
  expect(lazyExportBindSource.includes("pending = undefined") && lazyExportBindSource.includes("不写出替代摘要") && !lazyExportBindSource.includes("export-bar") && !lazyExportBindSource.includes("import(") && !lazyExportBindSource.includes("summary-export-bar"), "共享懒加载绑定丢掉了失败重试或失败不写替代摘要，或把导出模块拉进了共享绑定");
  expect(mainSource.includes("treeViewNeedsGltf") && mainSource.includes("createOnceLazyMount"), "方案几何摘要没有在需要 glTF 的视图按需加载");
  const networkFailedSource = readWorkbenchSrc("render-secondary-network.ts");
  const networkFailedStart = networkFailedSource.indexOf("function networkFailed");
  const networkFailedBody = networkFailedStart === -1 ? "" : networkFailedSource.slice(networkFailedStart);
  expect(networkCardBody.includes('id: "conductance-network-export"') && !networkFailedBody.includes("conductance-network-export"), "导热网络解析失败仍挂了导出条，或成功卡片没有挂载点");
  const launchFailedSource = readWorkbenchSrc("render-secondary-launch.ts");
  const launchFailedStart = launchFailedSource.indexOf("function launchFailed");
  const launchFailedEnd = launchFailedSource.indexOf("function launchCard");
  const launchFailedBody = launchFailedStart === -1 || launchFailedEnd === -1 ? "" : launchFailedSource.slice(launchFailedStart, launchFailedEnd);
  const coverageFailedSource = readWorkbenchSrc("render-secondary-coverage.ts");
  const coverageFailedBody = coverageFailedSource.slice(coverageFailedSource.indexOf("function coverageFailed"), coverageFailedSource.indexOf("function coverageSummary"));
  const islFailedSource = readWorkbenchSrc("render-secondary-isl.ts");
  const islFailedStart = islFailedSource.indexOf("function islFailed");
  const islFailedEnd = islFailedSource.indexOf("function islSummary");
  const islFailedBody = islFailedStart === -1 || islFailedEnd === -1 ? "" : islFailedSource.slice(islFailedStart, islFailedEnd);
  const validationFailedSource = readWorkbenchSrc("render-secondary-validation.ts");
  const validationFailedBody = validationFailedSource.slice(validationFailedSource.indexOf("function validationFailed"), validationFailedSource.indexOf("function validationSummary"));
  const referenceFailedSource = readWorkbenchSrc("render-detail-chrome.ts");
  const referenceFailedStart = referenceFailedSource.indexOf("export function referenceFailed");
  const referenceFailedEnd = referenceFailedSource.indexOf("function modelRow");
  const referenceFailedBody = referenceFailedStart === -1 || referenceFailedEnd === -1 ? "" : referenceFailedSource.slice(referenceFailedStart, referenceFailedEnd);
  expect(renderSource.includes('id: "launch-export"') && !launchFailedBody.includes("launch-export"), "发射约束解析失败仍挂了导出条");
  expect(renderSource.includes('id: "coverage-export"') && !coverageFailedBody.includes("coverage-export"), "覆盖与重访解析失败仍挂了导出条");
  expect(renderSource.includes('id: "isl-export"') && !islFailedBody.includes("isl-export"), "星间视线解析失败仍挂了导出条");
  expect(renderSource.includes('id: "validation-export"') && !validationFailedBody.includes("validation-export"), "验证清单解析失败仍挂了导出条");
  expect(renderSource.includes('id: "reference-eclipse-export"') && !referenceFailedBody.includes("reference-eclipse-export"), "地影参考读取失败仍挂了导出条");
  const indexHtml = readFileSync(join(workbench, "index.html"), "utf8");
  const favicon = readFileSync(join(workbench, "public/favicon.svg"), "utf8");
  expect(indexHtml.includes('href="./favicon.svg"') && indexHtml.includes('type="image/svg+xml"'), "入口没有相对路径 SVG 图标");
  expect(!indexHtml.includes('href="/favicon') && !indexHtml.includes("href='/favicon"), "入口图标用了根路径");
  expect(favicon.includes("#1F3D5C") && favicon.includes("<svg"), "图标没有沿用锁定墨蓝");
  expect(cssSource.includes(":focus-visible") && cssSource.includes('aria-current="true"'), "焦点或当前项不可见");
  expect(cssSource.includes(".factor-filter-search:focus-visible") && cssSource.includes("--focus: #1F3D5C") && cssSource.includes("--focus: #8FA8C4"), "检索框焦点没有沿用锁定配色");
  expect(cssSource.includes(".tree-path button:focus-visible") && cssSource.includes(".tree-card:focus-visible") && cssSource.includes(".factor-filter-pill:focus-visible"), "路径、树卡或领域筛选没有 :focus-visible");
  expect(!loadSource.replaceAll("batch-compare.json", "").replaceAll("sweep-altitude.json", "").replaceAll("sweep-ltan.json", "").replaceAll("sweep-grid-altitude-ltan.json", "").includes("compare.json") && !mainSource.includes("compare.json"), "首屏仍读取 compare.json");
  expect(loadSource.includes("fixtures/compare.txt") && loadSource.includes("fixtures/scheme-a.json") && loadSource.includes("fixtures/scheme-b.json") && loadSource.includes("fixtures/imaging-access.json"), "首屏没有读取主对照、方案和成像过境原文");
  const renderCall = mainSource.indexOf("renderWorkbench(");
  const loadCall = mainSource.indexOf("loadFirstScreen(");
  const bindThree = mainSource.indexOf("bindThreeViewports(");
  const gltfImport = mainSource.indexOf('import("./gltf-view.ts")');
  const accessImport = mainSource.indexOf('import("./access-view.ts")');
  const referenceCall = mainSource.indexOf("loadReferenceEclipse(");
  expect(loadCall !== -1 && renderCall > loadCall, "绘制没有等首屏读取");
  expect(bindThree > renderCall && gltfImport !== -1 && accessImport !== -1, "三维没有在文字卡片绘制之后按需动态加载");
  expect(!mainSource.includes('from "./gltf-view.ts"') && !mainSource.includes('from "./access-view.ts"') && !mainSource.includes('from "three"'), "主入口仍静态依赖三维视口或 three");
  expect(mainSource.includes('import("./render-compare.ts")') && !mainSource.includes('from "./render-compare.ts"'), "方案对照没有按需动态加载，或主入口仍静态依赖对照渲染");
  const firstPaintRender = readFileSync(join(workbench, "src/render.ts"), "utf8");
  const firstPaintNodes = readFileSync(join(workbench, "src/render-nodes.ts"), "utf8");
  const branchRender = `${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}`;
  const dispatchRender = `${firstPaintRender}\n${branchRender}`;
  expect(firstPaintRender.includes('import("./render-branch.ts")') && firstPaintRender.includes("lazyImport") && !firstPaintRender.includes('import { createWorkbenchBranch } from "./render-branch.ts"') && (firstPaintRender.includes('import type { AccessMount } from "./render-access.ts"') || firstPaintNodes.includes('import type { AccessMount } from "./render-access.ts"')) && !firstPaintRender.includes("renderAccessSection") && !firstPaintRender.includes("renderAccessError") && firstPaintRender.includes("ensureAccessViews") && firstPaintRender.includes("ensureBranch"), "非首屏装配或成像过境没有按需动态加载，或首屏渲染仍静态依赖 #access");
  expect(branchRender.includes('import("./render-access.ts")') && branchRender.includes("lazyImport") && !branchRender.includes('from "./render-access.ts"') && branchRender.includes("ACCESS_VIEWS_FAILED_TEXT"), "成像过境没有在非首屏装配里按需动态加载，或加载失败没有诚实降级");
  expect(dispatchRender.includes('import("./render-secondary.ts")') && !dispatchRender.includes('from "./render-secondary.ts"') && !firstPaintRender.includes('from "./parse-launch.ts"') && !firstPaintRender.includes('from "./parse-coverage.ts"') && !firstPaintRender.includes('from "./parse-isl.ts"') && !firstPaintRender.includes('from "./parse-validation.ts"'), "次级审计视图没有按需动态加载，或首屏渲染仍静态依赖发射、覆盖、星间视线或验证解析器");
  expect(dispatchRender.includes('import("./render-audit-views.ts")') && dispatchRender.includes("lazyImport") && !firstPaintRender.includes('from "./render-audit-views.ts"') && !branchRender.includes('from "./render-audit-views.ts"') && !firstPaintRender.includes("caseSection,") && !firstPaintRender.includes("factorSection,"), "工况与只改一项没有用字符串字面量按需动态加载，或首屏渲染仍静态依赖审计视图");
  expect(!mainSource.includes('from "./render-audit-views.ts"') && !mainSource.includes("caseSection") && !mainSource.includes("factorSection"), "主入口仍静态依赖工况或只改一项渲染");
  expect(dispatchRender.includes('import("./render-audit.ts")') && dispatchRender.includes("lazyImport") && !firstPaintRender.includes('from "./render-audit.ts"') && !branchRender.includes('from "./render-audit.ts"') && firstPaintRender.includes("ensureAuditRecords") && dispatchRender.includes("AUDIT_RECORDS_FAILED_TEXT"), "账本审计没有用字符串字面量按需动态加载，或首屏渲染仍静态依赖账本表辅助");
  expect(dispatchRender.includes('import("./render-detail-views.ts")') && dispatchRender.includes("lazyImport") && !firstPaintRender.includes('from "./render-detail-views.ts"') && !branchRender.includes('from "./render-detail-views.ts"') && !firstPaintRender.includes('from "./provenance.ts"') && !firstPaintRender.includes('from "./evidence.ts"') && firstPaintRender.includes("ensureDetailViews") && dispatchRender.includes("DETAIL_VIEWS_FAILED_TEXT"), "非首屏视图没有用字符串字面量按需动态加载，或首屏渲染仍静态依赖来源、证据或几何渲染");
  expect(!mainSource.includes('from "./render-audit.ts"') && mainSource.includes('import("./render-audit.ts")') && mainSource.includes("ensureAuditRecords") && mainSource.includes('tree === "records"'), "主入口仍静态依赖账本审计，或没有在账本与记录层按需加载");
  expect(accessSource.includes('import("./ui/access-export.ts")') && accessSource.includes("lazyImport") && !accessSource.includes('from "./ui/access-export.ts"') && accessSource.includes("过境摘要没有载入"), "过境摘要没有按需动态加载，或加载失败没有可读中文提示");
  expect(readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8").includes('export { caseSection } from "./render-cases-view.ts"') && readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8").includes('export { factorSection } from "./render-factors-view.ts"') && readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8").includes("export function caseSection") && readFileSync(join(workbench, "src/render-factors-view.ts"), "utf8").includes("export function factorSection") && !readFileSync(join(workbench, "src/render-audit.ts"), "utf8").includes("export function caseSection") && !readFileSync(join(workbench, "src/render-audit.ts"), "utf8").includes("export function factorSection") && !firstPaintRender.includes('from "./render-cases-view.ts"') && !firstPaintRender.includes('from "./render-factors-view.ts"') && !firstPaintRender.includes('from "./render-audit-shared.ts"') && !mainSource.includes('from "./render-cases-view.ts"') && !mainSource.includes('from "./render-factors-view.ts"') && !mainSource.includes('from "./render-audit-shared.ts"'), "工况与只改一项没有拆到独立懒块，或共享审计辅助仍夹带这两张视图");
  expect(dispatchRender.includes("AUDIT_VIEWS_LOADING_TEXT") && dispatchRender.includes("AUDIT_VIEWS_FAILED_TEXT") && firstPaintRender.includes("ensureAuditViews") && readFileSync(join(workbench, "src/render-shell.ts"), "utf8").includes("重试"), "工况与只改一项加载中或失败没有诚实状态与重试入口");
  expect(!mainSource.includes('from "./parse-launch.ts"') && !mainSource.includes('from "./parse-coverage.ts"') && !mainSource.includes('from "./parse-isl.ts"') && !mainSource.includes('from "./parse-validation.ts"') && !mainSource.includes('from "./render-secondary.ts"'), "主入口仍静态依赖次级审计解析器或渲染");
  expect(secondarySource.includes('from "./parse-launch.ts"') && secondarySource.includes('from "./parse-coverage.ts"') && secondarySource.includes('from "./parse-isl.ts"') && secondarySource.includes('from "./parse-validation.ts"'), "次级审计懒块没有接上对应解析器");
  expect(dispatchRender.includes("SECONDARY_AUDIT_LOADING_TEXT") && dispatchRender.includes("SECONDARY_AUDIT_FAILED_TEXT") && readFileSync(join(workbench, "src/render-shell.ts"), "utf8").includes("重试") && mainSource.includes("void loadLaunchInto(view)"), "次级审计加载中或失败没有诚实状态与重试入口");
  expect(mainSource.includes("hashNeedsCompareLead") && mainSource.includes("compareLeadGate") && mainSource.includes("createLoadGate"), "方案对照按需加载没有用路由或加载代次保护");
  expect(mainSource.indexOf("const compareLeadGate = createLoadGate()") !== -1 && mainSource.indexOf("const compareLeadGate = createLoadGate()") < mainSource.indexOf("openDeferred(view, window.location.hash)"), "方案对照加载代次没有在首次深链接打开前就绪");
  expect(mainSource.includes("createLoadGate") && mainSource.includes("subscribeTreeView") && mainSource.includes("treeViewNeedsGltf") && mainSource.includes("treeViewNeedsAccess"), "三维按需加载没有用树视图或加载代次保护");
  expect(referenceCall > renderCall, "地影参考在首次绘制之前读取");
  expect(!mainSource.includes("loadAccess("), "成像 JSON 仍留到打开锚点才读");
  expect(cssSource.includes("button.ghost") && cssSource.includes("background: var(--bg)") && !cssSource.includes("background: #10171c"), "浅色视口或 ghost 按钮没有修好");
  expect(cssSource.includes("150ms linear") && cssSource.includes("prefers-reduced-motion"), "没有 150 ms 的可减弱颜色过渡");
  expect(renderSource.includes("lead-trades") && renderSource.includes('id: "compare"') && renderSource.includes("功率裕度") && renderSource.includes('text: "地影能量"') && renderSource.includes('text: "温度包络"'), "方案对照三张卡片不在");
  expect(renderSource.includes("复制 Markdown 简报") && renderSource.includes("下载 .md 文件") && renderSource.includes("formatCompareBrief") && renderSource.includes("已复制"), "方案对照没有 Markdown 简报复制或下载");
  expect(renderSource.includes("复制完整简报（Markdown）") && renderSource.includes("下载完整简报（.md）") && renderSource.includes("formatFullEngineeringBriefMarkdown") && renderSource.includes("FULL_BRIEF_FILENAME") && renderSource.includes("compare-copy-full-brief") && renderSource.includes("compare-download-full-brief"), "方案对照没有完整工程简报复制或下载");
  expect(renderSource.includes("复制多方案权衡表（Markdown）") && renderSource.includes("下载多方案 CSV") && renderSource.includes("formatBatchCompareMarkdown") && renderSource.includes("formatBatchCompareCsv") && renderSource.includes("BATCH_COMPARE_CSV_FILENAME"), "方案对照没有多方案权衡表复制或下载");
  expect(renderSource.includes("missing") && renderSource.includes("不排名") && renderSource.includes("batch-compare"), "多方案权衡表没有保持 missing 或中立说明");
  const batchCompareViewSource = readFileSync(join(workbench, "src/ui/batch-compare-view.ts"), "utf8");
  expect(batchCompareViewSource.includes("全部指标") && batchCompareViewSource.includes("核心指标") && renderSource.includes("batch-compare-column-view") && renderSource.includes("batchCompareColumnViewBar") && renderSource.includes('"aria-pressed"') && renderSource.includes("batch-compare-column-view-status") && renderSource.includes('"aria-live": "polite"'), "多方案权衡表没有列视图切换、按下状态或状态播报");
  expect(renderSource.includes("本列最小（中立数值极值，非优劣排名）") || (renderSource.includes("batchCompareExtremaTitle") && batchCompareViewSource.includes("本列最小（中立数值极值，非优劣排名）") && batchCompareViewSource.includes("本列最大（中立数值极值，非优劣排名）")), "多方案权衡表没有中立极值 title");
  expect(batchCompareViewSource.includes("batchCompareExtremaMarks") && batchCompareViewSource.includes("batchCompareColumnVisible") && batchCompareViewSource.includes("reconcileBatchCompareSortForColumnView") && !batchCompareViewSource.includes("document."), "列视图或极值纯逻辑没有独立模块");
  expect(cssSource.includes(".batch-compare-column-view") && cssSource.includes(".batch-compare-extrema") && cssSource.includes(".batch-compare-col-hidden") && cssSource.includes(".batch-compare-extrema-min") && cssSource.includes("@media print"), "列视图或中立极值没有样式、窄屏或打印规则");
  const compareLoadSource = readFileSync(join(workbench, "src/load-compare-fixture.ts"), "utf8");
  expect(compareLoadSource.includes("fixtures/batch-compare.json") && compareLoadSource.includes("loadBatchCompare"), "数据加载器没有读取预计算的多方案权衡夹具");
  expect(!loadSource.includes("fixtures/batch-compare.json") && !loadSource.includes("loadBatchCompare") && !loadSource.includes("parse-batch-compare") && !loadSource.includes("parse-sweep") && !loadSource.includes("parse-sweep-grid"), "首屏夹具读取仍拉入对照夹具或次级解析器");
  expect(mainSource.includes("loadBatchCompare") && mainSource.includes("fillBatchCompare"), "工作台没有在打开方案对照时读取多方案权衡夹具");
  const firstScreenLoader = loadSource.slice(loadSource.indexOf("export async function loadFirstScreen"), loadSource.indexOf("async function loadAccessText"));
  expect(!firstScreenLoader.includes("batch-compare.json"), "首屏读取了多方案权衡夹具");
  expect(auditSource.includes("factor-filter") && auditSource.includes("清空筛选") && auditSource.includes("factorHitCounter") && auditSource.includes("检索单因素"), "只改一项没有领域筛选、检索或命中计数");
  expect(auditSource.includes('event.key !== "Escape"') && auditSource.includes("factor-filter-search") && auditSource.includes("stopPropagation"), "因素检索框不能用 Escape 清空检索词");
  expect(auditSource.includes('event.key === "Enter"') && auditSource.includes("复制当前筛选摘要") && auditSource.includes("formatFactorFilterSummaryMarkdown") && auditSource.includes("replaceViewHash"), "因素检索不能用 Enter 聚焦首条命中，或没有筛选摘要复制与 hash 持久化");
  expect(auditSource.includes('"aria-live": "polite"') && auditSource.includes("已复制当前筛选摘要"), "因素筛选摘要复制状态没有对读屏可见");
  const factorsExportSource = readFileSync(join(workbench, "src/ui/factors-export.ts"), "utf8");
  expect(auditSource.includes("下载 Markdown") && auditSource.includes("下载 CSV") && auditSource.includes("formatFactorsExportMarkdown") && auditSource.includes("formatFactorsExportCsv") && auditSource.includes("downloadFixtureFile"), "只改一项没有当前筛选 Markdown 或 CSV 下载");
  expect(auditSource.includes('"aria-label": "下载当前筛选 Markdown 工程表"') && auditSource.includes('"aria-label": "下载当前筛选 CSV 工程表"') && auditSource.includes("已下载"), "因素工程表下载按钮没有可访问名称或下载反馈");
  expect(factorsExportSource.includes("formatFactorsExportMarkdown") && factorsExportSource.includes("formatFactorsExportCsv") && factorsExportSource.includes("csvField") && factorsExportSource.includes("SAT-REQ-007: not_satisfied") && !factorsExportSource.includes("document."), "因素工程表纯逻辑没有独立模块，或丢掉了诚实边界");
  expect(auditSource.includes('"aria-pressed"') && auditSource.includes("按领域筛选"), "领域筛选没有按下状态或名称");
  expect(renderSource.includes("复制 Markdown 简报") && renderSource.includes('role: "status"') && renderSource.includes('"aria-live": "polite"') && renderSource.includes('"aria-atomic": "true"'), "复制或导出状态没有对读屏可见");
  expect(renderSource.includes("复制多方案权衡表（Markdown）") && renderSource.includes("batch-compare-copy-markdown") && renderSource.includes('"aria-label": "下载多方案 CSV"'), "多方案权衡表导出按钮没有可访问名称");
  const viteSource = readFileSync(join(workbench, "vite.config.js"), "utf8");
  expect(viteSource.includes("three-vendor") && viteSource.includes("codeSplitting") && viteSource.includes("sourcemap: false"), "演示包没有把 three 拆成独立 chunk，或仍写出 sourcemap");
  expect(cssSource.includes(".factor-filter") && cssSource.includes(".compare-brief") && cssSource.includes("flex-wrap: wrap"), "简报按钮或因素筛选没有可换行样式");
  expect(cssSource.includes(".batch-compare-table") && cssSource.includes(".batch-compare-table .num { font-size: 13px; white-space: nowrap; }") && cssSource.includes("position: sticky") && cssSource.includes("--bg: #F4F5F7") && cssSource.includes("--accent: #1F3D5C") && cssSource.includes("--bg: #12141A") && cssSource.includes("--accent: #8FA8C4"), "多方案权衡表没有沿用锁定配色，或方案列不能固定、数值会折行");
  expect(renderSource.includes('h("span", {') && renderSource.includes('className: shown === "missing" ? "num mark-gap" : "num"'), "多方案权衡表没有把数值放进单元格内的 num 标记");
  expect(renderSource.includes("参数扫频预览（Go 预计算 · 方案 A）") && renderSource.includes("轨道高度 altitude_m") && renderSource.includes("升交点地方时 ltan_hours") && renderSource.includes("下载当前扫频 CSV") && renderSource.includes("formatSweepCsv") && renderSource.includes("sweepCsvFilename"), "方案对照没有参数扫频预览、参数切换或 CSV 下载");
  expect(renderSource.includes("missing") && renderSource.includes("不排名") && renderSource.includes("sweep-preview"), "扫频预览没有保持 missing 或中立说明");
  expect(renderSource.includes('"aria-pressed"') && renderSource.includes("sweep-param-altitude") && renderSource.includes("sweep-param-ltan") && renderSource.includes('"aria-label": "下载当前扫频 CSV"'), "扫频参数切换没有按下状态，或下载按钮没有可访问名称");
  expect(renderSource.includes('role: "status"') && renderSource.includes('"aria-live": "polite"') && renderSource.includes("sweep-download-csv"), "扫频 CSV 下载状态没有对读屏可见");
  expect(compareLoadSource.includes("fixtures/sweep-altitude.json") && compareLoadSource.includes("fixtures/sweep-ltan.json") && compareLoadSource.includes("loadSweepReports"), "数据加载器没有读取预计算的扫频夹具");
  expect(mainSource.includes("loadSweepReports") && mainSource.includes("fillSweep"), "工作台没有在打开方案对照时读取扫频夹具");
  expect(!firstScreenLoader.includes("sweep-altitude.json") && !firstScreenLoader.includes("sweep-ltan.json") && !firstScreenLoader.includes("sweep-grid-altitude-ltan.json"), "首屏读取了扫频夹具");
  expect(compareLoadSource.includes("fixtures/sweep-grid-altitude-ltan.json") && compareLoadSource.includes("loadSweepGrid"), "数据加载器没有读取预计算的二维网格夹具");
  expect(mainSource.includes("loadSweepGrid") && mainSource.includes("fillSweepGrid"), "工作台没有在打开方案对照时读取二维网格夹具");
  expect(renderSource.includes("二维权衡矩阵（Go 预计算 · 方案 A）") && renderSource.includes("复制 CSV") && renderSource.includes("下载 CSV") && renderSource.includes("formatSweepGridCsv") && renderSource.includes("SWEEP_GRID_CSV_FILENAME") && renderSource.includes("复制当前矩阵 Markdown") && renderSource.includes("formatSweepGridCopyMarkdown"), "方案对照没有二维权衡矩阵、指标切换、Markdown 或 CSV 复制下载");
  expect(renderSource.includes("sweep-grid-copy-csv") && renderSource.includes("sweep-grid-download-csv") && renderSource.includes("sweep-grid-copy-markdown") && renderSource.includes('"aria-label": "复制二维权衡矩阵 CSV"') && renderSource.includes('"aria-label": "下载二维权衡矩阵 CSV"') && renderSource.includes('"aria-label": "复制当前矩阵 Markdown"'), "二维权衡矩阵导出按钮没有可访问名称");
  expect(renderSource.includes("illumination_sunlit_fraction") && renderSource.includes("eclipse_duration_s") && renderSource.includes("power_margin_w") && renderSource.includes("body_temperature_envelope_low_k") && renderSource.includes("array_temperature_envelope_low_k"), "二维权衡矩阵没有列出要求的五项指标");
  expect(renderSource.includes("基础方案源 SHA-256") && renderSource.includes("SAT-REQ-007: not_satisfied") && renderSource.includes("Stage F: not_met"), "二维权衡矩阵没有写下源哈希或阶段边界");
  expect(cssSource.includes(".sweep-grid-table") && cssSource.includes(".sweep-grid-toggle button:focus-visible") && cssSource.includes(".sweep-grid-heat") && cssSource.includes("--sweep-grid-t") && cssSource.includes(".sweep-grid-detail") && cssSource.includes(".sweep-grid-cross-row") && cssSource.includes(".sweep-grid-cross-col") && cssSource.includes(".sweep-grid-cross-header") && cssSource.includes("@media print"), "二维权衡矩阵没有沿用锁定配色、焦点、色阶、十字引导或打印样式");
  expect(renderSource.includes("sweep-grid-detail") && renderSource.includes('"aria-live": "polite"') && renderSource.includes("最小") && renderSource.includes("最大") && renderSource.includes("ArrowLeft") && renderSource.includes("formatSweepGridSelectedCellDetail") && renderSource.includes("sweepGridCrosshairKind") && renderSource.includes("sweepGridHeaderCrosshair"), "二维权衡矩阵没有详情条、中立极值标注、十字引导或键盘选格");
  const sweepGridMarkdownSource = readFileSync(join(workbench, "src/ui/sweep-grid-markdown.ts"), "utf8");
  expect(sweepGridMarkdownSource.includes("formatSweepGridCopyMarkdown") && sweepGridMarkdownSource.includes("formatSweepGridSelectedCellDetail") && sweepGridMarkdownSource.includes("格子 − 基线") && sweepGridMarkdownSource.includes("缺失") && !sweepGridMarkdownSource.includes("document."), "二维网格 Markdown 纯逻辑没有独立模块，或缺失值没有保持缺失");
  expect(cssSource.includes(".sweep-preview-table") && cssSource.includes(".sweep-toggle button:focus-visible") && cssSource.includes("--bg: #F4F5F7") && cssSource.includes("--accent: #1F3D5C") && cssSource.includes("--bg: #12141A") && cssSource.includes("--accent: #8FA8C4"), "扫频预览没有沿用锁定配色或焦点样式");
  const sweepTrendSource = `${readFileSync(join(workbench, "src/ui/sweep-trend-chart.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/sweep-trend-chart-model.ts"), "utf8")}`;
  expect(renderSource.includes("renderSweepTrendCharts") && renderSource.includes("sweep-trend-host") && sweepTrendSource.includes("buildSweepTrendChartModel") && sweepTrendSource.includes("renderSweepTrendSvg"), "扫频预览没有接入纯 SVG 趋势图");
  expect(sweepTrendSource.includes("missing") && sweepTrendSource.includes("role=\"img\"") && sweepTrendSource.includes("aria-label") && !sweepTrendSource.includes("echarts") && !sweepTrendSource.includes("chart.js"), "趋势图没有保持 missing 断线、无障碍属性，或引入了图表库");
  expect(cssSource.includes(".sweep-trend-svg") && cssSource.includes("width: 100%") && cssSource.includes(".sweep-trend-series-dash") && cssSource.includes("@media print"), "趋势图没有自适应 SVG 宽度、虚线温度高值或打印样式");
  expect(renderSource.includes("复制当前扫频 Markdown") && renderSource.includes("sweep-copy-markdown") && renderSource.includes("formatSweepFocusMarkdown") && renderSource.includes("sweep-preview-detail") && renderSource.includes("formatSweepPointDetail") && renderSource.includes("moveSweepPointSelection") && renderSource.includes("ArrowLeft") && renderSource.includes("重置选中"), "扫频预览没有逐点聚焦、详情条或 Markdown 复制");
  expect(renderSource.includes('"aria-label": "复制当前扫频 Markdown"') && renderSource.includes("已复制当前扫频 Markdown") && renderSource.includes('"aria-live": "polite"'), "扫频 Markdown 复制状态没有对读屏可见");
  expect(cssSource.includes(".sweep-preview-detail") && cssSource.includes(".sweep-trend-guide") && cssSource.includes(".sweep-preview-row-selected") && cssSource.includes(".sweep-trend-dot-ring"), "扫频逐点聚焦没有沿用锁定配色、辅助线或行高亮");
  const sweepFocusSource = readFileSync(join(workbench, "src/ui/sweep-point-focus.ts"), "utf8");
  expect(sweepFocusSource.includes("formatSweepPointDetail") && sweepFocusSource.includes("moveSweepPointSelection") && sweepFocusSource.includes("formatSweepFocusMarkdown") && !sweepFocusSource.includes("document.") && sweepFocusSource.includes("缺失"), "扫频逐点聚焦纯逻辑没有独立模块，或详情没有把 missing 显示为缺失");
  const publishedSource = readFileSync(join(workbench, "src/compare-published.ts"), "utf8");
  expect(renderSource.includes("关键差值") && renderSource.includes("COMPARE_BRIEF_KEY_NAMES") && renderSource.includes("publishedScanDirection") && publishedSource.includes("illumination_sunlit_fraction") && publishedSource.includes("eclipse_duration_s") && publishedSource.includes("array_generation_w"), "方案对照没有列出已发表关键差值");
  const compareDeltaMarkdownSource = readFileSync(join(workbench, "src/ui/compare-delta-markdown.ts"), "utf8");
  const compareCopyFeedbackSource = readFileSync(join(workbench, "src/ui/compare-copy-feedback.ts"), "utf8");
  expect(renderSource.includes("复制差值摘要（Markdown）") && renderSource.includes("formatCompareDeltaMarkdown") && renderSource.includes("compare-copy-delta-markdown") && renderSource.includes("已复制差值摘要 Markdown"), "方案对照没有关键差值摘要复制按钮");
  expect(renderSource.includes("bindCompareCopyFeedback") && renderSource.includes('"aria-live": "polite"') && compareCopyFeedbackSource.includes("copyText") && compareCopyFeedbackSource.includes("scheduleCopyStatusReset") && !compareCopyFeedbackSource.includes("document."), "对照懒块没有收口复制反馈助手，或复制状态没有对读屏可见");
  expect(compareDeltaMarkdownSource.includes("formatCompareDeltaMarkdown") && compareDeltaMarkdownSource.includes("missing") && compareDeltaMarkdownSource.includes("不是科学验收") && compareDeltaMarkdownSource.includes("identityPrefix") && !compareDeltaMarkdownSource.includes("document."), "关键差值摘要纯逻辑没有独立模块，或缺失值没有保持 missing");
  expect(auditSource.includes('className: "card card-span-6", attrs: { id: "factors" }') && auditSource.includes('className: "card card-span-6", attrs: { id: "cases" }'), "只改一项或工况没有铺满对照层，窄列会挤破长标识符");
  expect(!auditSource.includes('className: "card card-span-4", attrs: { id: "factors" }') && !auditSource.includes('className: "card card-span-2", attrs: { id: "cases" }'), "只改一项或工况仍停在四列加两列的窄排布");
  expect(cssSource.includes(".case-factor-table { width: max-content; min-width: 100%; table-layout: auto; }") && cssSource.includes("white-space: nowrap") && !cssSource.includes(".case-factor-table th, .case-factor-table td { overflow-wrap: anywhere; }"), "工况因素表仍会把长标识符从中间折断");
  expect(cssSource.includes(".factor-panel p { overflow-wrap: break-word; }") && !cssSource.includes(".factor-panel p { overflow-wrap: anywhere; }"), "因素或工况说明仍用 anywhere 折断标识符");
  const accessViewSource = `${readFileSync(join(workbench, "src/access-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-math.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-scene.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-playback.ts"), "utf8")}`;
  const gltfViewSource = `${readFileSync(join(workbench, "src/gltf-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/gltf-view-scene.ts"), "utf8")}\n${readFileSync(join(workbench, "src/gltf-view-status.ts"), "utf8")}`;
  const loadGltfSource = readFileSync(join(workbench, "src/load-gltf.ts"), "utf8");
  const shortcutsSource = `${readFileSync(join(workbench, "src/ui/shortcut-help.ts"), "utf8")}\n${readFileSync(join(workbench, "src/ui/shortcut-keys.ts"), "utf8")}`;
  const compareFocusSource = readFileSync(join(workbench, "src/ui/compare-focus.ts"), "utf8");
  expect(accessViewSource.includes('from "./load-gltf.ts"') && gltfViewSource.includes('from "./load-gltf.ts"') && loadGltfSource.includes("export function loadGltf") && !accessViewSource.includes("function loadGltf") && !gltfViewSource.includes("function loadGltf"), "glTF 加载没有收成一份共享助手");
  const webglGuardSource = readFileSync(join(workbench, "src/webgl-guard.ts"), "utf8");
  const viewportLoadSource = readFileSync(join(workbench, "src/viewport-load.ts"), "utf8");
  expect(webglGuardSource.includes("webglcontextlost") && webglGuardSource.includes("preventDefault") && webglGuardSource.includes("webglcontextrestored") && webglGuardSource.includes("probeWebGL"), "WebGL 守卫没有探测上下文或没有处理丢失与恢复");
  expect(gltfViewSource.includes("probeWebGL") && accessViewSource.includes("probeWebGL") && gltfViewSource.includes("bindWebGLContext") && accessViewSource.includes("bindWebGLContext"), "三维视口没有统一探测 WebGL 或绑定上下文事件");
  expect(viewportLoadSource.includes("当前环境无法创建 WebGL 渲染上下文") && viewportLoadSource.includes("已保留文字、表格与 SVG 视图可供查阅") && viewportLoadSource.includes("正在加载三维视口"), "视口降级没有中文只读说明");
  expect(cssSource.includes(".viewport-fallback") && cssSource.includes("background: var(--bg)"), "视口降级没有沿用锁定底色");
  expect(loadGltfSource.includes("event.lengthComputable") && accessViewSource.includes("byteMeter") && gltfViewSource.includes("byteMeter"), "共享 glTF 加载丢掉了诚实字节进度");
  expect(shortcutsSource.includes("if (closing)") && shortcutsSource.includes("finishClose(closeToken)"), "快捷键表关闭过渡期间 Escape 仍会空操作");
  expect(shortcutsSource.includes("播放或暂停成像过境") && shortcutsSource.includes("按已发表样本前后各走一步") && shortcutsSource.includes("重置默认视角"), "快捷键表没有登记成像过境的播放、样本步进或视口重置");
  expect(accessViewSource.includes("shouldResetViewportOnKey") && gltfViewSource.includes("shouldResetViewportOnKey") && accessViewSource.includes("setViewportResetAvailable") && gltfViewSource.includes("setViewportResetAvailable"), "三维视口没有接上 R 重置或 WebGL 降级收起重置控件");
  expect(cssSource.includes(".viewport:focus-visible") && cssSource.includes(".viewport-reset:focus-visible") && cssSource.includes(".access-camera button:focus-visible"), "三维视口或重置按钮没有可见键盘焦点样式");
  expect(shortcutsSource.includes('aria-haspopup": "dialog"') && shortcutsSource.includes('aria-modal": "true"') && shortcutsSource.includes("restoreTriggerFocus"), "快捷键帮助没有对话框语义或关闭后归还焦点");
  expect(renderSource.includes("mountShortcutHelp") && renderSource.includes('import("./ui/shortcut-help.ts")') && renderSource.includes("createShortcutHelpTrigger") && renderSource.includes("shortcutTrigger") && renderSource.includes("batchCompareFocusHost"), "顶栏没有快捷键入口，或对照表没有维度聚焦");
  expect(compareFocusSource.includes("轨道与地影") && compareFocusSource.includes("能源与功率") && compareFocusSource.includes("热控包络") && compareFocusSource.includes("compareMetricVisible"), "对照维度聚焦纯函数或按钮文案不在");
  expect(cssSource.includes(".compare-focus") && cssSource.includes(".compare-metric-dimmed") && cssSource.includes(".shortcut-help-trigger"), "对照聚焦或快捷键入口没有样式");
  const metricCopySource = readFileSync(join(workbench, "src/ui/metric-copy.ts"), "utf8");
  const tableScrollSource = readFileSync(join(workbench, "src/ui/table-scroll.ts"), "utf8");
  expect(renderSource.includes("formatCompareMetricCopyFromParsed") && renderSource.includes("metricCopyButton") && renderSource.includes("已复制") && renderSource.includes('"aria-label": `复制${label}`'), "方案对照没有单条指标复制按钮");
  expect(renderSource.includes("metric-copy-status") && renderSource.includes('"aria-live": "polite"') && metricCopySource.includes("simulated / unverified"), "单条复制状态没有对读屏可见，或摘要没有诚实边界");
  expect(metricCopySource.includes("formatCompareMetricCopyLine") && metricCopySource.includes("missing") && !metricCopySource.includes("go run"), "单条复制格式化没有保持 missing，或调用了 sat");
  expect(renderSource.includes("tableScroll(") && auditSource.includes("tableScroll(") && tableScrollSource.includes('role: "region"') && tableScrollSource.includes('tabindex: "0"') && tableScrollSource.includes('"aria-label"'), "多列表格没有套上无障碍横向滚动容器");
  expect(tableScrollSource.includes("多方案权衡表") || renderSource.includes("多方案权衡表，可横向滚动"), "多方案权衡表滚动容器没有中文名称");
  expect(renderSource.includes("参数扫频表，可横向滚动") && auditSource.includes("工况因素表，可横向滚动") && renderSource.includes("证据表，可横向滚动"), "扫频、因素或证据表滚动容器没有中文名称");
  expect(cssSource.includes(".sheet-scroll thead th") && cssSource.includes("position: sticky") && cssSource.includes("top: 0") && cssSource.includes(".sheet-scroll:focus-visible") && cssSource.includes("isolation: isolate"), "表头没有在滚动容器内粘性固定，或滚动区域焦点环被挡住");
  expect(cssSource.includes(".compare-focus button[aria-pressed=\"true\"]"), "对照维度聚焦的选中按钮没有可见底色");
  expect(cssSource.includes("button.ghost[aria-pressed=\"true\"]"), "深色切换的按下态被 ghost 透明底盖住");
  expect(cssSource.includes("@media print") && cssSource.includes(".sheet-scroll thead th") && cssSource.includes("max-height: none !important"), "打印样式没有展开表格滚动容器");
  expect(cssSource.includes(".metric-copy") && cssSource.includes("--bg: #F4F5F7") && cssSource.includes("--accent: #1F3D5C") && cssSource.includes("--bg: #12141A") && cssSource.includes("--accent: #8FA8C4"), "单条复制按钮没有沿用锁定配色");
  expect(readFileSync(join(repo, "docs/CAPABILITIES.md"), "utf8").endsWith("\n"), "CAPABILITIES.md 末尾没有换行");
  const rootStart = renderSource.indexOf("const rootCards = [");
  const rootEnd = renderSource.indexOf("const views", rootStart);
  const rootBlock = rootStart === -1 || rootEnd === -1 ? "" : renderSource.slice(rootStart, rootEnd);
  const imagingAt = rootBlock.indexOf('"区域成像"');
  const compareAt = rootBlock.indexOf('"方案对照"');
  const basisAt = rootBlock.indexOf('"依据"');
  const geometryAt = rootBlock.indexOf('"方案几何"');
  expect(imagingAt !== -1 && compareAt > imagingAt && basisAt > compareAt && geometryAt > basisAt, "第一屏不是四张根卡，或区域成像没有排在前面");
  expect(treeViewFromHash("") === "root" && treeViewFromHash("#compare") === "compare", "#compare 没有把树展到方案对照");
  expect(treeViewFromHash("#factors?q=高度") === "compare" && treeViewFromHash("#compare?focus=thermal") === "compare", "带查询参数的 #factors 或 #compare 没有把树展到方案对照");
  expect(treeViewFromHash("#access") === "playback" && treeParent("playback") === "imaging", "#access 没有进到过境的五拍");
  expect(treeViewFromHash("#access-region") === "imaging" && treeViewFromHash("#access-pass") === "imaging" && treeViewFromHash("#access-bus") === "imaging", "区域、过境或这趟母线没有展到区域成像");
  expect(treeViewFromHash("#provenance") === "basis" && treeViewFromHash("#evidence") === "basis", "来源或证据没有展到依据");
  expect(treeViewFromHash("#validation") === "validation" && treeParent("validation") === "basis" && treeHash("validation") === "#validation", "#validation 没有进到依据下的验证清单");
  expect(treeCrumbs("validation").map((crumb) => crumb.label).join(" / ") === "工作台 / 依据 / 验证清单", "验证清单的路径不是依据下的验证清单");
  expect(
    renderSource.includes('"data-fold": "evidence"') &&
      renderSource.includes('"data-fold": "provenance"') &&
      renderSource.includes('id !== "evidence"') &&
      renderSource.includes('id !== "provenance"'),
    "#evidence 或 #provenance 没有自动展开对应折页",
  );
  expect(treeViewFromHash("#launch") === "launch" && treeParent("launch") === "compare" && treeHash("launch") === "#launch", "#launch 没有进到方案对照下的发射约束");
  expect(treeViewFromHash("#coverage") === "coverage" && treeParent("coverage") === "imaging" && treeHash("coverage") === "#coverage", "#coverage 没有进到区域成像下的覆盖与重访");
  expect(treeViewFromHash("#conductance-network") === "conductance-network" && treeParent("conductance-network") === "compare" && treeHash("conductance-network") === "#conductance-network", "#conductance-network 没有进到方案对照下的导热网络");
  expect(treeViewFromHash("#isl") === "isl" && treeParent("isl") === "compare" && treeHash("isl") === "#isl", "#isl 没有进到方案对照下的星间视线");
  expect(treeCrumbs("isl").map((crumb) => crumb.label).join(" / ") === "工作台 / 方案对照 / 星间视线", "星间视线的路径不是方案对照下的星间视线");
  expect(!rootBlock.includes("发射约束") && !rootBlock.includes("覆盖与重访") && !rootBlock.includes("导热网络") && !rootBlock.includes("星间视线") && !rootBlock.includes("验证清单"), "发射约束、覆盖、导热网络、星间视线或验证清单被放进了四张根卡");
  expect(renderSource.includes('event.key === "Escape"') && renderSource.includes('event.key === "Enter"') && renderSource.includes('event.key === " "'), "树不能用回车、空格或 Escape 操作");
  expect(cssSource.includes("--bg: #F4F5F7") && cssSource.includes("--accent: #1F3D5C") && cssSource.includes("--bg: #12141A") && cssSource.includes("--accent: #8FA8C4"), "浅色或深色令牌不在");
  expect(!/#1a73e8|#4285f4|#10171c|#86b8f4|#f4efe6|#0f6e62/i.test(cssSource), "样式仍用旧石墨、暖纸或谷歌品牌蓝");
  const design = readFileSync(join(repo, "DESIGN.md"), "utf8");
  expect(design.includes("#F4F5F7") && design.includes("#1F3D5C") && design.includes("#12141A") && design.includes("#8FA8C4") && design.includes("Noto Sans SC") && design.includes("8 px") && design.includes("36 px"), "DESIGN.md 没有写上新令牌、字体或尺寸");
  expect(cssSource.includes("Noto Sans SC") && cssSource.includes("IBM Plex Mono") && cssSource.includes("tabular-nums") && cssSource.includes("/fonts/noto-sans-sc-400.woff2") && cssSource.includes("/fonts/ibm-plex-mono-400.woff2"), "正文字体或等宽数字没有自托管");
  expect(!cssSource.includes("fonts.googleapis.com") && !cssSource.includes("fonts.gstatic.com"), "运行时还在请求外部字体");
  expect(cssSource.includes("min-height: 36px") && cssSource.includes(".segmented") && cssSource.includes("border-radius: 8px") && cssSource.includes("border-radius: 4px") && cssSource.includes("border-radius: 6px"), "按钮高度、分段控件或圆角不在");
  expect(cssSource.includes("150ms ease-out") && cssSource.includes("120ms ease-in") && cssSource.includes("translateY(8px)") && cssSource.includes("animation-duration: 0s"), "树的进入、离开或减弱动态效果不在");
  expect(cssSource.includes(".boot-progress") && cssSource.includes("transition-duration: 0s !important") && !cssSource.includes("transition-duration: 150ms !important"), "首屏进度不在，或减弱动态效果被本地覆盖");
  expect(loadSource.includes("FIRST_PAINT_STEPS") && loadSource.includes("onStep?.(done, FIRST_PAINT_STEPS)") && !loadSource.includes("setInterval"), "首屏进度不是按已完成份数回报");
  expect(cssSource.includes("button:active") && cssSource.includes('aria-disabled="true"') && cssSource.includes(".mark-gap") && cssSource.includes(".state-shell") && cssSource.includes(".reading-honesty"), "按下、不可用、缺失或加载状态没有写成同一套");
  expect(renderSource.includes('className: "tree-kicker"') && renderSource.includes('text: "打开"') && renderSource.includes("reading-row") && renderSource.includes("function validationReadingRow") && !renderSource.includes("inventory-table"), "树的打开提示不在，或验证清单仍是十列宽表");
  expect(renderSource.includes('"正在读取"') && renderSource.includes('"读取失败"') && renderSource.includes('"待读取"') && renderSource.includes("夹具还没载入，导出不会写出替代内容。"), "加载、失败或未载入导出没有写明状态");
  expect(renderSource.includes('text: "区域"') && renderSource.includes('text: "过境"') && renderSource.includes('text: "这趟母线"'), "第一行任务标题不在");
  expect(renderSource.includes('id: "access-region"') && renderSource.includes('id: "access-pass"') && renderSource.includes('id: "access-bus"'), "任务卡片锚点不在");
  expect(renderSource.includes("夹具没有地名") && renderSource.includes("不是实时预报") && renderSource.includes("not_orbit_average_ledger"), "任务卡片没有写明已发表访问和账本边界");
  const passStart = renderSource.indexOf("function passCard");
  const passEnd = renderSource.indexOf("function busCard");
  expect(passStart !== -1 && passEnd > passStart, "过境卡片不在");
  const passBody = renderSource.slice(passStart, passEnd);
  const foldAt = passBody.indexOf('text: "合同字段"');
  expect(foldAt !== -1, "过境没有合同字段详情");
  const passMain = passBody.slice(0, foldAt);
  expect(passMain.includes('scanFact("判定"') && passMain.includes('scanFact("几何可达"') && passMain.includes('scanFact("光照差"'), "过境主标签不是中文");
  expect(!passMain.includes('"verdict"') && !passMain.includes('"geometry_reachable"') && !passMain.includes('"lighting_poor"'), "过境主路径仍用英文合同字段当标签");
  const passFold = passBody.slice(foldAt);
  expect(passFold.includes('"verdict"') && passFold.includes('"geometry_reachable"') && passFold.includes('"lighting_poor"'), "合同键名没有留在详情里");
  expect(renderSource.includes('href: "#access"') && renderSource.includes('text: "五拍播放"'), "五拍播放不再打开成像过境");
  expect(renderSource.includes('text: "证据表"') && renderSource.includes('text: "已登记来源"'), "来源或证据长表没有折起");
  expect(renderSource.includes('id: "provenance"') && renderSource.includes('id: "evidence"'), "来源或证据锚点不在");
  const leadRuleStart = cssSource.indexOf(".lead-trades {");
  const leadRuleEnd = cssSource.indexOf("}", leadRuleStart);
  const leadRule = leadRuleStart === -1 || leadRuleEnd === -1 ? "" : cssSource.slice(leadRuleStart, leadRuleEnd);
  expect(leadRule.includes("align-items: start") && !leadRule.includes("stretch"), "方案对照仍被拉成等高空档");
  expect(leadRule.includes("grid-column: 1 / -1"), "区域成像三张卡片没有铺满树网格，窄列会把字竖着折");
  expect(accessSource.includes('id: "access"') && renderSource.includes('id: "compare"'), "#access 或 #compare 不在");
  expect(
    accessSource.includes("仅在「放大」拍显示示意地面格网") &&
      accessSource.includes("simulated") &&
      accessSource.includes("不是谷歌地球") &&
      accessSource.includes("不是地固坐标") &&
      accessSource.includes("没有历元") &&
      accessSource.includes("不标地名") &&
      accessSource.includes("不是温度"),
    "过境说明没有与视口一致，或丢掉了诚实说明",
  );
  expect(renderSource.includes('text: "只改一项"') && renderSource.includes('text: "来源"'), "中文名称没有改过来");
  expect(!renderSource.includes('text: "单因素夹具"') && !renderSource.includes('text: "追溯"') && !renderSource.includes('text: "地影焦耳"'), "旧区块标题还在");
}

function checkTradeInspect(compare: ParsedCompare, arrayBody: ParsedCompare, bodyRadiator: ParsedCompare): void {
  const margin = compare.ledger.find((row) => row.name === "power_margin_w");
  expect(margin !== undefined, "主对照账本没有功率裕度");
  if (margin === undefined) return;
  const ledgerFacts = visibleRowInspectFacts(compare, margin, true);
  expect(
    ledgerFacts.map((fact) => `${fact.label}=${fact.value}`).join(" | ") === "角色=系统合计 | 符号=只等于功率端口之和",
    "功率裕度账本悬停重复了已经写出的数字，或改写了角色和符号",
  );
  const leadFacts = readingInspectFacts({
    sideA: "方案 A",
    sideB: "方案 B",
    differenceLabel: "方案差值",
    schemeA: margin.schemeA,
    schemeB: margin.schemeB,
    difference: margin.difference,
    unit: margin.unit,
    shownA: displayCliNumber(margin.schemeA.raw, margin.schemeA.present),
    shownB: displayCliNumber(margin.schemeB.raw, margin.schemeB.present),
    shownDifference: displayCliNumber(margin.difference.raw, margin.difference.present),
    role: margin.role,
    sign: margin.sign,
    owner: margin.owner,
    ownerVisible: false,
  });
  expect(leadFacts.some((fact) => fact.label === "所有者" && fact.value === "ledger"), "功率裕度悬停没有写出已发表的所有者");
  expect(!leadFacts.some((fact) => fact.value.includes("13.728951")), "功率裕度悬停重复了格子里已经写出的数字");
  const altitude = compare.rows.find((row) => row.name === "orbit_altitude_m");
  const altitudeFacts = altitude === undefined ? [] : singleCellInspectFacts("轨道高度", altitude.schemeA, altitude.unit);
  expect(altitudeFacts.length === 1 && altitudeFacts[0]?.value === "500000.000000 m", "轨道高度悬停没有保留命令行原文");
  const marginValue = compare.rows.find((row) => row.name === "power_margin_w");
  expect(marginValue !== undefined && singleCellInspectFacts("功率裕度", marginValue.schemeA, marginValue.unit).length === 0, "已经等于命令行原文的格子仍造了浮层");
  const arrayLow = compare.ledger.find((row) => row.name === "array_temperature_envelope_low_k");
  expect(arrayLow !== undefined, "主对照没有帆板温度低值");
  if (arrayLow !== undefined) {
    const lowFacts = readingInspectFacts({
      sideA: "方案 A",
      sideB: "方案 B",
      differenceLabel: "方案差值",
      schemeA: arrayLow.schemeA,
      schemeB: arrayLow.schemeB,
      difference: arrayLow.difference,
      unit: arrayLow.unit,
      emitDifference: differenceText(unchangedNames(compare.unchangedQuantities), arrayLow.name, arrayLow.difference),
      role: arrayLow.role,
      sign: arrayLow.sign,
      owner: arrayLow.owner,
      ownerVisible: false,
    });
    expect(lowFacts.some((fact) => fact.label === "方案 B" && fact.value === "缺失"), "帆板温度低值悬停没有保持方案 B 缺失");
    expect(!lowFacts.some((fact) => fact.label.includes("方案 B") && /\d/.test(fact.value)), "帆板温度低值悬停给方案 B 填了数字");
    expect(lowFacts.some((fact) => fact.label === "方案 A" && fact.value === "305.188877 K"), "帆板温度低值悬停没有写出方案 A 的已发表数字");
    expect(lowFacts.some((fact) => fact.label === "所有者" && fact.value === "array_node"), "帆板温度低值悬停没有写出所有者");
  }
  const sweep = sweepInspectFacts(compare);
  const sweepText = sweep.map((fact) => `${fact.label} ${fact.value}`).join("\n");
  expect(sweep.some((fact) => fact.label === "功率裕度 · 方案 A" && fact.value === "13.728951 W"), "主对照悬停没有写出已发表功率裕度");
  expect(sweep.some((fact) => fact.label === "功率裕度 · 方案差值" && fact.value === "-32.954275 W"), "主对照悬停没有写出已发表功率裕度差值");
  expect(sweep.some((fact) => fact.label === "帆板节点温度包络低值 · 方案 B" && fact.value === "缺失"), "主对照悬停把帆板低值填上了");
  expect(!sweep.some((fact) => fact.label.includes("散热节点")), "主对照悬停造了没有发表的散热节点");
  expect(sweep.some((fact) => fact.label === "方案 A · eclipse_verdict" && fact.value === "可以携带地影 · carries"), "主对照悬停改写了 carries");
  expect(sweep.some((fact) => fact.label === "方案 B · eclipse_verdict" && fact.value === "不能携带，能量亏缺 · deficit"), "主对照悬停改写了 deficit");
  expect(!sweepText.includes("通过") && !sweepText.includes("失败") && !/passed|failed/i.test(sweepText), "悬停把地影结论写成了通过或失败");
  const coupled = sweepInspectFacts(arrayBody);
  expect(coupled.some((fact) => fact.label === "功率裕度 · 单因素差值" && fact.value === "不变"), "导热悬停把点名为不变的功率裕度写成了变化");
  expect(coupled.some((fact) => fact.label === "功率裕度 · 命令行原文 · 单因素差值" && fact.value === "0.000000 W"), "导热悬停没有保留功率裕度的命令行原文");
  const coupledMargin = arrayBody.ledger.find((row) => row.name === "power_margin_w");
  const coupledRow = coupledMargin === undefined ? [] : visibleRowInspectFacts(arrayBody, coupledMargin, true);
  expect(coupledRow.some((fact) => fact.label === "命令行原文 · 单因素差值" && fact.value === "0.000000 W"), "账本行没有在「不变」旁边保留命令行原文");
  expect(!coupledRow.some((fact) => fact.label === "单因素差值"), "账本行把已经写成不变的差值又写了一遍");
  const radiatorSweep = sweepInspectFacts(bodyRadiator);
  expect(radiatorSweep.some((fact) => fact.label === "散热节点温度包络低值 · 方案 A" && fact.value === "缺失"), "散热节点低值悬停没有保持初态缺失");
  expect(radiatorSweep.some((fact) => fact.label === "散热节点温度包络低值 · 方案 B" && fact.value === "239.022987 K"), "散热节点低值悬停没有写出已发表数字");
  expect(radiatorSweep.some((fact) => fact.label === "散热节点温度包络高值 · 方案 B" && fact.value === "245.36347 K"), "散热节点高值悬停没有写出已发表数字");
  expect(radiatorSweep.some((fact) => fact.label === "散热节点温度包络高值 · 命令行原文 · 方案 B" && fact.value === "245.363470 K"), "散热节点高值悬停丢掉了命令行末尾的零");
  const fine = compare.refinement.find((row) => row.name === "body_temperature_envelope_high_k" && row.scheme === "scheme_a");
  const fineFacts = fine === undefined ? [] : refinementInspectFacts(fine);
  expect(fineFacts.some((fact) => fact.label === "命令行原文 · 绝对差" && fact.value === "0.000030 K"), "细化绝对差没有保留命令行末尾的零");
  expect(!fineFacts.some((fact) => fact.label === "粗"), "细化悬停重复了已经等于原文的粗样本");
  const inspectSource = readFileSync(join(workbench, "src/trade-inspect.ts"), "utf8");
  const auditSource = `${readFileSync(join(workbench, "src/render-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-factors-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-audit-views.ts"), "utf8")}`;
  const renderSource = `${readFileSync(join(workbench, "src/render.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-audit.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-detail.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-secondary.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-branch-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-placeholders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-disclosure.ts"), "utf8")}\n${detailSourceJoined}\n${secondarySourceJoined}\n${readFileSync(join(workbench, "src/render-compare.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-shared.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-scan.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-input-diff.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-lead.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-logic.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-pair.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-batch-table.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-compare-sweep-grid.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-header.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-nodes.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-export.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-tree.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-provenance.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-types.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-texts.ts"), "utf8")}`;
  const mainSource = `${readFileSync(join(workbench, "src/main.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-exports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-secondary-loaders.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-three-viewports.ts"), "utf8")}\n${readFileSync(join(workbench, "src/main-view-state.ts"), "utf8")}`;
  const cssSource = readFileSync(join(workbench, "src/styles.css"), "utf8");
  const workbenchDoc = readFileSync(join(repo, "docs/WORKBENCH.md"), "utf8");
  const readme = readFileSync(join(workbench, "README.md"), "utf8");
  expect(!inspectSource.includes("通过") && !inspectSource.includes("失败") && !/passed|failed/i.test(inspectSource), "悬停实现写成了通过或失败");
  expect(mainSource.includes('import("./trade-inspect.ts")') && mainSource.includes("mountTradeInspect()") && !mainSource.includes('from "./trade-inspect.ts"'), "工作台没有挂上对照悬停，或主入口仍静态依赖悬停模块");
  expect(renderSource.includes("readingInspectFacts") && renderSource.includes("singleCellInspectFacts"), "方案对照读数没有接上悬停");
  expect((auditSource.match(/sweepInspectFacts\(/g) ?? []).length === 2, "因素和工况没有在读入之后才挂悬停");
  expect((auditSource.match(/clearTradeInspect\(/g) ?? []).length === 2, "读取失败后没有撤下悬停");
  const emptyAt = auditSource.indexOf("function emptyPanel");
  const emptyBody = auditSource.slice(emptyAt, auditSource.indexOf("function showPanel"));
  expect(emptyAt !== -1 && !emptyBody.includes("sweepInspectFacts") && !emptyBody.includes("bindTradeInspect"), "未读入的因素面板被挂上了悬停");
  const casesViewSource = readFileSync(join(workbench, "src/render-cases-view.ts"), "utf8");
  const caseFactorAt = casesViewSource.indexOf("function caseFactorTable");
  const caseFactorBody = casesViewSource.slice(caseFactorAt);
  expect(caseFactorAt !== -1 && !caseFactorBody.includes("bindTradeInspect"), "工况因素表在没有多出来的字段时仍挂了悬停");
  expect(cssSource.includes(".trade-inspect-panel") && cssSource.includes("transition: opacity 150ms linear") && cssSource.includes("prefers-reduced-motion"), "悬停浮层没有 150 ms 透明度过渡");
  expect(workbenchDoc.includes("还没写出来的已发表字段") && workbenchDoc.includes("不把 carries 或 deficit 涂成通过或失败") && workbenchDoc.includes("SAT-REQ-007 仍未满足"), "工作台文档没有写明悬停边界，或改写了 SAT-REQ-007");
  expect(workbenchDoc.includes("render-audit-views") && workbenchDoc.includes("#cases"), "工作台架构文档没有写明工况与只改一项懒块");
  expect(workbenchDoc.includes("render-audit-*") && workbenchDoc.includes("#reference-eclipse"), "工作台架构文档没有写明账本审计懒块");
  expect(workbenchDoc.includes("access-export-*") && workbenchDoc.includes("trade-inspect-*") && workbenchDoc.includes("provenance-summary-*") && workbenchDoc.includes("partition-*") && workbenchDoc.includes("parse-compare-*") && workbenchDoc.includes("load-compare-fixture-*") && workbenchDoc.includes("viewport-load-*") && workbenchDoc.includes("shortcut-help-*") && workbenchDoc.includes("80,000") && workbenchDoc.includes("45,000") && workbenchDoc.includes("46,080") && workbenchDoc.includes("render-view.ts") && workbenchDoc.includes("render-tree.ts") && workbenchDoc.includes("render-header.ts") && workbenchDoc.includes("render-types.ts") && workbenchDoc.includes("render-nodes.ts") && workbenchDoc.includes("render-detail-views") && workbenchDoc.includes("render-access") && workbenchDoc.includes("render-branch"), "工作台架构文档没有写明过境摘要、对照悬停、冻结基线、对照分区、主对照解析、对照夹具、视口加载懒块、首屏 render 子模块、非首屏视图懒块、成像过境懒块、非首屏装配懒块或首屏体积预算");
  expect(readme.includes("不把已发表的 carries 或 deficit 涂成通过或失败"), "工作台说明没有写明悬停不评分");
  expect(readme.includes("render-audit-views") && readme.includes("check-demo-bundle") && readme.includes("#cases"), "工作台 README 没有写明 render-audit-views 懒块或演示包校验");
  expect(readme.includes("render-audit-*") && readme.includes("#reference-eclipse"), "工作台 README 没有写明 render-audit 懒块");
  expect(readme.includes("access-export-*") && readme.includes("trade-inspect-*") && readme.includes("provenance-summary-*") && readme.includes("partition-*") && readme.includes("parse-compare-*") && readme.includes("load-compare-fixture-*") && readme.includes("viewport-load-*") && readme.includes("shortcut-help-*") && readme.includes("80,000") && readme.includes("45,000") && readme.includes("46,080") && readme.includes("render-view.ts") && readme.includes("render-tree.ts") && readme.includes("render-header.ts") && readme.includes("render-types.ts") && readme.includes("render-nodes.ts") && readme.includes("render-detail-views") && readme.includes("render-access") && readme.includes("render-branch"), "工作台 README 没有写明过境摘要、对照悬停、冻结基线、对照分区、主对照解析、对照夹具、视口加载懒块、首屏 render 子模块、非首屏视图懒块、成像过境懒块、非首屏装配懒块或首屏体积预算");
  const rootReadme = readFileSync(join(repo, "README.md"), "utf8");
  expect(rootReadme.includes("go run ./cmd/sat compare --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json"), "根 README 没有主对照命令");
  expect(rootReadme.includes("go run ./cmd/sat compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json") && rootReadme.includes("--format json"), "根 README 没有 compare-report 的 Markdown 或 JSON 入口");
  expect(rootReadme.includes("configs/schemes/scheme-6u-dd.json") && rootReadme.includes("configs/schemes/scheme-6u-am.json") && rootReadme.includes("go run ./cmd/sat compare-report --a configs/schemes/scheme-6u-dd.json --b configs/schemes/scheme-6u-am.json"), "根 README 没有 6U 预设对照入口");
  expect(rootReadme.includes("npm run build:demo") && rootReadme.includes("docs/BUILD.md") && rootReadme.includes("docs/CAPABILITIES.md") && rootReadme.includes("trade_pack_common.go") && rootReadme.includes("trade_pack_common_test.go") && rootReadme.includes("render-view.ts"), "根 README 没有演示包、低配构建、能力边界、资料包共用装配或首屏 render 子模块入口");
  expect(rootReadme.includes("simulated") && rootReadme.includes("unverified") && rootReadme.includes("SAT-REQ-007: not_satisfied") && rootReadme.includes("Stage F: not_met"), "根 README 丢掉了 simulated、unverified 或阶段 F 未退出的声明");
}

function checkBatchCompareFixture(): void {
  const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
  const SCHEME_B_ID = "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f";
  const text = readFileSync(join(fixtures, "batch-compare.json"), "utf8");
  const report = parseBatchCompare(text);
  expect(report.headline === "indigit-sat batch-compare", "多方案权衡夹具命令名不对");
  expect(report.scientific_status === "unverified" && report.output_marking === "simulated", "多方案权衡夹具丢掉了 unverified 或 simulated");
  expect(report.node_kind === "ltan", "多方案权衡夹具的节点地方时不是 ltan");
  expect(report.scheme_count === 4 && report.rows.length === 4, "多方案权衡夹具不是四套预设");
  expect(report.rows.map((row) => row.scheme_id).join(",") === "scheme-a,scheme-b,scheme-6u-dd,scheme-6u-am", "多方案权衡夹具没有按固定顺序保留四套预设");
  expect(report.rows[0]?.frozen_identity === SCHEME_A_ID, "多方案权衡夹具的方案 A 冻结身份变了");
  expect(report.rows[1]?.frozen_identity === SCHEME_B_ID, "多方案权衡夹具的方案 B 冻结身份变了");
  expect(report.rows[0]?.array_generation_w === "43.728951" && report.rows[0]?.power_margin_w === "13.728951", "多方案权衡夹具没有保留方案 A 已发表发电或功率裕度");
  expect(report.rows[1]?.eclipse_duration_s === "2062.580341" && report.rows[1]?.array_temperature_envelope_low_k === "missing", "多方案权衡夹具没有保留方案 B 已发表地影时长或 missing 帆板低值");
  expect(report.honesty.output_marking === "simulated" && report.honesty.scientific_status === "unverified", "多方案权衡诚实标记不对");
  expect(report.honesty.sat_req_007 === "not_satisfied" && report.honesty.stage_f === "not_met", "多方案权衡夹具改写了 SAT-REQ-007 或 Stage F");
  expect(report.honesty.note.includes("不排名") && report.honesty.note.includes("SAT-REQ-007: not_satisfied") && report.honesty.note.includes("Stage F: not_met"), "多方案权衡诚实说明不完整");
  expect(!text.includes("measured") && !text.includes("calibrated"), "多方案权衡夹具把仿真写成了测量或校准");
  const markdown = formatBatchCompareMarkdown(report);
  const csv = formatBatchCompareCsv(report);
  expect(markdown.includes("SAT-REQ-007: not_satisfied") && markdown.includes("Stage F: not_met") && markdown.includes("missing"), "多方案权衡 Markdown 丢掉了诚实边界或 missing");
  expect(csv.includes("sat_req_007,stage_f") && csv.includes(",missing,239.983356,simulated,unverified,not_satisfied,not_met"), "多方案权衡 CSV 与命令行诚实列或 missing 不一致");
  expect(FACTOR_VIEWS.length === 30, "多方案权衡不能变成第三十一个因素");
}

function checkSweepFixtures(): void {
  const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
  const altitudeText = readFileSync(join(fixtures, "sweep-altitude.json"), "utf8");
  const ltanText = readFileSync(join(fixtures, "sweep-ltan.json"), "utf8");
  const altitude = parseSweep(altitudeText);
  const ltan = parseSweep(ltanText);
  expect(altitude.headline === "indigit-sat sweep" && ltan.headline === "indigit-sat sweep", "扫频夹具命令名不对");
  expect(altitude.scientific_status === "unverified" && altitude.output_marking === "simulated", "高度扫频夹具丢掉了 unverified 或 simulated");
  expect(ltan.scientific_status === "unverified" && ltan.output_marking === "simulated", "LTAN 扫频夹具丢掉了 unverified 或 simulated");
  expect(altitude.node_kind === "ltan" && ltan.node_kind === "ltan", "扫频夹具的节点地方时不是 ltan");
  expect(altitude.baseline_id === "scheme-a" && ltan.baseline_id === "scheme-a", "扫频夹具的基线不是方案 A");
  expect(altitude.baseline_frozen_identity === SCHEME_A_ID && ltan.baseline_frozen_identity === SCHEME_A_ID, "扫频夹具的方案 A 冻结身份变了");
  expect(altitude.param === "altitude_m" && altitude.from === "450000.000000" && altitude.to === "650000.000000" && altitude.step === "25000.000000", "高度扫频夹具的范围不对");
  expect(ltan.param === "ltan_hours" && ltan.from === "6.000000" && ltan.to === "12.000000" && ltan.step === "1.000000", "LTAN 扫频夹具的范围不对");
  expect(altitude.point_count === 9 && altitude.points.length === 9, "高度扫频夹具不是 9 点");
  expect(ltan.point_count === 7 && ltan.points.length === 7, "LTAN 扫频夹具不是 7 点");
  expect(altitude.points[0]?.param_value === "450000.000000" && altitude.points[8]?.param_value === "650000.000000", "高度扫频夹具的端点不对");
  expect(ltan.points[0]?.param_value === "6.000000" && ltan.points[6]?.param_value === "12.000000", "LTAN 扫频夹具的端点不对");
  expect(altitude.points[2]?.frozen_identity === SCHEME_A_ID && altitude.points[2]?.array_generation_w === "43.728951" && altitude.points[2]?.power_margin_w === "13.728951", "高度扫频夹具没有保留方案 A 已发表发电或功率裕度");
  expect(ltan.points[0]?.frozen_identity === SCHEME_A_ID && ltan.points[0]?.array_generation_w === "43.728951", "LTAN 扫频夹具没有保留方案 A 已发表发电");
  expect(ltan.points[2]?.array_temperature_envelope_low_k === "missing" && ltan.points[6]?.array_temperature_envelope_high_k === "missing", "LTAN 扫频夹具没有把缺失帆板温度保持为 missing");
  expect(altitude.honesty.output_marking === "simulated" && altitude.honesty.scientific_status === "unverified", "高度扫频诚实标记不对");
  expect(ltan.honesty.output_marking === "simulated" && ltan.honesty.scientific_status === "unverified", "LTAN 扫频诚实标记不对");
  expect(altitude.honesty.sat_req_007 === "not_satisfied" && altitude.honesty.stage_f === "not_met", "高度扫频夹具改写了 SAT-REQ-007 或 Stage F");
  expect(ltan.honesty.sat_req_007 === "not_satisfied" && ltan.honesty.stage_f === "not_met", "LTAN 扫频夹具改写了 SAT-REQ-007 或 Stage F");
  expect(altitude.honesty.note.includes("SAT-REQ-007: not_satisfied") && altitude.honesty.note.includes("Stage F: not_met") && altitude.honesty.note.includes("缺失保持缺失"), "高度扫频诚实说明不完整");
  expect(ltan.honesty.note.includes("SAT-REQ-007: not_satisfied") && ltan.honesty.note.includes("Stage F: not_met") && ltan.honesty.note.includes("缺失保持缺失"), "LTAN 扫频诚实说明不完整");
  expect(!altitudeText.includes("measured") && !altitudeText.includes("calibrated") && !ltanText.includes("measured") && !ltanText.includes("calibrated"), "扫频夹具把仿真写成了测量或校准");
  const altitudeCsv = formatSweepCsv(altitude);
  const ltanCsv = formatSweepCsv(ltan);
  expect(SWEEP_ALTITUDE_CSV_FILENAME === "indigit-sat-sweep-altitude.csv" && SWEEP_LTAN_CSV_FILENAME === "indigit-sat-sweep-ltan.csv", "扫频 CSV 文件名不对");
  expect(altitudeCsv.startsWith("param_name,param_value,frozen_identity,illumination_sunlit_fraction,eclipse_duration_s,array_generation_w,bus_load_w,power_margin_w,eclipse_verdict,body_temperature_envelope_low_k,body_temperature_envelope_high_k,array_temperature_envelope_low_k,array_temperature_envelope_high_k,output_marking,scientific_status,sat_req_007,stage_f\n"), "高度扫频 CSV 表头与 sat sweep --format csv 不一致");
  expect(ltanCsv.includes(",missing,") && ltanCsv.split("\n").slice(1, -1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "LTAN 扫频 CSV 没有保持 missing 或每行诚实列");
  expect(altitudeCsv.split("\n").slice(1, -1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "高度扫频 CSV 没有在每一行写下诚实列");
  expect(FACTOR_VIEWS.length === 30, "扫频预览不能变成第三十一个因素");
}

function checkSweepGridFixture(): void {
  const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
  const SCHEME_A_SOURCE = "sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47";
  const text = readFileSync(join(fixtures, "sweep-grid-altitude-ltan.json"), "utf8");
  const report = parseSweepGrid(text);
  expect(report.headline === "indigit-sat sweep-grid", "二维网格夹具命令名不对");
  expect(report.scientific_status === "unverified" && report.output_marking === "simulated", "二维网格夹具丢掉了 unverified 或 simulated");
  expect(report.node_kind === "ltan", "二维网格夹具的节点地方时不是 ltan");
  expect(report.baseline_id === "scheme-a" && report.baseline_frozen_identity === SCHEME_A_ID, "二维网格夹具的方案 A 冻结身份变了");
  expect(report.baseline_source_sha256 === SCHEME_A_SOURCE, "二维网格夹具的方案 A 源 SHA-256 变了");
  expect(report.x_param === "altitude_m" && report.x_min === "500000.000000" && report.x_max === "600000.000000" && report.x_steps === 5, "二维网格夹具的高度轴不对");
  expect(report.y_param === "ltan_hours" && report.y_min === "6.000000" && report.y_max === "12.000000" && report.y_steps === 5, "二维网格夹具的 LTAN 轴不对");
  expect(report.point_count === 25 && report.points.length === 25, "二维网格夹具不是 25 点");
  expect(report.x_values.join(",") === "500000.000000,525000.000000,550000.000000,575000.000000,600000.000000", "二维网格夹具的高度轴取值不对");
  expect(report.y_values.join(",") === "6.000000,7.500000,9.000000,10.500000,12.000000", "二维网格夹具的 LTAN 轴取值不对");
  expect(report.points[0]?.frozen_identity === SCHEME_A_ID && report.points[0]?.array_generation_w === "43.728951" && report.points[0]?.power_margin_w === "13.728951", "二维网格夹具没有保留方案 A 已发表发电或功率裕度");
  expect(report.points[5]?.array_temperature_envelope_low_k === "missing" && report.points[24]?.array_temperature_envelope_high_k === "missing", "二维网格夹具没有把缺失帆板温度保持为 missing");
  expect(report.honesty.output_marking === "simulated" && report.honesty.scientific_status === "unverified", "二维网格诚实标记不对");
  expect(report.honesty.sat_req_007 === "not_satisfied" && report.honesty.stage_f === "not_met", "二维网格夹具改写了 SAT-REQ-007 或 Stage F");
  expect(report.honesty.note.includes("SAT-REQ-007: not_satisfied") && report.honesty.note.includes("Stage F: not_met") && report.honesty.note.includes("缺失保持缺失"), "二维网格诚实说明不完整");
  expect(!text.includes("measured") && !text.includes("calibrated"), "二维网格夹具把仿真写成了测量或校准");
  const csv = formatSweepGridCsv(report);
  expect(SWEEP_GRID_CSV_FILENAME === "indigit-sat-sweep-grid-altitude-ltan.csv", "二维网格 CSV 文件名不对");
  expect(csv.startsWith(`${SWEEP_GRID_CSV_HEADER.join(",")}\n`), "二维网格 CSV 表头与 sat sweep-grid --format csv 不一致");
  expect(csv.split("\n").slice(1, -1).every((line) => line.endsWith(",simulated,unverified,not_satisfied,not_met")), "二维网格 CSV 没有在每一行写下诚实列");
  expect(csv.includes(",missing,"), "二维网格 CSV 没有保持 missing");
  expect(FACTOR_VIEWS.length === 30, "二维权衡矩阵不能变成第三十一个因素");
}

function checkNamedCases(fixture: DisplayFixture): void {
  expect(CASE_VIEWS.map((view) => view.key).join(",") === "hottest,coldest,unpowered", "命名工况登记顺序不对");
  const hottest = fixture.cases.hottest.compare;
  const coldest = fixture.cases.coldest.compare;
  const unpowered = fixture.cases.unpowered.compare;
  expect(fixture.cases.hottest.cli_text.includes("indigit-sat apply-case") && hottest.analysisCase === "hottest" && hottest.analysisCaseLabel === "最热" && hottest.caseBase === "scheme-a", "最热夹具身份不对");
  expect(coldest.analysisCase === "coldest" && coldest.analysisCaseLabel === "最冷" && coldest.caseBase === "scheme-a", "最冷夹具身份不对");
  expect(unpowered.analysisCase === "unpowered" && unpowered.analysisCaseLabel === "整轨断电" && unpowered.caseBase === "scheme-b", "整轨断电夹具身份不对");
  for (const item of [hottest, coldest, unpowered]) {
    expect(item.differenceClass === "named_case" && item.singleFactor === "none", `${item.analysisCase} 被标成了单因素或方案差值`);
    expect(item.scientificStatus === "unverified" && item.outputMarking === "simulated", `${item.analysisCase} 标记不对`);
    expect(item.caseFactors.length >= 2 && item.caseFactors.every((factor) => factor.source === "assumed"), `${item.analysisCase} 的因素不是 assumed`);
    expect(item.schemeB.id === `${item.caseBase}-case-${item.analysisCase}`, `${item.analysisCase} 派生编号不对`);
    expect(item.notes.some((note) => note.includes("这不是单因素结论")), `${item.analysisCase} 没有写明不是单因素结论`);
    expect(!item.notes.some((note) => note.includes("方案差值")), `${item.analysisCase} 被写成了方案差值`);
    expect(differenceIntro(item).includes(item.analysisCaseLabel) && differenceIntro(item).includes("这不是单因素结论"), `${item.analysisCase} 的差值说明不对`);
    const low = item.rows.find((row) => row.name === "body_temperature_envelope_low_k");
    const high = item.rows.find((row) => row.name === "body_temperature_envelope_high_k");
    expect(low?.marking === "simulated" && high?.marking === "simulated" && low.unit === "K" && high.unit === "K", `${item.analysisCase} 温度包络标记不对`);
  }
  expect(hottest.caseFactors.map((factor) => `${factor.factor}\t${factor.value}\t${factor.unit}`).join("\n") === [
    "radiator_emissivity\t0.5\t1",
    "radiator_area\t0.25\tm",
    "radiator_solar_absorptance\t0.6\t1",
    "array_area\t0.8\tm",
    "array_cell_efficiency\t0.2\t1",
    "array_solar_absorptance\t1\t1",
    "array_substrate_solar_absorptance\t0.9\t1",
    "albedo\t0.5\t1",
    "earth_ir\t300\tW/m2",
    "sunlit_load\t60\tW",
  ].join("\n"), "最热假定值与命令行不一致");
  expect(!hottest.caseFactors.some((factor) => factor.factor === "array_packing_factor" || factor.factor === "eclipse_load" || factor.factor === "altitude" || factor.factor === "ltan"), "最热工况改了装填因子、地影负载或轨道");
  expect(JSON.stringify(hottest.changedInputs) === JSON.stringify([
    "assumptions.albedo.value",
    "assumptions.earth_ir_w_m2.value",
    "assumptions.sunlit_load_w.value",
    "radiators[0].ir_emissivity",
    "radiators[0].solar_absorptance",
    "radiators[0].width_m",
    "solar_arrays[0].cell_efficiency",
    "solar_arrays[0].solar_absorptance",
    "solar_arrays[0].substrate_solar_absorptance",
    "solar_arrays[0].width_m",
    "solar_arrays[1].cell_efficiency",
    "solar_arrays[1].solar_absorptance",
    "solar_arrays[1].substrate_solar_absorptance",
    "solar_arrays[1].width_m",
  ]), "最热 changed_inputs 不对");
  const hotLow = hottest.rows.find((row) => row.name === "body_temperature_envelope_low_k");
  const hotHigh = hottest.rows.find((row) => row.name === "body_temperature_envelope_high_k");
  expect(hotLow?.schemeA.raw === "255.729250" && hotLow.schemeB.raw === "312.712692" && hotLow.difference.raw === "56.983443", "最热温度低值没有出现命令行给出的差值");
  expect(hotHigh?.schemeA.raw === "260.176601" && hotHigh.schemeB.raw === "318.760069" && hotHigh.difference.raw === "58.583469", "最热温度高值没有出现命令行给出的差值");
  const hotGeneration = hottest.ledger.find((row) => row.name === "array_generation_w");
  const hotMargin = hottest.ledger.find((row) => row.name === "power_margin_w");
  const hotBus = hottest.auxiliary.find((row) => row.name === "bus_load_w");
  expect(hotGeneration?.schemeA.raw === "43.728951" && hotGeneration.schemeB.raw === "58.305268" && hotGeneration.difference.raw === "14.576317", "最热发电没有出现命令行给出的差值");
  expect(hotMargin?.schemeA.raw === "13.728951" && hotMargin.schemeB.raw === "-1.694732" && hotMargin.difference.raw === "-15.423683", "最热功率裕度没有出现命令行给出的差值");
  expect(hotBus?.schemeA.raw === "30.000000" && hotBus.schemeB.raw === "60.000000" && hotBus.difference.raw === "30.000000", "最热合成负载没有出现命令行给出的差值");
  expect(hottest.rows.find((row) => row.name === "eclipse_duration_s")?.difference.raw === "0.000000", "最热改变了地影时长");
  expect(hottest.eclipseVerdictA === "carries" && hottest.eclipseVerdictB === "carries", "最热地影结论不对");
  expect(hottest.notes.some((note) => note.includes("不改装填因子")), "最热没有写明省略装填因子");

  expect(coldest.caseFactors.map((factor) => `${factor.factor}\t${factor.value}\t${factor.unit}`).join("\n") === [
    "radiator_emissivity\t0.95\t1",
    "radiator_area\t1\tm",
    "radiator_solar_absorptance\t0.05\t1",
    "array_area\t0.2\tm",
    "array_cell_efficiency\t0.4\t1",
    "array_packing_factor\t0.7\t1",
    "array_solar_absorptance\t0.6\t1",
    "array_substrate_solar_absorptance\t0.2\t1",
    "albedo\t0.1\t1",
    "earth_ir\t100\tW/m2",
  ].join("\n"), "最冷假定值与命令行不一致");
  expect(!coldest.caseFactors.some((factor) => factor.factor === "sunlit_load" || factor.factor === "eclipse_load" || factor.factor === "altitude" || factor.factor === "ltan"), "最冷工况改了负载或轨道");
  const coldLow = coldest.rows.find((row) => row.name === "body_temperature_envelope_low_k");
  const coldHigh = coldest.rows.find((row) => row.name === "body_temperature_envelope_high_k");
  expect(coldLow?.schemeA.raw === "255.729250" && coldLow.schemeB.raw === "222.634280" && coldLow.difference.raw === "-33.094969", "最冷温度低值没有出现命令行给出的差值");
  expect(coldHigh?.schemeA.raw === "260.176601" && coldHigh.schemeB.raw === "224.538575" && coldHigh.difference.raw === "-35.638025", "最冷温度高值没有出现命令行给出的差值");
  const coldGeneration = coldest.ledger.find((row) => row.name === "array_generation_w");
  const coldBus = coldest.auxiliary.find((row) => row.name === "bus_load_w");
  expect(coldGeneration?.difference.raw === "-21.054680" && coldGeneration.schemeB.raw === "22.674271", "最冷发电没有出现命令行给出的差值");
  expect(coldBus?.difference.raw === "0.000000" && coldBus.schemeA.raw === "30.000000" && coldBus.schemeB.raw === "30.000000", "最冷合成负载被改写");
  expect(coldest.rows.find((row) => row.name === "eclipse_duration_s")?.difference.raw === "0.000000", "最冷改变了地影时长");

  expect(unpowered.caseFactors.map((factor) => `${factor.factor}\t${factor.path}\t${factor.value}\t${factor.unit}`).join("\n") === [
    "sunlit_load\tassumptions.sunlit_load_w.value\t0\tW",
    "eclipse_load\tassumptions.eclipse_load_w.value\t0\tW",
  ].join("\n"), "整轨断电的因素不是两段 0 W 负载");
  expect(JSON.stringify(unpowered.changedInputs) === JSON.stringify(["assumptions.eclipse_load_w.value", "assumptions.sunlit_load_w.value"]), "整轨断电 changed_inputs 不对");
  const offLow = unpowered.rows.find((row) => row.name === "body_temperature_envelope_low_k");
  const offHigh = unpowered.rows.find((row) => row.name === "body_temperature_envelope_high_k");
  expect(offLow?.schemeA.raw === "205.973620" && offLow.schemeB.raw === "118.421494" && offLow.difference.raw === "-87.552126", "整轨断电温度低值没有出现命令行给出的差值");
  expect(offHigh?.schemeA.raw === "275.017099" && offHigh.schemeB.raw === "253.310988" && offHigh.difference.raw === "-21.706112", "整轨断电温度高值没有出现命令行给出的差值");
  const offGeneration = unpowered.ledger.find((row) => row.name === "array_generation_w");
  const offBus = unpowered.auxiliary.find((row) => row.name === "bus_load_w");
  const offEclipse = unpowered.rows.find((row) => row.name === "eclipse_duration_s");
  const offSunlit = unpowered.rows.find((row) => row.name === "illumination_sunlit_fraction");
  expect(offGeneration?.schemeA.raw === "10.774676" && offGeneration.schemeB.raw === "10.774676" && offGeneration.difference.raw === "0.000000", "整轨断电关掉了发电");
  expect(offBus?.schemeA.raw === "30.000000" && offBus.schemeB.raw === "0.000000" && offBus.difference.raw === "-30.000000" && offBus.marking === "simulated", "整轨断电的合成负载不是 0");
  expect(offEclipse?.schemeA.raw === "2062.580341" && offEclipse.difference.raw === "0.000000", "整轨断电改变了地影时长");
  expect(offSunlit?.schemeA.raw === "0.644458" && offSunlit.difference.raw === "0.000000", "整轨断电改变了日照分数");
  const offLoadEnergy = unpowered.eclipseEnergy.find((row) => row.name === "eclipse_load_energy_j");
  expect(offLoadEnergy?.schemeB.raw === "0.000000" && offLoadEnergy.difference.raw === "-61877.410238", "整轨断电的地影负载能量没有归零");
  expect(unpowered.eclipseVerdictA === "deficit" && unpowered.eclipseVerdictB === "carries", "整轨断电地影结论不对");
  expect(unpowered.notes.some((note) => note.includes("没有授权因素可以关掉帆板发电") && note.includes("也不是关机序列")), "整轨断电没有写明发电仍按入射计算");
}

function missingSample(): string {
  return [
    "indigit-sat compare",
    "model_id: test",
    "scientific_status: unverified",
    "output_marking: simulated",
    "node_kind: ltan",
    "beta_mapping: ltan",
    "difference_class: scheme",
    "single_factor: none",
    "scheme_a.id: a",
    "scheme_a.frozen_identity: sha256:aa",
    "scheme_a.source_sha256: sha256:bb",
    "scheme_b.id: b",
    "scheme_b.frozen_identity: sha256:cc",
    "scheme_b.source_sha256: sha256:dd",
    "changed_inputs: none",
    "samples_per_orbit: 360",
    "sample_span: one_nodal_orbit",
    "shared_sample_times: psi",
    "sample_psi_formula: psi=-pi+(i+0.5)*2*pi/360",
    "sample_times_sha256: sha256:ee",
    "sample_psi_first_rad: -3.132866",
    "sample_psi_last_rad: 3.132866",
    "refinement_samples: 720",
    "refinement_marking: simulated",
    "column\tquantity\tunit\tmarking\tscheme_a\tscheme_b\tdifference",
    "value\tbody_temperature_envelope_low_k\tK\tsimulated\tmissing\tmissing\tmissing",
    "auxiliary",
    "auxiliary\tbus_load_w\tW\tassumed\t1.000000\t1.000000\t0.000000",
    "applicability",
    "domain\tenvironment\tcircular SSO approximation; no epoch; assumed nadir_body_axes",
    "ledger",
    "ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\tbody_node\tsimulated\tmissing\tmissing\tmissing",
    "eclipse_energy",
    "eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
    "eclipse_verdict\tscheme_a\tcarries\tsimulated",
    "eclipse_verdict\tscheme_b\tcarries\tsimulated",
    "refinement",
    "refinement\tbody_temperature_envelope_low_k\tK\tscheme_a\t360\t720\tmissing\tmissing\tmissing",
    "note: 缺值保持缺失。",
    "",
  ].join("\n");
}
