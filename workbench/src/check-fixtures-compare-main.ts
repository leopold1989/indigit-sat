import type { CheckFixturesContext } from "./check-fixtures-shared.ts";
import { expect } from "./check-fixtures-shared.ts";
import { DISPLAY_FIXTURE_NOTICE, FIXTURE_COMMANDS, GEOMETRY_AUTHORITY_NOTE, SIMULATED_QUANTITIES, differenceColumnLabel, differenceIntro, marksBesideNumber, showsSimulatedBadge } from "./labels.ts";

export function runCheckFixturesCompareMain(ctx: CheckFixturesContext): void {
expect(ctx.fixture.cli_text === ctx.cliText, "compare.json 的 cli_text 与 compare.txt 不一致");
expect(JSON.stringify(ctx.fixture.compare) === JSON.stringify(ctx.parsed), "compare.json 的对照与命令行文本解析结果不一致");
expect(ctx.fixture.fixture.role === "display_fixture", "夹具角色不对");
expect(ctx.fixture.fixture.not_measured_data === true, "夹具必须标明不是测量数据");
expect(ctx.fixture.fixture.not_validation_reference === true, "夹具必须标明不是验证参考");
expect(ctx.fixture.fixture.scientific_status === "unverified", "夹具科学状态不是 unverified");
expect(ctx.fixture.fixture.notice === DISPLAY_FIXTURE_NOTICE, "夹具说明与界面文案不一致");
expect(JSON.stringify(ctx.fixture.commands) === JSON.stringify([...FIXTURE_COMMANDS]), "记录的命令与锁定列表不一致");
expect(ctx.parsed.scientificStatus === "unverified", "scientific_status 不是 unverified");
expect(ctx.parsed.outputMarking === "simulated", "output_marking 不是 simulated");
expect(ctx.parsed.nodeKind === "ltan", "node_kind 不是 ltan");
expect(ctx.parsed.betaMapping === "ltan", "beta_mapping 不是 ltan");
expect(ctx.parsed.differenceClass === "scheme", "示例对照的 difference_class 不是 scheme");
expect(ctx.parsed.samplesPerOrbit === "360", "发表样本数不是 360");
expect(ctx.parsed.refinementSamples === "720", "细化样本数不是 720");
expect(ctx.parsed.sampleSpan === "one_nodal_orbit", "采样没有覆盖一轨");
expect(ctx.parsed.sharedSampleTimes === "psi", "共享采样时刻不是 ψ");
expect(ctx.parsed.refinementMarking === "simulated", "时间细化标记不是 simulated");
expect(/^sha256:[0-9a-f]{64}$/.test(ctx.parsed.sampleTimesSha256), "样本时刻哈希不是计算出的 sha256");
expect(!ctx.cliText.includes("pending"), "命令行文本仍含 pending");
expect(!ctx.cliText.includes("ltdn"), "命令行文本把 ltdn 当成了输入词");
expect(showsSimulatedBadge(ctx.parsed), "本屏有仿真输出，应显示 simulated 标记");
expect(differenceColumnLabel(ctx.parsed.differenceClass).startsWith("方案差值"), "方案差值列名不对");
expect(differenceIntro(ctx.parsed).includes("方案差值"), "方案差值说明不对");
expect(GEOMETRY_AUTHORITY_NOTE.includes("Three.js 场景图不是几何权威"), "几何权威说明丢失");

for (const name of SIMULATED_QUANTITIES) {
  const row = ctx.parsed.rows.find((item) => item.name === name);
  expect(row !== undefined, `缺少 ${name}`);
  expect(row?.marking === "simulated", `${name} 的标记不是 simulated`);
  if (row) {
    const marks = marksBesideNumber(ctx.parsed.scientificStatus, row.marking);
    expect(marks.includes("未验证") && marks.includes("unverified") && marks.includes("simulated"), `${name} 的单元格标记不完整`);
  }
}

const phrases = ["circular SSO approximation", "no epoch", "assumed nadir_body_axes"];
for (const model of ["environment", "geometry", "attitude", "array_pointing", "power", "battery", "thermal"]) {
  const domain = ctx.parsed.domains.find((item) => item.model === model);
  expect(domain !== undefined, `缺少 ${model} 的适用域`);
  for (const phrase of phrases) {
    expect(domain?.text.includes(phrase) === true, `${model} 的适用域缺少 ${phrase}`);
  }
}
const ledgerMargin = ctx.parsed.ledger.find((item) => item.name === "power_margin_w");
const valueMargin = ctx.parsed.rows.find((item) => item.name === "power_margin_w");
expect(ledgerMargin?.role === "system_total" && ledgerMargin.sign === "sum_of_power_ports", "功率裕度不是系统合计");
expect(ledgerMargin !== undefined && valueMargin !== undefined && ledgerMargin.schemeA.raw === valueMargin.schemeA.raw && ledgerMargin.schemeB.raw === valueMargin.schemeB.raw && ledgerMargin.difference.raw === valueMargin.difference.raw, "账本合计与对照表功率裕度不是同一格原文");
const ledgerLoad = ctx.parsed.ledger.find((item) => item.name === "bus_load_w");
expect(ledgerLoad?.sign === "negative_draw" && ledgerLoad.owner === "composed.bus_load_w" && ledgerLoad.schemeA.raw === "-30.000000" && ledgerLoad.schemeB.raw === "-30.000000", "账本负载不是记负号的合成负载");
const auxBus = ctx.parsed.auxiliary.find((item) => item.name === "bus_load_w");
const auxSun = ctx.parsed.auxiliary.find((item) => item.name === "sunlit_load_w");
expect(auxBus?.marking === "simulated" && auxBus.schemeA.raw === "30.000000" && auxBus.schemeB.raw === "30.000000" && auxBus.difference.raw === "0.000000", "主对照的轨道平均负载不是合成后的 30 W");
expect(auxSun?.marking === "assumed" && auxSun.schemeA.raw === "30.000000" && auxSun.schemeB.raw === "30.000000", "日照负载不是假定的 30 W");
const ledgerGeneration = ctx.parsed.ledger.find((item) => item.name === "array_generation_w");
const auxiliaryGeneration = ctx.parsed.auxiliary.find((item) => item.name === "generated_power_w");
expect(ledgerGeneration?.role === "power_port" && ledgerGeneration.sign === "positive_supply", "帆板发电不是正的功率端口");
expect(ledgerGeneration !== undefined && auxiliaryGeneration !== undefined && ledgerGeneration.schemeA.raw === auxiliaryGeneration.schemeA.raw && ledgerGeneration.schemeB.raw === auxiliaryGeneration.schemeB.raw, "账本发电与辅助发电不是同一格原文");
expect(ctx.parsed.ledger.every((row) => row.marking === "simulated"), "账本有一项不是 simulated");
expect(ctx.parsed.ledger.every((row) => row.unit !== "J"), "账本含有焦耳项");
expect(ctx.parsed.ledger.some((row) => row.name === "illumination_sunlit_fraction" && row.role === "context" && row.sign === "not_in_power_total" && row.unit === "1"), "光照没有作为背景量留在账本里");
expect(ctx.parsed.ledger.some((row) => row.name === "eclipse_duration_s" && row.unit === "s" && row.sign === "not_in_power_total"), "地影没有留在账本里");
expect(ctx.parsed.ledger.some((row) => row.name === "body_temperature_envelope_low_k" && row.role === "thermal" && row.unit === "K"), "温度低值没有留在账本里");
const eclipseNames = ["eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"];
for (const name of eclipseNames) {
  const row = ctx.parsed.eclipseEnergy.find((item) => item.name === name);
  expect(row !== undefined && row.unit === "J" && row.role === "eclipse_joule" && row.sign === "not_in_power_total" && row.marking === "simulated", `${name} 不在账本旁的地影焦耳段`);
}
const eclipseLoad = ctx.parsed.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const eclipseGen = ctx.parsed.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
expect(eclipseLoad?.schemeA.raw === "0.000000" && eclipseLoad.schemeB.raw !== "0.000000", "主对照的地影负载抽取与方案 A 无地影、方案 B 有地影不一致");
expect(eclipseGen?.schemeA.raw === "0.000000" && eclipseGen.schemeB.raw === "0.000000", "地影发电不是 0 J");
expect(ctx.parsed.eclipseVerdictA === "carries" && ctx.parsed.eclipseVerdictB === "deficit", "主对照的地影结论不对");
const powerDomain = ctx.parsed.domains.find((item) => item.model === "power");
expect(powerDomain?.text.includes("not restated as joules") === true, "电源适用域仍把瓦特写成了焦耳");
expect(ctx.parsed.refinement.some((row) => row.name === "body_temperature_envelope_low_k" && row.baseSamples === "360" && row.fineSamples === "720"), "温度细化没有使用 360 和 720");
}