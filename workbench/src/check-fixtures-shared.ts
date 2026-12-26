import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { parseCompare } from "./parse-compare.ts";
import { FACTOR_EXPORT_FILES } from "./export-view.ts";
import { FACTOR_VIEWS, type FactorKey } from "./partition.ts";
import { buildProvenance } from "./provenance.ts";
import type { DisplayFixture, ParsedCompare } from "./types.ts";

/** 工作台 check-fixtures 共享夹具路径、断言收集与源码拼接辅助。 */
export const workbench = dirname(dirname(fileURLToPath(import.meta.url)));
export const fixtures = join(workbench, "public", "fixtures");
export const repo = dirname(workbench);
export const errors: string[] = [];

export function expect(condition: boolean, message: string): void {
  if (!condition) errors.push(message);
}

export function readWorkbenchSrc(name: string): string {
  return readFileSync(join(workbench, "src", name), "utf8");
}

export function concatWorkbenchSrc(names: readonly string[]): string {
  return names.map((name) => readWorkbenchSrc(name)).join("\n");
}

export const secondarySplitFiles = [
  "render-secondary.ts",
  "render-secondary-network.ts",
  "render-secondary-isl.ts",
  "render-secondary-validation.ts",
  "render-secondary-launch.ts",
  "render-secondary-coverage.ts",
  "render-secondary-shared.ts",
] as const;

export const detailSplitFiles = [
  "render-detail-views.ts",
  "render-detail-geometry.ts",
  "render-detail-basis.ts",
  "render-detail-imaging.ts",
  "render-detail-chrome.ts",
  "render-detail-schemes.ts",
] as const;

export const secondarySourceJoined = concatWorkbenchSrc(secondarySplitFiles);
export const detailSourceJoined = concatWorkbenchSrc(detailSplitFiles);

export type FactorFileMap = Record<FactorKey, { text: string; parsed: ParsedCompare }>;

export interface CheckFixturesContext {
  cliText: string;
  fixture: DisplayFixture;
  parsed: ParsedCompare;
  factorFile: FactorFileMap;
  altitude: ParsedCompare;
  ltanOnly: ParsedCompare;
  attitudeOnly: ParsedCompare;
  arrayPointingOnly: ParsedCompare;
  batteryOnly: ParsedCompare;
  batteryUsableFractionOnly: ParsedCompare;
  batteryChargeDischargeEfficiencyOnly: ParsedCompare;
  radiatorOnly: ParsedCompare;
  arrayAreaOnly: ParsedCompare;
  arrayCellEfficiencyOnly: ParsedCompare;
  arrayEfficiencyTemperatureCoeffOnly: ParsedCompare;
  arrayPackingFactorOnly: ParsedCompare;
  iamOnly: ParsedCompare;
  eolOnly: ParsedCompare;
  lineLossOnly: ParsedCompare;
  designMarginOnly: ParsedCompare;
  arraySolarAbsorptanceOnly: ParsedCompare;
  arraySubstrateSolarAbsorptanceOnly: ParsedCompare;
  eclipseLoadOnly: ParsedCompare;
  radiatorEmissivityOnly: ParsedCompare;
  radiatorSolarAbsorptanceOnly: ParsedCompare;
  albedoOnly: ParsedCompare;
  earthIrOnly: ParsedCompare;
  sunlitLoadOnly: ParsedCompare;
  solarDeclinationOnly: ParsedCompare;
  arrayIREmissivityOnly: ParsedCompare;
  bodySolarAbsorptanceOnly: ParsedCompare;
  bodyIREmissivityOnly: ParsedCompare;
  bodyRadiatorConductanceOnly: ParsedCompare;
  arrayBodyConductanceOnly: ParsedCompare;
  firstPaintFiles: string[];
  provenance: ReturnType<typeof buildProvenance>;
}

export function createCheckFixturesContext(): CheckFixturesContext {
  const cliText = readFileSync(join(fixtures, "compare.txt"), "utf8");
  const fixture = JSON.parse(readFileSync(join(fixtures, "compare.json"), "utf8")) as DisplayFixture;
  const parsed = parseCompare(cliText);
  const factorFile = Object.fromEntries(
    FACTOR_VIEWS.map((view) => {
      const text = readFileSync(join(fixtures, FACTOR_EXPORT_FILES[view.key]), "utf8");
      return [view.key, { text, parsed: parseCompare(text) }];
    }),
  ) as FactorFileMap;
  for (const view of FACTOR_VIEWS) {
    const file = factorFile[view.key];
    const published = fixture.factors[view.key];
    expect(
      published.cli_text === file.text && JSON.stringify(published.compare) === JSON.stringify(file.parsed),
      `${view.label}单因素夹具与命令行文本不一致`,
    );
  }
  return {
    cliText,
    fixture,
    parsed,
    factorFile,
    altitude: factorFile.altitude.parsed,
    ltanOnly: factorFile.ltan.parsed,
    attitudeOnly: factorFile.attitude.parsed,
    arrayPointingOnly: factorFile.array_pointing.parsed,
    batteryOnly: factorFile.battery_capacity.parsed,
    batteryUsableFractionOnly: factorFile.battery_usable_fraction.parsed,
    batteryChargeDischargeEfficiencyOnly: factorFile.battery_charge_discharge_efficiency.parsed,
    radiatorOnly: factorFile.radiator_area.parsed,
    arrayAreaOnly: factorFile.array_area.parsed,
    arrayCellEfficiencyOnly: factorFile.array_cell_efficiency.parsed,
    arrayEfficiencyTemperatureCoeffOnly: factorFile.array_efficiency_temperature_coeff.parsed,
    arrayPackingFactorOnly: factorFile.array_packing_factor.parsed,
    iamOnly: factorFile.iam.parsed,
    eolOnly: factorFile.eol.parsed,
    lineLossOnly: factorFile.line_loss.parsed,
    designMarginOnly: factorFile.design_margin.parsed,
    arraySolarAbsorptanceOnly: factorFile.array_solar_absorptance.parsed,
    arraySubstrateSolarAbsorptanceOnly: factorFile.array_substrate_solar_absorptance.parsed,
    eclipseLoadOnly: factorFile.eclipse_load.parsed,
    radiatorEmissivityOnly: factorFile.radiator_emissivity.parsed,
    radiatorSolarAbsorptanceOnly: factorFile.radiator_solar_absorptance.parsed,
    albedoOnly: factorFile.albedo.parsed,
    earthIrOnly: factorFile.earth_ir.parsed,
    sunlitLoadOnly: factorFile.sunlit_load.parsed,
    solarDeclinationOnly: factorFile.solar_declination.parsed,
    arrayIREmissivityOnly: factorFile.array_ir_emissivity.parsed,
    bodySolarAbsorptanceOnly: factorFile.body_solar_absorptance.parsed,
    bodyIREmissivityOnly: factorFile.body_ir_emissivity.parsed,
    bodyRadiatorConductanceOnly: factorFile.body_radiator_conductance.parsed,
    arrayBodyConductanceOnly: factorFile.array_body_conductance.parsed,
    firstPaintFiles: ["compare.txt", "scheme-a.json", "scheme-b.json", "export-a.txt", "export-b.txt", "imaging-access.json"],
    provenance: [],
  };
}

export function finishCheckFixtures(rowCount: number, provenanceLength: number): void {
  if (errors.length > 0) {
    for (const error of errors) console.error(error);
    process.exit(1);
  }
  console.log(`fixtures ok: ${String(rowCount)} value rows, ${String(provenanceLength)} provenance items`);
}
