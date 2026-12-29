import { checkScreeningPack } from "./check-screening-pack.ts";
import { checkReview } from "./check-review.ts";
import { checkCatalog } from "./check-catalog.ts";
import { checkScreening } from "./check-unit-screening.ts";
/**
 * 工作台无 mock 单元检查入口：按领域顺序执行各 check-unit-*.ts 模块。
 */
import { createCheckUnitContext, finishCheckUnit } from "./check-unit-shared.ts";
import { runCheckUnitCompareBatch } from "./check-unit-compare-batch.ts";
import { runCheckUnitSweepGrid } from "./check-unit-sweep-grid.ts";
import { runCheckUnitBriefSummary } from "./check-unit-brief-summary.ts";
import { runCheckUnitFactorsExport } from "./check-unit-factors-export.ts";
import { runCheckUnitAccessExport } from "./check-unit-access-export.ts";
import { runCheckUnitCasesGeometry } from "./check-unit-cases-geometry.ts";
import { runCheckUnitProvenanceLaunch } from "./check-unit-provenance-launch.ts";
import { runCheckUnitValidationExport } from "./check-unit-validation-export.ts";
import { runCheckUnitConductanceNetwork } from "./check-unit-conductance-network.ts";
import { runCheckUnitUiInteraction } from "./check-unit-ui-interaction.ts";
import { runCheckUnitRenderSource } from "./check-unit-render-source.ts";
import { runCheckUnitViewSplits } from "./check-unit-view-splits.ts";
import { runCheckUnitPureParse } from "./check-unit-pure-parse.ts";
import { runCheckUnitPureDisplay } from "./check-unit-pure-display.ts";

const ctx = createCheckUnitContext();
runCheckUnitCompareBatch(ctx);
runCheckUnitSweepGrid(ctx);
checkScreening();
await checkScreeningPack();
await checkCatalog();
await checkReview();
runCheckUnitBriefSummary(ctx);
runCheckUnitFactorsExport(ctx);
runCheckUnitAccessExport(ctx);
runCheckUnitCasesGeometry(ctx);
runCheckUnitProvenanceLaunch(ctx);
runCheckUnitValidationExport(ctx);
runCheckUnitConductanceNetwork(ctx);
runCheckUnitUiInteraction(ctx);
await runCheckUnitRenderSource(ctx);
runCheckUnitViewSplits(ctx);
runCheckUnitPureParse(ctx);
runCheckUnitPureDisplay(ctx);
finishCheckUnit();
