import { CASE_VIEWS, FACTOR_VIEWS } from "./audit-keys.ts";
import type { CaseKey, FactorKey } from "./audit-keys.ts";
import type { DisplayFixture } from "./types.ts";
import type { LoadedExportText } from "./export-view-types.ts";

export type { ExportView } from "./export-view-types.ts";
export type { LoadedExportText, ExportFile } from "./export-view-types.ts";

export {
  ACCESS_EXPORT_FILE,
  ACCESS_EXPORT_IDS,
  CASE_EXPORT_FILES,
  COMPARE_EXPORT_FILE,
  CONDUCTANCE_NETWORK_EXPORT_FILE,
  COVERAGE_EXPORT_FILE,
  FACTOR_EXPORT_FILES,
  ISL_EXPORT_FILE,
  LAUNCH_EXPORT_FILE,
  REFERENCE_EXPORT_FILE,
  VALIDATION_EXPORT_FILE,
} from "./export-view-files.ts";

export {
  currentNavHref,
  exportControlName,
  exportControlText,
  exportFile,
  exportViewFromHash,
} from "./export-view-resolve.ts";

export function loadedExportFromFixture(
  fixture: DisplayFixture,
  accessText: string | undefined,
  referenceText: string | undefined,
  launchText: string | undefined = undefined,
  coverageText: string | undefined = undefined,
  networkText: string | undefined = undefined,
  islText: string | undefined = undefined,
  validationText: string | undefined = undefined,
): LoadedExportText {
  const factors = {} as Record<FactorKey, string>;
  for (const view of FACTOR_VIEWS) {
    factors[view.key] = fixture.factors[view.key].cli_text;
  }
  const cases = {} as Record<CaseKey, string>;
  for (const view of CASE_VIEWS) {
    cases[view.key] = fixture.cases[view.key].cli_text;
  }
  return {
    compareText: fixture.cli_text,
    factors,
    cases,
    accessText,
    referenceText,
    launchText,
    coverageText,
    networkText,
    islText,
    validationText,
  };
}