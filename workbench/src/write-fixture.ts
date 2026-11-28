import { copyFileSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { DISPLAY_FIXTURE_NOTICE, FIXTURE_COMMANDS } from "./labels.ts";
import { parseCompare } from "./parse-compare.ts";
import type { DisplayFixture } from "./types.ts";

const workbench = dirname(dirname(fileURLToPath(import.meta.url)));
const fixtures = join(workbench, "public", "fixtures");
const repo = dirname(workbench);

const cliText = readFileSync(join(fixtures, "compare.txt"), "utf8");
const altitudeText = readFileSync(join(fixtures, "compare-altitude.txt"), "utf8");
const ltanText = readFileSync(join(fixtures, "compare-ltan.txt"), "utf8");
const attitudeText = readFileSync(join(fixtures, "compare-attitude.txt"), "utf8");
const arrayPointingText = readFileSync(join(fixtures, "compare-array-pointing.txt"), "utf8");
const batteryText = readFileSync(join(fixtures, "compare-battery.txt"), "utf8");
const batteryUsableFractionText = readFileSync(join(fixtures, "compare-battery-usable-fraction.txt"), "utf8");
const batteryChargeDischargeEfficiencyText = readFileSync(join(fixtures, "compare-battery-charge-discharge-efficiency.txt"), "utf8");
const radiatorText = readFileSync(join(fixtures, "compare-radiator.txt"), "utf8");
const arrayAreaText = readFileSync(join(fixtures, "compare-array-area.txt"), "utf8");
const arrayCellEfficiencyText = readFileSync(join(fixtures, "compare-array-cell-efficiency.txt"), "utf8");
const arrayEfficiencyTemperatureCoeffText = readFileSync(join(fixtures, "compare-array-efficiency-temperature-coeff.txt"), "utf8");
const arrayPackingFactorText = readFileSync(join(fixtures, "compare-array-packing-factor.txt"), "utf8");
const iamText = readFileSync(join(fixtures, "compare-iam.txt"), "utf8");
const eolText = readFileSync(join(fixtures, "compare-eol.txt"), "utf8");
const lineLossText = readFileSync(join(fixtures, "compare-line-loss.txt"), "utf8");
const designMarginText = readFileSync(join(fixtures, "compare-design-margin.txt"), "utf8");
const arraySolarAbsorptanceText = readFileSync(join(fixtures, "compare-array-solar-absorptance.txt"), "utf8");
const arraySubstrateSolarAbsorptanceText = readFileSync(join(fixtures, "compare-array-substrate-solar-absorptance.txt"), "utf8");
const eclipseLoadText = readFileSync(join(fixtures, "compare-eclipse-load.txt"), "utf8");
const radiatorEmissivityText = readFileSync(join(fixtures, "compare-radiator-emissivity.txt"), "utf8");
const radiatorSolarAbsorptanceText = readFileSync(join(fixtures, "compare-radiator-solar-absorptance.txt"), "utf8");
const albedoText = readFileSync(join(fixtures, "compare-albedo.txt"), "utf8");
const earthIrText = readFileSync(join(fixtures, "compare-earth-ir.txt"), "utf8");
const sunlitLoadText = readFileSync(join(fixtures, "compare-sunlit-load.txt"), "utf8");
const solarDeclinationText = readFileSync(join(fixtures, "compare-solar-declination.txt"), "utf8");
const arrayIREmissivityText = readFileSync(join(fixtures, "compare-array-ir-emissivity.txt"), "utf8");
const bodySolarAbsorptanceText = readFileSync(join(fixtures, "compare-body-solar-absorptance.txt"), "utf8");
const bodyIREmissivityText = readFileSync(join(fixtures, "compare-body-ir-emissivity.txt"), "utf8");
const bodyRadiatorConductanceText = readFileSync(join(fixtures, "compare-body-radiator-conductance.txt"), "utf8");
const arrayBodyConductanceText = readFileSync(join(fixtures, "compare-array-body-conductance.txt"), "utf8");
const hottestText = readFileSync(join(fixtures, "case-hottest.txt"), "utf8");
const coldestText = readFileSync(join(fixtures, "case-coldest.txt"), "utf8");
const unpoweredText = readFileSync(join(fixtures, "case-unpowered.txt"), "utf8");
const exportA = readFileSync(join(fixtures, "export-a.txt"), "utf8");
const exportB = readFileSync(join(fixtures, "export-b.txt"), "utf8");
const schemeAText = readFileSync(join(repo, "configs", "schemes", "scheme-a.json"), "utf8");
const schemeBText = readFileSync(join(repo, "configs", "schemes", "scheme-b.json"), "utf8");

const fixture: DisplayFixture = {
  fixture: {
    role: "display_fixture",
    label: "模拟/未验证显示夹具",
    not_measured_data: true,
    not_validation_reference: true,
    scientific_status: "unverified",
    notice: DISPLAY_FIXTURE_NOTICE,
  },
  commands: [...FIXTURE_COMMANDS],
  cli_text: cliText,
  export_gltf: { scheme_a: exportA, scheme_b: exportB },
  gltf: { scheme_a: "fixtures/scheme-a.gltf", scheme_b: "fixtures/scheme-b.gltf" },
  compare: parseCompare(cliText),
  scheme_a: JSON.parse(schemeAText) as unknown,
  scheme_b: JSON.parse(schemeBText) as unknown,
  scheme_a_text: schemeAText,
  scheme_b_text: schemeBText,
  factors: {
    altitude: { cli_text: altitudeText, compare: parseCompare(altitudeText) },
    ltan: { cli_text: ltanText, compare: parseCompare(ltanText) },
    attitude: { cli_text: attitudeText, compare: parseCompare(attitudeText) },
    array_pointing: { cli_text: arrayPointingText, compare: parseCompare(arrayPointingText) },
    battery_capacity: { cli_text: batteryText, compare: parseCompare(batteryText) },
    battery_usable_fraction: { cli_text: batteryUsableFractionText, compare: parseCompare(batteryUsableFractionText) },
    battery_charge_discharge_efficiency: { cli_text: batteryChargeDischargeEfficiencyText, compare: parseCompare(batteryChargeDischargeEfficiencyText) },
    radiator_area: { cli_text: radiatorText, compare: parseCompare(radiatorText) },
    array_area: { cli_text: arrayAreaText, compare: parseCompare(arrayAreaText) },
    array_cell_efficiency: { cli_text: arrayCellEfficiencyText, compare: parseCompare(arrayCellEfficiencyText) },
    array_efficiency_temperature_coeff: { cli_text: arrayEfficiencyTemperatureCoeffText, compare: parseCompare(arrayEfficiencyTemperatureCoeffText) },
    array_packing_factor: { cli_text: arrayPackingFactorText, compare: parseCompare(arrayPackingFactorText) },
    iam: { cli_text: iamText, compare: parseCompare(iamText) },
    eol: { cli_text: eolText, compare: parseCompare(eolText) },
    line_loss: { cli_text: lineLossText, compare: parseCompare(lineLossText) },
    design_margin: { cli_text: designMarginText, compare: parseCompare(designMarginText) },
    array_solar_absorptance: { cli_text: arraySolarAbsorptanceText, compare: parseCompare(arraySolarAbsorptanceText) },
    array_substrate_solar_absorptance: { cli_text: arraySubstrateSolarAbsorptanceText, compare: parseCompare(arraySubstrateSolarAbsorptanceText) },
    eclipse_load: { cli_text: eclipseLoadText, compare: parseCompare(eclipseLoadText) },
    radiator_emissivity: { cli_text: radiatorEmissivityText, compare: parseCompare(radiatorEmissivityText) },
    radiator_solar_absorptance: { cli_text: radiatorSolarAbsorptanceText, compare: parseCompare(radiatorSolarAbsorptanceText) },
    albedo: { cli_text: albedoText, compare: parseCompare(albedoText) },
    earth_ir: { cli_text: earthIrText, compare: parseCompare(earthIrText) },
    sunlit_load: { cli_text: sunlitLoadText, compare: parseCompare(sunlitLoadText) },
    solar_declination: { cli_text: solarDeclinationText, compare: parseCompare(solarDeclinationText) },
    array_ir_emissivity: { cli_text: arrayIREmissivityText, compare: parseCompare(arrayIREmissivityText) },
    body_solar_absorptance: { cli_text: bodySolarAbsorptanceText, compare: parseCompare(bodySolarAbsorptanceText) },
    body_ir_emissivity: { cli_text: bodyIREmissivityText, compare: parseCompare(bodyIREmissivityText) },
    body_radiator_conductance: { cli_text: bodyRadiatorConductanceText, compare: parseCompare(bodyRadiatorConductanceText) },
    array_body_conductance: { cli_text: arrayBodyConductanceText, compare: parseCompare(arrayBodyConductanceText) },
  },
  cases: {
    hottest: { cli_text: hottestText, compare: parseCompare(hottestText) },
    coldest: { cli_text: coldestText, compare: parseCompare(coldestText) },
    unpowered: { cli_text: unpoweredText, compare: parseCompare(unpoweredText) },
  },
};

const out = join(fixtures, "compare.json");
writeFileSync(out, `${JSON.stringify(fixture, null, 2)}\n`);
copyFileSync(join(repo, "configs", "schemes", "scheme-a.json"), join(fixtures, "scheme-a.json"));
copyFileSync(join(repo, "configs", "schemes", "scheme-b.json"), join(fixtures, "scheme-b.json"));
console.log(out);
