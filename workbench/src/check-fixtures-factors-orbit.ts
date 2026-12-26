import type { CheckFixturesContext } from "./check-fixtures-shared.ts";
import { expect } from "./check-fixtures-shared.ts";
import { differenceText, findQuantity, isListedUnchanged, unchangedNames } from "./partition.ts";

export function runCheckFixturesFactorsOrbit(ctx: CheckFixturesContext): void {
expect(ctx.altitude.differenceClass === "single_factor" && ctx.altitude.singleFactor === "orbit.altitude_m.value" && JSON.stringify(ctx.altitude.changedInputs) === JSON.stringify(["orbit.altitude_m.value"]), "高度对照不是单因素");
expect(ctx.ltanOnly.differenceClass === "single_factor" && ctx.ltanOnly.singleFactor === "orbit.nodal_local_time_h.value" && JSON.stringify(ctx.ltanOnly.changedInputs) === JSON.stringify(["orbit.nodal_local_time_h.value"]), "LTAN 对照不是单因素");
expect(ctx.altitude.derivedFactor === "altitude" && ctx.altitude.derivedBase === "scheme-a" && ctx.altitude.derivedOther === "scheme-b" && ctx.altitude.derivedSource === "canonical_bytes", "高度派生说明不对");
expect(ctx.ltanOnly.derivedFactor === "ltan" && ctx.ltanOnly.derivedSource === "canonical_bytes", "LTAN 派生说明不对");
expect(ctx.altitude.schemeB.frozenIdentity === ctx.altitude.schemeB.sourceSha256 && ctx.ltanOnly.schemeB.frozenIdentity === ctx.ltanOnly.schemeB.sourceSha256, "派生方案的源哈希应等于其规范字节的冻结身份");
expect(ctx.altitude.sampleTimesSha256 === ctx.parsed.sampleTimesSha256 && ctx.ltanOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "单因素对照没有使用主对照的同一组样本时刻");
const altitudeRow = ctx.altitude.rows.find((item) => item.name === "orbit_altitude_m");
const altitudeLtan = ctx.altitude.rows.find((item) => item.name === "nodal_local_time_h");
expect(altitudeRow?.difference.raw === "100000.000000" && altitudeLtan?.difference.raw === "0.000000", "高度单因素把 LTAN 也改了");
const ltanAltitude = ctx.ltanOnly.rows.find((item) => item.name === "orbit_altitude_m");
const ltanRow = ctx.ltanOnly.rows.find((item) => item.name === "nodal_local_time_h");
expect(ltanAltitude?.difference.raw === "0.000000" && ltanRow?.difference.raw === "4.500000", "LTAN 单因素把高度也改了");
expect(ctx.altitude.scientificStatus === "unverified" && ctx.ltanOnly.outputMarking === "simulated", "单因素对照的标记不对");
expect(ctx.altitude.ledger.every((row) => row.marking === "simulated") && ctx.ltanOnly.ledger.every((row) => row.marking === "simulated"), "单因素账本不是 simulated");
expect(ctx.attitudeOnly.differenceClass === "single_factor" && ctx.attitudeOnly.singleFactor === "assumptions.attitude_mode.mode" && JSON.stringify(ctx.attitudeOnly.changedInputs) === JSON.stringify(["assumptions.attitude_mode.mode"]), "姿态对照不是单因素");
expect(ctx.attitudeOnly.derivedFactor === "attitude" && ctx.attitudeOnly.derivedBase === "scheme-a" && ctx.attitudeOnly.derivedOther === "scheme-attitude" && ctx.attitudeOnly.derivedSource === "canonical_bytes", "姿态派生说明不对");
expect(ctx.attitudeOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "姿态单因素没有使用主对照的同一组样本时刻");
expect(ctx.attitudeOnly.scientificStatus === "unverified" && ctx.attitudeOnly.outputMarking === "simulated", "姿态对照的标记不对");
expect(ctx.attitudeOnly.ledger.every((row) => row.marking === "simulated"), "姿态账本不是 simulated");
const attitudeAltitude = ctx.attitudeOnly.rows.find((item) => item.name === "orbit_altitude_m");
const attitudeLtan = ctx.attitudeOnly.rows.find((item) => item.name === "nodal_local_time_h");
const attitudeSun = ctx.attitudeOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const attitudeEclipse = ctx.attitudeOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(attitudeAltitude?.difference.raw === "0.000000" && attitudeLtan?.difference.raw === "0.000000", "姿态单因素改了轨道输入");
expect(attitudeSun?.difference.raw === "0.000000" && attitudeEclipse?.difference.raw === "0.000000", "姿态模式改变了光照或地影");
const attitudeGeneration = ctx.attitudeOnly.ledger.find((item) => item.name === "array_generation_w");
const attitudeMargin = ctx.attitudeOnly.ledger.find((item) => item.name === "power_margin_w");
expect(attitudeGeneration?.role === "power_port" && attitudeGeneration.sign === "positive_supply" && attitudeGeneration.difference.present && attitudeGeneration.difference.raw !== "0.000000", "姿态模式没有改变账本发电");
expect(attitudeMargin?.role === "system_total" && attitudeMargin.difference.raw === attitudeGeneration?.difference.raw, "姿态模式的功率裕度差不是发电差");
expect(
  attitudeGeneration !== undefined && differenceText(unchangedNames(ctx.attitudeOnly.unchangedQuantities), "array_generation_w", attitudeGeneration.difference) !== "不变",
  "姿态发电的差值被写成了不变",
);
expect(ctx.arrayPointingOnly.differenceClass === "single_factor" && ctx.arrayPointingOnly.singleFactor === "assumptions.array_pointing.mode" && JSON.stringify(ctx.arrayPointingOnly.changedInputs) === JSON.stringify(["assumptions.array_pointing.mode"]), "帆板指向对照不是单因素");
expect(ctx.arrayPointingOnly.derivedFactor === "array_pointing" && ctx.arrayPointingOnly.derivedBase === "scheme-a" && ctx.arrayPointingOnly.derivedOther === "scheme-array-pointing" && ctx.arrayPointingOnly.derivedSource === "canonical_bytes", "帆板指向派生说明不对");
expect(ctx.arrayPointingOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "帆板指向单因素没有使用主对照的同一组样本时刻");
expect(ctx.arrayPointingOnly.scientificStatus === "unverified" && ctx.arrayPointingOnly.outputMarking === "simulated", "帆板指向对照的标记不对");
expect(ctx.arrayPointingOnly.ledger.every((row) => row.marking === "simulated"), "帆板指向账本不是 simulated");
const pointingAltitude = ctx.arrayPointingOnly.rows.find((item) => item.name === "orbit_altitude_m");
const pointingLtan = ctx.arrayPointingOnly.rows.find((item) => item.name === "nodal_local_time_h");
const pointingSun = ctx.arrayPointingOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const pointingEclipse = ctx.arrayPointingOnly.rows.find((item) => item.name === "eclipse_duration_s");
expect(pointingAltitude?.difference.raw === "0.000000" && pointingLtan?.difference.raw === "0.000000", "帆板指向单因素改了轨道输入");
expect(pointingSun?.difference.raw === "0.000000" && pointingEclipse?.difference.raw === "0.000000", "帆板指向改变了光照或地影");
const pointingGeneration = ctx.arrayPointingOnly.ledger.find((item) => item.name === "array_generation_w");
const pointingMargin = ctx.arrayPointingOnly.ledger.find((item) => item.name === "power_margin_w");
expect(pointingGeneration?.role === "power_port" && pointingGeneration.sign === "positive_supply" && pointingGeneration.difference.present && pointingGeneration.difference.raw !== "0.000000", "帆板指向没有改变账本发电");
expect(pointingMargin?.role === "system_total" && pointingMargin.difference.raw === pointingGeneration?.difference.raw, "帆板指向的功率裕度差不是发电差");
const pointingDomain = ctx.arrayPointingOnly.domains.find((item) => item.model === "array_pointing");
expect(pointingDomain?.text.includes("body_fixed") === true && pointingDomain.text.includes("sun_facing") === true, "帆板指向适用域没有写明模式词");
expect(ctx.batteryOnly.differenceClass === "single_factor" && ctx.batteryOnly.singleFactor === "assumptions.battery.energy_capacity_j.value" && JSON.stringify(ctx.batteryOnly.changedInputs) === JSON.stringify(["assumptions.battery.energy_capacity_j.value"]), "蓄电池对照不是单因素");
expect(ctx.batteryOnly.derivedFactor === "battery_capacity" && ctx.batteryOnly.derivedBase === "scheme-b" && ctx.batteryOnly.derivedOther === "scheme-battery" && ctx.batteryOnly.derivedSource === "canonical_bytes", "蓄电池派生说明不对");
expect(ctx.batteryOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "蓄电池单因素没有使用主对照的同一组样本时刻");
expect(ctx.batteryOnly.scientificStatus === "unverified" && ctx.batteryOnly.outputMarking === "simulated", "蓄电池对照的标记不对");
expect(ctx.batteryOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "蓄电池账本不是纯瓦特账");
const batteryAltitude = ctx.batteryOnly.rows.find((item) => item.name === "orbit_altitude_m");
const batteryLtan = ctx.batteryOnly.rows.find((item) => item.name === "nodal_local_time_h");
const batterySun = ctx.batteryOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const batteryEclipse = ctx.batteryOnly.rows.find((item) => item.name === "eclipse_duration_s");
const batteryMargin = ctx.batteryOnly.rows.find((item) => item.name === "power_margin_w");
expect(batteryAltitude?.difference.raw === "0.000000" && batteryLtan?.difference.raw === "0.000000", "蓄电池单因素改了轨道输入");
expect(batterySun?.difference.raw === "0.000000" && batteryEclipse?.difference.raw === "0.000000", "蓄电池容量改变了光照或地影时长");
expect(batteryMargin?.difference.raw === "0.000000", "蓄电池容量改变了瓦特功率裕度");
const batteryLoadJ = ctx.batteryOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const batteryGenJ = ctx.batteryOnly.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
const batteryMarginJ = ctx.batteryOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
expect(batteryLoadJ?.difference.raw === "0.000000" && batteryGenJ?.schemeA.raw === "0.000000" && batteryGenJ.schemeB.raw === "0.000000", "蓄电池单因素改变了地影抽取或发电");
expect(batteryMarginJ?.difference.present === true && batteryMarginJ.difference.raw !== "0.000000", "蓄电池容量没有改变地影焦耳余量");
expect(
  batteryMarginJ !== undefined && differenceText(unchangedNames(ctx.batteryOnly.unchangedQuantities), "eclipse_energy_margin_j", batteryMarginJ.difference) !== "不变",
  "蓄电池余量的变化被写成了不变",
);
expect(ctx.batteryOnly.eclipseVerdictA === "deficit" && ctx.batteryOnly.eclipseVerdictB === "carries", "蓄电池单因素没有从亏缺变成可以携带");
expect(ctx.batteryOnly.eclipseEnergy.every((row) => row.unit === "J" && row.role === "eclipse_joule" && row.sign === "not_in_power_total" && row.marking === "simulated"), "蓄电池地影焦耳合同不对");
const batteryDomain = ctx.batteryOnly.domains.find((item) => item.model === "battery");
expect(batteryDomain?.text.includes("not added to power_margin_w") === true && batteryDomain.text.includes("eclipse samples to 0 W") === true, "蓄电池适用域没有写明焦耳不进瓦特合计");
expect(ctx.batteryUsableFractionOnly.differenceClass === "single_factor" && ctx.batteryUsableFractionOnly.singleFactor === "assumptions.battery.usable_fraction.value" && JSON.stringify(ctx.batteryUsableFractionOnly.changedInputs) === JSON.stringify(["assumptions.battery.usable_fraction.value"]), "可用比例对照不是单因素");
expect(ctx.batteryUsableFractionOnly.derivedFactor === "battery_usable_fraction" && ctx.batteryUsableFractionOnly.derivedBase === "scheme-b" && ctx.batteryUsableFractionOnly.derivedOther === "scheme-battery-usable-fraction" && ctx.batteryUsableFractionOnly.derivedSource === "canonical_bytes", "可用比例派生说明不对");
expect(ctx.batteryUsableFractionOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "可用比例单因素没有使用主对照的同一组样本时刻");
expect(ctx.batteryUsableFractionOnly.scientificStatus === "unverified" && ctx.batteryUsableFractionOnly.outputMarking === "simulated", "可用比例对照的标记不对");
expect(ctx.batteryUsableFractionOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "可用比例账本不是纯瓦特账");
expect(ctx.batteryUsableFractionOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j", "可用比例里不变的量没有按命令行列出");
const usableFractionGeneration = ctx.batteryUsableFractionOnly.ledger.find((item) => item.name === "array_generation_w");
const usableFractionMargin = ctx.batteryUsableFractionOnly.ledger.find((item) => item.name === "power_margin_w");
const usableFractionLow = ctx.batteryUsableFractionOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const usableFractionHigh = ctx.batteryUsableFractionOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const usableFractionLoad = ctx.batteryUsableFractionOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const usableFractionGen = ctx.batteryUsableFractionOnly.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
const usableFractionUsable = ctx.batteryUsableFractionOnly.eclipseEnergy.find((item) => item.name === "battery_usable_energy_j");
const usableFractionEnergyMargin = ctx.batteryUsableFractionOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
expect(usableFractionGeneration?.schemeA.raw === "10.774676" && usableFractionGeneration.schemeB.raw === "10.774676" && usableFractionGeneration.difference.raw === "0.000000", "可用比例改变了发电");
expect(usableFractionMargin?.schemeA.raw === "-19.225324" && usableFractionMargin.schemeB.raw === "-19.225324" && usableFractionMargin.difference.raw === "0.000000", "可用比例改变了功率裕度");
expect(usableFractionLow?.schemeA.raw === "205.973620" && usableFractionLow.difference.raw === "0.000000" && usableFractionLow.marking === "simulated", "可用比例改变了温度低值");
expect(usableFractionHigh?.schemeA.raw === "275.017099" && usableFractionHigh.difference.raw === "0.000000" && usableFractionHigh.marking === "simulated", "可用比例改变了温度高值");
expect(usableFractionLoad?.schemeA.raw === "61877.410238" && usableFractionLoad.difference.raw === "0.000000" && usableFractionGen?.schemeA.raw === "0.000000" && usableFractionGen.difference.raw === "0.000000", "可用比例改变了地影抽取或发电");
expect(usableFractionUsable?.schemeA.raw === "43200.000000" && usableFractionUsable.schemeB.raw === "27000.000000" && usableFractionUsable.difference.raw === "-16200.000000" && usableFractionUsable.marking === "simulated", "可用能量没有出现命令行给出的差值");
expect(usableFractionEnergyMargin?.schemeA.raw === "-18677.410238" && usableFractionEnergyMargin.schemeB.raw === "-34877.410238" && usableFractionEnergyMargin.difference.raw === "-16200.000000" && usableFractionEnergyMargin.marking === "simulated", "地影能量余量没有出现命令行给出的差值");
expect(ctx.batteryUsableFractionOnly.eclipseVerdictA === "deficit" && ctx.batteryUsableFractionOnly.eclipseVerdictB === "deficit", "可用比例对照的地影结论不对");
const usableFractionUnchanged = unchangedNames(ctx.batteryUsableFractionOnly.unchangedQuantities);
for (const name of ["illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"]) {
  expect(isListedUnchanged(usableFractionUnchanged, name) === false, `${name} 差值为 0 时也不改写成不变`);
}
expect(
  usableFractionUsable !== undefined && differenceText(usableFractionUnchanged, "battery_usable_energy_j", usableFractionUsable.difference) === "-16200",
  "可用能量的差值被写成了不变",
);
expect(ctx.batteryUsableFractionOnly.notes.some((note) => note.includes("仅蓄电池可用比例发生变化") && note.includes("不是充放电效率")), "输出没有写明可用比例只进入可用能量");
const usableFractionDomain = ctx.batteryUsableFractionOnly.domains.find((item) => item.model === "battery");
expect(usableFractionDomain?.text.includes("battery_usable_fraction changes only assumptions.battery.usable_fraction.value") === true && usableFractionDomain.text.includes("does not enter the watt ledger or the temperature envelope") === true, "蓄电池适用域没有写明可用比例已经进入可用能量");
expect(ctx.batteryChargeDischargeEfficiencyOnly.differenceClass === "single_factor" && ctx.batteryChargeDischargeEfficiencyOnly.singleFactor === "assumptions.battery.charge_discharge_efficiency.value" && JSON.stringify(ctx.batteryChargeDischargeEfficiencyOnly.changedInputs) === JSON.stringify(["assumptions.battery.charge_discharge_efficiency.value"]), "充放电效率对照不是单因素");
expect(ctx.batteryChargeDischargeEfficiencyOnly.derivedFactor === "battery_charge_discharge_efficiency" && ctx.batteryChargeDischargeEfficiencyOnly.derivedBase === "scheme-a" && ctx.batteryChargeDischargeEfficiencyOnly.derivedOther === "scheme-battery-charge-discharge-efficiency" && ctx.batteryChargeDischargeEfficiencyOnly.derivedSource === "canonical_bytes", "充放电效率派生说明不对");
expect(ctx.batteryChargeDischargeEfficiencyOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "充放电效率单因素没有使用主对照的同一组样本时刻");
expect(ctx.batteryChargeDischargeEfficiencyOnly.scientificStatus === "unverified" && ctx.batteryChargeDischargeEfficiencyOnly.outputMarking === "simulated", "充放电效率对照的标记不对");
expect(ctx.batteryChargeDischargeEfficiencyOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "充放电效率账本不是纯瓦特账");
expect(ctx.batteryChargeDischargeEfficiencyOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j", "充放电效率里不变的量没有按命令行列出");
const efficiencyGeneration = ctx.batteryChargeDischargeEfficiencyOnly.ledger.find((item) => item.name === "array_generation_w");
const efficiencyMargin = ctx.batteryChargeDischargeEfficiencyOnly.ledger.find((item) => item.name === "power_margin_w");
const efficiencyLow = ctx.batteryChargeDischargeEfficiencyOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const efficiencyHigh = ctx.batteryChargeDischargeEfficiencyOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const efficiencyLoad = ctx.batteryChargeDischargeEfficiencyOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const efficiencyGen = ctx.batteryChargeDischargeEfficiencyOnly.eclipseEnergy.find((item) => item.name === "eclipse_generation_energy_j");
const efficiencyUsable = ctx.batteryChargeDischargeEfficiencyOnly.eclipseEnergy.find((item) => item.name === "battery_usable_energy_j");
const efficiencyEnergyMargin = ctx.batteryChargeDischargeEfficiencyOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
expect(efficiencyGeneration?.schemeA.raw === "43.728951" && efficiencyGeneration.schemeB.raw === "43.728951" && efficiencyGeneration.difference.raw === "0.000000", "充放电效率改变了发电");
expect(efficiencyMargin?.schemeA.raw === "13.728951" && efficiencyMargin.schemeB.raw === "13.728951" && efficiencyMargin.difference.raw === "0.000000", "充放电效率改变了功率裕度");
expect(efficiencyLow?.schemeA.raw === "255.729250" && efficiencyLow.difference.raw === "0.000000" && efficiencyLow.marking === "simulated", "充放电效率改变了温度低值");
expect(efficiencyHigh?.schemeA.raw === "260.176601" && efficiencyHigh.difference.raw === "0.000000" && efficiencyHigh.marking === "simulated", "充放电效率改变了温度高值");
expect(efficiencyLoad?.schemeA.raw === "0.000000" && efficiencyLoad.difference.raw === "0.000000" && efficiencyGen?.schemeA.raw === "0.000000" && efficiencyGen.difference.raw === "0.000000", "充放电效率改变了地影抽取或发电");
expect(efficiencyUsable?.schemeA.raw === "43200.000000" && efficiencyUsable.schemeB.raw === "34560.000000" && efficiencyUsable.difference.raw === "-8640.000000" && efficiencyUsable.marking === "simulated", "充放电效率没有让可用能量出现命令行给出的差值");
expect(efficiencyEnergyMargin?.schemeA.raw === "43200.000000" && efficiencyEnergyMargin.schemeB.raw === "34560.000000" && efficiencyEnergyMargin.difference.raw === "-8640.000000" && efficiencyEnergyMargin.marking === "simulated", "充放电效率没有让地影能量余量出现命令行给出的差值");
expect(ctx.batteryChargeDischargeEfficiencyOnly.eclipseVerdictA === "carries" && ctx.batteryChargeDischargeEfficiencyOnly.eclipseVerdictB === "carries", "充放电效率对照的地影结论不对");
const efficiencyUnchanged = unchangedNames(ctx.batteryChargeDischargeEfficiencyOnly.unchangedQuantities);
for (const name of ["illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"]) {
  expect(isListedUnchanged(efficiencyUnchanged, name) === false, `${name} 差值为 0 时也不改写成不变`);
}
expect(
  efficiencyUsable !== undefined && differenceText(efficiencyUnchanged, "battery_usable_energy_j", efficiencyUsable.difference) === "-8640",
  "可用能量的差值被写成了不变",
);
expect(ctx.batteryChargeDischargeEfficiencyOnly.notes.some((note) => note.includes("仅蓄电池充放电效率发生变化") && note.includes("合成一个因素") && note.includes("至少 1 J")), "输出没有写明充放电效率只进入可用能量");
const efficiencyDomain = ctx.batteryChargeDischargeEfficiencyOnly.domains.find((item) => item.model === "battery");
expect(efficiencyDomain?.text.includes("battery_charge_discharge_efficiency changes only assumptions.battery.charge_discharge_efficiency.value") === true && efficiencyDomain.text.includes("one shared factor on usable energy") === true && efficiencyDomain.text.includes("at least 1 J") === true, "蓄电池适用域没有写明充放电效率已经进入可用能量");
expect(ctx.radiatorOnly.differenceClass === "single_factor" && ctx.radiatorOnly.singleFactor === "radiators[0].width_m" && JSON.stringify(ctx.radiatorOnly.changedInputs) === JSON.stringify(["radiators[0].width_m"]), "散热面积对照不是单因素");
expect(ctx.radiatorOnly.derivedFactor === "radiator_area" && ctx.radiatorOnly.derivedBase === "scheme-a" && ctx.radiatorOnly.derivedOther === "scheme-radiator" && ctx.radiatorOnly.derivedSource === "canonical_bytes", "散热面积派生说明不对");
expect(ctx.radiatorOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "散热面积单因素没有使用主对照的同一组样本时刻");
expect(ctx.radiatorOnly.scientificStatus === "unverified" && ctx.radiatorOnly.outputMarking === "simulated", "散热面积对照的标记不对");
expect(ctx.radiatorOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "散热面积账本不是纯瓦特或温度账");
expect(ctx.radiatorOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "不变的量没有按命令行列出");
const radiatorLow = ctx.radiatorOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const radiatorHigh = ctx.radiatorOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(radiatorLow?.marking === "simulated" && radiatorLow.unit === "K" && radiatorLow.difference.raw === "-25.231660", "温度低值没有出现命令行给出的差值");
expect(radiatorHigh?.marking === "simulated" && radiatorHigh.unit === "K" && radiatorHigh.difference.raw === "-21.165579", "温度高值没有出现命令行给出的差值");
const radiatorGeneration = ctx.radiatorOnly.ledger.find((item) => item.name === "array_generation_w");
const radiatorMargin = ctx.radiatorOnly.ledger.find((item) => item.name === "power_margin_w");
expect(radiatorGeneration?.difference.raw === "0.000000" && radiatorMargin?.difference.raw === "0.000000", "散热面积改变了发电或功率裕度");
expect(ctx.radiatorOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "散热面积改变了地影焦耳");
expect(ctx.radiatorOnly.notes.some((note) => note.includes("差值为 0，不是变化")), "输出没有写明不变的量不是变化");
const radiatorDomain = ctx.radiatorOnly.domains.find((item) => item.model === "thermal");
expect(radiatorDomain?.text.includes("width_m times height_m") === true && radiatorDomain.text.includes("the array node owns solar-array planforms") === true && radiatorDomain.text.includes("the two nodes do not exchange heat") === true && radiatorDomain.text.includes("no finite-element model") === true, "热适用域没有写明面积和单节点包络");
expect(ctx.arrayAreaOnly.differenceClass === "single_factor" && ctx.arrayAreaOnly.singleFactor === "solar_arrays.width_m" && JSON.stringify(ctx.arrayAreaOnly.changedInputs) === JSON.stringify(["solar_arrays[0].width_m", "solar_arrays[1].width_m"]), "帆板面积对照不是单因素");
expect(ctx.arrayAreaOnly.derivedFactor === "array_area" && ctx.arrayAreaOnly.derivedBase === "scheme-a" && ctx.arrayAreaOnly.derivedOther === "scheme-array-area" && ctx.arrayAreaOnly.derivedSource === "canonical_bytes", "帆板面积派生说明不对");
expect(ctx.arrayAreaOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "帆板面积单因素没有使用主对照的同一组样本时刻");
expect(ctx.arrayAreaOnly.scientificStatus === "unverified" && ctx.arrayAreaOnly.outputMarking === "simulated", "帆板面积对照的标记不对");
expect(ctx.arrayAreaOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "帆板面积账本不是纯瓦特或温度账");
expect(ctx.arrayAreaOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "帆板面积里不变的量没有按命令行列出");
const arrayAreaGeneration = ctx.arrayAreaOnly.ledger.find((item) => item.name === "array_generation_w");
const arrayAreaMargin = ctx.arrayAreaOnly.ledger.find((item) => item.name === "power_margin_w");
const arrayAreaAux = ctx.arrayAreaOnly.auxiliary.find((item) => item.name === "generated_power_w");
expect(arrayAreaGeneration?.difference.raw === "43.728951" && arrayAreaGeneration.schemeA.raw === "43.728951" && arrayAreaGeneration.schemeB.raw === "87.457903", "帆板发电没有出现命令行给出的差值");
expect(arrayAreaMargin?.difference.raw === "43.728951" && arrayAreaMargin.schemeA.raw === "13.728951" && arrayAreaMargin.schemeB.raw === "57.457903", "功率裕度没有出现命令行给出的差值");
expect(arrayAreaAux?.difference.raw === "43.728951" && arrayAreaAux.marking === "simulated", "辅助发电没有出现命令行给出的差值");
expect(
  arrayAreaGeneration !== undefined && differenceText(unchangedNames(ctx.arrayAreaOnly.unchangedQuantities), "array_generation_w", arrayAreaGeneration.difference) === "43.728951",
  "帆板发电的差值被写成了不变",
);
const arrayAreaLow = ctx.arrayAreaOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const arrayAreaHigh = ctx.arrayAreaOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(arrayAreaLow?.marking === "simulated" && arrayAreaLow.unit === "K" && arrayAreaLow.difference.raw === "0.000000", "温度低值没有出现命令行给出的差值");
expect(arrayAreaHigh?.marking === "simulated" && arrayAreaHigh.unit === "K" && arrayAreaHigh.difference.raw === "0.000000", "温度高值没有出现命令行给出的差值");
expect(ctx.arrayAreaOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "帆板面积改变了地影焦耳");
const arrayAreaUnchanged = unchangedNames(ctx.arrayAreaOnly.unchangedQuantities);
for (const name of arrayAreaUnchanged) {
  const found = findQuantity(ctx.arrayAreaOnly, name);
  expect(found !== undefined && found.difference.raw === "0.000000", `${name} 没有命令行差值 0`);
  if (found !== undefined) {
    expect(differenceText(arrayAreaUnchanged, name, found.difference) === "不变", `${name} 应写成不变`);
  }
}
expect(isListedUnchanged(arrayAreaUnchanged, "body_temperature_envelope_low_k") === true && isListedUnchanged(arrayAreaUnchanged, "array_temperature_envelope_low_k") === true, "相消的节点温度没有列入不变的量");
expect(isListedUnchanged(arrayAreaUnchanged, "array_generation_w") === false && isListedUnchanged(arrayAreaUnchanged, "power_margin_w") === false, "发电或功率裕度被列入不变的量");
const arrayAreaPower = ctx.arrayAreaOnly.domains.find((item) => item.model === "power");
expect(arrayAreaPower?.text.includes("width_m times height_m") === true && arrayAreaPower.text.includes("authorized geometric size for generation") === true, "电源适用域没有写明帆板面积");
expect(ctx.arrayCellEfficiencyOnly.differenceClass === "single_factor" && ctx.arrayCellEfficiencyOnly.singleFactor === "solar_arrays.cell_efficiency" && JSON.stringify(ctx.arrayCellEfficiencyOnly.changedInputs) === JSON.stringify(["solar_arrays[0].cell_efficiency", "solar_arrays[1].cell_efficiency"]), "电池效率对照不是单因素");
expect(ctx.arrayCellEfficiencyOnly.derivedFactor === "array_cell_efficiency" && ctx.arrayCellEfficiencyOnly.derivedBase === "scheme-a" && ctx.arrayCellEfficiencyOnly.derivedOther === "scheme-array-cell-efficiency" && ctx.arrayCellEfficiencyOnly.derivedSource === "canonical_bytes", "电池效率派生说明不对");
expect(ctx.arrayEfficiencyTemperatureCoeffOnly.differenceClass === "single_factor" && ctx.arrayEfficiencyTemperatureCoeffOnly.singleFactor === "solar_arrays.efficiency_temperature_coeff_per_k" && JSON.stringify(ctx.arrayEfficiencyTemperatureCoeffOnly.changedInputs) === JSON.stringify(["solar_arrays[0].efficiency_temperature_coeff_per_k", "solar_arrays[1].efficiency_temperature_coeff_per_k"]), "效率温度系数对照不是单因素");
expect(ctx.arrayEfficiencyTemperatureCoeffOnly.derivedFactor === "array_efficiency_temperature_coeff" && ctx.arrayEfficiencyTemperatureCoeffOnly.derivedBase === "scheme-a" && ctx.arrayEfficiencyTemperatureCoeffOnly.derivedOther === "scheme-array-efficiency-temperature-coeff" && ctx.arrayEfficiencyTemperatureCoeffOnly.derivedSource === "canonical_bytes", "效率温度系数派生说明不对");
expect(ctx.arrayEfficiencyTemperatureCoeffOnly.scientificStatus === "unverified" && ctx.arrayEfficiencyTemperatureCoeffOnly.outputMarking === "simulated", "效率温度系数对照的标记不对");
expect(ctx.arrayEfficiencyTemperatureCoeffOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "效率温度系数里不变的量没有按命令行列出");
const temperatureCoeffGeneration = ctx.arrayEfficiencyTemperatureCoeffOnly.ledger.find((item) => item.name === "array_generation_w");
const temperatureCoeffMargin = ctx.arrayEfficiencyTemperatureCoeffOnly.ledger.find((item) => item.name === "power_margin_w");
expect(temperatureCoeffGeneration?.schemeA.raw === "43.728951" && temperatureCoeffGeneration.schemeB.raw === "42.594431" && temperatureCoeffGeneration.difference.raw === "-1.134521", "效率温度系数没有让帆板发电出现命令行给出的差值");
expect(temperatureCoeffMargin?.schemeA.raw === "13.728951" && temperatureCoeffMargin.schemeB.raw === "12.594431" && temperatureCoeffMargin.difference.raw === "-1.134521", "效率温度系数没有让功率裕度出现命令行给出的差值");
const temperatureCoeffLow = ctx.arrayEfficiencyTemperatureCoeffOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const temperatureCoeffHigh = ctx.arrayEfficiencyTemperatureCoeffOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(temperatureCoeffLow?.difference.raw === "0.000000" && temperatureCoeffLow.schemeA.raw === "305.188877" && temperatureCoeffHigh?.difference.raw === "0.000000" && temperatureCoeffHigh.schemeA.raw === "305.188877", "效率温度系数改动了帆板温度");
expect(isListedUnchanged(unchangedNames(ctx.arrayEfficiencyTemperatureCoeffOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(ctx.arrayEfficiencyTemperatureCoeffOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(ctx.arrayEfficiencyTemperatureCoeffOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const temperatureCoeffPower = ctx.arrayEfficiencyTemperatureCoeffOnly.domains.find((item) => item.model === "power");
expect(temperatureCoeffPower?.text.includes("efficiency_temperature_coeff_per_k") === true && temperatureCoeffPower.text.includes("not a DET voltage model") === true, "电源适用域没有写明效率温度系数");
expect(ctx.lineLossOnly.differenceClass === "single_factor" && ctx.lineLossOnly.singleFactor === "assumptions.line_loss_fraction" && JSON.stringify(ctx.lineLossOnly.changedInputs) === JSON.stringify(["assumptions.line_loss_fraction"]), "线损对照不是单因素");
expect(ctx.lineLossOnly.derivedFactor === "line_loss" && ctx.lineLossOnly.derivedBase === "scheme-a" && ctx.lineLossOnly.derivedOther === "scheme-line-loss" && ctx.lineLossOnly.derivedSource === "canonical_bytes", "线损派生说明不对");
expect(ctx.lineLossOnly.scientificStatus === "unverified" && ctx.lineLossOnly.outputMarking === "simulated", "线损对照的标记不对");
expect(ctx.lineLossOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "线损里不变的量没有按命令行列出");
const lineLossGeneration = ctx.lineLossOnly.ledger.find((item) => item.name === "array_generation_w");
const lineLossMargin = ctx.lineLossOnly.ledger.find((item) => item.name === "power_margin_w");
expect(lineLossGeneration?.schemeA.raw === "43.728951" && lineLossGeneration.schemeB.raw === "41.542504" && lineLossGeneration.difference.raw === "-2.186448", "线损没有让帆板发电出现命令行给出的差值");
expect(lineLossMargin?.schemeA.raw === "13.728951" && lineLossMargin.schemeB.raw === "11.542504" && lineLossMargin.difference.raw === "-2.186448", "线损没有让功率裕度出现命令行给出的差值");
const lineLossBodyLow = ctx.lineLossOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const lineLossArrayHigh = ctx.lineLossOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(lineLossBodyLow?.difference.raw === "0.000000" && lineLossBodyLow.schemeA.raw === "255.729250" && lineLossArrayHigh?.difference.raw === "0.000000" && lineLossArrayHigh.schemeA.raw === "305.188877", "线损改动了温度包络");
expect(ctx.lineLossOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "线损改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(ctx.lineLossOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(ctx.lineLossOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(ctx.lineLossOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const lineLossPower = ctx.lineLossOnly.domains.find((item) => item.model === "power");
expect(lineLossPower?.text.includes("line_loss_fraction") === true && lineLossPower.text.includes("not an incidence modifier") === true && lineLossPower.text.includes("efficiency_temperature_coeff_per_k") === true, "电源适用域没有写明线损或效率温度系数");
const lineLossThermal = ctx.lineLossOnly.domains.find((item) => item.model === "thermal");
expect(lineLossThermal?.text.includes("line_loss_fraction") === true && lineLossThermal.text.includes("harness ohmic heat is not a node") === true, "热适用域没有写明线损不进入残差");
expect(ctx.lineLossOnly.notes.some((note) => note.includes("仅可选线损分数发生变化") && note.includes("不抄讲义里的百分数")), "输出没有写明线损只进入发电");
expect(ctx.designMarginOnly.differenceClass === "single_factor" && ctx.designMarginOnly.singleFactor === "assumptions.design_margin_fraction" && JSON.stringify(ctx.designMarginOnly.changedInputs) === JSON.stringify(["assumptions.design_margin_fraction"]), "设计裕度对照不是单因素");
expect(ctx.designMarginOnly.derivedFactor === "design_margin" && ctx.designMarginOnly.derivedBase === "scheme-a" && ctx.designMarginOnly.derivedOther === "scheme-design-margin" && ctx.designMarginOnly.derivedSource === "canonical_bytes", "设计裕度派生说明不对");
expect(ctx.designMarginOnly.scientificStatus === "unverified" && ctx.designMarginOnly.outputMarking === "simulated", "设计裕度对照的标记不对");
expect(ctx.designMarginOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "设计裕度里不变的量没有按命令行列出");
const designMarginGeneration = ctx.designMarginOnly.ledger.find((item) => item.name === "array_generation_w");
const designMarginPowerMargin = ctx.designMarginOnly.ledger.find((item) => item.name === "power_margin_w");
expect(designMarginGeneration?.schemeA.raw === "43.728951" && designMarginGeneration.schemeB.raw === "42.417083" && designMarginGeneration.difference.raw === "-1.311869", "设计裕度没有让帆板发电出现命令行给出的差值");
expect(designMarginPowerMargin?.schemeA.raw === "13.728951" && designMarginPowerMargin.schemeB.raw === "12.417083" && designMarginPowerMargin.difference.raw === "-1.311869", "设计裕度没有让功率裕度出现命令行给出的差值");
const designMarginBodyLow = ctx.designMarginOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const designMarginArrayHigh = ctx.designMarginOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(designMarginBodyLow?.difference.raw === "0.000000" && designMarginBodyLow.schemeA.raw === "255.729250" && designMarginArrayHigh?.difference.raw === "0.000000" && designMarginArrayHigh.schemeA.raw === "305.188877" && designMarginArrayHigh.schemeB.raw === "305.188877", "设计裕度改动了温度包络");
expect(ctx.designMarginOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "设计裕度改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(ctx.designMarginOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(ctx.designMarginOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(ctx.designMarginOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长或合成负载被写成不变");
const designMarginPower = ctx.designMarginOnly.domains.find((item) => item.model === "power");
expect(designMarginPower?.text.includes("design_margin_fraction") === true && designMarginPower.text.includes("planning contingency") === true, "电源适用域没有写明设计裕度");
const designMarginThermal = ctx.designMarginOnly.domains.find((item) => item.model === "thermal");
expect(designMarginThermal?.text.includes("design_margin_fraction") === true && designMarginThermal.text.includes("not written into this residual") === true, "热适用域没有写明设计裕度不进入残差");
expect(ctx.designMarginOnly.notes.some((note) => note.includes("仅可选设计裕度分数发生变化") && note.includes("不抄讲义里的百分数")), "输出没有写明设计裕度只进入发电");
expect(ctx.iamOnly.differenceClass === "single_factor" && ctx.iamOnly.singleFactor === "assumptions.iam_b0" && JSON.stringify(ctx.iamOnly.changedInputs) === JSON.stringify(["assumptions.iam_b0"]), "入射角修正对照不是单因素");
expect(ctx.iamOnly.derivedFactor === "iam" && ctx.iamOnly.derivedBase === "scheme-a" && ctx.iamOnly.derivedOther === "scheme-iam" && ctx.iamOnly.derivedSource === "canonical_bytes", "入射角修正派生说明不对");
expect(ctx.iamOnly.scientificStatus === "unverified" && ctx.iamOnly.outputMarking === "simulated", "入射角修正对照的标记不对");
expect(ctx.iamOnly.unchangedQuantities === "body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "入射角修正里不变的量没有按命令行列出");
const iamGeneration = ctx.iamOnly.ledger.find((item) => item.name === "array_generation_w");
const iamMargin = ctx.iamOnly.ledger.find((item) => item.name === "power_margin_w");
expect(iamGeneration?.schemeA.raw === "43.728951" && iamGeneration.schemeB.raw === "42.626605" && iamGeneration.difference.raw === "-1.102346", "入射角修正没有让帆板发电出现命令行给出的差值");
expect(iamMargin?.schemeA.raw === "13.728951" && iamMargin.schemeB.raw === "12.626605" && iamMargin.difference.raw === "-1.102346", "入射角修正没有让功率裕度出现命令行给出的差值");
}