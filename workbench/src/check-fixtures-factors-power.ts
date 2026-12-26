import type { CheckFixturesContext } from "./check-fixtures-shared.ts";
import { expect } from "./check-fixtures-shared.ts";
import { differenceText, findQuantity, isListedUnchanged, unchangedNames } from "./partition.ts";

export function runCheckFixturesFactorsPower(ctx: CheckFixturesContext): void {
const iamArrayLow = ctx.iamOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const iamArrayHigh = ctx.iamOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
const iamBodyLow = ctx.iamOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
expect(iamArrayLow?.schemeA.raw === "305.188877" && iamArrayLow.schemeB.raw === "303.247076" && iamArrayLow.difference.raw === "-1.941801", "入射角修正没有让帆板温度低值出现命令行给出的差值");
expect(iamArrayHigh?.schemeA.raw === "305.188877" && iamArrayHigh.schemeB.raw === "303.247076" && iamArrayHigh.difference.raw === "-1.941801", "入射角修正没有让帆板温度高值出现命令行给出的差值");
expect(iamBodyLow?.difference.raw === "0.000000" && iamBodyLow.schemeA.raw === "255.729250", "入射角修正改动了本体温度");
expect(isListedUnchanged(unchangedNames(ctx.iamOnly.unchangedQuantities), "array_temperature_envelope_low_k") === false && isListedUnchanged(unchangedNames(ctx.iamOnly.unchangedQuantities), "array_temperature_envelope_high_k") === false, "有差值的帆板温度被写成不变");
expect(ctx.iamOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "入射角修正改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(ctx.iamOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(ctx.iamOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(ctx.iamOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const iamPower = ctx.iamOnly.domains.find((item) => item.model === "power");
expect(iamPower?.text.includes("iam_b0") === true && iamPower.text.includes("does not replace the cosine") === true, "电源适用域没有写明入射角修正");
expect(ctx.iamOnly.notes.some((note) => note.includes("仅可选入射角修正系数发生变化") && note.includes("不抄讲义里的百分数") && note.includes("不是寿命末期") && note.includes("不是设计裕度")), "输出没有写明入射角修正的范围");
expect(ctx.eolOnly.differenceClass === "single_factor" && ctx.eolOnly.singleFactor === "assumptions.eol_degradation" && JSON.stringify(ctx.eolOnly.changedInputs) === JSON.stringify(["assumptions.eol_degradation"]), "寿命末期退化对照不是单因素");
expect(ctx.eolOnly.derivedFactor === "eol" && ctx.eolOnly.derivedBase === "scheme-a" && ctx.eolOnly.derivedOther === "scheme-eol" && ctx.eolOnly.derivedSource === "canonical_bytes", "寿命末期退化派生说明不对");
expect(ctx.eolOnly.scientificStatus === "unverified" && ctx.eolOnly.outputMarking === "simulated", "寿命末期退化对照的标记不对");
expect(ctx.eolOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "寿命末期退化里不变的量没有按命令行列出");
const eolGeneration = ctx.eolOnly.ledger.find((item) => item.name === "array_generation_w");
const eolMargin = ctx.eolOnly.ledger.find((item) => item.name === "power_margin_w");
expect(eolGeneration?.schemeA.raw === "43.728951" && eolGeneration.schemeB.raw === "42.417083" && eolGeneration.difference.raw === "-1.311869", "寿命末期退化没有让帆板发电出现命令行给出的差值");
expect(eolMargin?.schemeA.raw === "13.728951" && eolMargin.schemeB.raw === "12.417083" && eolMargin.difference.raw === "-1.311869", "寿命末期退化没有让功率裕度出现命令行给出的差值");
const eolArrayLow = ctx.eolOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const eolArrayHigh = ctx.eolOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
const eolBodyLow = ctx.eolOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
expect(eolArrayLow?.schemeA.raw === "305.188877" && eolArrayLow.schemeB.raw === "306.102402" && eolArrayLow.difference.raw === "0.913525", "寿命末期退化没有让帆板温度低值出现命令行给出的差值");
expect(eolArrayHigh?.schemeA.raw === "305.188877" && eolArrayHigh.schemeB.raw === "306.102402" && eolArrayHigh.difference.raw === "0.913525", "寿命末期退化没有让帆板温度高值出现命令行给出的差值");
expect(eolBodyLow?.difference.raw === "0.000000" && eolBodyLow.schemeA.raw === "255.729250", "寿命末期退化改动了本体温度");
expect(isListedUnchanged(unchangedNames(ctx.eolOnly.unchangedQuantities), "array_temperature_envelope_low_k") === false && isListedUnchanged(unchangedNames(ctx.eolOnly.unchangedQuantities), "array_temperature_envelope_high_k") === false, "有差值的帆板温度被写成不变");
expect(ctx.eolOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "寿命末期退化改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(ctx.eolOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(ctx.eolOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(ctx.eolOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const eolPower = ctx.eolOnly.domains.find((item) => item.model === "power");
expect(eolPower?.text.includes("eol_degradation") === true && eolPower.text.includes("same effective efficiency") === true, "电源适用域没有写明寿命末期退化");
expect(ctx.eolOnly.notes.some((note) => note.includes("仅可选寿命末期退化分数发生变化") && note.includes("不是讲义里的剩余 93%") && note.includes("不是设计裕度")), "输出没有写明寿命末期退化的范围");
expect(ctx.arrayCellEfficiencyOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "电池效率单因素没有使用主对照的同一组样本时刻");
expect(ctx.arrayCellEfficiencyOnly.scientificStatus === "unverified" && ctx.arrayCellEfficiencyOnly.outputMarking === "simulated", "电池效率对照的标记不对");
expect(ctx.arrayCellEfficiencyOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "电池效率账本不是纯瓦特或温度账");
expect(ctx.arrayCellEfficiencyOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "电池效率里不变的量没有按命令行列出");
const cellEfficiencyGeneration = ctx.arrayCellEfficiencyOnly.ledger.find((item) => item.name === "array_generation_w");
const cellEfficiencyMargin = ctx.arrayCellEfficiencyOnly.ledger.find((item) => item.name === "power_margin_w");
const cellEfficiencyAux = ctx.arrayCellEfficiencyOnly.auxiliary.find((item) => item.name === "generated_power_w");
const cellEfficiencyBus = ctx.arrayCellEfficiencyOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(cellEfficiencyGeneration?.difference.raw === "14.576317" && cellEfficiencyGeneration.schemeA.raw === "43.728951" && cellEfficiencyGeneration.schemeB.raw === "58.305268", "电池效率没有让帆板发电出现命令行给出的差值");
expect(cellEfficiencyMargin?.difference.raw === "14.576317" && cellEfficiencyMargin.schemeA.raw === "13.728951" && cellEfficiencyMargin.schemeB.raw === "28.305268", "电池效率没有让功率裕度出现命令行给出的差值");
expect(cellEfficiencyAux?.difference.raw === "14.576317" && cellEfficiencyAux.marking === "simulated", "辅助发电没有出现命令行给出的差值");
expect(cellEfficiencyBus?.difference.raw === "0.000000" && cellEfficiencyBus.schemeA.raw === "30.000000" && cellEfficiencyBus.marking === "simulated", "电池效率改动了合成后的轨道平均负载");
expect(
  cellEfficiencyGeneration !== undefined && differenceText(unchangedNames(ctx.arrayCellEfficiencyOnly.unchangedQuantities), "array_generation_w", cellEfficiencyGeneration.difference) === "14.576317",
  "帆板发电的差值被写成了不变",
);
const cellEfficiencyLow = ctx.arrayCellEfficiencyOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const cellEfficiencyHigh = ctx.arrayCellEfficiencyOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(cellEfficiencyLow?.marking === "simulated" && cellEfficiencyLow.unit === "K" && cellEfficiencyLow.schemeA.raw === "305.188877" && cellEfficiencyLow.schemeB.raw === "294.438079" && cellEfficiencyLow.difference.raw === "-10.750798", "温度低值没有出现命令行给出的差值");
expect(cellEfficiencyHigh?.marking === "simulated" && cellEfficiencyHigh.unit === "K" && cellEfficiencyHigh.schemeA.raw === "305.188877" && cellEfficiencyHigh.schemeB.raw === "294.438079" && cellEfficiencyHigh.difference.raw === "-10.750798", "温度高值没有出现命令行给出的差值");
expect(ctx.arrayCellEfficiencyOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "电池效率改变了地影焦耳");
const cellEfficiencyUnchanged = unchangedNames(ctx.arrayCellEfficiencyOnly.unchangedQuantities);
for (const name of cellEfficiencyUnchanged) {
  const found = findQuantity(ctx.arrayCellEfficiencyOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(cellEfficiencyUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(cellEfficiencyUnchanged, "array_temperature_envelope_low_k") === false && isListedUnchanged(cellEfficiencyUnchanged, "array_temperature_envelope_high_k") === false, "有差值的温度包络被列入不变的量");
expect(isListedUnchanged(cellEfficiencyUnchanged, "array_generation_w") === false && isListedUnchanged(cellEfficiencyUnchanged, "power_margin_w") === false && isListedUnchanged(cellEfficiencyUnchanged, "bus_load_w") === false, "发电、功率裕度或合成负载被列入不变的量");
const cellEfficiencyPower = ctx.arrayCellEfficiencyOnly.domains.find((item) => item.model === "power");
expect(cellEfficiencyPower?.text.includes("shared solar-array cell_efficiency") === true && cellEfficiencyPower.text.includes("not a cell I-V library") === true, "电源适用域没有写明电池效率");
const cellEfficiencyThermal = ctx.arrayCellEfficiencyOnly.domains.find((item) => item.model === "thermal");
expect(cellEfficiencyThermal?.text.includes("generation leftover is not a heat input") === true && cellEfficiencyThermal.text.includes("electrical heat uses the composed orbit-average bus_load_w") === true, "热适用域没有写明电热仍用合成负载");
expect(ctx.arrayCellEfficiencyOnly.notes.some((note) => note.includes("仅发电表面共同的电池效率发生变化") && note.includes("不把发电余量当作热输入")), "输出没有写明电池效率只进入发电");
expect(ctx.arrayPackingFactorOnly.differenceClass === "single_factor" && ctx.arrayPackingFactorOnly.singleFactor === "solar_arrays.packing_factor" && JSON.stringify(ctx.arrayPackingFactorOnly.changedInputs) === JSON.stringify(["solar_arrays[0].packing_factor", "solar_arrays[1].packing_factor"]), "装填因子对照不是单因素");
expect(ctx.arrayPackingFactorOnly.derivedFactor === "array_packing_factor" && ctx.arrayPackingFactorOnly.derivedBase === "scheme-a" && ctx.arrayPackingFactorOnly.derivedOther === "scheme-array-packing-factor" && ctx.arrayPackingFactorOnly.derivedSource === "canonical_bytes", "装填因子派生说明不对");
expect(ctx.arrayPackingFactorOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "装填因子单因素没有使用主对照的同一组样本时刻");
expect(ctx.arrayPackingFactorOnly.scientificStatus === "unverified" && ctx.arrayPackingFactorOnly.outputMarking === "simulated", "装填因子对照的标记不对");
expect(ctx.arrayPackingFactorOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "装填因子账本不是纯瓦特或温度账");
expect(ctx.arrayPackingFactorOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "装填因子里不变的量没有按命令行列出");
const packingGeneration = ctx.arrayPackingFactorOnly.ledger.find((item) => item.name === "array_generation_w");
const packingMargin = ctx.arrayPackingFactorOnly.ledger.find((item) => item.name === "power_margin_w");
const packingAux = ctx.arrayPackingFactorOnly.auxiliary.find((item) => item.name === "generated_power_w");
const packingBus = ctx.arrayPackingFactorOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(packingGeneration?.difference.raw === "-9.717545" && packingGeneration.schemeA.raw === "43.728951" && packingGeneration.schemeB.raw === "34.011407", "装填因子没有让帆板发电出现命令行给出的差值");
expect(packingMargin?.difference.raw === "-9.717545" && packingMargin.schemeA.raw === "13.728951" && packingMargin.schemeB.raw === "4.011407", "装填因子没有让功率裕度出现命令行给出的差值");
expect(packingAux?.difference.raw === "-9.717545" && packingAux.marking === "simulated", "辅助发电没有出现命令行给出的差值");
expect(packingBus?.difference.raw === "0.000000" && packingBus.schemeA.raw === "30.000000" && packingBus.marking === "simulated", "装填因子改动了合成后的轨道平均负载");
expect(
  packingGeneration !== undefined && differenceText(unchangedNames(ctx.arrayPackingFactorOnly.unchangedQuantities), "array_generation_w", packingGeneration.difference) === "-9.717545",
  "帆板发电的差值被写成了不变",
);
const packingLow = ctx.arrayPackingFactorOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const packingHigh = ctx.arrayPackingFactorOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(packingLow?.marking === "simulated" && packingLow.unit === "K" && packingLow.schemeA.raw === "305.188877" && packingLow.schemeB.raw === "298.993564" && packingLow.difference.raw === "-6.195313", "温度低值没有出现命令行给出的差值");
expect(packingHigh?.marking === "simulated" && packingHigh.unit === "K" && packingHigh.schemeA.raw === "305.188877" && packingHigh.schemeB.raw === "298.993564" && packingHigh.difference.raw === "-6.195313", "温度高值没有出现命令行给出的差值");
expect(ctx.arrayPackingFactorOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "装填因子改变了地影焦耳");
const packingUnchanged = unchangedNames(ctx.arrayPackingFactorOnly.unchangedQuantities);
for (const name of packingUnchanged) {
  const found = findQuantity(ctx.arrayPackingFactorOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(packingUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(packingUnchanged, "array_temperature_envelope_low_k") === false && isListedUnchanged(packingUnchanged, "array_temperature_envelope_high_k") === false, "有差值的温度包络被列入不变的量");
expect(isListedUnchanged(packingUnchanged, "array_generation_w") === false && isListedUnchanged(packingUnchanged, "power_margin_w") === false && isListedUnchanged(packingUnchanged, "bus_load_w") === false, "发电、功率裕度或合成负载被列入不变的量");
const packingPower = ctx.arrayPackingFactorOnly.domains.find((item) => item.model === "power");
expect(packingPower?.text.includes("shared solar-array packing_factor") === true && packingPower.text.includes("not a shadowing model") === true, "电源适用域没有写明装填因子");
const packingThermal = ctx.arrayPackingFactorOnly.domains.find((item) => item.model === "thermal");
expect(packingThermal?.text.includes("generation leftover is not a heat input") === true && packingThermal.text.includes("array_packing_factor changes only that shared packing_factor") === true, "热适用域没有写明装填因子仍用合成负载");
expect(ctx.arrayPackingFactorOnly.notes.some((note) => note.includes("仅发电表面共同的装填因子发生变化") && note.includes("不把发电余量当作热输入")), "输出没有写明装填因子只进入发电");
expect(ctx.arraySolarAbsorptanceOnly.differenceClass === "single_factor" && ctx.arraySolarAbsorptanceOnly.singleFactor === "solar_arrays.solar_absorptance" && JSON.stringify(ctx.arraySolarAbsorptanceOnly.changedInputs) === JSON.stringify(["solar_arrays[0].solar_absorptance", "solar_arrays[1].solar_absorptance"]), "帆板太阳吸收率对照不是单因素");
expect(ctx.arraySolarAbsorptanceOnly.derivedFactor === "array_solar_absorptance" && ctx.arraySolarAbsorptanceOnly.derivedBase === "scheme-a" && ctx.arraySolarAbsorptanceOnly.derivedOther === "scheme-array-solar-absorptance" && ctx.arraySolarAbsorptanceOnly.derivedSource === "canonical_bytes", "帆板太阳吸收率派生说明不对");
expect(ctx.arraySolarAbsorptanceOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "帆板太阳吸收率单因素没有使用主对照的同一组样本时刻");
expect(ctx.arraySolarAbsorptanceOnly.scientificStatus === "unverified" && ctx.arraySolarAbsorptanceOnly.outputMarking === "simulated", "帆板太阳吸收率对照的标记不对");
expect(ctx.arraySolarAbsorptanceOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "帆板太阳吸收率账本不是纯瓦特或温度账");
expect(ctx.arraySolarAbsorptanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "帆板太阳吸收率里不变的量没有按命令行列出");
const arraySolarGeneration = ctx.arraySolarAbsorptanceOnly.ledger.find((item) => item.name === "array_generation_w");
const arraySolarMargin = ctx.arraySolarAbsorptanceOnly.ledger.find((item) => item.name === "power_margin_w");
const arraySolarAux = ctx.arraySolarAbsorptanceOnly.auxiliary.find((item) => item.name === "generated_power_w");
const arraySolarBus = ctx.arraySolarAbsorptanceOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(arraySolarGeneration?.difference.raw === "0.000000" && arraySolarGeneration.schemeA.raw === "43.728951" && arraySolarGeneration.schemeB.raw === "43.728951", "帆板太阳吸收率改变了帆板发电");
expect(arraySolarMargin?.difference.raw === "0.000000" && arraySolarMargin.schemeA.raw === "13.728951" && arraySolarMargin.schemeB.raw === "13.728951", "帆板太阳吸收率改变了功率裕度");
expect(arraySolarAux?.difference.raw === "0.000000" && arraySolarAux.marking === "simulated", "辅助发电被帆板太阳吸收率改动");
expect(arraySolarBus?.difference.raw === "0.000000" && arraySolarBus.schemeA.raw === "30.000000" && arraySolarBus.marking === "simulated", "帆板太阳吸收率改动了合成后的轨道平均负载");
expect(
  arraySolarGeneration !== undefined && differenceText(unchangedNames(ctx.arraySolarAbsorptanceOnly.unchangedQuantities), "array_generation_w", arraySolarGeneration.difference) === "不变",
  "差值为 0 的帆板发电没有写成不变",
);
const arraySolarLow = ctx.arraySolarAbsorptanceOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const arraySolarHigh = ctx.arraySolarAbsorptanceOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(arraySolarLow?.marking === "simulated" && arraySolarLow.unit === "K" && arraySolarLow.schemeA.raw === "305.188877" && arraySolarLow.schemeB.raw === "276.589009" && arraySolarLow.difference.raw === "-28.599867", "温度低值没有出现命令行给出的差值");
expect(arraySolarHigh?.marking === "simulated" && arraySolarHigh.unit === "K" && arraySolarHigh.schemeA.raw === "305.188877" && arraySolarHigh.schemeB.raw === "276.589009" && arraySolarHigh.difference.raw === "-28.599867", "温度高值没有出现命令行给出的差值");
expect(ctx.arraySolarAbsorptanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "帆板太阳吸收率改变了地影焦耳");
const arraySolarUnchanged = unchangedNames(ctx.arraySolarAbsorptanceOnly.unchangedQuantities);
for (const name of arraySolarUnchanged) {
  const found = findQuantity(ctx.arraySolarAbsorptanceOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(arraySolarUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(arraySolarUnchanged, "array_temperature_envelope_low_k") === false && isListedUnchanged(arraySolarUnchanged, "array_temperature_envelope_high_k") === false, "有差值的温度包络被列入不变的量");
expect(isListedUnchanged(arraySolarUnchanged, "array_generation_w") === true && isListedUnchanged(arraySolarUnchanged, "power_margin_w") === true, "差值为 0 的发电或功率裕度没有列入不变的量");
expect(isListedUnchanged(arraySolarUnchanged, "illumination_sunlit_fraction") === false && isListedUnchanged(arraySolarUnchanged, "eclipse_duration_s") === false && isListedUnchanged(arraySolarUnchanged, "orbit_altitude_m") === false && isListedUnchanged(arraySolarUnchanged, "bus_load_w") === false, "差值为 0 的日照分数、地影时长、高度或合成负载被改写成不变");
const arraySolarSun = ctx.arraySolarAbsorptanceOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const arraySolarEclipse = ctx.arraySolarAbsorptanceOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(
  arraySolarSun !== undefined && arraySolarSun.difference.raw === "0.000000" && differenceText(arraySolarUnchanged, "illumination_sunlit_fraction", arraySolarSun.difference) === "0",
  "未被点名的日照分数 0 被改写成了不变",
);
expect(
  arraySolarEclipse !== undefined && arraySolarEclipse.difference.raw === "0.000000" && differenceText(arraySolarUnchanged, "eclipse_duration_s", arraySolarEclipse.difference) === "0",
  "未被点名的地影时长 0 被改写成了不变",
);
const arraySolarPower = ctx.arraySolarAbsorptanceOnly.domains.find((item) => item.model === "power");
expect(arraySolarPower?.text.includes("shared solar-array solar_absorptance does not scale electrical generation") === true, "电源适用域没有写明帆板太阳吸收率不进入发电");
const arraySolarThermal = ctx.arraySolarAbsorptanceOnly.domains.find((item) => item.model === "thermal");
expect(arraySolarThermal?.text.includes("array_solar_absorptance changes only the shared solar-array solar_absorptance") === true && arraySolarThermal.text.includes("does not enter electrical generation") === true && arraySolarThermal.text.includes("no view factor") === true && arraySolarThermal.text.includes("no multi-node thermal network") === true, "热适用域没有写明帆板太阳吸收率已经进入吸收残差");
expect(ctx.arraySolarAbsorptanceOnly.notes.some((note) => note.includes("仅发电表面共同的太阳吸收率发生变化") && note.includes("不进入帆板发电")), "输出没有写明帆板太阳吸收率不进入发电");
expect(ctx.arraySubstrateSolarAbsorptanceOnly.differenceClass === "single_factor" && ctx.arraySubstrateSolarAbsorptanceOnly.singleFactor === "solar_arrays.substrate_solar_absorptance" && JSON.stringify(ctx.arraySubstrateSolarAbsorptanceOnly.changedInputs) === JSON.stringify(["solar_arrays[0].substrate_solar_absorptance", "solar_arrays[1].substrate_solar_absorptance"]), "基板太阳吸收率对照不是单因素");
expect(ctx.arraySubstrateSolarAbsorptanceOnly.derivedFactor === "array_substrate_solar_absorptance" && ctx.arraySubstrateSolarAbsorptanceOnly.derivedBase === "scheme-a" && ctx.arraySubstrateSolarAbsorptanceOnly.derivedOther === "scheme-array-substrate-solar-absorptance" && ctx.arraySubstrateSolarAbsorptanceOnly.derivedSource === "canonical_bytes", "基板太阳吸收率派生说明不对");
expect(ctx.arraySubstrateSolarAbsorptanceOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "基板太阳吸收率单因素没有使用主对照的同一组样本时刻");
expect(ctx.arraySubstrateSolarAbsorptanceOnly.scientificStatus === "unverified" && ctx.arraySubstrateSolarAbsorptanceOnly.outputMarking === "simulated", "基板太阳吸收率对照的标记不对");
expect(ctx.arraySubstrateSolarAbsorptanceOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "基板太阳吸收率账本不是纯瓦特或温度账");
expect(ctx.arraySubstrateSolarAbsorptanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "基板太阳吸收率里不变的量没有按命令行列出");
const arraySubstrateGeneration = ctx.arraySubstrateSolarAbsorptanceOnly.ledger.find((item) => item.name === "array_generation_w");
const arraySubstrateMargin = ctx.arraySubstrateSolarAbsorptanceOnly.ledger.find((item) => item.name === "power_margin_w");
const arraySubstrateAux = ctx.arraySubstrateSolarAbsorptanceOnly.auxiliary.find((item) => item.name === "generated_power_w");
const arraySubstrateBus = ctx.arraySubstrateSolarAbsorptanceOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(arraySubstrateGeneration?.difference.raw === "0.000000" && arraySubstrateGeneration.schemeA.raw === "43.728951" && arraySubstrateGeneration.schemeB.raw === "43.728951", "基板太阳吸收率改变了帆板发电");
expect(arraySubstrateMargin?.difference.raw === "0.000000" && arraySubstrateMargin.schemeA.raw === "13.728951" && arraySubstrateMargin.schemeB.raw === "13.728951", "基板太阳吸收率改变了功率裕度");
expect(arraySubstrateAux?.difference.raw === "0.000000" && arraySubstrateAux.marking === "simulated", "辅助发电被基板太阳吸收率改动");
expect(arraySubstrateBus?.difference.raw === "0.000000" && arraySubstrateBus.schemeA.raw === "30.000000" && arraySubstrateBus.marking === "simulated", "基板太阳吸收率改动了合成后的轨道平均负载");
expect(
  arraySubstrateGeneration !== undefined && differenceText(unchangedNames(ctx.arraySubstrateSolarAbsorptanceOnly.unchangedQuantities), "array_generation_w", arraySubstrateGeneration.difference) === "不变",
  "差值为 0 的帆板发电没有写成不变",
);
const arraySubstrateLow = ctx.arraySubstrateSolarAbsorptanceOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const arraySubstrateHigh = ctx.arraySubstrateSolarAbsorptanceOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(arraySubstrateLow?.marking === "simulated" && arraySubstrateLow.unit === "K" && arraySubstrateLow.schemeA.raw === "305.188877" && arraySubstrateLow.schemeB.raw === "311.167843" && arraySubstrateLow.difference.raw === "5.978967", "基板太阳吸收率的温度低值没有出现命令行给出的差值");
expect(arraySubstrateHigh?.marking === "simulated" && arraySubstrateHigh.unit === "K" && arraySubstrateHigh.schemeA.raw === "305.188877" && arraySubstrateHigh.schemeB.raw === "311.167843" && arraySubstrateHigh.difference.raw === "5.978967", "基板太阳吸收率的温度高值没有出现命令行给出的差值");
expect(ctx.arraySubstrateSolarAbsorptanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "基板太阳吸收率改变了地影焦耳");
const arraySubstrateUnchanged = unchangedNames(ctx.arraySubstrateSolarAbsorptanceOnly.unchangedQuantities);
for (const name of arraySubstrateUnchanged) {
  const found = findQuantity(ctx.arraySubstrateSolarAbsorptanceOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(arraySubstrateUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(arraySubstrateUnchanged, "array_temperature_envelope_low_k") === false && isListedUnchanged(arraySubstrateUnchanged, "array_temperature_envelope_high_k") === false, "有差值的温度包络被列入不变的量");
expect(isListedUnchanged(arraySubstrateUnchanged, "array_generation_w") === true && isListedUnchanged(arraySubstrateUnchanged, "power_margin_w") === true, "差值为 0 的发电或功率裕度没有列入不变的量");
expect(isListedUnchanged(arraySubstrateUnchanged, "illumination_sunlit_fraction") === false && isListedUnchanged(arraySubstrateUnchanged, "eclipse_duration_s") === false && isListedUnchanged(arraySubstrateUnchanged, "orbit_altitude_m") === false && isListedUnchanged(arraySubstrateUnchanged, "bus_load_w") === false, "差值为 0 的日照分数、地影时长、高度或合成负载被改写成不变");
const arraySubstrateSun = ctx.arraySubstrateSolarAbsorptanceOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const arraySubstrateEclipse = ctx.arraySubstrateSolarAbsorptanceOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(
  arraySubstrateSun !== undefined && arraySubstrateSun.difference.raw === "0.000000" && differenceText(arraySubstrateUnchanged, "illumination_sunlit_fraction", arraySubstrateSun.difference) === "0",
  "未被点名的日照分数 0 被改写成了不变",
);
expect(
  arraySubstrateEclipse !== undefined && arraySubstrateEclipse.difference.raw === "0.000000" && differenceText(arraySubstrateUnchanged, "eclipse_duration_s", arraySubstrateEclipse.difference) === "0",
  "未被点名的地影时长 0 被改写成了不变",
);
const arraySubstratePower = ctx.arraySubstrateSolarAbsorptanceOnly.domains.find((item) => item.model === "power");
expect(arraySubstratePower?.text.includes("shared solar-array substrate_solar_absorptance does not scale electrical generation") === true, "电源适用域没有写明基板太阳吸收率不进入发电");
const arraySubstrateThermal = ctx.arraySubstrateSolarAbsorptanceOnly.domains.find((item) => item.model === "thermal");
expect(arraySubstrateThermal?.text.includes("array_substrate_solar_absorptance changes only that shared substrate_solar_absorptance") === true && arraySubstrateThermal.text.includes("does not enter electrical generation") === true && arraySubstrateThermal.text.includes("not a scientifically accepted input") === true && arraySubstrateThermal.text.includes("no view factor") === true && arraySubstrateThermal.text.includes("no multi-node thermal network") === true, "热适用域没有写明基板太阳吸收率进入直射残差");
expect(ctx.arraySubstrateSolarAbsorptanceOnly.notes.some((note) => note.includes("仅发电表面共同的基板太阳吸收率发生变化") && note.includes("不进入帆板发电") && note.includes("至少 1 K")), "输出没有写明基板太阳吸收率的发表门槛");
expect(ctx.eclipseLoadOnly.differenceClass === "single_factor" && ctx.eclipseLoadOnly.singleFactor === "assumptions.eclipse_load_w.value" && JSON.stringify(ctx.eclipseLoadOnly.changedInputs) === JSON.stringify(["assumptions.eclipse_load_w.value"]), "地影负载对照不是单因素");
expect(ctx.eclipseLoadOnly.derivedFactor === "eclipse_load" && ctx.eclipseLoadOnly.derivedBase === "scheme-b" && ctx.eclipseLoadOnly.derivedOther === "scheme-eclipse-load" && ctx.eclipseLoadOnly.derivedSource === "canonical_bytes", "地影负载派生说明不对");
expect(ctx.eclipseLoadOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "地影负载单因素没有使用主对照的同一组样本时刻");
expect(ctx.eclipseLoadOnly.scientificStatus === "unverified" && ctx.eclipseLoadOnly.outputMarking === "simulated", "地影负载对照的标记不对");
expect(ctx.eclipseLoadOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "地影负载账本不是纯瓦特或温度账");
expect(ctx.eclipseLoadOnly.unchangedQuantities === "array_generation_w generated_power_w array_temperature_envelope_high_k eclipse_generation_energy_j battery_usable_energy_j", "地影负载里不变的量没有按命令行列出");
const eclipseLoadDuration = ctx.eclipseLoadOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(eclipseLoadDuration?.difference.raw === "0.000000" && eclipseLoadDuration.schemeA.raw === "2062.580341", "发表用的地影负载对照初态地影时长不是大于 0 的命令行原文");
const eclipseLoadJ = ctx.eclipseLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const eclipseMarginJ = ctx.eclipseLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
const eclipseGenJ = ctx.eclipseLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
expect(eclipseLoadJ?.schemeA.raw === "61877.410238" && eclipseLoadJ.schemeB.raw === "123754.820476" && eclipseLoadJ.difference.raw === "61877.410238" && eclipseLoadJ.marking === "simulated" && eclipseLoadJ.unit === "J", "地影负载抽取没有出现命令行给出的差值");
expect(eclipseMarginJ?.schemeA.raw === "-18677.410238" && eclipseMarginJ.schemeB.raw === "-80554.820476" && eclipseMarginJ.difference.raw === "-61877.410238" && eclipseMarginJ.marking === "simulated", "地影能量余量没有出现命令行给出的差值");
expect(eclipseGenJ?.difference.raw === "0.000000", "地影发电被地影负载改动");
expect(
  eclipseLoadJ !== undefined && differenceText(unchangedNames(ctx.eclipseLoadOnly.unchangedQuantities), "eclipse_load_energy_j", eclipseLoadJ.difference) === "61877.410238",
  "地影负载抽取的差值被写成了不变",
);
expect(
  eclipseMarginJ !== undefined && differenceText(unchangedNames(ctx.eclipseLoadOnly.unchangedQuantities), "eclipse_energy_margin_j", eclipseMarginJ.difference) === "-61877.410238",
  "地影能量余量的差值被写成了不变",
);
const eclipseLoadGeneration = ctx.eclipseLoadOnly.ledger.find((item) => item.name === "array_generation_w");
const eclipseLoadMargin = ctx.eclipseLoadOnly.ledger.find((item) => item.name === "power_margin_w");
expect(eclipseLoadGeneration?.difference.raw === "0.000000" && eclipseLoadGeneration.schemeA.raw === "10.774676", "地影负载改变了帆板发电");
expect(eclipseLoadMargin?.difference.raw === "-10.666254" && eclipseLoadMargin.schemeA.raw === "-19.225324" && eclipseLoadMargin.schemeB.raw === "-29.891577" && eclipseLoadMargin.role === "system_total", "地影负载没有通过合成负载改动功率裕度");
const eclipseLoadLow = ctx.eclipseLoadOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const eclipseLoadHigh = ctx.eclipseLoadOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(eclipseLoadLow?.difference.raw === "14.665652" && eclipseLoadLow.schemeA.raw === "205.973620" && eclipseLoadLow.schemeB.raw === "220.639272", "地影负载的温度低值没有按合成负载写出");
expect(eclipseLoadHigh?.difference.raw === "6.608832" && eclipseLoadHigh.schemeA.raw === "275.017099" && eclipseLoadHigh.schemeB.raw === "281.625931", "地影负载的温度高值没有按合成负载写出");
const eclipseLoadBus = ctx.eclipseLoadOnly.auxiliary.find((item) => item.name === "bus_load_w");
expect(eclipseLoadBus?.marking === "simulated" && eclipseLoadBus.schemeA.raw === "30.000000" && eclipseLoadBus.schemeB.raw === "40.666254" && eclipseLoadBus.difference.raw === "10.666254", "地影负载没有改动合成后的轨道平均负载");
const eclipseLoadUnchanged = unchangedNames(ctx.eclipseLoadOnly.unchangedQuantities);
for (const name of eclipseLoadUnchanged) {
  const found = findQuantity(ctx.eclipseLoadOnly, name);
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
}