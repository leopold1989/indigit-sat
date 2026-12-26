import { checkCatalogFixtures } from "./check-catalog.ts";
import { checkScreeningFixtures } from "./check-fixtures-screening.ts";
/**
 * 工作台夹具检查入口：按领域顺序执行各 check-fixtures-*.ts 模块。
 */
import { createCheckFixturesContext, finishCheckFixtures } from "./check-fixtures-shared.ts";
import { runCheckFixturesCompareMain } from "./check-fixtures-compare-main.ts";
import { runCheckFixturesFactorsOrbit } from "./check-fixtures-factors-orbit.ts";
import { runCheckFixturesFactorsPower } from "./check-fixtures-factors-power.ts";
import { runCheckFixturesFactorsThermal } from "./check-fixtures-factors-thermal.ts";
import { runCheckFixturesNamedCases } from "./check-fixtures-named-cases.ts";
import { runCheckFixturesBatchSweep } from "./check-fixtures-batch-sweep.ts";
import { runCheckFixturesTradeInspect } from "./check-fixtures-trade-inspect.ts";
import { runCheckFixturesPartition } from "./check-fixtures-partition.ts";
import { runCheckFixturesProvenance } from "./check-fixtures-provenance.ts";
import { runCheckFixturesReports } from "./check-fixtures-reports.ts";
import { runCheckFixturesExportPayloadFiles } from "./check-fixtures-export-files.ts";
import { runCheckFixturesExportUi } from "./check-fixtures-export-ui.ts";
import { runCheckFixturesEarthSchematic } from "./check-fixtures-earth-schematic.ts";

const ctx = createCheckFixturesContext();
runCheckFixturesCompareMain(ctx);
runCheckFixturesFactorsOrbit(ctx);
runCheckFixturesFactorsPower(ctx);
runCheckFixturesFactorsThermal(ctx);
runCheckFixturesNamedCases(ctx.fixture);
runCheckFixturesBatchSweep();
checkScreeningFixtures();
await checkCatalogFixtures();
runCheckFixturesTradeInspect(ctx.parsed, ctx.arrayBodyConductanceOnly, ctx.bodyRadiatorConductanceOnly);
runCheckFixturesPartition(ctx);
runCheckFixturesProvenance(ctx);
runCheckFixturesReports(ctx);
runCheckFixturesExportPayloadFiles(ctx.fixture);
runCheckFixturesExportUi(ctx.fixture);
runCheckFixturesEarthSchematic();
finishCheckFixtures(ctx.parsed.rows.length, ctx.provenance.length);