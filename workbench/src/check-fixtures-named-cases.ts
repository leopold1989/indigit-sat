import { expect } from "./check-fixtures-shared.ts";
import { differenceIntro } from "./labels.ts";
import { CASE_VIEWS } from "./partition.ts";
import type { DisplayFixture } from "./types.ts";

export function runCheckFixturesNamedCases(fixture: DisplayFixture): void {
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