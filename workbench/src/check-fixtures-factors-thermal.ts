import type { CheckFixturesContext } from "./check-fixtures-shared.ts";
import { expect } from "./check-fixtures-shared.ts";
import { FACTOR_VIEWS, differenceText, findQuantity, isListedUnchanged, unchangedNames } from "./partition.ts";
export function runCheckFixturesFactorsThermal(ctx: CheckFixturesContext): void {
const eclipseLoadWatts = ctx.eclipseLoadOnly.auxiliary.find((item) => item.name === "eclipse_load_w");
expect(eclipseLoadWatts?.marking === "assumed" && eclipseLoadWatts.schemeA.raw === "30.000000" && eclipseLoadWatts.schemeB.raw === "60.000000" && eclipseLoadWatts.difference.raw === "30.000000", "地影负载输入没有出现命令行给出的差值");
expect(ctx.eclipseLoadOnly.eclipseVerdictA === "deficit" && ctx.eclipseLoadOnly.eclipseVerdictB === "deficit", "地影负载对照的结论词不对");
expect(ctx.eclipseLoadOnly.eclipseEnergy.every((row) => row.unit === "J" && row.role === "eclipse_joule" && row.sign === "not_in_power_total" && row.marking === "simulated"), "地影负载的焦耳合同不对");
const eclipseLoadDomain = ctx.eclipseLoadOnly.domains.find((item) => item.model === "battery");
expect(eclipseLoadDomain?.text.includes("assumptions.eclipse_load_w") === true && eclipseLoadDomain.text.includes("not added to power_margin_w") === true && eclipseLoadDomain.text.includes("not a charge controller") === true && eclipseLoadDomain.text.includes("only through the composed bus_load_w") === true, "蓄电池适用域没有写明地影负载只通过合成负载进入瓦特账");
expect(ctx.sunlitLoadOnly.differenceClass === "single_factor" && ctx.sunlitLoadOnly.singleFactor === "assumptions.sunlit_load_w.value" && JSON.stringify(ctx.sunlitLoadOnly.changedInputs) === JSON.stringify(["assumptions.sunlit_load_w.value"]), "日照负载对照不是单因素");
expect(ctx.sunlitLoadOnly.derivedFactor === "sunlit_load" && ctx.sunlitLoadOnly.derivedBase === "scheme-b" && ctx.sunlitLoadOnly.derivedOther === "scheme-sunlit-load" && ctx.sunlitLoadOnly.derivedSource === "canonical_bytes", "日照负载派生说明不对");
expect(ctx.sunlitLoadOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "日照负载单因素没有使用主对照的同一组样本时刻");
expect(ctx.sunlitLoadOnly.scientificStatus === "unverified" && ctx.sunlitLoadOnly.outputMarking === "simulated", "日照负载对照的标记不对");
expect(ctx.sunlitLoadOnly.unchangedQuantities === "array_generation_w generated_power_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_high_k", "日照负载里不变的量没有按命令行列出");
const sunlitMargin = ctx.sunlitLoadOnly.ledger.find((item) => item.name === "power_margin_w");
const sunlitGeneration = ctx.sunlitLoadOnly.ledger.find((item) => item.name === "array_generation_w");
const sunlitBus = ctx.sunlitLoadOnly.auxiliary.find((item) => item.name === "bus_load_w");
const sunlitWatts = ctx.sunlitLoadOnly.auxiliary.find((item) => item.name === "sunlit_load_w");
const sunlitJ = ctx.sunlitLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const sunlitMarginJ = ctx.sunlitLoadOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
const sunlitLow = ctx.sunlitLoadOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const sunlitHigh = ctx.sunlitLoadOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(sunlitGeneration?.difference.raw === "0.000000" && sunlitGeneration.schemeA.raw === "10.774676", "日照负载改变了帆板发电");
expect(sunlitMargin?.difference.raw === "-19.333746" && sunlitMargin.schemeA.raw === "-19.225324" && sunlitMargin.schemeB.raw === "-38.559070" && sunlitMargin.role === "system_total", "日照负载没有让功率裕度出现命令行给出的差值");
expect(sunlitBus?.marking === "simulated" && sunlitBus.schemeA.raw === "30.000000" && sunlitBus.schemeB.raw === "49.333746" && sunlitBus.difference.raw === "19.333746", "日照负载没有改动合成后的轨道平均负载");
expect(sunlitWatts?.marking === "assumed" && sunlitWatts.schemeA.raw === "30.000000" && sunlitWatts.schemeB.raw === "60.000000" && sunlitWatts.difference.raw === "30.000000", "日照负载输入没有出现命令行给出的差值");
expect(sunlitJ?.difference.raw === "0.000000" && sunlitJ.schemeA.raw === "61877.410238" && sunlitJ.schemeB.raw === "61877.410238", "日照负载改变了地影负载抽取");
expect(sunlitMarginJ?.difference.raw === "0.000000" && sunlitMarginJ.schemeA.raw === "-18677.410238" && sunlitMarginJ.schemeB.raw === "-18677.410238", "日照负载改变了地影能量余量");
expect(sunlitLow?.difference.raw === "24.736001" && sunlitLow.schemeA.raw === "205.973620" && sunlitLow.schemeB.raw === "230.709620", "日照负载的温度低值没有按合成负载写出");
expect(sunlitHigh?.difference.raw === "11.655830" && sunlitHigh.schemeA.raw === "275.017099" && sunlitHigh.schemeB.raw === "286.672930", "日照负载的温度高值没有按合成负载写出");
const sunlitUnchanged = unchangedNames(ctx.sunlitLoadOnly.unchangedQuantities);
expect(isListedUnchanged(sunlitUnchanged, "eclipse_load_energy_j") === true && isListedUnchanged(sunlitUnchanged, "eclipse_energy_margin_j") === true, "差值为 0 的地影焦耳没有列入不变的量");
expect(isListedUnchanged(sunlitUnchanged, "power_margin_w") === false && isListedUnchanged(sunlitUnchanged, "body_temperature_envelope_low_k") === false, "有差值的功率裕度或温度被列入不变的量");
expect(isListedUnchanged(sunlitUnchanged, "illumination_sunlit_fraction") === false && isListedUnchanged(sunlitUnchanged, "eclipse_duration_s") === false, "未被点名的 0 被列入不变的量");
expect(
  sunlitJ !== undefined && differenceText(sunlitUnchanged, "eclipse_load_energy_j", sunlitJ.difference) === "不变",
  "差值为 0 的地影负载抽取没有写成不变",
);
const sunlitSunFraction = ctx.sunlitLoadOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
expect(
  sunlitSunFraction !== undefined && sunlitSunFraction.difference.raw === "0.000000" && differenceText(sunlitUnchanged, "illumination_sunlit_fraction", sunlitSunFraction.difference) === "0",
  "未被点名的日照分数 0 被改写成了不变",
);
expect(ctx.sunlitLoadOnly.notes.some((note) => note.includes("按 illumination_sunlit_fraction 合成") && note.includes("eclipse_load_energy_j 与 eclipse_energy_margin_j 差值为 0")), "输出没有写明日照负载的合成和不变的地影焦耳");
expect(ctx.solarDeclinationOnly.differenceClass === "single_factor" && ctx.solarDeclinationOnly.singleFactor === "assumptions.solar_declination_rad.value" && JSON.stringify(ctx.solarDeclinationOnly.changedInputs) === JSON.stringify(["assumptions.solar_declination_rad.value"]), "太阳赤纬对照不是单因素");
expect(ctx.solarDeclinationOnly.derivedFactor === "solar_declination" && ctx.solarDeclinationOnly.derivedBase === "scheme-a" && ctx.solarDeclinationOnly.derivedOther === "scheme-solar-declination" && ctx.solarDeclinationOnly.derivedSource === "canonical_bytes", "太阳赤纬派生说明不对");
expect(ctx.solarDeclinationOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "太阳赤纬单因素没有使用主对照的同一组样本时刻");
expect(ctx.solarDeclinationOnly.scientificStatus === "unverified" && ctx.solarDeclinationOnly.outputMarking === "simulated", "太阳赤纬对照的标记不对");
expect(ctx.solarDeclinationOnly.unchangedQuantities === "eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "太阳赤纬里不变的量没有按命令行列出");
const declinationGeneration = ctx.solarDeclinationOnly.ledger.find((item) => item.name === "array_generation_w");
const declinationMargin = ctx.solarDeclinationOnly.ledger.find((item) => item.name === "power_margin_w");
const declinationBus = ctx.solarDeclinationOnly.auxiliary.find((item) => item.name === "bus_load_w");
const declinationSun = ctx.solarDeclinationOnly.rows.find((item) => item.name === "illumination_sunlit_fraction");
const declinationEclipse = ctx.solarDeclinationOnly.rows.find((item) => item.name === "eclipse_duration_s");
const declinationLow = ctx.solarDeclinationOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const declinationHigh = ctx.solarDeclinationOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const declinationLoadJ = ctx.solarDeclinationOnly.eclipseEnergy.find((item) => item.name === "eclipse_load_energy_j");
const declinationMarginJ = ctx.solarDeclinationOnly.eclipseEnergy.find((item) => item.name === "eclipse_energy_margin_j");
expect(declinationGeneration?.difference.raw === "-1.239718" && declinationGeneration.schemeA.raw === "43.728951" && declinationGeneration.schemeB.raw === "42.489233", "太阳赤纬没有让帆板发电出现命令行给出的差值");
expect(declinationMargin?.difference.raw === "-1.239718" && declinationMargin.schemeA.raw === "13.728951" && declinationMargin.schemeB.raw === "12.489233", "太阳赤纬没有让功率裕度出现命令行给出的差值");
expect(declinationSun?.difference.raw === "0.000000" && declinationSun.schemeA.raw === "1.000000" && declinationSun.schemeB.raw === "1.000000", "方案 A 的日照分数被赤纬改动");
expect(declinationEclipse?.difference.raw === "0.000000" && declinationEclipse.schemeA.raw === "0.000000" && declinationEclipse.schemeB.raw === "0.000000", "方案 A 的地影时长被赤纬改动");
expect(declinationBus?.marking === "simulated" && declinationBus.schemeA.raw === "30.000000" && declinationBus.schemeB.raw === "30.000000" && declinationBus.difference.raw === "0.000000", "方案 A 的合成负载被赤纬改动");
expect(declinationLow?.schemeA.raw === "255.729250" && declinationLow.schemeB.raw === "256.337661" && declinationLow.difference.raw === "0.608411" && declinationLow.marking === "simulated", "温度低值没有出现命令行给出的差值");
expect(declinationHigh?.schemeA.raw === "260.176601" && declinationHigh.schemeB.raw === "265.271286" && declinationHigh.difference.raw === "5.094685" && declinationHigh.marking === "simulated", "温度高值没有出现命令行给出的差值");
expect(declinationLoadJ?.difference.raw === "0.000000" && declinationLoadJ.schemeA.raw === "0.000000" && declinationMarginJ?.difference.raw === "0.000000" && declinationMarginJ.schemeA.raw === "43200.000000", "方案 A 的地影焦耳被赤纬改动");
const declinationUnchanged = unchangedNames(ctx.solarDeclinationOnly.unchangedQuantities);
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
expect(ctx.solarDeclinationOnly.notes.some((note) => note.includes("不是精密星历，不是带日期的季节模型，也不引入历元") && note.includes("合成母线负载的公式不改")), "输出没有写明赤纬不是历元并且不改合成公式");
const declinationDomain = ctx.solarDeclinationOnly.domains.find((item) => item.model === "environment");
expect(declinationDomain?.text.includes("assumed solar_declination_rad in rad enters that existing beta mapping") === true && declinationDomain.text.includes("not an epoch") === true, "环境适用域没有写明假定赤纬");
expect(ctx.radiatorEmissivityOnly.differenceClass === "single_factor" && ctx.radiatorEmissivityOnly.singleFactor === "radiators[0].ir_emissivity" && JSON.stringify(ctx.radiatorEmissivityOnly.changedInputs) === JSON.stringify(["radiators[0].ir_emissivity"]), "散热发射率对照不是单因素");
expect(ctx.radiatorEmissivityOnly.derivedFactor === "radiator_emissivity" && ctx.radiatorEmissivityOnly.derivedBase === "scheme-a" && ctx.radiatorEmissivityOnly.derivedOther === "scheme-radiator-emissivity" && ctx.radiatorEmissivityOnly.derivedSource === "canonical_bytes", "散热发射率派生说明不对");
expect(ctx.radiatorEmissivityOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "散热发射率单因素没有使用主对照的同一组样本时刻");
expect(ctx.radiatorEmissivityOnly.scientificStatus === "unverified" && ctx.radiatorEmissivityOnly.outputMarking === "simulated", "散热发射率对照的标记不对");
expect(ctx.radiatorEmissivityOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "散热发射率账本不是纯瓦特或温度账");
expect(ctx.radiatorEmissivityOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "散热发射率里不变的量没有按命令行列出");
const emissivityLow = ctx.radiatorEmissivityOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const emissivityHigh = ctx.radiatorEmissivityOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(emissivityLow?.marking === "simulated" && emissivityLow.unit === "K" && emissivityLow.schemeA.raw === "255.729250" && emissivityLow.schemeB.raw === "271.434816" && emissivityLow.difference.raw === "15.705566", "温度低值没有出现命令行给出的差值");
expect(emissivityHigh?.marking === "simulated" && emissivityHigh.unit === "K" && emissivityHigh.schemeA.raw === "260.176601" && emissivityHigh.schemeB.raw === "276.155300" && emissivityHigh.difference.raw === "15.978700", "温度高值没有出现命令行给出的差值");
const emissivityGeneration = ctx.radiatorEmissivityOnly.ledger.find((item) => item.name === "array_generation_w");
const emissivityMargin = ctx.radiatorEmissivityOnly.ledger.find((item) => item.name === "power_margin_w");
const emissivityAux = ctx.radiatorEmissivityOnly.auxiliary.find((item) => item.name === "generated_power_w");
expect(emissivityGeneration?.difference.raw === "0.000000" && emissivityGeneration.schemeA.raw === "43.728951" && emissivityGeneration.schemeB.raw === "43.728951", "散热发射率改变了帆板发电");
expect(emissivityMargin?.difference.raw === "0.000000" && emissivityMargin.schemeA.raw === "13.728951" && emissivityMargin.schemeB.raw === "13.728951" && emissivityMargin.role === "system_total", "散热发射率改变了功率裕度");
expect(emissivityAux?.difference.raw === "0.000000" && emissivityAux.marking === "simulated", "辅助发电被发射率改动");
expect(ctx.radiatorEmissivityOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "散热发射率改变了地影焦耳");
const emissivityUnchanged = unchangedNames(ctx.radiatorEmissivityOnly.unchangedQuantities);
for (const name of emissivityUnchanged) {
  const found = findQuantity(ctx.radiatorEmissivityOnly, name);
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
expect(ctx.radiatorEmissivityOnly.notes.some((note) => note.includes("同时用于该散热面的热辐射和地球红外吸收") && note.includes("净结果")), "输出没有写明发射率同时用于热辐射和地球红外吸收");
const emissivityDomain = ctx.radiatorEmissivityOnly.domains.find((item) => item.model === "thermal");
expect(emissivityDomain?.text.includes("used both for that radiator's heat rejection and for its Earth-infrared absorption") === true && emissivityDomain.text.includes("published temperature envelope is the net") === true && emissivityDomain.text.includes("no view factor") === true && emissivityDomain.text.includes("no multi-node thermal network") === true, "热适用域没有写明发射率的两项用途");
expect(ctx.radiatorSolarAbsorptanceOnly.differenceClass === "single_factor" && ctx.radiatorSolarAbsorptanceOnly.singleFactor === "radiators[0].solar_absorptance" && JSON.stringify(ctx.radiatorSolarAbsorptanceOnly.changedInputs) === JSON.stringify(["radiators[0].solar_absorptance"]), "太阳吸收率对照不是单因素");
expect(ctx.radiatorSolarAbsorptanceOnly.derivedFactor === "radiator_solar_absorptance" && ctx.radiatorSolarAbsorptanceOnly.derivedBase === "scheme-a" && ctx.radiatorSolarAbsorptanceOnly.derivedOther === "scheme-radiator-solar-absorptance" && ctx.radiatorSolarAbsorptanceOnly.derivedSource === "canonical_bytes", "太阳吸收率派生说明不对");
expect(ctx.radiatorSolarAbsorptanceOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "太阳吸收率单因素没有使用主对照的同一组样本时刻");
expect(ctx.radiatorSolarAbsorptanceOnly.scientificStatus === "unverified" && ctx.radiatorSolarAbsorptanceOnly.outputMarking === "simulated", "太阳吸收率对照的标记不对");
expect(ctx.radiatorSolarAbsorptanceOnly.ledger.every((row) => row.marking === "simulated" && row.unit !== "J"), "太阳吸收率账本不是纯瓦特或温度账");
expect(ctx.radiatorSolarAbsorptanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j body_temperature_envelope_low_k array_temperature_envelope_low_k array_temperature_envelope_high_k", "太阳吸收率里不变的量没有按命令行列出");
const absorptanceLow = ctx.radiatorSolarAbsorptanceOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const absorptanceHigh = ctx.radiatorSolarAbsorptanceOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(absorptanceLow?.marking === "simulated" && absorptanceLow.unit === "K" && absorptanceLow.schemeA.raw === "255.729250" && absorptanceLow.schemeB.raw === "255.729250" && absorptanceLow.difference.raw === "0.000000", "温度低值不应随太阳吸收率改变");
expect(absorptanceHigh?.marking === "simulated" && absorptanceHigh.unit === "K" && absorptanceHigh.schemeA.raw === "260.176601" && absorptanceHigh.schemeB.raw === "270.007808" && absorptanceHigh.difference.raw === "9.831207", "温度高值没有出现命令行给出的差值");
const absorptanceGeneration = ctx.radiatorSolarAbsorptanceOnly.ledger.find((item) => item.name === "array_generation_w");
const absorptanceMargin = ctx.radiatorSolarAbsorptanceOnly.ledger.find((item) => item.name === "power_margin_w");
const absorptanceAux = ctx.radiatorSolarAbsorptanceOnly.auxiliary.find((item) => item.name === "generated_power_w");
expect(absorptanceGeneration?.difference.raw === "0.000000" && absorptanceGeneration.schemeA.raw === "43.728951" && absorptanceGeneration.schemeB.raw === "43.728951", "太阳吸收率改变了帆板发电");
expect(absorptanceMargin?.difference.raw === "0.000000" && absorptanceMargin.schemeA.raw === "13.728951" && absorptanceMargin.schemeB.raw === "13.728951" && absorptanceMargin.role === "system_total", "太阳吸收率改变了功率裕度");
expect(absorptanceAux?.difference.raw === "0.000000" && absorptanceAux.marking === "simulated", "辅助发电被太阳吸收率改动");
expect(ctx.radiatorSolarAbsorptanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "太阳吸收率改变了地影焦耳");
const absorptanceUnchanged = unchangedNames(ctx.radiatorSolarAbsorptanceOnly.unchangedQuantities);
for (const name of absorptanceUnchanged) {
  const found = findQuantity(ctx.radiatorSolarAbsorptanceOnly, name);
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
expect(ctx.radiatorSolarAbsorptanceOnly.notes.some((note) => note.includes("只缩放该散热面的太阳直射吸收和反照吸收") && note.includes("不进入帆板发电")), "输出没有写明太阳吸收率只缩放该面的太阳吸收");
const absorptanceDomain = ctx.radiatorSolarAbsorptanceOnly.domains.find((item) => item.model === "thermal");
expect(absorptanceDomain?.text.includes("scales that face's direct solar absorption and its albedo absorption") === true && absorptanceDomain.text.includes("does not scale Earth-infrared absorption or electrical generation") === true && absorptanceDomain.text.includes("radiator_solar_absorptance changes only radiators[0].solar_absorptance") === true && absorptanceDomain.text.includes("no view factor") === true && absorptanceDomain.text.includes("no multi-node thermal network") === true, "热适用域没有写明太阳吸收率");
expect(ctx.albedoOnly.differenceClass === "single_factor" && ctx.albedoOnly.singleFactor === "assumptions.albedo.value" && JSON.stringify(ctx.albedoOnly.changedInputs) === JSON.stringify(["assumptions.albedo.value"]), "反照率对照不是单因素");
expect(ctx.albedoOnly.derivedFactor === "albedo" && ctx.albedoOnly.derivedBase === "scheme-a" && ctx.albedoOnly.derivedOther === "scheme-albedo" && ctx.albedoOnly.derivedSource === "canonical_bytes", "反照率派生说明不对");
expect(ctx.albedoOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "反照率单因素没有使用主对照的同一组样本时刻");
expect(ctx.albedoOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "反照率里不变的量没有按命令行列出");
const albedoLow = ctx.albedoOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const albedoHigh = ctx.albedoOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(albedoLow?.marking === "simulated" && albedoLow.unit === "K" && albedoLow.schemeA.raw === "255.729250" && albedoLow.schemeB.raw === "257.876561" && albedoLow.difference.raw === "2.147312", "温度低值没有出现命令行给出的差值");
expect(albedoHigh?.marking === "simulated" && albedoHigh.unit === "K" && albedoHigh.schemeA.raw === "260.176601" && albedoHigh.schemeB.raw === "262.217358" && albedoHigh.difference.raw === "2.040757", "温度高值没有出现命令行给出的差值");
const albedoGeneration = ctx.albedoOnly.ledger.find((item) => item.name === "array_generation_w");
const albedoMargin = ctx.albedoOnly.ledger.find((item) => item.name === "power_margin_w");
expect(albedoGeneration?.difference.raw === "0.000000" && albedoMargin?.difference.raw === "0.000000", "反照率改变了发电或功率裕度");
expect(ctx.albedoOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J"), "反照率改变了地影焦耳");
expect(ctx.albedoOnly.notes.some((note) => note.includes("已经缩放进该面所在节点的稳态包络") && note.includes("不进入帆板发电")), "输出没有写明反照率缩放包络吸收");
const albedoDomain = ctx.albedoOnly.domains.find((item) => item.model === "thermal");
expect(albedoDomain?.text.includes("SAT-REQ-005 albedo changes only assumptions.albedo.value") === true && albedoDomain.text.includes("does not change orbit illumination, electrical generation or eclipse joules") === true && albedoDomain.text.includes("no view factor") === true && albedoDomain.text.includes("no multi-node thermal network") === true, "热适用域没有写明反照率");
expect(ctx.earthIrOnly.differenceClass === "single_factor" && ctx.earthIrOnly.singleFactor === "assumptions.earth_ir_w_m2.value" && JSON.stringify(ctx.earthIrOnly.changedInputs) === JSON.stringify(["assumptions.earth_ir_w_m2.value"]), "地球红外对照不是单因素");
expect(ctx.earthIrOnly.derivedFactor === "earth_ir" && ctx.earthIrOnly.derivedBase === "scheme-a" && ctx.earthIrOnly.derivedOther === "scheme-earth-ir" && ctx.earthIrOnly.derivedSource === "canonical_bytes", "地球红外派生说明不对");
expect(ctx.earthIrOnly.sampleTimesSha256 === ctx.parsed.sampleTimesSha256, "地球红外单因素没有使用主对照的同一组样本时刻");
expect(ctx.earthIrOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "地球红外里不变的量没有按命令行列出");
const earthIrLow = ctx.earthIrOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const earthIrHigh = ctx.earthIrOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(earthIrLow?.marking === "simulated" && earthIrLow.unit === "K" && earthIrLow.schemeA.raw === "255.729250" && earthIrLow.schemeB.raw === "254.051166" && earthIrLow.difference.raw === "-1.678083", "地球红外温度低值没有出现命令行给出的差值");
expect(earthIrHigh?.marking === "simulated" && earthIrHigh.unit === "K" && earthIrHigh.schemeA.raw === "260.176601" && earthIrHigh.schemeB.raw === "258.584164" && earthIrHigh.difference.raw === "-1.592437", "地球红外温度高值没有出现命令行给出的差值");
const earthIrGeneration = ctx.earthIrOnly.ledger.find((item) => item.name === "array_generation_w");
const earthIrMargin = ctx.earthIrOnly.ledger.find((item) => item.name === "power_margin_w");
expect(earthIrGeneration?.difference.raw === "0.000000" && earthIrMargin?.difference.raw === "0.000000", "地球红外改变了发电或功率裕度");
expect(ctx.earthIrOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J"), "地球红外改变了地影焦耳");
expect(ctx.earthIrOnly.notes.some((note) => note.includes("已经缩放进该面所在节点的稳态包络") && note.includes("不进入帆板发电")), "输出没有写明地球红外缩放包络吸收");
const earthIrDomain = ctx.earthIrOnly.domains.find((item) => item.model === "thermal");
expect(earthIrDomain?.text.includes("SAT-REQ-005 earth_ir changes only assumptions.earth_ir_w_m2.value") === true && earthIrDomain.text.includes("earth_ir does not change orbit illumination, electrical generation or eclipse joules") === true && earthIrDomain.text.includes("no view factor") === true && earthIrDomain.text.includes("no multi-node thermal network") === true, "热适用域没有写明地球红外");
expect(ctx.arrayIREmissivityOnly.differenceClass === "single_factor" && ctx.arrayIREmissivityOnly.singleFactor === "solar_arrays.ir_emissivity" && JSON.stringify(ctx.arrayIREmissivityOnly.changedInputs) === JSON.stringify(["solar_arrays[0].ir_emissivity", "solar_arrays[1].ir_emissivity"]), "帆板红外发射率对照不是单因素");
expect(ctx.arrayIREmissivityOnly.derivedFactor === "array_ir_emissivity" && ctx.arrayIREmissivityOnly.derivedBase === "scheme-a" && ctx.arrayIREmissivityOnly.derivedOther === "scheme-array-ir-emissivity" && ctx.arrayIREmissivityOnly.derivedSource === "canonical_bytes", "帆板红外发射率派生说明不对");
expect(ctx.arrayIREmissivityOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j body_temperature_envelope_low_k body_temperature_envelope_high_k", "帆板红外发射率里不变的量没有按命令行列出");
const arrayIRLow = ctx.arrayIREmissivityOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const arrayIRHigh = ctx.arrayIREmissivityOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(arrayIRLow?.marking === "simulated" && arrayIRLow.schemeA.raw === "305.188877" && arrayIRLow.schemeB.raw === "348.482466" && arrayIRLow.difference.raw === "43.293589", "帆板红外发射率温度低值没有出现命令行给出的差值");
expect(arrayIRHigh?.marking === "simulated" && arrayIRHigh.schemeA.raw === "305.188877" && arrayIRHigh.schemeB.raw === "348.482466" && arrayIRHigh.difference.raw === "43.293589", "帆板红外发射率温度高值没有出现命令行给出的差值");
expect(ctx.arrayIREmissivityOnly.notes.some((note) => note.includes("不是背面发射率") && note.includes("不是已接受的科学输入")), "输出没有写明帆板红外发射只用一面");
const arrayIRDomain = ctx.arrayIREmissivityOnly.domains.find((item) => item.model === "thermal");
expect(arrayIRDomain?.text.includes("SAT-REQ-005 array_ir_emissivity changes only that shared ir_emissivity") === true && arrayIRDomain.text.includes("not a scientifically accepted input") === true, "热适用域没有写明帆板红外发射率");
expect(ctx.bodySolarAbsorptanceOnly.differenceClass === "single_factor" && ctx.bodySolarAbsorptanceOnly.singleFactor === "body.faces.solar_absorptance" && ctx.bodySolarAbsorptanceOnly.changedInputs.length === 6, "本体太阳吸收率对照不是单因素");
expect(ctx.bodySolarAbsorptanceOnly.derivedFactor === "body_solar_absorptance" && ctx.bodySolarAbsorptanceOnly.derivedOther === "scheme-body-solar-absorptance", "本体太阳吸收率派生说明不对");
expect(ctx.bodySolarAbsorptanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "本体太阳吸收率里不变的量没有按命令行列出");
const bodySolarLow = ctx.bodySolarAbsorptanceOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const bodySolarHigh = ctx.bodySolarAbsorptanceOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(bodySolarLow?.marking === "simulated" && bodySolarLow.schemeA.raw === "255.729250" && bodySolarLow.schemeB.raw === "229.840708" && bodySolarLow.difference.raw === "-25.888541", "本体太阳吸收率温度低值没有出现命令行给出的差值");
expect(bodySolarHigh?.marking === "simulated" && bodySolarHigh.schemeA.raw === "260.176601" && bodySolarHigh.schemeB.raw === "236.561801" && bodySolarHigh.difference.raw === "-23.614799", "本体太阳吸收率温度高值没有出现命令行给出的差值");
expect(ctx.bodyIREmissivityOnly.differenceClass === "single_factor" && ctx.bodyIREmissivityOnly.singleFactor === "body.faces.ir_emissivity" && ctx.bodyIREmissivityOnly.changedInputs.length === 6, "本体红外发射率对照不是单因素");
expect(ctx.bodyIREmissivityOnly.derivedFactor === "body_ir_emissivity" && ctx.bodyIREmissivityOnly.derivedOther === "scheme-body-ir-emissivity", "本体红外发射率派生说明不对");
expect(ctx.bodyIREmissivityOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "本体红外发射率里不变的量没有按命令行列出");
const bodyIRLow = ctx.bodyIREmissivityOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const bodyIRHigh = ctx.bodyIREmissivityOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
expect(bodyIRLow?.marking === "simulated" && bodyIRLow.schemeA.raw === "255.729250" && bodyIRLow.schemeB.raw === "267.719128" && bodyIRLow.difference.raw === "11.989878", "本体红外发射率温度低值没有出现命令行给出的差值");
expect(bodyIRHigh?.marking === "simulated" && bodyIRHigh.schemeA.raw === "260.176601" && bodyIRHigh.schemeB.raw === "272.454581" && bodyIRHigh.difference.raw === "12.277980", "本体红外发射率温度高值没有出现命令行给出的差值");
expect(ctx.bodyIREmissivityOnly.notes.some((note) => note.includes("不是多节点热网络") && note.includes("不是多层隔热网络")), "输出没有写明本体红外发射仍是单节点");
expect(ctx.bodyRadiatorConductanceOnly.differenceClass === "single_factor" && ctx.bodyRadiatorConductanceOnly.singleFactor === "assumptions.body_radiator_conductance_w_per_k" && JSON.stringify(ctx.bodyRadiatorConductanceOnly.changedInputs) === JSON.stringify(["assumptions.body_radiator_conductance_w_per_k"]), "本体到散热面导热对照不是单因素");
expect(ctx.bodyRadiatorConductanceOnly.derivedFactor === "body_radiator_conductance" && ctx.bodyRadiatorConductanceOnly.derivedBase === "scheme-a" && ctx.bodyRadiatorConductanceOnly.derivedOther === "scheme-body-radiator-conductance" && ctx.bodyRadiatorConductanceOnly.derivedSource === "canonical_bytes", "本体到散热面导热派生说明不对");
expect(ctx.bodyRadiatorConductanceOnly.scientificStatus === "unverified" && ctx.bodyRadiatorConductanceOnly.outputMarking === "simulated", "本体到散热面导热对照的标记不对");
expect(ctx.bodyRadiatorConductanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k", "本体到散热面导热里不变的量没有按命令行列出");
const conductanceBodyLow = ctx.bodyRadiatorConductanceOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const conductanceBodyHigh = ctx.bodyRadiatorConductanceOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const conductanceArrayHigh = ctx.bodyRadiatorConductanceOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
const conductanceRadiatorLow = ctx.bodyRadiatorConductanceOnly.rows.find((item) => item.name === "radiator_temperature_envelope_low_k");
const conductanceRadiatorHigh = ctx.bodyRadiatorConductanceOnly.rows.find((item) => item.name === "radiator_temperature_envelope_high_k");
expect(conductanceBodyLow?.schemeA.raw === "255.729250" && conductanceBodyLow.schemeB.raw === "270.487378" && conductanceBodyLow.difference.raw === "14.758128", "本体到散热面导热没有让本体温度低值出现命令行给出的差值");
expect(conductanceBodyHigh?.schemeA.raw === "260.176601" && conductanceBodyHigh.schemeB.raw === "273.683286" && conductanceBodyHigh.difference.raw === "13.506685", "本体到散热面导热没有让本体温度高值出现命令行给出的差值");
expect(conductanceArrayHigh?.difference.raw === "0.000000" && conductanceArrayHigh.schemeA.raw === "305.188877" && conductanceArrayHigh.schemeB.raw === "305.188877", "本体到散热面导热改动了帆板温度");
expect(conductanceRadiatorLow?.schemeA.present === false && conductanceRadiatorLow.schemeA.raw === "missing" && conductanceRadiatorLow.schemeB.raw === "239.022987" && conductanceRadiatorLow.difference.present === false && conductanceRadiatorLow.difference.raw === "missing", "散热节点低值应只在导热一侧出现");
expect(conductanceRadiatorHigh?.schemeA.present === false && conductanceRadiatorHigh.schemeA.raw === "missing" && conductanceRadiatorHigh.schemeB.raw === "245.363470" && conductanceRadiatorHigh.difference.present === false && conductanceRadiatorHigh.difference.raw === "missing", "散热节点高值应只在导热一侧出现");
expect(ctx.bodyRadiatorConductanceOnly.ledger.find((item) => item.name === "array_generation_w")?.difference.raw === "0.000000", "本体到散热面导热改变了发电");
expect(ctx.bodyRadiatorConductanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "本体到散热面导热改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(ctx.bodyRadiatorConductanceOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(ctx.bodyRadiatorConductanceOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(ctx.bodyRadiatorConductanceOnly.unchangedQuantities), "bus_load_w") === false && isListedUnchanged(unchangedNames(ctx.bodyRadiatorConductanceOnly.unchangedQuantities), "radiator_temperature_envelope_low_k") === false, "光照、地影时长、合成负载或单侧散热温度被写成不变");
const conductanceThermal = ctx.bodyRadiatorConductanceOnly.domains.find((item) => item.model === "thermal");
expect(conductanceThermal?.text.includes("body-to-radiator conductance") === true && conductanceThermal.text.includes("no multi-node thermal network") === true && conductanceThermal.text.includes("not a Thermal Desktop replacement") === true, "热适用域没有写明可选散热节点");
expect(ctx.bodyRadiatorConductanceOnly.notes.some((note) => note.includes("仅可选本体到散热面导热发生变化") && note.includes("不是为了跨过门槛而故意加大的陡峭假设")), "输出没有写明导热是假定圆整值");
expect(ctx.arrayBodyConductanceOnly.differenceClass === "single_factor" && ctx.arrayBodyConductanceOnly.singleFactor === "assumptions.array_body_conductance_w_per_k" && JSON.stringify(ctx.arrayBodyConductanceOnly.changedInputs) === JSON.stringify(["assumptions.array_body_conductance_w_per_k"]), "帆板到本体导热对照不是单因素");
expect(ctx.arrayBodyConductanceOnly.derivedFactor === "array_body_conductance" && ctx.arrayBodyConductanceOnly.derivedBase === "scheme-a" && ctx.arrayBodyConductanceOnly.derivedOther === "scheme-array-body-conductance" && ctx.arrayBodyConductanceOnly.derivedSource === "canonical_bytes", "帆板到本体导热派生说明不对");
expect(ctx.arrayBodyConductanceOnly.scientificStatus === "unverified" && ctx.arrayBodyConductanceOnly.outputMarking === "simulated", "帆板到本体导热对照的标记不对");
expect(ctx.arrayBodyConductanceOnly.unchangedQuantities === "array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j", "帆板到本体导热里不变的量没有按命令行列出");
const arrayBodyBodyLow = ctx.arrayBodyConductanceOnly.rows.find((item) => item.name === "body_temperature_envelope_low_k");
const arrayBodyBodyHigh = ctx.arrayBodyConductanceOnly.rows.find((item) => item.name === "body_temperature_envelope_high_k");
const arrayBodyArrayLow = ctx.arrayBodyConductanceOnly.rows.find((item) => item.name === "array_temperature_envelope_low_k");
const arrayBodyArrayHigh = ctx.arrayBodyConductanceOnly.rows.find((item) => item.name === "array_temperature_envelope_high_k");
expect(arrayBodyBodyLow?.schemeA.raw === "255.729250" && arrayBodyBodyLow.schemeB.raw === "257.204205" && arrayBodyBodyLow.difference.raw === "1.474955", "帆板到本体导热没有让本体温度低值出现命令行给出的差值");
expect(arrayBodyBodyHigh?.schemeA.raw === "260.176601" && arrayBodyBodyHigh.schemeB.raw === "261.454796" && arrayBodyBodyHigh.difference.raw === "1.278196", "帆板到本体导热没有让本体温度高值出现命令行给出的差值");
expect(arrayBodyArrayLow?.schemeA.raw === "305.188877" && arrayBodyArrayLow.schemeB.raw === "303.762947" && arrayBodyArrayLow.difference.raw === "-1.425930", "帆板到本体导热没有让帆板温度低值出现命令行给出的差值");
expect(arrayBodyArrayHigh?.schemeA.raw === "305.188877" && arrayBodyArrayHigh.schemeB.raw === "303.890047" && arrayBodyArrayHigh.difference.raw === "-1.298830", "帆板到本体导热没有让帆板温度高值出现命令行给出的差值");
expect(ctx.arrayBodyConductanceOnly.rows.some((item) => item.name.startsWith("radiator_temperature_")) === false, "帆板到本体导热不应拆出散热节点");
expect(ctx.arrayBodyConductanceOnly.ledger.find((item) => item.name === "array_generation_w")?.difference.raw === "0.000000", "帆板到本体导热改变了发电");
expect(ctx.arrayBodyConductanceOnly.eclipseEnergy.every((row) => row.difference.raw === "0.000000" && row.unit === "J" && row.marking === "simulated"), "帆板到本体导热改变了地影焦耳");
expect(isListedUnchanged(unchangedNames(ctx.arrayBodyConductanceOnly.unchangedQuantities), "illumination_sunlit_fraction") === false && isListedUnchanged(unchangedNames(ctx.arrayBodyConductanceOnly.unchangedQuantities), "eclipse_duration_s") === false && isListedUnchanged(unchangedNames(ctx.arrayBodyConductanceOnly.unchangedQuantities), "orbit_altitude_m") === false && isListedUnchanged(unchangedNames(ctx.arrayBodyConductanceOnly.unchangedQuantities), "bus_load_w") === false, "光照、地影时长、高度或合成负载被写成不变");
const arrayBodyThermal = ctx.arrayBodyConductanceOnly.domains.find((item) => item.model === "thermal");
expect(arrayBodyThermal?.text.includes("array-to-body conductance") === true && arrayBodyThermal.text.includes("no multi-node thermal network") === true && arrayBodyThermal.text.includes("not a Thermal Desktop replacement") === true, "热适用域没有写明可选帆板到本体导热");
expect(ctx.arrayBodyConductanceOnly.notes.some((note) => note.includes("Q = G (T_array - T_body)") && note.includes("偏陡的假定 what-if") && note.includes("0.0063") && note.includes("不是 DET")), "输出没有写明帆板到本体导热是偏陡的假定");
expect(FACTOR_VIEWS.map((view) => view.key).join(",") === "altitude,ltan,attitude,array_pointing,battery_capacity,battery_usable_fraction,battery_charge_discharge_efficiency,radiator_area,array_area,array_cell_efficiency,array_efficiency_temperature_coeff,array_packing_factor,iam,eol,line_loss,design_margin,array_solar_absorptance,array_substrate_solar_absorptance,eclipse_load,radiator_emissivity,radiator_solar_absorptance,albedo,earth_ir,sunlit_load,solar_declination,array_ir_emissivity,body_solar_absorptance,body_ir_emissivity,body_radiator_conductance,array_body_conductance", "授权因素登记顺序不对");
expect(FACTOR_VIEWS.length === 30, "授权因素不是三十项");
}